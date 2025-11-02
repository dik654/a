package server

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query/models"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/view"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
)

func (s *FilecoinServer) MSigProposePoolWithdraw(ctx context.Context, req *fmpb.MSigProposePoolWithdrawRequest) (*fmpb.MSigProposePoolWithdrawResponse, error) {
	amount := view.RemoveDotFromNumberString(req.Amount)
	msg, msgCID, _, err := message.MSigProposePoolWithdraw(req.FromF1Address, req.ToFilAddress, amount)
	if err != nil {
		types.JsonLog.Errorf("error to sign message: %v", err)
		return &fmpb.MSigProposePoolWithdrawResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to make message: %v", err)
	}

	signedMessage, err := kms.SignMessage(1, types.SUB_AWS_KEY_ID, msg, msgCID)
	if err != nil {
		types.JsonLog.Errorf("error to sign message: %v", err)
		return &fmpb.MSigProposePoolWithdrawResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to sign message: %v", err)
	}

	txCID, err := message.MpoolPush(signedMessage)
	if err != nil {
		types.JsonLog.Errorf("error to mpool push: %v", err)
		return &fmpb.MSigProposePoolWithdrawResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to mpool push: %v", err)
	}

	// TODO syncer에 넣기

	// liquidity tx update
	liquidId, err := strconv.ParseUint(req.LiquidId, 10, 64)
	if err != nil {
		types.JsonLog.Errorf("fail to parse liquid id string to int64: %v", err)
		return &fmpb.MSigProposePoolWithdrawResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("fail to parse liquid id string to int64: %v", err)
	}

	status := "출금진행중"
	txType := "msig_withdraw"
	approveStatus := "propose_pending"
	// amountBig := data[0].(*big.Int)
	// totalGasFeeBig := data[1].(*big.Int)
	// sendAmount := new(big.Int)
	// sendAmountDB := view.InsertDecimalPoint(sendAmount.Sub(amountBig, totalGasFeeBig).String())
	updateLiquidityTx := &models.LiquidityTx{
		LiquidID:      liquidId,
		FilAmount:     &req.Amount,
		Status:        &status,
		Type:          &txType,
		TxMessage:     &txCID,
		ApproveStatus: &approveStatus,
	}

	err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
	if err != nil {
		types.JsonLog.Errorf("error to update db liquidy tx: %v", err)
		return &fmpb.MSigProposePoolWithdrawResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to update db liquidy tx: %v", err)
	}

	go func() {
		types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
		receipt, err := view.CheckMessageStatus(txCID)
		if err != nil {
			types.Log.Errorf("메시지 상태 확인 오류: %v\n", err)
			return
		}
		types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

		var proposeReturn multisig.ProposeReturn

		err = proposeReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
		if err != nil {
			types.Log.Errorf("CBOR 디코딩 오류: %v", err)
			return
		}
		if err != nil {
			types.Log.Errorf("반환 값 디코딩 오류: %v\n", err)
			return
		}

		if receipt.ExitCode == 0 {
			approveStatus := "propose_accept"
			txId := fmt.Sprintf("%d", uint64(proposeReturn.TxnID))
			updateLiquidityTx := &models.LiquidityTx{
				LiquidID:      liquidId,
				ApproveStatus: &approveStatus,
				MSigID:        &txId,
			}
			err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
			if err != nil {
				types.Log.Errorf("error to update propose withdraw accept db liquidity tx: %v", err)
			}
		} else {
			ethReturnBytes, err := view.LotusDecodingCbor(proposeReturn.Ret)
			if err != nil {
				types.JsonLog.Errorf("error to decoding return cbor: %v", err)
				return
			}
			ethReturnString := hex.EncodeToString(ethReturnBytes)
			approveStatus := "propose_failed:" + receipt.ExitCode.Error()
			updateLiquidityTx := &models.LiquidityTx{
				LiquidID:      liquidId,
				ApproveStatus: &approveStatus,
				MSigID:        &ethReturnString,
			}
			err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
			if err != nil {
				types.Log.Errorf("error to update propose withdraw fail db liquidity tx: %v", err)
			}
		}
	}()

	return &fmpb.MSigProposePoolWithdrawResponse{
		Success: true,
		Cid:     txCID,
	}, nil
}
