package repository

import (
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

func UpdateDepositVestingQueueByTxUuid(tx *sql.Tx, record *models.DepositVestingQueue) error {
	query := `
		UPDATE deposit_vesting_queue
		SET tx_type = ?, unlock_at = ?
		WHERE tx_uuid = ?
	`

	res, err := tx.Exec(query, record.TxType, record.UnlockAt, record.TxUUID)
	if err != nil {
		return fmt.Errorf("update vesting queue by tx_uuid failed: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no deposit_vesting_queue found with tx_uuid = %s", record.TxUUID)
	}

	return nil
}
