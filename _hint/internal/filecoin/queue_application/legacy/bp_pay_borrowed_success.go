package processor

// import (
// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/internal/chains/filecoin/view"
// 	"fm-go-rpc/types"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func BpPayBorrowedSuccess(receipt *types.MessageReceipt, proposeReturn *multisig.ProposeReturn, approveReturn *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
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
// 				types.JsonLog.Errorf("fail to transaction rollback: %v", rollbackErr)
// 			}
// 			return
// 		}

// 		// 모든 작업이 성공하면 트랜잭션 커밋
// 		if commitErr := dbTx.Commit(); commitErr != nil {
// 			types.JsonLog.Errorf("fail to transaction commit: %v", commitErr)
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

// 	// amount 가져오기
// 	statusAfter, ok := task.TxVariables["statusAfter"].(string)
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get statusAfter")
// 		return
// 	}

// 	// amount 가져오기
// 	repaymentTypeAfter, ok := task.TxVariables["repaymentTypeAfter"].(string)
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get repaymentTypeAfter")
// 		return
// 	}

// 	filAmount, err := view.AbiDecodingPoolPayBorrowed(ethReturnBytes)
// 	if err != nil {
// 		types.JsonLog.Errorf("failed to decoding abi: %v", err)
// 		return
// 	}
// 	filAmountDB := view.InsertDecimalPoint(filAmount.String())

// 	updateBorrowInfo := &models.BorrowInfo{
// 		Uuid: task.TxUuid,
// 	}
// 	// borrow_info UPDATE fee
// 	query.UpdateBorrowInfoDetails(dbTx, updateBorrowInfo, "-"+amount, amount, "0")

// 	// bp_repayment_tx UPDATE
// 	updateRepaymentTx := &models.RepaymentTx{
// 		RepaymentTxID:   repaymentTxId,
// 		RepaymentStatus: &statusAfter,
// 		RepaymentType:   &repaymentTypeAfter,
// 		TxMessage:       &task.TxMessage,
// 	}
// 	query.UpdateRepaymentTxDetails(dbTx, updateRepaymentTx)

// 	// total_liquidity_info UPDATE total_hot +, total_borrowed -
// 	err = query.UpdateTotalLiquidityInfo(nil, &models.TotalLiquidityInfo{}, filAmountDB, "0", "0", "-"+filAmountDB, "0")
// 	if err != nil {
// 		types.Log.Errorf("fail to insert lp deposit record: %v", err)
// 		return
// 	}
// }
