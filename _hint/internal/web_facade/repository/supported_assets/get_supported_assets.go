package repository

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
)

func GetSupportedAssets(ctx context.Context) ([]*models.SupportedAsset, error) {
	query := `SELECT id, network, currency, token_address, decimals, is_enabled FROM supported_assets`

	rows, err := types.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("db query failed: %v", err))
	}
	defer rows.Close()

	var assets []*models.SupportedAsset
	for rows.Next() {
		var a models.SupportedAsset
		if err := rows.Scan(&a.ID, &a.Network, &a.Currency, &a.TokenAddress, &a.Decimals, &a.IsEnabled); err != nil {
			return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("row scan failed: %v", err))
		}
		assets = append(assets, &a)
	}
	return assets, nil
}
