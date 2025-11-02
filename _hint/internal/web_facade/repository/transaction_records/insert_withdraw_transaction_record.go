package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fmt"
)

func InsertWithdrawTransactionRecord(ctx context.Context, tx *sql.Tx, network, currency string, record *models.WithdrawTransactionRecord) error {
	tableName := repository.BuildTableName(network, currency, "withdraw_transaction_records")
	query := fmt.Sprintf(`
		INSERT INTO %s (
			tx_uuid, created_at, transfer_id, from_address, to_address,
			requested_amount, executed_amount, company_fee, tx_fee,
			proposed_at, proposed_tx_hash, proposed_tx_reason,
			confirmed_at, confirmed_tx_hash, confirmed_tx_reason,
			trade_price, high_value_reason
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)

	_, err := tx.ExecContext(
		ctx,
		query,
		record.TxUUID,
		record.CreatedAt,
		record.TransferID,
		record.FromAddress,
		record.ToAddress,
		record.RequestedAmount,
		record.ExecutedAmount,
		record.CompanyFee,
		record.TxFee,
		record.ProposedAt,
		record.ProposedTxHash,
		record.ProposedTxReason,
		record.ConfirmedAt,
		record.ConfirmedTxHash,
		record.ConfirmedTxReason,
		record.TradePrice,
		record.HighValueReason,
	)
	if err != nil {
		return fmt.Errorf("insert withdraw transaction record failed: %w", err)
	}
	return nil
}
