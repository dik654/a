package processor

// import (
// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/types"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func BpPayInterestSuccess(_ *types.MessageReceipt, _ *multisig.ProposeReturn, _ *multisig.ApproveReturn, _ []byte, task models.SyncerTask) {
// 	// DB 트랜잭션 시작
// 	dbTx, err := types.DB.Begin()
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to start transaction: %v", err)
// 		return
// 	}

// 	defer func() {
// 		if err != nil {
// 			// 오류가 발생하면 트랜잭션 롤백
// 			if rollbackErr := dbTx.Rollback(); rollbackErr != nil {
// 				types.JsonLog.Errorf("transaction rollback failed: %v", rollbackErr)
// 			}
// 			return
// 		}

// 		// 모든 작업이 성공하면 트랜잭션 커밋
// 		if commitErr := dbTx.Commit(); commitErr != nil {
// 			types.JsonLog.Errorf("transaction commit failed: %v", commitErr)
// 		}
// 	}()

// 	// repaymentTxId 가져오기
// 	txIdValue, ok := task.TxVariables["txId"]
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get txId")
// 		return
// 	}
// 	txIdFloat, ok := txIdValue.(float64)
// 	if !ok {
// 		types.JsonLog.Errorf("txId is not a valid float64")
// 		return
// 	}
// 	repaymentTxId := uint64(txIdFloat)

// 	// amount 가져오기
// 	amount, ok := task.TxVariables["amount"].(string)
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get amount")
// 		return
// 	}

// 	weeklyInterestCheck := "1"
// 	updateBorrowInfo := &models.BorrowInfo{
// 		Uuid:                task.TxUuid,
// 		WeeklyInterestCheck: &weeklyInterestCheck,
// 	}
// 	// borrow_info UPDATE borrow_amount
// 	query.UpdateBorrowInfoDetails(dbTx, updateBorrowInfo, "0", "0", amount)

// 	// bp_repayment_tx UPDATE
// 	status := "이자상환완료"
// 	repaymentType := "repayment_fee_success"
// 	updateRepaymentTx := &models.RepaymentTx{
// 		RepaymentTxID:   repaymentTxId,
// 		RepaymentStatus: &status,
// 		RepaymentType:   &repaymentType,
// 		TxMessage:       &task.TxMessage,
// 	}
// 	query.UpdateRepaymentTxDetails(dbTx, updateRepaymentTx)

// 	// total_liquidity_info UPDATE
// 	query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, "0", "0", "0", "0", amount)
// }
