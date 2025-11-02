package server

import (
	"encoding/hex"
	"strconv"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query/models"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/view"
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
)

func WithdrawApproveSuccess(ethReturnBytes []byte, userIdStr string, liquidId uint64, filAmount, txCID string) {
	// DB 트랜잭션 시작
	dbTx, err := types.DB.Begin()
	if err != nil {
		types.JsonLog.Errorf("fail to start transaction: %v", err)
		return
	}

	defer func() {
		if err != nil {
			// 오류가 발생하면 트랜잭션 롤백
			if rollbackErr := dbTx.Rollback(); rollbackErr != nil {
				types.JsonLog.Errorf("fail to transaction rollback: %v", rollbackErr)
			}
			return
		}

		// 모든 작업이 성공하면 트랜잭션 커밋
		if commitErr := dbTx.Commit(); commitErr != nil {
			types.JsonLog.Errorf("fail to transaction commit: %v", commitErr)
		}
	}()

	_, zfilAmount, err := view.AbiDecodingPoolWithdraw(ethReturnBytes)
	if err != nil {
		types.JsonLog.Errorf("failed to decoding abi: %v", err)
		return
	}
	zfilAmountDB := view.InsertDecimalPoint(zfilAmount.String())

	userId, err := strconv.ParseUint(userIdStr, 10, 64) // 문자열을 32비트 정수로 변환
	if err != nil {
		types.JsonLog.Errorf("fail to parse user id string to uint64: %v", err)
	}

	// Liqudity_info UPDATE
	updateLiquidityInfo := &models.LiquidityInfo{
		UserID: &userId,
	}
	err = query.UpdateLiquidityInfoDetails(dbTx, updateLiquidityInfo, "-"+filAmount, "-"+zfilAmountDB, filAmount, "-"+filAmount, "0", "0")
	if err != nil {
		types.JsonLog.Errorf("fail to update approve withdraw success Liquidity_info db: %v", err)
		return
	}

	// Liquidity_tx UPDATE
	status := "출금완료"
	approveStatus := "approve_success"
	updateLiquidityTx := &models.LiquidityTx{
		LiquidID:      liquidId,
		Status:        &status,
		TxMessage:     &txCID,
		ApproveStatus: &approveStatus,
		ZfilAmount:    &zfilAmountDB,
	}
	err = query.UpdateLiquidityTxDetails(dbTx, updateLiquidityTx)
	if err != nil {
		types.JsonLog.Errorf("fail to update approve withdraw success Liquidity_tx db: %v", err)
		return
	}

	// total_liquidity_info UPDATE
	err = query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, "-"+filAmount, "0", "-"+zfilAmountDB, "0", "0")
	if err != nil {
		types.JsonLog.Errorf("fail to update approve withdraw success total_liquidity_info: %v", err)
		return
	}
}

func WithdrawApproveFail(approveReturn multisig.ApproveReturn, liquidId uint64) {
	ethReturnBytes, err := view.LotusDecodingCbor(approveReturn.Ret)
	if err != nil {
		types.JsonLog.Errorf("fail to approve withdraw fail decode cbor return bytes")
	}
	ethReturnString := hex.EncodeToString(ethReturnBytes)
	// TODO fail 원인 디코딩 후 DB에 추가
	approveStatus := "approve_failed:" + approveReturn.Code.String()
	updateLiquidityTx := &models.LiquidityTx{
		LiquidID:      liquidId,
		ApproveStatus: &approveStatus,
		MSigID:        &ethReturnString,
	}
	err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
	if err != nil {
		types.JsonLog.Errorf("fail to update approve withdraw fail Liquidity_tx db: %v", err)
		return
	}
}
