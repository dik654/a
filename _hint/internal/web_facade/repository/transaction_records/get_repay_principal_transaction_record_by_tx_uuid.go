package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/web_facade/models"
// 	"fm-go-rpc/internal/web_facade/repository"
// 	"fm-go-rpc/types"
// 	"fmt"
// )

// func GetRepayPrincipalTransactionByTxUuid(
// 	network, currency, txUUID string,
// ) (*models.RepayPrincipalTransactionRecord, string, error) {
// 	repayTable := repository.BuildTableName(network, currency, "repay_principal_transaction_records")
// 	transactionTable := repository.BuildTableName(network, currency, "transaction_records")

// 	query := fmt.Sprintf(`
// 		SELECT
// 			r.tx_uuid, r.from_address, r.to_address,
// 			r.requested_amount, r.executed_amount, r.company_fee, r.tx_fee,
// 			r.confirmed_at, r.confirmed_tx_hash, r.confirmed_tx_reason, r.token_price_at_time
// 			t.user_uuid
// 		FROM %s AS r
// 		LEFT JOIN %s AS t ON r.tx_uuid = t.tx_uuid
// 		WHERE r.tx_uuid = ?
// 	`, repayTable, transactionTable)

// 	row := types.DB.QueryRow(query, txUUID)

// 	var record models.RepayPrincipalTransactionRecord
// 	var userUUID sql.NullString

// 	err := row.Scan(
// 		&record.TxUUID,
// 		&record.FromAddress,
// 		&record.ToAddress,
// 		&record.RequestedAmount,
// 		&record.ExecutedAmount,
// 		&record.CompanyFee,
// 		&record.TxFee,
// 		&record.ConfirmedAt,
// 		&record.ConfirmedTxHash,
// 		&record.ConfirmedTxReason,
// 		&record.TokenPriceAtTime,
// 		&userUUID,
// 	)
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return nil, "", nil
// 		}
// 		return nil, "", fmt.Errorf("get repay principal tx + user_uuid by tx_uuid failed: %w", err)
// 	}

// 	return &record, userUUID.String, nil
// }
