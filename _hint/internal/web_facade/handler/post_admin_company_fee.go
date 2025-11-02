package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	company_fee_info_repository "fm-go-rpc/internal/web_facade/repository/company_fee_info"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"

	"github.com/shopspring/decimal"
)

func (s *WebFacadeServer) PostCompanyFee(ctx context.Context, req *cvpb.PostCompanyFeeRequest) (*cvpb.PostCompanyFeeResponse, error) {
	tx, err := s.repository.GetDB().Begin()
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	defer tx.Rollback()

	depositFee, err := decimal.NewFromString(req.CurrentDepositFee)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	borrowFee, err := decimal.NewFromString(req.CurrentBorrowFee)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	withdrawFee, err := decimal.NewFromString(req.CurrentWithdrawFee)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	repayFee, err := decimal.NewFromString(req.CurrentRepayFee)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	info := &models.CompanyFeeInfo{
		Currency:           req.Currency,
		CurrentDepositFee:  depositFee,
		CurrentBorrowFee:   borrowFee,
		CurrentWithdrawFee: withdrawFee,
		CurrentRepayFee:    repayFee,
	}
	err = company_fee_info_repository.InsertCompanyFeeInfo(ctx, tx, info)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	err = tx.Commit()
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to commit db transaction: %v", err)))
	}

	return &cvpb.PostCompanyFeeResponse{}, nil
}
