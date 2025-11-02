package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	repository "fm-go-rpc/internal/web_facade/repository/infos"
	cvpb "fm-go-rpc/pkg/web_facade"
)

func (s *WebFacadeServer) GetTotalDepositInfo(ctx context.Context, req *cvpb.GetTotalDepositInfoRequest) (*cvpb.GetTotalDepositInfoResponse, error) {
	// 트랜잭션 시작
	tx, err := s.dbService.BeginTx(ctx)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	defer tx.Rollback()

	info, err := repository.GetTotalDepositInfoByNetworkCurrency(ctx, tx, req.Network, req.Currency)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	if info == nil {
		// 조회 결과 없을 때
		return &cvpb.GetTotalDepositInfoResponse{}, nil
	}

	// 응답 변환
	resp := &cvpb.GetTotalDepositInfoResponse{
		Network:             info.Network,
		Currency:            info.Currency,
		TotalBalance:        info.TotalBalance.String(),
		LockedDeposit:       info.LockedDeposit.String(),
		WithdrawableBalance: info.WithdrawableBalance.String(),
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	return resp, nil
}
