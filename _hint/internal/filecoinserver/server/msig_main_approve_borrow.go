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

func BorrowApproveSuccess(ethReturnBytes []byte, userIdStr string, borrowId uint64, txCID string) {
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

	filAmount, _, err := view.AbiDecodingPoolBorrow(ethReturnBytes)
	if err != nil {
		types.JsonLog.Errorf("fail to decoding abi: %v", err)
		return
	}
	filAmountDB := view.InsertDecimalPoint(filAmount.String())

	userId, err := strconv.ParseUint(userIdStr, 10, 64) // 문자열을 32비트 정수로 변환
	if err != nil {
		types.JsonLog.Errorf("fail to parse user id string to uint64: %v", err)
	}

	// borrow_info UPDATE
	updateBorrowInfo := &models.BorrowInfo{
		UserID: &userId,
	}
	err = query.UpdateBorrowInfoDetails(dbTx, updateBorrowInfo, filAmountDB, "0", "0")
	if err != nil {
		types.JsonLog.Errorf("fail to update approve borrow success borrow_info db: %v", err)
		return
	}

	// borrow_tx UPDATE
	status := "대출완료"
	approveStatus := "approve_success"
	updateBorrowTx := &models.BorrowTx{
		BorrowID:      borrowId,
		BorrowStatus:  &status,
		TxMessage:     &txCID,
		ApproveStatus: &approveStatus,
	}
	err = query.UpdateBorrowTxDetails(dbTx, updateBorrowTx)
	if err != nil {
		types.JsonLog.Errorf("fail to update approve borrow success borrow_tx db: %v", err)
		return
	}

	// total_liquidity_info UPDATE
	err = query.UpdateTotalLiquidityInfo(dbTx, &models.TotalLiquidityInfo{}, "-"+filAmountDB, "0", "0", filAmountDB, "0")
	if err != nil {
		types.JsonLog.Errorf("fail to update approve borrow success total_liquidity_info: %v", err)
		return
	}
}

func BorrowApproveFail(approveReturn multisig.ApproveReturn, borrowId uint64) {
	ethReturnBytes, err := view.LotusDecodingCbor(approveReturn.Ret)
	if err != nil {
		types.JsonLog.Errorf("fail to approve borrow fail decode cbor return bytes")
	}
	ethReturnString := hex.EncodeToString(ethReturnBytes)
	// TODO fail 원인 디코딩 후 DB에 추가
	approveStatus := "approve_failed:" + approveReturn.Code.String()
	updateBorrowTx := &models.BorrowTx{
		BorrowID:      borrowId,
		ApproveStatus: &approveStatus,
		MSigID:        &ethReturnString,
	}
	err = query.UpdateBorrowTxDetails(nil, updateBorrowTx)
	if err != nil {
		types.JsonLog.Errorf("fail to update approve borrow fail borrow_tx db: %v", err)
		return
	}
}
