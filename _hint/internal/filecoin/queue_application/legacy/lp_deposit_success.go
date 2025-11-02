package processor

// import (
// 	"strconv"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/internal/chains/filecoin/view"
// 	"fm-go-rpc/types"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func LpDepositSuccess(_ *types.MessageReceipt, _ *multisig.ProposeReturn, _ *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
// 	filAmount, zfilAmount, hotFilAmount, coldFilAmount, err := view.AbiDecodingPoolDeposit(ethReturnBytes)
// 	if err != nil {
// 		types.JsonLog.Errorf("failed to decoding abi: %v", err)
// 		return
// 	}
// 	filAmountDB := view.InsertDecimalPoint(filAmount.String())
// 	zfilAmountDB := view.InsertDecimalPoint(zfilAmount.String())
// 	hotFilAmountDB := view.InsertDecimalPoint(hotFilAmount.String())
// 	coldFilAmountDB := view.InsertDecimalPoint(coldFilAmount.String())

// 	liquidIdStr, ok := task.TxVariables["txId"].(string)
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get borrow id")
// 	}
// 	liquidId, err := strconv.ParseUint(liquidIdStr, 10, 64) // 문자열을 32비트 정수로 변환
// 	if err != nil {
// 		types.JsonLog.Errorf("failed to parse liquid id string to int64: %v", err)
// 		return
// 	}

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

// 	// Liquidity Tx UPDATE
// 	txType := "deposit_success"
// 	status := "입금완료"
// 	lockedStatus := "1"
// 	updateLiquidityTx := &models.LiquidityTx{
// 		LiquidID:     liquidId,
// 		Status:       &status,
// 		Type:         &txType,
// 		FilAmount:    &filAmountDB,
// 		ZfilAmount:   &zfilAmountDB,
// 		TxMessage:    &task.TxMessage,
// 		LockedStatus: &lockedStatus,
// 	}
// 	err = query.UpdateLiquidityTxDetails(dbTx, updateLiquidityTx)
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update liquidity tx: %v", err)
// 		return
// 	}

// 	updateLiquidityInfo := &models.LiquidityInfo{
// 		Uuid: task.TxUuid,
// 	}
// 	err = query.UpdateLiquidityInfoDetails(dbTx, updateLiquidityInfo, filAmountDB, zfilAmountDB, "0", "0", filAmountDB, "0")
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update liquidity info: %v", err)
// 		return
// 	}

// 	// total_liquidity_info UPDATE
// 	err = query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, hotFilAmountDB, coldFilAmountDB, zfilAmountDB, "0", "0")
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to update total liquidity info: %v", err)
// 		return
// 	}
// }
