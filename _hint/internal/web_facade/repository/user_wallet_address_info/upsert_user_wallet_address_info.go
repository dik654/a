package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/errs"
)

func UpsertUserWalletAddressInfo(ctx context.Context, dbSvc database.DatabaseService, userUuid, network, currency, addressType, address string) error {
	now := time.Now()
	var (
		depositAddr, repayAddr, borrowerAddr                sql.NullString
		depositCreatedAt, repayCreatedAt, borrowerCreatedAt sql.NullTime
		depositUpdatedAt, repayUpdatedAt, borrowerUpdatedAt sql.NullTime
		updateClause                                        string
	)

	switch addressType {
	case "deposit":
		depositAddr = sql.NullString{String: address, Valid: true}
		depositCreatedAt = sql.NullTime{Time: now, Valid: true}
		depositUpdatedAt = sql.NullTime{Time: now, Valid: true}
		updateClause = `
			deposit_address = VALUES(deposit_address),
			deposit_address_updated_at = VALUES(deposit_address_updated_at),
			deposit_address_created_at = IF(deposit_address_created_at IS NULL, VALUES(deposit_address_created_at), deposit_address_created_at)
		`
	case "repay":
		repayAddr = sql.NullString{String: address, Valid: true}
		repayCreatedAt = sql.NullTime{Time: now, Valid: true}
		repayUpdatedAt = sql.NullTime{Time: now, Valid: true}
		updateClause = `
			repay_address = VALUES(repay_address),
			repay_address_updated_at = VALUES(repay_address_updated_at),
			repay_address_created_at = IF(repay_address_created_at IS NULL, VALUES(repay_address_created_at), repay_address_created_at)
		`
	case "borrow":
		borrowerAddr = sql.NullString{String: address, Valid: true}
		borrowerCreatedAt = sql.NullTime{Time: now, Valid: true}
		borrowerUpdatedAt = sql.NullTime{Time: now, Valid: true}
		updateClause = `
			borrower_address = VALUES(borrower_address),
			borrower_address_updated_at = VALUES(borrower_address_updated_at),
			borrower_address_created_at = IF(borrower_address_created_at IS NULL, VALUES(borrower_address_created_at), borrower_address_created_at)
		`
	default:
		return errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("unknown address type: %s", addressType))
	}

	query := fmt.Sprintf(`
		INSERT INTO user_wallet_address_info (
			user_uuid, network, currency,
			deposit_address, deposit_address_created_at, deposit_address_updated_at,
			repay_address, repay_address_created_at, repay_address_updated_at,
			borrower_address, borrower_address_created_at, borrower_address_updated_at
		) VALUES (?, ?, ?,
				?, ?, ?,
				?, ?, ?,
				?, ?, ?)
		ON DUPLICATE KEY UPDATE
			%s;
	`, updateClause)

	_, err := dbSvc.GetDB().ExecContext(ctx, query,
		userUuid, network, currency,
		depositAddr, depositCreatedAt, depositUpdatedAt,
		repayAddr, repayCreatedAt, repayUpdatedAt,
		borrowerAddr, borrowerCreatedAt, borrowerUpdatedAt,
	)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("web_facade repository: upsert user_wallet_address_info failed: %v", err))
	}
	return nil
}
