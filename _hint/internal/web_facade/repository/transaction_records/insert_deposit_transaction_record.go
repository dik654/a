package repository

import (
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fmt"
)

func InsertDepositTransactionRecord(tx *sql.Tx, network, currency string, record *models.DepositTransactionRecord) error {
	tableName := repository.BuildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
	INSERT INTO %s (
		tx_uuid, created_at, transfer_id, from_address, to_address,
		requested_amount, executed_amount, company_fee, tx_fee,
		confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)

	_, err := tx.Exec(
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
		record.ConfirmedAt,
		record.ConfirmedTxHash,
		record.ConfirmedTxReason,
		record.TradePrice,
	)
	if err != nil {
		return fmt.Errorf("insert deposit transaction record failed: %w", err)
	}
	return nil
}
