package repository

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
)

// 전체 chain + currency 조회
func GetAllUserDepositInfos(ctx context.Context, userUUID string) ([]*models.UserDepositInfo, error) {
	query := `
		SELECT user_uuid, network, currency,
		user_total_balance, user_locked_deposit,
		user_withdrawable_balance
		FROM user_deposit_info
		WHERE user_uuid = ?
	`

	rows, err := types.DB.QueryContext(ctx, query, userUUID)
	if err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("web_facade repository: query failed: %v", err))
	}
	defer rows.Close()

	var infos []*models.UserDepositInfo
	for rows.Next() {
		var info models.UserDepositInfo
		if err := rows.Scan(
			&info.UserUUID,
			&info.Network,
			&info.Currency,
			&info.UserTotalBalance,
			&info.UserLockedDeposit,
			&info.UserWithdrawableBalance,
		); err != nil {
			return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("row scan failed: %v", err))
		}
		infos = append(infos, &info)
	}

	return infos, nil
}
