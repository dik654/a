package repository

import (
	"context"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
)

func GetAllCompanyFeesList(ctx context.Context) ([]models.CompanyFeeInfo, error) {
	query := `
		SELECT id, currency,
		       current_deposit_fee, current_borrow_fee, current_withdraw_fee, current_repay_fee,
		       start_at,
		       future_deposit_fee, future_borrow_fee, future_withdraw_fee, future_repay_fee
		FROM company_fee_info
	`

	rows, err := types.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("GetAllCompanyFeesList query failed: %w", err)
	}
	defer rows.Close()

	var feeList []models.CompanyFeeInfo

	for rows.Next() {
		var info models.CompanyFeeInfo
		if err := rows.Scan(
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
		); err != nil {
			return nil, fmt.Errorf("row scan failed: %w", err)
		}
		feeList = append(feeList, info)
	}

	return feeList, nil
}
