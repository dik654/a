package server

import (
	"bytes"
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query/models"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/view"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
)

func (s *FilecoinServer) MSigMainApprove(ctx context.Context, req *fmpb.MSigMainApproveRequest) (*fmpb.MSigMainApproveResponse, error) {
	var txType, filAmount, userId, txCID, approveStatus, msigId string
	var err error
	switch req.ApproveType {
	case 1:
		txType, filAmount, userId, approveStatus, msigId, err = query.GetTxDetailsFromLiquidityTxLiquidId(req.TxId)
		if err != nil {
			types.JsonLog.Errorf("fail to get data from liquidity tx's liquidity id: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("fail to get data from liquidity tx's liquidity id: %v", err)
		}

		var msigType uint8
		switch txType {
		case "msig_withdraw":
			if approveStatus != "propose_accept" {
				types.JsonLog.Errorf("not accepted msig withdraw propose")
				return &fmpb.MSigMainApproveResponse{
					Success: false,
					Cid:     "",
				}, fmt.Errorf("not accepted msig withdraw propose")
			}
		case "msig_borrow":
			if approveStatus != "propose_accept" {
				types.JsonLog.Errorf("not accepted msig borrow propose")
				return &fmpb.MSigMainApproveResponse{
					Success: false,
					Cid:     "",
				}, fmt.Errorf("not accepted msig borrow propose")
			}
		default:
			types.JsonLog.Errorf("unknown tx type")
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("unknown tx type")
		}

		msg, msgCID, err := message.MSigMainApprove(msigType, msigId)
		if err != nil {
			types.JsonLog.Errorf("error to make message: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("error to make message: %v", err)
		}
		signedMessage, err := kms.SignMessage(2, types.MAIN_AWS_KEY_ID, msg, msgCID)
		if err != nil {
			types.JsonLog.Errorf("error to sign message: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("error to sign message: %v", err)
		}
		txCID, err = message.MpoolPush(signedMessage)
		if err != nil {
			types.JsonLog.Errorf("error to mpool push: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("error to mpool push: %v", err)
		}
		approveStatus := "approve_pending"

		updateLiquidityTx := &models.LiquidityTx{
			LiquidID:      req.TxId,
			TxMessage:     &txCID,
			ApproveStatus: &approveStatus,
		}
		err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
		if err != nil {
			types.JsonLog.Errorf("fail to update msig approve withdraw liquidity tx db: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("fail to update msig approve withdraw liquidity tx db: %v", err)
		}
	case 2:
		txType, filAmount, userId, approveStatus, msigId, err = query.GetTxDetailsFromBorrowTxBorrowId(req.TxId)
		if err != nil {
			types.JsonLog.Errorf("fail to get data from borrow tx's borrow id: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("fail to get data from borrow tx's borrow id: %v", err)
		}

		var msigType uint8
		switch txType {
		case "msig_withdraw":
			if approveStatus != "propose_accept" {
				types.JsonLog.Errorf("not accepted msig withdraw propose")
				return &fmpb.MSigMainApproveResponse{
					Success: false,
					Cid:     "",
				}, fmt.Errorf("not accepted msig withdraw propose")
			}
		case "msig_borrow":
			if approveStatus != "propose_accept" {
				types.JsonLog.Errorf("not accepted msig borrow propose")
				return &fmpb.MSigMainApproveResponse{
					Success: false,
					Cid:     "",
				}, fmt.Errorf("not accepted msig borrow propose")
			}
		default:
			types.JsonLog.Errorf("unknown tx type")
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("unknown tx type")
		}

		msg, msgCID, err := message.MSigMainApprove(msigType, msigId)
		if err != nil {
			types.JsonLog.Errorf("error to make message: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("error to make message: %v", err)
		}
		signedMessage, err := kms.SignMessage(2, types.MAIN_AWS_KEY_ID, msg, msgCID)
		if err != nil {
			types.JsonLog.Errorf("error to sign message: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("error to sign message: %v", err)
		}
		txCID, err = message.MpoolPush(signedMessage)
		if err != nil {
			types.JsonLog.Errorf("error to mpool push: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("error to mpool push: %v", err)
		}
		approveStatus := "approve_pending"

		updateBorrowTx := &models.BorrowTx{
			BorrowID:      req.TxId,
			TxMessage:     &txCID,
			ApproveStatus: &approveStatus,
		}
		err = query.UpdateBorrowTxDetails(nil, updateBorrowTx)
		if err != nil {
			types.JsonLog.Errorf("fail to update msig approve withdraw liquidity tx db: %v", err)
			return &fmpb.MSigMainApproveResponse{
				Success: false,
				Cid:     "",
			}, fmt.Errorf("fail to update msig approve withdraw liquidity tx db: %v", err)
		}
	}

	go func() {
		types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
		receipt, err := view.CheckMessageStatus(txCID)
		if err != nil {
			types.JsonLog.Errorf("메시지 상태 확인 오류: %v\n", err)
			return
		}
		types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

		var approveReturn multisig.ApproveReturn

		err = approveReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
		if err != nil {
			types.JsonLog.Errorf("approve return decoding error: %v\n", err)
			return
		}
		ethReturnBytes, err := view.LotusDecodingCbor(approveReturn.Ret)
		if err != nil {
			types.JsonLog.Errorf("fail to decoding cbor: %v", err)
			return
		}
		switch txType {
		case "msig_withdraw":
			if approveReturn.Applied && approveReturn.Code == 0 {
				WithdrawApproveSuccess(ethReturnBytes, userId, req.TxId, filAmount, txCID)
			} else {
				WithdrawApproveFail(approveReturn, req.TxId)
			}
		case "msig_borrow":
			if approveReturn.Applied && approveReturn.Code == 0 {
				BorrowApproveSuccess(ethReturnBytes, userId, req.TxId, txCID)
			} else {
				BorrowApproveFail(approveReturn, req.TxId)
			}
		default:
			types.JsonLog.Error("approve goroutine: unknown tx type")
		}
	}()

	return &fmpb.MSigMainApproveResponse{
		Success: true,
		Cid:     txCID,
	}, nil
}
