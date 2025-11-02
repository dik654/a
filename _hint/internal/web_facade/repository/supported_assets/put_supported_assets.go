package repository

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
	"strconv"
)

func PutSupportedAsset(ctx context.Context, idStr string, network string, currency string, tokenAddress string, decimalsStr string, isEnabled bool) error {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("invalid decimals: %v", err)
	}

	decimals, err := strconv.Atoi(decimalsStr)
	if err != nil {
		return fmt.Errorf("invalid decimals: %v", err)
	}

	query := `
		UPDATE supported_assets
		SET network = ?, currency = ?, token_address, decimals, is_enabled = ?
		WHERE id = ?
	`

	res, err := types.DB.ExecContext(ctx, query, network, currency, tokenAddress, decimals, isEnabled, id)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("replace asset failed: %v", err))
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("failed to check update result: %v", err))
	}

	if affected == 0 {
		var exists bool
		err := types.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM supported_assets WHERE id = ?)", id).Scan(&exists)
		if err != nil {
			return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("existence check failed: %v", err))
		}
		if !exists {
			return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("asset not found"))
		}
	}

	return nil
}
