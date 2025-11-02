package repository

import (
	"context"
	"database/sql"
	"fmt"

	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
)

func GetUserWalletAddressInfo(ctx context.Context, dbSvc database.DatabaseService, addressType, userUuid, network string) (string, error) {
	query := `
		SELECT
			user_uuid, network,
			deposit_address, deposit_address_created_at, deposit_address_updated_at,
			repay_address, repay_address_created_at, repay_address_updated_at,
			borrower_address, borrower_address_created_at, borrower_address_updated_at
		FROM user_wallet_address_info
		WHERE user_uuid = ? AND network = ?
		LIMIT 1
	`
	row := dbSvc.GetDB().QueryRowContext(ctx, query, userUuid, network)

	var info models.UserWalletAddressInfo
	err := row.Scan(
		&info.UserUuid, &info.Network,
		&info.DepositAddress, &info.DepositCreatedAt, &info.DepositUpdatedAt,
		&info.RepayAddress, &info.RepayCreatedAt, &info.RepayUpdatedAt,
		&info.BorrowerAddress, &info.BorrowerCreatedAt, &info.BorrowerUpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil // 데이터가 없는 경우 nil 반환
		}
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("web_facade repository: get user_wallet_address_info failed: %v", err))
	}

	switch addressType {
	case "deposit":
		return info.DepositAddress.String, nil
	case "repay":
		return info.RepayAddress.String, nil
	case "borrow":
		return info.BorrowerAddress.String, nil
	default:
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("web_facade repository: invalid wallet address type"))
	}
}
