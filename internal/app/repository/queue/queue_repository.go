package queue

import (
	"context"
	"database/sql"
	"fmt"
)

// InsertSyncerTask는 syncer task를 삽입합니다.
func InsertSyncerTask(ctx context.Context, tx *sql.Tx, txType uint8, network, currency, txUuid, txMessage, txVariables string) error {
	query := `
		INSERT INTO syncer_task (tx_type, tx_network, tx_currency, tx_uuid, tx_message, tx_variables)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := tx.ExecContext(ctx, query, txType, network, currency, txUuid, txMessage, txVariables)
	if err != nil {
		return fmt.Errorf("insert syncer task failed: %w", err)
	}
	return nil
}
