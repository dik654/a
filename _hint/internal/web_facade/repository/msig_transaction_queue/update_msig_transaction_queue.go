package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func UpdateMsigTransactionQueueByTxUuid(
	ctx context.Context,
	tx *sql.Tx,
	txUuid string,
	txId string,
	approvalStatus string,
) error {
	setClauses := []string{}
	args := []interface{}{}

	if txId != "" {
		setClauses = append(setClauses, "tx_id = ?")
		args = append(args, txId)
	}

	setClauses = append(setClauses, "approval_status = ?")
	args = append(args, approvalStatus)

	args = append(args, txUuid)

	query := fmt.Sprintf(`
		UPDATE msig_transaction_queue
		SET %s
		WHERE tx_uuid = ?
	`, strings.Join(setClauses, ", "))

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute update query: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no msig_transaction_queue row found for tx_uuid = %s", txUuid)
	}

	return nil
}
