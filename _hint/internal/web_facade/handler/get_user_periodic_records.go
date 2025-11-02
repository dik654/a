package handler

import (
	"context"
	"database/sql"
	"errors"
	"fm-go-rpc/internal/errs"
	repository "fm-go-rpc/internal/web_facade/repository/user_periodic_records"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) GetUserPeriodicRecords(
	ctx context.Context,
	req *cvpb.GetUserPeriodicRecordsRequest,
) (*cvpb.GetUserPeriodicRecordsResponse, error) {

	// 1) 입력 검증
	if req == nil || req.UserUuid == "" || req.Network == "" || req.Currency == "" {
		return nil, errs.MapToGRPCError(
			errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("missing required fields (userUuid, network, currency)")),
		)
	}

	// 2) 조회
	rec, err := repository.GetUserPeriodicRecord(ctx, req.UserUuid, req.Network, req.Currency)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// 없어도 200으로 기본값 리턴 (정책에 맞게 404로 바꾸고 싶으면 여기서 바꿔)
			return &cvpb.GetUserPeriodicRecordsResponse{
				CreatedAt:       "",
				PeriodicRewards: "0",
			}, nil
		}
		return nil, errs.MapToGRPCError(
			errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get user periodic record: %v", err)),
		)
	}

	// 3) 정상 응답
	return &cvpb.GetUserPeriodicRecordsResponse{
		CreatedAt:       timeToStr(rec.CreatedAt),
		PeriodicRewards: decimalToStr(rec.PeriodicRewards),
	}, nil
}
