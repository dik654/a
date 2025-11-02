package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/repository"
	"fmt"
)

func UpdateTransactionRecordByTxUuid(
	ctx context.Context,
	tx *sql.Tx,
	network, currency, txUUID, status, reason string,
) error {
	tableName := repository.BuildTableName(network, currency, "transaction_records")

	query := fmt.Sprintf(`
        UPDATE %s
        SET status = ?, reason = ?
        WHERE tx_uuid = ?
	`, tableName)

	res, err := tx.ExecContext(ctx, query, status, reason, txUUID)
	if err != nil {
		return fmt.Errorf("update transaction record status/reason failed: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected check failed: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("no transaction_record found for tx_uuid = %s", txUUID)
	}

	return nil
}
