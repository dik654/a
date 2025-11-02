package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

func InsertTotalDepositInfo(ctx context.Context, tx *sql.Tx, info *models.TotalDepositInfo) error {
	query := `
	INSERT INTO total_deposit_info (
		network, currency, total_balance, locked_deposit,
		withdrawable_balance
	) VALUES (?, ?, ?, ?, ?)
	`
	_, err := tx.ExecContext(ctx, query,
		info.Network,
		info.Currency,
		info.TotalBalance.String(),
		info.LockedDeposit.String(),
		info.WithdrawableBalance.String(),
	)
	if err != nil {
		return fmt.Errorf("insert total_deposit_info failed: %w", err)
	}
	return nil
}
