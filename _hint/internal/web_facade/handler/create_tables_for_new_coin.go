package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/application"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) CreateTablesForNewCoin(ctx context.Context, req *cvpb.CreateTablesForNewCoinRequest) (*cvpb.CreateTablesForNewCoinResponse, error) {
	supportedAsset, err := supported_assets_repository.GetSupportedAsset(ctx, req.Network, req.Currency)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	if !supportedAsset.IsEnabled {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInternal, fmt.Errorf("unsupported asset")))
	}
	err = application.CreateTablesForNewCoin(ctx, req.Network, req.Currency)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}
	return &cvpb.CreateTablesForNewCoinResponse{}, nil
}
