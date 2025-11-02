package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

func InsertDepositVestingQueue(
	ctx context.Context,
	tx *sql.Tx,
	record *models.DepositVestingQueue,
) error {
	query := `
		INSERT INTO deposit_vesting_queue (tx_uuid, network, currency, tx_type, unlock_at)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err := tx.ExecContext(ctx, query, record.TxUUID, record.Network, record.Currency, record.TxType, record.UnlockAt)
	if err != nil {
		return fmt.Errorf("insert vesting queue failed: %w", err)
	}
	return nil
}
