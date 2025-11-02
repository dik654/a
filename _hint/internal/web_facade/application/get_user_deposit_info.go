package application

import (
	"context"
	"fm-go-rpc/internal/web_facade/models"
	repository "fm-go-rpc/internal/web_facade/repository/user_deposit_info"
	"fm-go-rpc/types"

	"github.com/shopspring/decimal"
)

func GetUserDepositInfo(ctx context.Context, userUuid, network, currency string) (*models.UserDepositInfo, error) {
	info, err := repository.GetUserDepositInfo(ctx, types.DB, userUuid, network, currency)
	if err != nil {
		return nil, err
	}

	if info == nil {
		// Lazy Init
		info = &models.UserDepositInfo{
			UserUUID:                userUuid,
			Network:                 network,
			Currency:                currency,
			UserTotalBalance:        decimal.Zero,
			UserLockedDeposit:       decimal.Zero,
			UserWithdrawableBalance: decimal.Zero,
		}

		err := repository.UpsertUserDepositInfo(ctx, info)
		if err != nil {
			return nil, err
		}
	}

	return info, nil
}
