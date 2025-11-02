package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/application"
	cvpb "fm-go-rpc/pkg/web_facade"
)

func (s *WebFacadeServer) GetUserDepositInfo(ctx context.Context, req *cvpb.GetUserDepositInfoRequest) (*cvpb.GetUserDepositInfoResponse, error) {
	// 유저 잔액 정보 API
	// TODO: 타입 확인하여 전체 또는 각 currency별 Balance 가져올지
	info, err := application.GetUserDepositInfo(ctx, req.UserUuid, req.Network, req.Currency)
	if err != nil {
		errs.MapToGRPCError(err)
	}

	return &cvpb.GetUserDepositInfoResponse{
		UserUuid:                info.UserUUID,
		Network:                 info.Network,
		Currency:                info.Currency,
		UserTotalBalance:        info.UserTotalBalance.String(),
		UserLockedDeposit:       info.UserLockedDeposit.String(),
		UserWithdrawableBalance: info.UserWithdrawableBalance.String(),
	}, nil
}
