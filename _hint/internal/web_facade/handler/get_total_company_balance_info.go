package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	repository "fm-go-rpc/internal/web_facade/repository/total_company_balance_info"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) GetTotalCompanyBalanceInfo(
	ctx context.Context,
	req *cvpb.GetTotalCompanyBalanceInfoRequest,
) (*cvpb.GetTotalCompanyBalanceInfoResponse, error) {
	fmt.Println(req)

	items, err := repository.GetTotalCompanyBalanceInfo(ctx, s.dbService.GetDB())
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	resp := &cvpb.GetTotalCompanyBalanceInfoResponse{
		Items: make([]*cvpb.CompanyBalanceInfo, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, &cvpb.CompanyBalanceInfo{
			Network:           it.Network,
			Currency:          it.Currency,
			TotalCompanyFee:   decimalToStr(it.TotalCompanyFee),
			TotalTxFee:        decimalToStr(it.TotalTxFee),
			TotalProfit:       decimalToStr(it.TotalProfit),
			TotalWithdrawable: decimalToStr(it.TotalWithdrawable),
			TotalWithdrawn:    decimalToStr(it.TotalWithdrawn),
		})
	}
	return resp, nil
}
