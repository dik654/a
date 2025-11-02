package repository

import (
	"database/sql"
	"fmt"
)

func DeleteDepositVestingQueueByTxUUID(tx *sql.Tx, txUUID string) error {
	query := `
		DELETE FROM deposit_vesting_queue
		WHERE tx_uuid = ?
	`

	_, err := tx.Exec(query, txUUID)
	if err != nil {
		return fmt.Errorf("delete vesting queue by tx_uuid failed: %w", err)
	}
	return nil
}
