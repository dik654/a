package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

// CompanyTransactionRecord 모델에 맞는 insert 함수
func InsertCompanyTransactionRecord(ctx context.Context, tx *sql.Tx, record *models.CompanyTransactionRecord) error {
	query := `
		INSERT INTO company_transaction_records (
			tx_uuid, requested_at, transfer_type, transfer_reason,
			from_address, to_address, executed_amount, tx_fee,
			proposed_at, proposed_tx_hash, proposed_tx_reason,
			confirmed_at, confirmed_tx_hash, confirmed_tx_reason
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := tx.ExecContext(
		ctx,
		query,
		record.TxUUID,
		record.RequestedAt,
		record.TransferType,
		record.TransferReason,
		record.FromAddress,
		record.ToAddress,
		record.ExecutedAmount,
		record.TxFee,
		record.ProposedAt,
		record.ProposedTxHash,
		record.ProposedTxReason,
		record.ConfirmedAt,
		record.ConfirmedTxHash,
		record.ConfirmedTxReason,
	)
	if err != nil {
		return fmt.Errorf("insert company transaction record failed: %w", err)
	}
	return nil
}
