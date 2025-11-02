package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/shopspring/decimal"
)

func IncrementTotalCompanyBalance(
	ctx context.Context,
	tx *sql.Tx,
	network, currency string,
	addCompanyFee, addTxFee decimal.Decimal,
) error {
	// tx_fee는 propose_admin_address, approve_admin_address에서 나감
	query := `
		UPDATE total_company_balance_info
		SET 
			total_company_fee = total_company_fee + ?,
			total_tx_fee = total_tx_fee + ?,
			total_profit = total_profit + total_company_fee,
			total_withdrawable = total_withdrawable + total_company_fee
		WHERE network = ? AND currency = ?`

	res, err := tx.ExecContext(
		ctx,
		query,
		addCompanyFee,
		addTxFee,
		network,
		currency,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no matching row to update for network=%s, currency=%s", network, currency)
	}

	return nil
}
