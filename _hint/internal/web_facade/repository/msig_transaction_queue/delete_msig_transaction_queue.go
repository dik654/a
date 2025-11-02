package repository

import (
	"context"
	"database/sql"
)

func DeleteMsigTransactionQueueByTxUuid(
	ctx context.Context,
	tx *sql.Tx,
	txUUID string,
) error {
	query := `DELETE FROM msig_transaction_queue WHERE tx_uuid = ?`
	_, err := tx.ExecContext(ctx, query, txUUID)
	return err
}
