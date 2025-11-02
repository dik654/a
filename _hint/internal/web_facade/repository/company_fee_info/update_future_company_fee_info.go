package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

func SetFutureCompanyFees(tx *sql.Tx, currency string, startAt time.Time,
	dep, bor, wd, rep decimal.Decimal) error {

	query := `
		UPDATE company_fee_info
		SET 
			start_at = ?, 
			future_deposit_fee = ?, 
			future_borrow_fee = ?, 
			future_withdraw_fee = ?, 
			future_repay_fee = ?
		WHERE currency = ?`

	res, err := tx.Exec(query,
		startAt,
		dep.String(),
		bor.String(),
		wd.String(),
		rep.String(),
		currency,
	)
	if err != nil {
		return fmt.Errorf("set future company fees failed: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("no company_fee_info row found for currency = %s", currency)
	}

	return nil
}
