package repository

import (
	"database/sql"
	"fmt"
)

func IncrementTotalBorrowInfoFields(
	tx *sql.Tx,
	network, currency string,
	deltas map[string]string,
) error {
	validFields := map[string]bool{
		"total_borrowed":            true,
		"total_locked_principal":    true,
		"total_repayable_principal": true,
		"total_repay_fees":          true,
		"total_repayable_fees":      true,
		"total_repaid_fees":         true,
	}

	setClause := ""
	args := []interface{}{}

	for field, delta := range deltas {
		if !validFields[field] {
			return fmt.Errorf("invalid field: %s", field)
		}
		if setClause != "" {
			setClause += ", "
		}
		setClause += fmt.Sprintf("%s = %s + ?", field, field)
		args = append(args, delta)
	}

	if setClause == "" {
		return fmt.Errorf("no valid fields to update")
	}

	query := fmt.Sprintf(`
		UPDATE total_borrow_info
		SET %s
		WHERE network = ? AND currency = ?
	`, setClause)
	args = append(args, network, currency)

	res, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("increment total_borrow_info failed: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected for borrow_info: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no total_borrow_info row found for network=%s currency=%s", network, currency)
	}

	return nil
}
