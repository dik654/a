package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/web_facade/models"
// 	"fm-go-rpc/internal/web_facade/repository"
// 	"fm-go-rpc/types"
// 	"fmt"
// )

// func GetBorrowTransactionByTxUuid(
// 	network, currency, txUUID string,
// ) (*models.BorrowTransactionRecord, string, error) {
// 	borrowTable := repository.BuildTableName(network, currency, "borrow_transaction_records")
// 	transactionTable := repository.BuildTableName(network, currency, "transaction_records")

// 	query := fmt.Sprintf(`
// 		SELECT
// 			b.tx_uuid, b.created_at, b.from_address, b.to_address,
// 			b.requested_amount, b.executed_amount, b.borrow_buffer,
// 			b.company_fee, b.tx_fee,
// 			b.proposed_at, b.proposed_tx_hash, b.proposed_tx_reason,
// 			b.confirmed_at, b.confirmed_tx_hash, b.confirmed_tx_reason,
// 			b.trade_price, b.high_value_reason,
// 			t.user_uuid
// 		FROM %s AS b
// 		LEFT JOIN %s AS t ON b.tx_uuid = t.tx_uuid
// 		WHERE b.tx_uuid = ?
// 	`, borrowTable, transactionTable)

// 	row := types.DB.QueryRow(query, txUUID)

// 	var record models.BorrowTransactionRecord
// 	var userUUID sql.NullString

// 	err := row.Scan(
// 		&record.TxUUID,
// 		&record.CreatedAt,
// 		&record.FromAddress,
// 		&record.ToAddress,
// 		&record.RequestedAmount,
// 		&record.ExecutedAmount,
// 		&record.BorrowBuffer,
// 		&record.CompanyFee,
// 		&record.TxFee,
// 		&record.ProposedAt,
// 		&record.ProposedTxHash,
// 		&record.ProposedTxReason,
// 		&record.ConfirmedAt,
// 		&record.ConfirmedTxHash,
// 		&record.ConfirmedTxReason,
// 		&record.TokenPriceAtTime,
// 		&record.HighValueReason,
// 		&userUUID,
// 	)
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return nil, "", nil
// 		}
// 		return nil, "", fmt.Errorf("get borrow tx + user_uuid by tx_uuid failed: %w", err)
// 	}

// 	return &record, userUUID.String, nil
// }
