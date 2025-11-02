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
// 	"fm-go-rpc/types"

// 	fmpb "fm-go-rpc/pkg/filmountain"
// )

// func (s *FilecoinServer) BorrowerPoolPayBorrowed(ctx context.Context, req *fmpb.BorrowerPoolPayBorrowedRequest) (*fmpb.BorrowerPoolPayBorrowedResponse, error) {
// 	// TODO 원금 상환시 대출한 양 그대로 인쇄되어서 유보금을 계산하기위해서
// 	// 현재 중간 지갑에 들어있는 개수를 보여줄 필요가 있음
// 	// + 갚아야할 양 보여줄 때 "갚아야할 양 + 고정된 수수료 수치"

// 	// TODO 원금 상환시에는 고정 수수료 포함, 청산시에는 유보금만 빼므로 유보금 원금만
// 	amount := view.RemoveDotFromNumberString(req.Amount)
// 	msg, msgCID, err := message.BorrowerPoolPayBorrowedMessage(req.FromF1Address, amount)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to make message: %v", err)
// 		return &fmpb.BorrowerPoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := kms.SignMessageFilecoin(0, req.FromKeyId, msg, msgCID)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to sign message: %v", err)
// 		return &fmpb.BorrowerPoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to mpool push: %v", err)
// 		return &fmpb.BorrowerPoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	// TODO status
// 	// query.Insert
// 	var statusBefore, statusAfter, repaymentTypeBefore, repaymentTypeAfter string
// 	switch req.TxType {
// 	case 1: // 원금 상환
// 		statusBefore = "원금상환진행중"
// 		statusAfter = "원금상환완료"
// 		repaymentTypeBefore = "repayment_borrowed_pending"
// 		repaymentTypeAfter = "repayment_borrowed_success"
// 	case 2: // 청산
// 		statusBefore = "청산진행중"
// 		statusAfter = "청산완료"
// 		repaymentTypeBefore = "liquidation_pending"
// 		repaymentTypeAfter = "liquidation_success"
// 	default:
// 		types.JsonLog.Errorf("error to unknown tx type: %v", err)
// 		return &fmpb.BorrowerPoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to unknown tx type: %v", err)
// 	}

// 	// bp_repayment_tx UPDATE
// 	updateRepaymentTx := &models.RepaymentTx{
// 		RepaymentTxID:   req.RepaymentTxId,
// 		RepaymentStatus: &statusBefore,
// 		RepaymentType:   &repaymentTypeBefore,
// 		RepaymentAmount: &req.Amount,
// 		TxMessage:       &txCID,
// 	}
// 	query.UpdateRepaymentTxDetails(nil, updateRepaymentTx)

// 	// query.Insert
// 	txVariables := map[string]interface{}{
// 		"txId":               req.RepaymentTxId,
// 		"amount":             req.Amount,
// 		"statusAfter":        statusAfter,
// 		"repaymentTypeAfter": repaymentTypeAfter,
// 	}
// 	txVariablesJSON, err := json.Marshal(txVariables)
// 	if err != nil {
// 		return &fmpb.BorrowerPoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("JSON 변환 실패: %v", err)
// 	}
// 	err = query.InsertSyncerTask(uint8(syncer.BpPoolPayBorrowed), req.Uuid, txCID, string(txVariablesJSON))
// 	if err != nil {
// 		types.JsonLog.Errorf("error to insert syncer task: %v", err)
// 	}

// 	// go func() {
// 	// 	// DB 트랜잭션 시작
// 	// 	dbTx, err := types.DB.Begin()
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("fail to start transaction: %v", err)
// 	// 		return
// 	// 	}

// 	// 	defer func() {
// 	// 		if err != nil {
// 	// 			// 오류가 발생하면 트랜잭션 롤백
// 	// 			if rollbackErr := dbTx.Rollback(); rollbackErr != nil {
// 	// 				types.JsonLog.Errorf("transaction rollback failed: %v", rollbackErr)
// 	// 			}
// 	// 			return
// 	// 		}

// 	// 		// 모든 작업이 성공하면 트랜잭션 커밋
// 	// 		if commitErr := dbTx.Commit(); commitErr != nil {
// 	// 			types.JsonLog.Errorf("transaction commit failed: %v", commitErr)
// 	// 		}
// 	// 	}()

// 	// 	types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
// 	// 	receipt, err := view.CheckMessageStatus(txCID)
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("메시지 상태 확인 오류: %v\n", err)
// 	// 		return
// 	// 	}
// 	// 	types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

// 	// 	ethReturnBytes, err := view.LotusDecodingCbor(receipt.Return)
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("failed to decoding cbor: %v", err)
// 	// 		return
// 	// 	}

// 	// 	if receipt.ExitCode == 0 {
// 	// 		filAmount, err := view.AbiDecodingPoolPayBorrowed(ethReturnBytes)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("failed to decoding abi: %v", err)
// 	// 			return
// 	// 		}
// 	// 		filAmountDB := view.InsertDecimalPoint(filAmount.String())

// 	// 		updateBorrowInfo := &models.BorrowInfo{
// 	// 			Uuid: req.Uuid,
// 	// 		}
// 	// 		// borrow_info UPDATE fee
// 	// 		query.UpdateBorrowInfoDetails(dbTx, updateBorrowInfo, "-"+req.Amount, req.Amount, "0")

// 	// 		// bp_repayment_tx UPDATE
// 	// 		updateRepaymentTx := &models.RepaymentTx{
// 	// 			RepaymentTxID:   req.RepaymentTxId,
// 	// 			RepaymentStatus: &statusAfter,
// 	// 			RepaymentType:   &repaymentTypeAfter,
// 	// 			TxMessage:       &txCID,
// 	// 		}
// 	// 		query.UpdateRepaymentTxDetails(dbTx, updateRepaymentTx)

// 	// 		// total_liquidity_info UPDATE total_hot +, total_borrowed -
// 	// 		err = query.UpdateTotalLiquidityInfo(nil, &models.TotalLiquidityInfo{}, filAmountDB, "0", "0", "-"+filAmountDB, "0")
// 	// 		if err != nil {
// 	// 			types.Log.Errorf("fail to insert lp deposit record: %v", err)
// 	// 			return
// 	// 		}
// 	// 	}
// 	// }()

// 	return &fmpb.BorrowerPoolPayBorrowedResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
