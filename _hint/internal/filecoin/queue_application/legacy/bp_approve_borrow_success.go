package processor

// import (
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/internal/chains/filecoin/view"
// 	"fm-go-rpc/types"
// 	"fm-go-rpc/utils"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// 	"github.com/sirupsen/logrus"
// )

// func BpApproveBorrowSuccess(_ *types.MessageReceipt, _ *multisig.ProposeReturn, approveReturn *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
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

// 	filAmount, _, err := view.AbiDecodingPoolBorrow(ethReturnBytes)
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to decoding abi: %v", err)
// 		return
// 	}
// 	filAmountDB := view.InsertDecimalPoint(filAmount.String())

// 	// borrow_info UPDATE
// 	updateBorrowInfo := &models.BorrowInfo{
// 		Uuid: task.TxUuid,
// 	}
// 	err = query.UpdateBorrowInfoDetails(dbTx, updateBorrowInfo, filAmountDB, "0", "0")
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update approve borrow success borrow_info db: %v", err)
// 		return
// 	}

// 	txIdValue, ok := task.TxVariables["txId"]
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get txId")
// 		return
// 	}

// 	// float64로 타입 단언
// 	txIdFloat, ok := txIdValue.(float64)
// 	if !ok {
// 		types.JsonLog.Errorf("txId is not a valid float64")
// 		return
// 	}

// 	// uint64로 변환
// 	borrowId := uint64(txIdFloat)

// 	// borrow_tx UPDATE
// 	status := "대출완료"
// 	approveStatus := "approve_success"
// 	updateBorrowTx := &models.BorrowTx{
// 		BorrowID:      borrowId,
// 		BorrowStatus:  &status,
// 		TxMessage:     &task.TxMessage,
// 		ApproveStatus: &approveStatus,
// 	}
// 	err = query.UpdateBorrowTxDetails(dbTx, updateBorrowTx)
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update approve borrow success borrow_tx db: %v", err)
// 		return
// 	}

// 	// total_liquidity_info UPDATE
// 	err = query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, "-"+filAmountDB, "0", "0", filAmountDB, "0")
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update approve borrow success total_liquidity_info: %v", err)
// 		return
// 	}

// 	message := fmt.Sprintf("DB withdraw tx table index: %d\n amount: %s\n txCID: %s", borrowId, filAmountDB, task.TxMessage)
// 	err = utils.SendSlackNotification("대출 2차 승인 실행완료", types.TX_SLACK_CHANNEL, message)
// 	if err != nil {
// 		logrus.WithFields(logrus.Fields{
// 			"error": err.Error(),
// 		}).Error("Failed to send Slack notification")
// 	}
// }
