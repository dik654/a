package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/application"
	cvpb "fm-go-rpc/pkg/web_facade"
)

func (s *WebFacadeServer) PostUserWalletAddress(ctx context.Context, req *cvpb.PostUserWalletAddressRequest) (*cvpb.PostUserWalletAddressResponse, error) {
	// 지갑 등록 API
	// 타입이 deposit, repay라면
	// 1. kms 키 생성
	// 2. alias 붙이기
	// 3. key id DB에 저장
	// 4. 공개키 주소 확인
	// 5. 지갑 주소 확인
	// 6. 지갑 주소 DB에 저장
	walletAddress, err := application.RegisterUserWalletAddress(ctx, req.UserUuid, req.AddressType, req.Network, req.Currency, req.Address)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	return &cvpb.PostUserWalletAddressResponse{
		Address: walletAddress,
	}, nil
}
