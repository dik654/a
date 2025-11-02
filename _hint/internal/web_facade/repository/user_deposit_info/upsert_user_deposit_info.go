package repository

import (
	"context"
	"fmt"

	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
)

func UpsertUserDepositInfo(ctx context.Context, dbSvc database.DatabaseService, info *models.UserDepositInfo) error {
	query := `
		INSERT INTO user_deposit_info (
			user_uuid, network, currency,
			user_total_balance,
			user_locked_deposit,
			user_withdrawable_balance
		) VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE id = id;
	`
	_, err := dbSvc.GetDB().ExecContext(ctx, query,
		info.UserUUID,
		info.Network,
		info.Currency,
		info.UserTotalBalance,
		info.UserLockedDeposit,
		info.UserWithdrawableBalance,
	)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("UpsertUserDepositInfo failed: %v", err))
	}
	return nil
}
