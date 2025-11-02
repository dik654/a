package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	user_deposit_info_repository "fm-go-rpc/internal/web_facade/repository/user_deposit_info"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// 실제 보내고 등록 update
func (s *WebFacadeServer) PostAdminWriteSendNodeIncome(
	ctx context.Context,
	req *cvpb.PostAdminWriteSendNodeIncomeRequest,
) (*cvpb.PostAdminWriteSendNodeIncomeResponse, error) {
	incomeAmount, err := decimal.NewFromString(req.IncomeAmount)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to deposit amount string to decimal")))
	}

	tx, err := s.repository.GetDB().Begin()
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to start db transaction: %v", err)))
	}

	// from, to, amount
	// company_transaction_records
	txUuid := s.utility.GenerateUUIDv4()
	transactionRecord := &models.CompanyTransactionRecord{
		TxUUID:         txUuid,
		TransferType:   "NODE_INCOME",
		TransferReason: req.GoogleFormIndex,
		RequestedAt:    time.Now(),
		ExecutedAmount: req.IncomeAmount,
		TxFee:          req.TxFee,
	}
	err = transaction_records_repository.InsertCompanyTransactionRecord(ctx, tx, transactionRecord)
	if err != nil {
		tx.Rollback()
	}

	// total rewards 업데이트 및 각 유저 rewards 업데이트
	err = user_deposit_info_repository.DistributeIncomeProRata(ctx, tx, req.Network, req.Currency, incomeAmount)
	if err != nil {
		tx.Rollback()
	}

	tx.Commit()
	return &cvpb.PostAdminWriteSendNodeIncomeResponse{}, nil
}
