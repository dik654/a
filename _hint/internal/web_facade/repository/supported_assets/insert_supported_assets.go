package repository

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
	"strconv"
)

func InsertSupportedAsset(ctx context.Context, network string, currency string, tokenAddress string, decimalsStr string, isEnabled bool) error {
	decimals, err := strconv.Atoi(decimalsStr)
	if err != nil {
		return fmt.Errorf("invalid decimals: %v", err)
	}

	query := `
		INSERT INTO supported_assets (network, currency, token_address, decimals, is_enabled)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err = types.DB.ExecContext(ctx, query, network, currency, tokenAddress, decimals, isEnabled)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, err)
	}
	return nil
}
