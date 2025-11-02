package handler

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	"fm-go-rpc/internal/filecoin/message"
// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/syncer"
// 	"fm-go-rpc/internal/chains/filecoin/view"
// 	"fm-go-rpc/types"

// 	fmpb "fm-go-rpc/pkg/filmountain"
// )

// func (s *FilecoinServer) UserPoolDeposit(ctx context.Context, req *fmpb.UserPoolDepositRequest) (*fmpb.UserPoolDepositResponse, error) {
// 	amount := view.RemoveDotFromNumberString(req.Amount)
// 	msg, msgCID, err := message.UserPoolDepositMessage(req.FromF1Address, amount)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to make message: %v", err)
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := kms.SignMessageFilecoin(0, req.FromKeyId, msg, msgCID)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to sign message: %v", err)
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to mpool push: %v", err)
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	// TODO status
// 	// query.Insert
// 	txVariables := map[string]interface{}{
// 		"txId": req.LiquidId,
// 	}
// 	txVariablesJSON, err := json.Marshal(txVariables)
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("JSON 변환 실패: %v", err)
// 	}

// 	err = query.InsertSyncerTask(uint8(syncer.LpPoolDeposit), req.Uuid, txCID, string(txVariablesJSON))
// 	if err != nil {
// 		types.JsonLog.Errorf("error to insert syncer task: %v", err)
// 	}

// 	// go func() {
// 	// 	types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
// 	// 	receipt, err := view.CheckMessageStatus(txCID)
// 	// 	if err != nil {
// 	// 		types.JsonLog.Errorf("CheckMessageStatus error: %v\n", err)
// 	// 		return
// 	// 	}
// 	// 	types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

// 	// 	if receipt.ExitCode == 0 {
// 	// 		ethReturnBytes, err := view.LotusDecodingCbor(receipt.Return)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("failed to decoding cbor: %v", err)
// 	// 			return
// 	// 		}
// 	// 		filAmount, zfilAmount, hotFilAmount, coldFilAmount, err := view.AbiDecodingPoolDeposit(ethReturnBytes)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("failed to decoding abi: %v", err)
// 	// 			return
// 	// 		}
// 	// 		filAmountDB := view.InsertDecimalPoint(filAmount.String())
// 	// 		zfilAmountDB := view.InsertDecimalPoint(zfilAmount.String())
// 	// 		hotFilAmountDB := view.InsertDecimalPoint(hotFilAmount.String())
// 	// 		coldFilAmountDB := view.InsertDecimalPoint(coldFilAmount.String())
// 	// 		liquidId, err := strconv.ParseUint(req.LiquidId, 10, 64) // 문자열을 32비트 정수로 변환
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("failed to parse liquid id string to int64: %v", err)
// 	// 			return
// 	// 		}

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

// 	// 		// Liquidity Tx UPDATE
// 	// 		txType := "deposit_success"
// 	// 		status := "입금완료"
// 	// 		lockedStatus := "1"
// 	// 		updateLiquidityTx := &models.LiquidityTx{
// 	// 			LiquidID:     liquidId,
// 	// 			Status:       &status,
// 	// 			Type:         &txType,
// 	// 			FilAmount:    &filAmountDB,
// 	// 			ZfilAmount:   &zfilAmountDB,
// 	// 			TxMessage:    &txCID,
// 	// 			LockedStatus: &lockedStatus,
// 	// 		}
// 	// 		err = query.UpdateLiquidityTxDetails(dbTx, updateLiquidityTx)
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("fail to update liquidity tx: %v", err)
// 	// 			return
// 	// 		}

// 	// 		updateLiquidityInfo := &models.LiquidityInfo{
// 	// 			Uuid: req.Uuid,
// 	// 		}
// 	// 		err = query.UpdateLiquidityInfoDetails(dbTx, updateLiquidityInfo, filAmountDB, zfilAmountDB, "0", "0", filAmountDB, "0")
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("fail to update liquidity info: %v", err)
// 	// 			return
// 	// 		}

// 	// 		// total_liquidity_info UPDATE
// 	// 		err = query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, hotFilAmountDB, coldFilAmountDB, zfilAmountDB, "0", "0")
// 	// 		if err != nil {
// 	// 			types.JsonLog.Errorf("fail to update total liquidity info: %v", err)
// 	// 			return
// 	// 		}
// 	// 	}
// 	// }()

// 	return &fmpb.UserPoolDepositResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
