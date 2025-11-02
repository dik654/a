package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/repository"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

func UpdateApproveWithdrawTransactionRecordByTxUuid(
	ctx context.Context,
	tx *sql.Tx,
	network, currency, txUUID string,
	confirmedAt time.Time,
	confirmedTxHash, confirmedTxReason string,
	additionalFee *decimal.Decimal,
) error {
	tableName := repository.BuildTableName(network, currency, "withdraw_transaction_records")

	setClauses := []string{
		"confirmed_at = ?",
		"confirmed_tx_hash = ?",
		"confirmed_tx_reason = ?",
	}
	args := []interface{}{confirmedAt, confirmedTxHash, confirmedTxReason}

	if additionalFee != nil {
		setClauses = append(setClauses, "tx_fee = IFNULL(tx_fee, 0) + ?")
		args = append(args, additionalFee.String())
	}

	args = append(args, txUUID)

	query := fmt.Sprintf(`
		UPDATE %s
		SET %s
		WHERE tx_uuid = ?`, tableName, strings.Join(setClauses, ",\n"))

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update withdraw transaction record failed: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected check failed: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("no withdraw_transaction_record found for tx_uuid = %s", txUUID)
	}

	return nil
}
