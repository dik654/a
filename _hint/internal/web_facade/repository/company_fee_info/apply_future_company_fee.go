package repository

import (
	"database/sql"
	"fmt"
)

func ApplyFutureCompanyFees(tx *sql.Tx, currency string) error {
	query := `
		UPDATE company_fee_info
		SET
			current_deposit_fee = IFNULL(future_deposit_fee, current_deposit_fee),
			current_borrow_fee = IFNULL(future_borrow_fee, current_borrow_fee),
			current_withdraw_fee = IFNULL(future_withdraw_fee, current_withdraw_fee),
			current_repay_fee = IFNULL(future_repay_fee, current_repay_fee),
			future_deposit_fee = NULL,
			future_borrow_fee = NULL,
			future_withdraw_fee = NULL,
			future_repay_fee = NULL,
			start_at = NULL
		WHERE currency = ?
		AND start_at IS NOT NULL
		AND start_at <= NOW()`

	res, err := tx.Exec(query, currency)
	if err != nil {
		return fmt.Errorf("apply future company fees failed: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no company_fee_info row updated: either currency=%s not found or start_at > NOW()", currency)
	}

	return nil
}
