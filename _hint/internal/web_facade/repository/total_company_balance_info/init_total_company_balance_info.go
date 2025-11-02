package repository

import (
	"context"
	"fm-go-rpc/types"

	"github.com/shopspring/decimal"
)

func InitTotalCompanyBalanceInfo(ctx context.Context, network, currency string) error {
	query := `
		INSERT INTO total_company_balance_info (
			network, currency, total_company_fee, total_tx_fee, total_profit, total_withdrawable, total_withdrawn
		) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE id = id` // 중복 시 무시

	zero := decimal.NewFromInt(0)
	_, err := types.DB.ExecContext(ctx, query, network, currency, zero, zero, zero, zero, zero)
	return err
}
