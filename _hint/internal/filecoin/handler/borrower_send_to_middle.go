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
// )

// func (s *FilecoinServer) UserSendToMiddle(ctx context.Context, req *fmpb.UserSendToMiddleRequest) (*fmpb.UserSendToMiddleResponse, error) {
// 	// TODO 현재 유보금을 유저 aws 주소에 넣어놓는 방식으로는
// 	// 유보금으로 이자를 갚는건지 실제로 내서 갚는건지 체크가 불가능

// 	// 가스비가 백엔드에서 처리되고 있음
// 	// 갚아야할 양 보여줄 때 "갚아야할 양 + 고정된 수수료 수치"

// 	amount := view.RemoveDotFromNumberString(req.Amount)
// 	msg, msgCID, err := message.JustSendMessage(0, req.FromF1Address, types.MIDDLE_AWS_ADDRESS, amount)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to make message: %v", err)
// 		return &fmpb.UserSendToMiddleResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := kms.SignMessageFilecoin(0, req.FromKeyId, msg, msgCID)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to sign message: %v", err)
// 		return &fmpb.UserSendToMiddleResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to mpool push: %v", err)
// 		return &fmpb.UserSendToMiddleResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	status := "이자상환진행중"
// 	repaymentType := "repayment_fee_pending"
// 	// bp_repayment_tx UPDATE
// 	updateRepaymentTx := &models.RepaymentTx{
// 		RepaymentTxID:   req.RepaymentTxId,
// 		RepaymentStatus: &status,
// 		RepaymentType:   &repaymentType,
// 		TxMessage:       &txCID,
// 	}
// 	query.UpdateRepaymentTxDetails(nil, updateRepaymentTx)

// 	// query.Insert
// 	txVariables := map[string]interface{}{
// 		"txId":   req.RepaymentTxId,
// 		"amount": req.Amount,
// 	}
// 	txVariablesJSON, err := json.Marshal(txVariables)
// 	if err != nil {
// 		return &fmpb.UserSendToMiddleResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("JSON 변환 실패: %v", err)
// 	}
// 	err = query.InsertSyncerTask(uint8(syncer.BpPoolPayInterest), req.Uuid, txCID, string(txVariablesJSON))
// 	if err != nil {
// 		types.JsonLog.Errorf("error to insert syncer task: %v", err)
// 	}

// 	// go func() {
// 	// 	types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
// 	// 	receipt, err := view.CheckMessageStatus(txCID)
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("메시지 상태 확인 오류: %v\n", err)
// 	// 		return
// 	// 	}
// 	// 	types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)
// 	// 	if receipt.ExitCode == 0 {
// 	// 		// DB 트랜잭션 시작
// 	// 		dbTx, err := types.DB.Begin()
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("fail to start transaction: %v", err)
// 	// 			return
// 	// 		}

// 	// 		defer func() {
// 	// 			if err != nil {
// 	// 				// 오류가 발생하면 트랜잭션 롤백
// 	// 				if rollbackErr := dbTx.Rollback(); rollbackErr != nil {
// 	// 					types.JsonLog.Errorf("transaction rollback failed: %v", rollbackErr)
// 	// 				}
// 	// 				return
// 	// 			}

// 	// 			// 모든 작업이 성공하면 트랜잭션 커밋
// 	// 			if commitErr := dbTx.Commit(); commitErr != nil {
// 	// 				types.JsonLog.Errorf("transaction commit failed: %v", commitErr)
// 	// 			}
// 	// 		}()

// 	// 		weeklyInterestCheck := "1"
// 	// 		updateBorrowInfo := &models.BorrowInfo{
// 	// 			Uuid:                req.Uuid,
// 	// 			WeeklyInterestCheck: &weeklyInterestCheck,
// 	// 		}
// 	// 		// borrow_info UPDATE borrow_amount
// 	// 		query.UpdateBorrowInfoDetails(dbTx, updateBorrowInfo, "0", "0", req.Amount)

// 	// 		// bp_repayment_tx UPDATE
// 	// 		status := "이자상환완료"
// 	// 		repaymentType := "repayment_fee_success"
// 	// 		updateRepaymentTx := &models.RepaymentTx{
// 	// 			RepaymentTxID:   req.RepaymentTxId,
// 	// 			RepaymentStatus: &status,
// 	// 			RepaymentType:   &repaymentType,
// 	// 			TxMessage:       &txCID,
// 	// 		}
// 	// 		query.UpdateRepaymentTxDetails(dbTx, updateRepaymentTx)

// 	// 		// total_liquidity_info UPDATE
// 	// 		query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, "0", "0", "0", "0", req.Amount)
// 	// 	} else {
// 	// 		ethReturnBytes, err := view.LotusDecodingCbor(receipt.Return)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("fail to approve borrow fail decode cbor return bytes")
// 	// 		}
// 	// 		ethReturnString := hex.EncodeToString(ethReturnBytes)

// 	// 		repaymentType := "repayment_failed:" + receipt.ExitCode.String()
// 	// 		// bp_repayment_tx UPDATE
// 	// 		updateRepaymentTx := &models.RepaymentTx{
// 	// 			RepaymentTxID: req.RepaymentTxId,
// 	// 			TxMessage:     &txCID,
// 	// 			RepaymentType: &repaymentType,
// 	// 			Memo:          &ethReturnString,
// 	// 		}
// 	// 		query.UpdateRepaymentTxDetails(nil, updateRepaymentTx)
// 	// 	}
// 	// }()

// 	return &fmpb.UserSendToMiddleResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
