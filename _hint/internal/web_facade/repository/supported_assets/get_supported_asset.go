package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
)

func GetSupportedAsset(
	ctx context.Context,
	network string,
	currency string,
) (*models.SupportedAsset, error) {
	query := `
		SELECT id, network, currency, token_address, decimals, is_enabled 
		FROM supported_assets 
		WHERE network = ? AND currency = ?
		LIMIT 1
	`

	var asset models.SupportedAsset
	err := types.DB.QueryRowContext(ctx, query, network, currency).Scan(
		&asset.ID,
		&asset.Network,
		&asset.Currency,
		&asset.TokenAddress,
		&asset.Decimals,
		&asset.IsEnabled,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errs.Wrap(errs.ErrDBNotFound, fmt.Errorf("get supported asset not found: %s/%s", network, currency))
		}
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("get supported asset query failed: %v", err))
	}

	return &asset, nil
}
