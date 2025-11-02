package handler

// import (
// 	"context"
// 	"fm-go-rpc/internal/errs"
// 	"fm-go-rpc/internal/web_facade/application"
// 	cvpb "fm-go-rpc/pkg/web_facade"
// 	"fmt"
// )

// func (s *WebFacadeServer) GetUserBorrowInfo(ctx context.Context, req *cvpb.GetUserBorrowInfoRequest) (*cvpb.GetUserBorrowInfoResponse, error) {
// 	// 유저 잔액 정보 API
// 	// TODO: 타입 확인하여 전체 또는 각 currency별 Balance 가져올지
// 	info, err := application.GetUserBorrowInfo(req.UserUuid, req.Network, req.Currency)
// 	if err != nil {
// 		errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get user borrow info: %v", err))
// 	}

// 	return &cvpb.GetUserBorrowInfoResponse{
// 		UserUuid:               info.UserUUID,
// 		Network:                info.Network,
// 		Currency:               info.Currency,
// 		CreditLevel:            info.CreditLevel,
// 		UserTotalBorrow:        info.UserTotalBorrow.String(),
// 		UserLockedPrincipal:    info.UserLockedPrincipal.String(),
// 		UserRepayablePrincipal: info.UserRepayablePrincipal.String(),
// 		UserRepaidFee:          info.UserRepaidFee.String(),
// 		UserRepayableFee:       info.UserRepayableFee.String(),
// 	}, nil
// }
