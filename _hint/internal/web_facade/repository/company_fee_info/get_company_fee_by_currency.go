package repository

import (
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
)

func GetCompanyFeeByCurrency(currency string) (*models.CompanyFeeInfo, error) {
	query := `
		SELECT id, currency,
		       current_deposit_fee, current_borrow_fee, current_withdraw_fee, current_repay_fee,
		       start_at,
		       future_deposit_fee, future_borrow_fee, future_withdraw_fee, future_repay_fee
		FROM company_fee_info
		WHERE currency = ?
	`

	row := types.DB.QueryRow(query, currency)

	var info models.CompanyFeeInfo
	err := row.Scan(
		&info.ID,
		&info.Currency,
		&info.CurrentDepositFee,
		&info.CurrentBorrowFee,
		&info.CurrentWithdrawFee,
		&info.CurrentRepayFee,
		&info.StartAt,
		&info.FutureDepositFee,
		&info.FutureBorrowFee,
		&info.FutureWithdrawFee,
		&info.FutureRepayFee,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("GetCompanyFeeByCurrency failed: %w", err)
	}

	return &info, nil
}
