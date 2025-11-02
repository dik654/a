package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/web_facade/models"
// 	"fm-go-rpc/internal/web_facade/repository"
// 	"fmt"
// )

// func InsertBorrowTransactionRecord(tx *sql.Tx, network, currency string, record *models.BorrowTransactionRecord) error {
// 	tableName := repository.BuildTableName(network, currency, "borrow_transaction_records")
// 	query := fmt.Sprintf(`
// 	INSERT INTO %s (
// 		tx_uuid, created_at, from_address, to_address,
// 		requested_amount, executed_amount, borrow_buffer, company_fee, tx_fee,
// 		proposed_at, proposed_tx_hash, proposed_tx_reason,
// 		confirmed_at, confirmed_tx_hash, confirmed_tx_reason,
// 		token_price_at_time, high_value_reason
// 	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
// 	`, tableName)

// 	_, err := tx.Exec(
// 		query,
// 		record.TxUUID,
// 		record.CreatedAt,
// 		record.FromAddress,
// 		record.ToAddress,
// 		record.RequestedAmount,
// 		record.ExecutedAmount,
// 		record.BorrowBuffer,
// 		record.CompanyFee,
// 		record.TxFee,
// 		record.ProposedAt,
// 		record.ProposedTxHash,
// 		record.ProposedTxReason,
// 		record.ConfirmedAt,
// 		record.ConfirmedTxHash,
// 		record.ConfirmedTxReason,
// 		record.TokenPriceAtTime,
// 		record.HighValueReason,
// 	)
// 	if err != nil {
// 		return fmt.Errorf("insert borrow transaction record failed: %w", err)
// 	}
// 	return nil
// }
