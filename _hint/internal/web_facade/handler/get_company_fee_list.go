package handler

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	company_fee_info_repository "fm-go-rpc/internal/web_facade/repository/company_fee_info"
	cvpb "fm-go-rpc/pkg/web_facade"
)

func (s *WebFacadeServer) GetAllCompanyFeeInfo(
	ctx context.Context,
	req *cvpb.GetAllCompanyFeeInfoRequest,
) (*cvpb.GetAllCompanyFeeInfoResponse, error) {

	fees, err := company_fee_info_repository.GetAllCompanyFeesList(ctx)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	// nil slice라면 빈 응답 리턴
	if len(fees) == 0 {
		return &cvpb.GetAllCompanyFeeInfoResponse{
			Fee: []*cvpb.CompanyFeeInfo{},
		}, nil
	}

	var result []*cvpb.CompanyFeeInfo
	for _, f := range fees {
		var startAt int64
		if f.StartAt.Valid {
			startAt = f.StartAt.Time.Unix()
		}

		result = append(result, &cvpb.CompanyFeeInfo{
			Id:                 uint64(f.ID),
			Currency:           f.Currency,
			CurrentDepositFee:  f.CurrentDepositFee.String(),
			CurrentBorrowFee:   f.CurrentBorrowFee.String(),
			CurrentWithdrawFee: f.CurrentWithdrawFee.String(),
			CurrentRepayFee:    f.CurrentRepayFee.String(),
			StartAt:            startAt,
			FutureDepositFee:   nullToString(f.FutureDepositFee),
			FutureBorrowFee:    nullToString(f.FutureBorrowFee),
			FutureWithdrawFee:  nullToString(f.FutureWithdrawFee),
			FutureRepayFee:     nullToString(f.FutureRepayFee),
		})
	}

	return &cvpb.GetAllCompanyFeeInfoResponse{
		Fee: result,
	}, nil
}

func nullToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
