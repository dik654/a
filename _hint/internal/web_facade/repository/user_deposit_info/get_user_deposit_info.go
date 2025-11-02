package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

// 특정 chain + currency 조회
func GetUserDepositInfo(ctx context.Context, db *sql.DB, userUUID, network, currency string) (*models.UserDepositInfo, error) {
	query := `
		SELECT user_uuid, network, currency,
		user_total_balance, user_locked_deposit,
		user_withdrawable_balance
		FROM user_deposit_info
		WHERE user_uuid = ? AND network = ? AND currency = ?
		LIMIT 1
	`

	var info models.UserDepositInfo
	err := db.QueryRowContext(ctx, query, userUUID, network, currency).Scan(
		&info.UserUUID,
		&info.Network,
		&info.Currency,
		&info.UserTotalBalance,
		&info.UserLockedDeposit,
		&info.UserWithdrawableBalance,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("web_facade repository: query failed: %v", err))
	}

	return &info, nil
}
