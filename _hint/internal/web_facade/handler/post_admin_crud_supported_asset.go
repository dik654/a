package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	cvpb "fm-go-rpc/pkg/web_facade"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *WebFacadeServer) PostAdminCrudSupportedAsset(ctx context.Context, req *cvpb.PostAdminCrudSupportedAssetRequest) (*cvpb.PostAdminCrudSupportedAssetResponse, error) {
	switch req.CmdType {
	case "CREATE":
		err := supported_assets_repository.InsertSupportedAsset(ctx, req.Network, req.Currency, req.TokenAddress, req.Decimals, req.IsEnabled)
		if err != nil {
			return nil, errs.MapToGRPCError(err)
		}
		return &cvpb.PostAdminCrudSupportedAssetResponse{}, nil
	case "READ":
		assets, err := supported_assets_repository.GetSupportedAssets(ctx)
		if err != nil {
			return nil, errs.MapToGRPCError(err)
		}
		var res []*cvpb.SupportedAsset
		for _, a := range assets {
			res = append(res, &cvpb.SupportedAsset{
				Id:           a.ID,
				Network:      a.Network,
				Currency:     a.Currency,
				TokenAddress: a.TokenAddress,
				Decimals:     a.Decimals,
				IsEnabled:    a.IsEnabled,
			})
		}
		return &cvpb.PostAdminCrudSupportedAssetResponse{
			Assets: res,
		}, nil
	case "UPDATE":
		err := supported_assets_repository.UpdateSupportedAssetStatus(ctx, req.Network, req.Currency, req.IsEnabled)
		if err != nil {
			return nil, errs.MapToGRPCError(err)
		}
		return &cvpb.PostAdminCrudSupportedAssetResponse{}, nil
	case "PUT":
		err := supported_assets_repository.PutSupportedAsset(ctx, req.Id, req.Network, req.Currency, req.TokenAddress, req.Decimals, req.IsEnabled)
		if err != nil {
			return nil, errs.MapToGRPCError(err)
		}
		return &cvpb.PostAdminCrudSupportedAssetResponse{}, nil
	case "DELETE":
		err := supported_assets_repository.DeleteSupportedAssetsStatus(ctx, req.Id)
		if err != nil {
			return nil, errs.MapToGRPCError(err)
		}
		return &cvpb.PostAdminCrudSupportedAssetResponse{}, nil
	default:
		return &cvpb.PostAdminCrudSupportedAssetResponse{}, status.Errorf(codes.InvalidArgument, "invalid command type")
	}
}
