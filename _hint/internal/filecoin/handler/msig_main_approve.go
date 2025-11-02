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
// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"
// 	"fm-go-rpc/utils"

// 	"github.com/sirupsen/logrus"
// )

// type approveType uint8

// const (
// 	_ approveType = iota
// 	withdraw
// 	borrow
// )

// func (s *FilecoinServer) MSigMainApprove(ctx context.Context, req *fmpb.MSigMainApproveRequest) (*fmpb.MSigMainApproveResponse, error) {
// 	var txCID string
// 	switch approveType(req.ApproveType) {
// 	case withdraw:
// 		_, filAmount, uuid, approveStatus, msigId, err := query.GetTxDetailsFromLiquidityTxLiquidId(req.TxId)
// 		if err != nil {
// 			types.JsonLog.Errorf("fail to get data from liquidity tx's liquidity id: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("fail to get data from liquidity tx's liquidity id: %v", err)
// 		}

// 		// switch txType {
// 		// case "msig_withdraw":
// 		// 	if approveStatus != "propose_accept" {
// 		// 		types.JsonLog.Errorf("not accepted msig withdraw propose")
// 		// 		return &fmpb.MSigMainApproveResponse{
// 		// 			Success: false,
// 		// 			Cid:     "",
// 		// 		}, fmt.Errorf("not accepted msig withdraw propose")
// 		// 	}
// 		// case "msig_borrow":
// 		if approveStatus != "propose_accept" {
// 			types.JsonLog.Errorf("not accepted msig borrow propose")
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("not accepted msig borrow propose")
// 		}
// 		// default:
// 		// 	types.JsonLog.Errorf("unknown tx type")
// 		// 	return &fmpb.MSigMainApproveResponse{
// 		// 		Success: false,
// 		// 		Cid:     "",
// 		// 	}, fmt.Errorf("unknown tx type")
// 		// }

// 		msg, msgCID, err := message.MSigMainApprove(0, msigId)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to make message: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("error to make message: %v", err)
// 		}
// 		signedMessage, err := kms.SignMessageFilecoin(2, types.MAIN_AWS_KEY_ID, msg, msgCID)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to sign message: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("error to sign message: %v", err)
// 		}
// 		txCID, err = message.MpoolPush(signedMessage)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to mpool push: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("error to mpool push: %v", err)
// 		}
// 		approveStatus = "approve_pending"

// 		updateLiquidityTx := &models.LiquidityTx{
// 			LiquidID:      req.TxId,
// 			TxMessage:     &txCID,
// 			ApproveStatus: &approveStatus,
// 		}
// 		err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
// 		if err != nil {
// 			types.JsonLog.Errorf("fail to update msig approve withdraw liquidity tx db: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("fail to update msig approve withdraw liquidity tx db: %v", err)
// 		}

// 		txVariables := map[string]interface{}{
// 			"txId":      req.TxId,
// 			"filAmount": filAmount,
// 		}
// 		txVariablesJSON, err := json.Marshal(txVariables)
// 		if err != nil {
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("JSON 변환 실패: %v", err)
// 		}

// 		query.InsertSyncerTask(uint8(syncer.LpPoolApproveWithdraw), uuid, txCID, string(txVariablesJSON))

// 		message := fmt.Sprintf("DB withdraw tx table index: %d\n amount: %s\n txCID: %s", req.TxId, filAmount, txCID)
// 		err = utils.SendSlackNotification("출금 2차 승인 진행중", types.TX_SLACK_CHANNEL, message)
// 		if err != nil {
// 			logrus.WithFields(logrus.Fields{
// 				"error": err.Error(),
// 			}).Error("Failed to send Slack notification")
// 		}
// 	case borrow:
// 		_, filAmount, uuid, approveStatus, msigId, err := query.GetTxDetailsFromBorrowTxBorrowId(req.TxId)
// 		if err != nil {
// 			types.JsonLog.Errorf("fail to get data from borrow tx's borrow id: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("fail to get data from borrow tx's borrow id: %v", err)
// 		}

// 		// switch txType {
// 		// case "msig_withdraw":
// 		// 	if approveStatus != "propose_accept" {
// 		// 		types.JsonLog.Errorf("not accepted msig withdraw propose")
// 		// 		return &fmpb.MSigMainApproveResponse{
// 		// 			Success: false,
// 		// 			Cid:     "",
// 		// 		}, fmt.Errorf("not accepted msig withdraw propose")
// 		// 	}
// 		// case "msig_borrow":
// 		if approveStatus != "propose_accept" {
// 			types.JsonLog.Errorf("not accepted msig borrow propose")
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("not accepted msig borrow propose")
// 		}
// 		// default:
// 		// 	types.JsonLog.Errorf("unknown tx type")
// 		// 	return &fmpb.MSigMainApproveResponse{
// 		// 		Success: false,
// 		// 		Cid:     "",
// 		// 	}, fmt.Errorf("unknown tx type")
// 		// }

// 		msg, msgCID, err := message.MSigMainApprove(0, msigId)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to make message: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("error to make message: %v", err)
// 		}
// 		signedMessage, err := kms.SignMessageFilecoin(2, types.MAIN_AWS_KEY_ID, msg, msgCID)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to sign message: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("error to sign message: %v", err)
// 		}
// 		txCID, err = message.MpoolPush(signedMessage)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to mpool push: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("error to mpool push: %v", err)
// 		}
// 		approveStatus = "approve_pending"

// 		updateBorrowTx := &models.BorrowTx{
// 			BorrowID:      req.TxId,
// 			TxMessage:     &txCID,
// 			ApproveStatus: &approveStatus,
// 		}
// 		err = query.UpdateBorrowTxDetails(nil, updateBorrowTx)
// 		if err != nil {
// 			types.JsonLog.Errorf("fail to update msig approve borrow tx db: %v", err)
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("fail to update msig approve borrow tx db: %v", err)
// 		}

// 		txVariables := map[string]interface{}{
// 			"txId":      req.TxId,
// 			"filAmount": filAmount,
// 		}
// 		txVariablesJSON, err := json.Marshal(txVariables)
// 		if err != nil {
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("JSON 변환 실패: %v", err)
// 		}
// 		query.InsertSyncerTask(uint8(syncer.BpPoolApproveBorrow), uuid, txCID, string(txVariablesJSON))

// 		message := fmt.Sprintf("DB borrow tx table index: %d\n amount: %s\n txCID: %s", req.TxId, filAmount, txCID)
// 		err = utils.SendSlackNotification("대출 2차 승인 진행중", types.TX_SLACK_CHANNEL, message)
// 		if err != nil {
// 			logrus.WithFields(logrus.Fields{
// 				"error": err.Error(),
// 			}).Error("Failed to send Slack notification")
// 		}
// 	}

// 	// go func() {
// 	// 	types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
// 	// 	receipt, err := view.CheckMessageStatus(txCID)
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("메시지 상태 확인 오류: %v\n", err)
// 	// 		return
// 	// 	}
// 	// 	types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

// 	// 	var approveReturn multisig.ApproveReturn

// 	// 	err = approveReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("approve return decoding error: %v\n", err)
// 	// 		return
// 	// 	}
// 	// 	ethReturnBytes, err := view.LotusDecodingCbor(approveReturn.Ret)
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("fail to decoding cbor: %v", err)
// 	// 		return
// 	// 	}
// 	// 	switch txType {
// 	// 	case "msig_withdraw":
// 	// 		if approveReturn.Applied && approveReturn.Code == 0 {
// 	// 			WithdrawApproveSuccess(ethReturnBytes, uuid, req.TxId, filAmount, txCID)
// 	// 		} else {
// 	// 			WithdrawApproveFail(approveReturn, req.TxId)
// 	// 		}
// 	// 	case "msig_borrow":
// 	// 		if approveReturn.Applied && approveReturn.Code == 0 {
// 	// 			BorrowApproveSuccess(ethReturnBytes, uuid, req.TxId, txCID)
// 	// 		} else {
// 	// 			BorrowApproveFail(approveReturn, req.TxId)
// 	// 		}
// 	// 	default:
// 	// 		types.JsonLog.Error("approve goroutine: unknown tx type")
// 	// 	}
// 	// }()

// 	return &fmpb.MSigMainApproveResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
