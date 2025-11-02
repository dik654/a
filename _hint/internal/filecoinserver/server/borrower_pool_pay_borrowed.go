package server

import (
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query/models"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/view"
	"github.com/KimDaeikk/fm-go-rpc/types"

	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
)

func (s *FilecoinServer) BorrowerPoolPayBorrowed(ctx context.Context, req *fmpb.BorrowerPoolPayBorrowedRequest) (*fmpb.BorrowerPoolPayBorrowedResponse, error) {
	amount := view.RemoveDotFromNumberString(req.Amount)
	msg, msgCID, err := message.BorrowerPoolPayBorrowedMessage(req.FromF1Address, amount)
	if err != nil {
		types.JsonLog.Errorf("error to make message: %v", err)
		return &fmpb.BorrowerPoolPayBorrowedResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to make message: %v", err)
	}

	signedMessage, err := kms.SignMessage(0, req.FromKeyId, msg, msgCID)
	if err != nil {
		types.JsonLog.Errorf("error to sign message: %v", err)
		return &fmpb.BorrowerPoolPayBorrowedResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to sign message: %v", err)
	}

	txCID, err := message.MpoolPush(signedMessage)
	if err != nil {
		types.JsonLog.Errorf("error to mpool push: %v", err)
		return &fmpb.BorrowerPoolPayBorrowedResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to mpool push: %v", err)
	}

	// TODO status
	// query.Insert
	var statusBefore, statusAfter, repaymentTypeBefore, repaymentTypeAfter string
	switch req.TxType {
	case 1: // 원금 상환
		statusBefore = "원금상환진행중"
		statusAfter = "원금상환완료"
		repaymentTypeBefore = "repayment_borrowed_pending"
		repaymentTypeAfter = "repayment_borrowed_success"
	case 2: // 청산
		statusBefore = "청산진행중"
		statusAfter = "청산완료"
		repaymentTypeBefore = "liquidation_pending"
		repaymentTypeAfter = "liquidation_success"
	default:
		types.JsonLog.Errorf("error to unknown tx type: %v", err)
		return &fmpb.BorrowerPoolPayBorrowedResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to unknown tx type: %v", err)
	}

	// bp_repayment_tx UPDATE

	updateRepaymentTx := &models.RepaymentTx{
		RepaymentTxID:   req.RepaymentTxId,
		RepaymentStatus: &statusBefore,
		RepaymentType:   &repaymentTypeBefore,
		RepaymentAmount: &req.Amount,
		TxMessage:       &txCID,
	}
	query.UpdateRepaymentTxDetails(nil, updateRepaymentTx)

	go func() {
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
					types.JsonLog.Errorf("transaction rollback failed: %v", rollbackErr)
				}
				return
			}

			// 모든 작업이 성공하면 트랜잭션 커밋
			if commitErr := dbTx.Commit(); commitErr != nil {
				types.JsonLog.Errorf("transaction commit failed: %v", commitErr)
			}
		}()

		types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
		receipt, err := view.CheckMessageStatus(txCID)
		if err != nil {
			types.JsonLog.Errorf("메시지 상태 확인 오류: %v\n", err)
			return
		}
		types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

		ethReturnBytes, err := view.LotusDecodingCbor(receipt.Return)
		if err != nil {
			types.JsonLog.Errorf("failed to decoding cbor: %v", err)
			return
		}

		if receipt.ExitCode == 0 {
			filAmount, err := view.AbiDecodingPoolPayBorrowed(ethReturnBytes)
			if err != nil {
				types.JsonLog.Errorf("failed to decoding abi: %v", err)
				return
			}
			filAmountDB := view.InsertDecimalPoint(filAmount.String())

			updateBorrowInfo := &models.BorrowInfo{
				UserID: &req.UserId,
			}
			// borrow_info UPDATE fee
			query.UpdateBorrowInfoDetails(dbTx, updateBorrowInfo, "-"+req.Amount, req.Amount, "0")

			// bp_repayment_tx UPDATE
			updateRepaymentTx := &models.RepaymentTx{
				RepaymentTxID:   req.RepaymentTxId,
				RepaymentStatus: &statusAfter,
				RepaymentType:   &repaymentTypeAfter,
				TxMessage:       &txCID,
			}
			query.UpdateRepaymentTxDetails(dbTx, updateRepaymentTx)

			// total_liquidity_info UPDATE total_hot +, total_borrowed -
			err = query.UpdateTotalLiquidityInfo(nil, &models.TotalLiquidityInfo{}, filAmountDB, "0", "0", "-"+filAmountDB, "0")
			if err != nil {
				types.Log.Errorf("fail to insert lp deposit record: %v", err)
				return
			}
		}
	}()

	return &fmpb.BorrowerPoolPayBorrowedResponse{
		Success: true,
		Cid:     txCID,
	}, nil
}
