package repository

import (
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func GetNetworkByCurrency(currency string) (string, error) {
	query := `
		SELECT network
		FROM supported_assets
		WHERE currency = ?
		LIMIT 1
	`

	var network string
	err := types.DB.QueryRow(query, currency).Scan(&network)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errs.Wrap(errs.ErrDBNotFound, fmt.Errorf("network not found for currency: %s", currency))
		}
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("get network by currency query failed: %v", err))
	}

	return network, nil
}
