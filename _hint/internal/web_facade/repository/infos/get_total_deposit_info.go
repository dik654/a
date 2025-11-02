package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

func GetTotalDepositInfoByNetworkCurrency(ctx context.Context, tx *sql.Tx, network, currency string) (*models.TotalDepositInfo, error) {
	query := `
		SELECT network, currency, total_balance, locked_deposit,
			withdrawable_balance
		FROM total_deposit_info
		WHERE network = ? AND currency = ?
	`

	row := tx.QueryRowContext(ctx, query, network, currency)

	var info models.TotalDepositInfo
	err := row.Scan(
		&info.Network,
		&info.Currency,
		&info.TotalBalance,
		&info.LockedDeposit,
		&info.WithdrawableBalance,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get total_deposit_info failed: %w", err)
	}
	return &info, nil
}
