package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/web_facade/repository"
// 	"fmt"
// 	"strings"
// 	"time"

// 	"github.com/shopspring/decimal"
// )

// func UpdateRepayFeeTransactionRecordByTxUuid(
// 	tx *sql.Tx,
// 	network, currency, txUuid string,
// 	confirmedAt time.Time,
// 	confirmedTxHash, confirmedTxReason string,
// 	additionalFee *decimal.Decimal,
// ) error {
// 	tableName := repository.BuildTableName(network, currency, "repay_fee_transaction_records")

// 	setClauses := []string{
// 		"confirmed_at = ?",
// 		"confirmed_tx_hash = ?",
// 		"confirmed_tx_reason = ?",
// 	}
// 	args := []interface{}{confirmedAt, confirmedTxHash, confirmedTxReason}

// 	if additionalFee != nil {
// 		setClauses = append(setClauses, "tx_fee = IFNULL(tx_fee, 0) + ?")
// 		args = append(args, additionalFee.String())
// 	}

// 	args = append(args, txUuid)

// 	query := fmt.Sprintf(`
// 		UPDATE %s
// 		SET %s
// 		WHERE tx_uuid = ?`, tableName, strings.Join(setClauses, ",\n"))

// 	res, err := tx.Exec(query, args...)
// 	if err != nil {
// 		return fmt.Errorf("update repay fee transaction record failed: %w", err)
// 	}

// 	rowsAffected, err := res.RowsAffected()
// 	if err != nil {
// 		return fmt.Errorf("rows affected check failed: %w", err)
// 	}
// 	if rowsAffected == 0 {
// 		return fmt.Errorf("no repay_fee_transaction_record updated for tx_uuid = %s", txUuid)
// 	}

// 	return nil
// }
