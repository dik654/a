package repository

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func UpdateSupportedAssetStatus(ctx context.Context, network string, currency string, isEnabled bool) error {
	query := `
		UPDATE supported_assets
		SET is_enabled = ?
		WHERE network = ? AND currency = ?
	`

	res, err := types.DB.ExecContext(ctx, query, isEnabled, network, currency)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("update asset failed: %v", err))
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		var exists bool
		err := types.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM supported_assets WHERE network = ? AND currency = ?)", network, currency).Scan(&exists)
		if err != nil {
			return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("existence check failed: %v", err))
		}
		if !exists {
			return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("asset not found"))
		}
	}
	return nil
}
