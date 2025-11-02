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

// func LpApproveWithdrawSuccess(receipt *types.MessageReceipt, proposeReturn *multisig.ProposeReturn, approveReturn *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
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

// 	_, zfilAmount, err := view.AbiDecodingPoolWithdraw(ethReturnBytes)
// 	if err != nil {
// 		types.JsonLog.Errorf("failed to decoding abi: %v", err)
// 		return
// 	}
// 	zfilAmountDB := view.InsertDecimalPoint(zfilAmount.String())

// 	filAmount, ok := task.TxVariables["filAmount"].(string)
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get fil amount")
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
// 	liquidId := uint64(txIdFloat)

// 	// Liqudity_info UPDATE
// 	updateLiquidityInfo := &models.LiquidityInfo{
// 		Uuid: task.TxUuid,
// 	}
// 	err = query.UpdateLiquidityInfoDetails(dbTx, updateLiquidityInfo, "-"+filAmount, "-"+zfilAmountDB, filAmount, "-"+filAmount, "0", "0")
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update approve withdraw success Liquidity_info db: %v", err)
// 		return
// 	}

// 	// Liquidity_tx UPDATE
// 	status := "출금완료"
// 	approveStatus := "approve_success"
// 	updateLiquidityTx := &models.LiquidityTx{
// 		LiquidID:      liquidId,
// 		Status:        &status,
// 		TxMessage:     &task.TxMessage,
// 		ApproveStatus: &approveStatus,
// 		ZfilAmount:    &zfilAmountDB,
// 	}
// 	err = query.UpdateLiquidityTxDetails(dbTx, updateLiquidityTx)
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update approve withdraw success Liquidity_tx db: %v", err)
// 		return
// 	}

// 	// total_liquidity_info UPDATE
// 	err = query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, "-"+filAmount, "0", "-"+zfilAmountDB, "0", "0")
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update approve withdraw success total_liquidity_info: %v", err)
// 		return
// 	}

// 	message := fmt.Sprintf("DB withdraw tx table index: %d\n amount: %s\n txCID: %s", liquidId, filAmount, task.TxMessage)
// 	err = utils.SendSlackNotification("출금 2차 승인 실행완료", types.TX_SLACK_CHANNEL, message)
// 	if err != nil {
// 		logrus.WithFields(logrus.Fields{
// 			"error": err.Error(),
// 		}).Error("Failed to send Slack notification")
// 	}
// }
