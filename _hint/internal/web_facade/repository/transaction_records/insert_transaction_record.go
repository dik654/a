package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fmt"
)

func InsertTransactionRecord(ctx context.Context, tx *sql.Tx, network, currency string, record *models.TransactionRecord) error {
	tableName := repository.BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		INSERT INTO %s (
			tx_uuid,
			user_uuid,
			created_at,
			tx_hash,
			type,
			amount,
			status,
			reason
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)

	_, err := tx.ExecContext(
		ctx,
		query,
		record.TxUUID,
		record.UserUUID,
		record.CreatedAt,
		record.TxHash,
		record.Type,
		record.Amount,
		record.Status,
		record.Reason,
	)
	if err != nil {
		return fmt.Errorf("insert transaction record failed: %w", err)
	}
	return nil
}
