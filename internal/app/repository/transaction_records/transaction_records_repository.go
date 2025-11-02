package transaction_records

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"new-fm-go-rpc/internal/app/model"
)

// buildTableName은 network, currency에 따른 테이블 이름을 생성합니다.
// _hint 패턴: 소문자로 변환
func buildTableName(network, currency, suffix string) string {
	return fmt.Sprintf("%s_%s_%s", strings.ToLower(network), strings.ToLower(currency), suffix)
}

// InsertTransactionRecord는 transaction record를 삽입합니다.
func InsertTransactionRecord(ctx context.Context, tx *sql.Tx, network, currency string, record *model.TransactionRecord) error {
	tableName := buildTableName(network, currency, "transaction_records")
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

// InsertDepositTransactionRecord는 deposit transaction record를 삽입합니다.
func InsertDepositTransactionRecord(ctx context.Context, tx *sql.Tx, network, currency string, record *model.DepositTransactionRecord) error {
	tableName := buildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
	INSERT INTO %s (
		tx_uuid, created_at, transfer_id, from_address, to_address,
		requested_amount, executed_amount, company_fee, tx_fee,
		confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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
