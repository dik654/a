package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

func GetTotalCompanyBalanceInfo(ctx context.Context, db *sql.DB) ([]*models.TotalCompanyBalanceInfo, error) {
	const q = `
		SELECT
			network,
			currency,
			total_company_fee,
			total_tx_fee,
			total_profit,
			total_withdrawable,
			total_withdrawn
		FROM total_company_balance_info
		ORDER BY network, currency
	`

	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("query total_company_balance_info: %v", err))
	}
	defer rows.Close()

	out := make([]*models.TotalCompanyBalanceInfo, 0, 16)
	for rows.Next() {
		var m models.TotalCompanyBalanceInfo
		if err := rows.Scan(
			&m.Network,
			&m.Currency,
			&m.TotalCompanyFee,
			&m.TotalTxFee,
			&m.TotalProfit,
			&m.TotalWithdrawable,
			&m.TotalWithdrawn,
		); err != nil {
			return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("scan total_company_balance_info: %v", err))
		}
		out = append(out, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("rows total_company_balance_info: %v", err))
	}
	return out, nil // 행이 0개면 빈 슬라이스 반환
}
