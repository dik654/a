package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// Deprecated: Use QueueRepository.InsertSyncerTask instead
func InsertSyncerTask(ctx context.Context, tx *sql.Tx, txType uint8, network, currency, txUuid, txMessage, txVariables string) error {
	// This function is deprecated and should be replaced with QueueRepository usage
	// For now, we'll use a hardcoded database name as a temporary solution
	dbName := "fm_go_rpc" // TODO: Get from config service

	syncerTaskInsertQuery := fmt.Sprintf(`
		INSERT INTO %s.syncer_task (tx_type, tx_network, tx_currency, tx_uuid, tx_message, tx_variables)
		VALUES (?, ?, ?, ?, ?, ?)
	`, dbName)
	_, err := tx.ExecContext(ctx, syncerTaskInsertQuery, txType, network, currency, txUuid, txMessage, txVariables)
	if err != nil {
		return fmt.Errorf("syncer_task INSERT 실패: %v", err)
	}
	fmt.Printf("%+v", syncerTaskInsertQuery)

	return nil
}
