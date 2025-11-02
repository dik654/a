package handler

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	"fm-go-rpc/internal/filecoin/message"
// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/internal/filecoin/syncer"
// 	"fm-go-rpc/internal/chains/filecoin/view"
// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"
// 	"fm-go-rpc/utils"

// 	"github.com/sirupsen/logrus"
// )

// func (s *FilecoinServer) MSigProposePoolBorrow(ctx context.Context, req *fmpb.MSigProposePoolBorrowRequest) (*fmpb.MSigProposePoolBorrowResponse, error) {
// 	userMiddleFilAddress, err := query.GetBpF1AddressFromBorrowTxBorrowId(req.BorrowId)
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to get user middle wallet from borrow_tx borrow_id: %v", err)
// 		return &fmpb.MSigProposePoolBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to get user middle wallet from borrow_tx borrow_id: %v", err)
// 	}
// 	amount := view.RemoveDotFromNumberString(req.Amount)
// 	msg, msgCID, err := message.MSigProposePoolBorrow(userMiddleFilAddress, req.ToFilAddress, amount)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to make message: %v", err)
// 		return &fmpb.MSigProposePoolBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := kms.SignMessageFilecoin(1, types.SUB_AWS_KEY_ID, msg, msgCID)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to sign message: %v", err)
// 		return &fmpb.MSigProposePoolBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to mpool push: %v", err)
// 		return &fmpb.MSigProposePoolBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	// TODO syncer에 넣기

// 	// borrow_tx UPDATE

// 	status := "대출진행중"
// 	txType := "msig_borrow"
// 	approveStatus := "propose_pending"
// 	// amountBig := data[0].(*big.Int)
// 	// totalGasFeeBig := data[1].(*big.Int)
// 	// sendAmount := new(big.Int)
// 	// sendAmountDB := view.InsertDecimalPoint(sendAmount.Sub(amountBig, totalGasFeeBig).String())
// 	updateBorrowTx := &models.BorrowTx{
// 		BorrowID:      req.BorrowId,
// 		BorrowAmount:  &req.Amount,
// 		BorrowStatus:  &status,
// 		Type:          &txType,
// 		TxMessage:     &txCID,
// 		ApproveStatus: &approveStatus,
// 	}

// 	err = query.UpdateBorrowTxDetails(nil, updateBorrowTx)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to update db liquidy tx: %v", err)
// 		return &fmpb.MSigProposePoolBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to update db liquidy tx: %v", err)
// 	}

// 	txVariables := map[string]interface{}{
// 		"txId": req.BorrowId,
// 	}
// 	txVariablesJSON, err := json.Marshal(txVariables)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("JSON 변환 실패: %v", err)
// 	}
// 	err = query.InsertSyncerTask(uint8(syncer.BpPoolProposeBorrow), "", txCID, string(txVariablesJSON))
// 	if err != nil {
// 		types.JsonLog.Errorf("error to insert syncer task: %v", err)
// 	}

// 	message := fmt.Sprintf("DB borrow tx table index: %d\n amount: %s\n txCID: %s", req.BorrowId, req.Amount, txCID)
// 	err = utils.SendSlackNotification("대출 1차 승인 진행중", types.TX_SLACK_CHANNEL, message)
// 	if err != nil {
// 		logrus.WithFields(logrus.Fields{
// 			"error": err.Error(),
// 		}).Error("Failed to send Slack notification")
// 	}

// 	// go func() {
// 	// 	types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
// 	// 	receipt, err := view.CheckMessageStatus(txCID)
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("메시지 상태 확인 오류: %v\n", err)
// 	// 		return
// 	// 	}
// 	// 	types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

// 	// 	var proposeReturn multisig.ProposeReturn

// 	// 	err = proposeReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("CBOR 디코딩 오류: %v", err)
// 	// 		return
// 	// 	}

// 	// 	if receipt.ExitCode == 0 {
// 	// 		approveStatus := "propose_accept"
// 	// 		txId := fmt.Sprintf("%d", uint64(proposeReturn.TxnID))
// 	// 		updateBorrowTx := &models.BorrowTx{
// 	// 			BorrowID:      req.BorrowId,
// 	// 			ApproveStatus: &approveStatus,
// 	// 			TxMessage:     &txCID,
// 	// 			MSigID:        &txId,
// 	// 		}
// 	// 		err = query.UpdateBorrowTxDetails(nil, updateBorrowTx)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("error to update propose withdraw accept db liquidity tx: %v", err)
// 	// 			return
// 	// 		}
// 	// 	} else {
// 	// 		ethReturnBytes, err := view.LotusDecodingCbor(proposeReturn.Ret)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("error to decoding return cbor: %v", err)
// 	// 			return
// 	// 		}
// 	// 		ethReturnString := hex.EncodeToString(ethReturnBytes)
// 	// 		approveStatus := "propose_failed:" + receipt.ExitCode.Error()
// 	// 		updateBorrowTx := &models.BorrowTx{
// 	// 			BorrowID:      req.BorrowId,
// 	// 			ApproveStatus: &approveStatus,
// 	// 			TxMessage:     &txCID,
// 	// 			MSigID:        &ethReturnString,
// 	// 		}
// 	// 		err = query.UpdateBorrowTxDetails(nil, updateBorrowTx)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("error to update propose withdraw fail db liquidity tx: %v", err)
// 	// 			return
// 	// 		}
// 	// 		return
// 	// 	}
// 	// }()

// 	return &fmpb.MSigProposePoolBorrowResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
