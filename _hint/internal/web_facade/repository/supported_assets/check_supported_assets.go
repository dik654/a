package repository

import (
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func CheckSupportedAsset(currency string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM supported_assets WHERE currency = ?
		)
	`

	var exists bool
	err := types.DB.QueryRow(query, currency).Scan(&exists)
	if err != nil {
		return false, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("get supported asset query failed: %v", err))
	}

	return exists, nil
}
