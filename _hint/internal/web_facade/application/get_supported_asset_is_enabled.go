package application

import (
	"context"
	repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
)

func GetSupportedAssetIsEnabled(ctx context.Context, network string, currency string) (bool, error) {
	asset, err := repository.GetSupportedAsset(ctx, network, currency)
	// 서비스하고 있는 코인이 아니라면 false
	if err != nil {
		return false, err
	}
	// 서비스하고 있다면, 해당 서비스가 활성화된 상태인지
	return asset.IsEnabled, nil
}
