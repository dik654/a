package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
)

func InsertCompanyFeeInfo(ctx context.Context, tx *sql.Tx, info *models.CompanyFeeInfo) error {
	query := `
		INSERT INTO company_fee_info (
			currency, current_deposit_fee, current_borrow_fee, current_withdraw_fee, current_repay_fee
		) VALUES (?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, query, info.Currency, info.CurrentDepositFee, info.CurrentBorrowFee, info.CurrentWithdrawFee, info.CurrentRepayFee)
	return err
}
