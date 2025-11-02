package repository

import (
	"database/sql"
	"fmt"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
)

// GetUserUUIDByTxUUID retrieves user_uuid from transaction_records based on tx_uuid
func GetUserUuidByTxUuid(network, currency, txUuid string) (string, error) {
	tableName := repository.BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`SELECT user_uuid FROM %s WHERE tx_uuid = ? LIMIT 1`, tableName)

	var userUuid string
	err := types.DB.QueryRow(query, txUuid).Scan(&userUuid)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errs.Wrap(errs.ErrDBNotFound, fmt.Errorf("no user_uuid found for tx_uuid: %s", txUuid))
		}
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("failed to query user_uuid for tx_uuid: %s: %v", txUuid, err))
	}

	return userUuid, nil
}
