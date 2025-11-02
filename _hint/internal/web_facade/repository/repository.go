// Package repository provides data access layer for web facade
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/logger"
	"fm-go-rpc/internal/web_facade/models"
)

// Repository provides centralized data access with injected dependencies
type Repository struct {
	dbService database.DatabaseService
	logger    logger.LoggerService
}

// NewRepository creates a new repository with injected dependencies
func NewRepository(dbService database.DatabaseService, logger logger.LoggerService) *Repository {
	return &Repository{
		dbService: dbService,
		logger:    logger,
	}
}

// GetDBService returns the database service
func (r *Repository) GetDBService() database.DatabaseService {
	return r.dbService
}

// GetLogger returns the logger service
func (r *Repository) GetLogger() logger.LoggerService {
	return r.logger
}

// GetDB returns the database connection
func (r *Repository) GetDB() *sql.DB {
	return r.dbService.GetDB()
}

// WithTx executes a function within a database transaction
func (r *Repository) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	return r.dbService.WithTx(ctx, fn)
}

// User Wallet Address Info methods
func (r *Repository) GetUserWalletAddressInfo(ctx context.Context, addressType, userUuid, network string) (string, error) {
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
	row := r.GetDB().QueryRowContext(ctx, query, userUuid, network)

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
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("get user_wallet_address_info failed: %v", err))
	}

	switch addressType {
	case "deposit":
		return info.DepositAddress.String, nil
	case "repay":
		return info.RepayAddress.String, nil
	case "borrow":
		return info.BorrowerAddress.String, nil
	default:
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("invalid wallet address type"))
	}
}

func (r *Repository) GetUserUuidByDepositAddress(currency, depositAddress string) (string, error) {
	query := `
		SELECT user_uuid
		FROM user_wallet_address_info
		WHERE deposit_address = ? AND currency = ?
		`

	rows, err := r.GetDB().Query(query, depositAddress, currency)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("query failed: %v", err))
	}
	defer rows.Close()

	userUuidSet := make(map[string]struct{})

	for rows.Next() {
		var userUuid string
		if err := rows.Scan(&userUuid); err != nil {
			return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("scan failed: %v", err))
		}
		userUuidSet[userUuid] = struct{}{}
	}

	if err := rows.Err(); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("rows iteration failed: %v", err))
	}

	if len(userUuidSet) == 0 {
		return "", nil // 존재하지 않음
	}

	if len(userUuidSet) > 1 {
		// 중복 user_uuid 존재 → 에러 리턴
		uuids := ""
		for uuid := range userUuidSet {
			uuids += uuid + ", "
		}
		return "", errs.Wrap(errs.ErrDBDuplicate, fmt.Errorf("multiple user_uuid found for address=%s currency=%s : [%s]", depositAddress, currency, uuids))
	}

	// 정상 케이스: 유일한 user_uuid 리턴
	for uuid := range userUuidSet {
		return uuid, nil
	}

	// 이론상 절대 도달하지 않음
	return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("unexpected logic error"))
}

// UserRecord represents a user record with UUID and currency
type UserRecord struct {
	UserUuid string
	Currency string
}

func (r *Repository) GetCurrencyAndUserUuidByAddress(address string) (*UserRecord, error) {
	query := `
        SELECT currency, user_uuid
        FROM user_wallet_address_info
        WHERE deposit_address = ? OR repay_address = ? OR borrower_address = ?
    `

	rows, err := r.GetDB().Query(query, address, address, address)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	userUuidSet := make(map[string]string) // user_uuid -> currency

	for rows.Next() {
		var currency string
		var userUuid string
		if err := rows.Scan(&currency, &userUuid); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		userUuidSet[userUuid] = currency
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if len(userUuidSet) == 0 {
		return nil, nil // 아무 것도 없음
	}

	if len(userUuidSet) > 1 {
		uuids := ""
		for uuid := range userUuidSet {
			uuids += uuid + ", "
		}
		return nil, fmt.Errorf("address collision: multiple user_uuid found: %s", uuids)
	}

	// 유일한 결과 반환
	for uuid, currency := range userUuidSet {
		return &UserRecord{
			UserUuid: uuid,
			Currency: currency,
		}, nil
	}

	// 이론상 여기 올 일 없음
	return nil, fmt.Errorf("unexpected logic error")
}

// UpsertUserDepositInfo upserts user deposit information
func (r *Repository) UpsertUserDepositInfo(ctx context.Context, info *models.UserDepositInfo) error {
	query := `
		INSERT INTO user_deposit_info (
			user_uuid, network, currency,
			user_total_balance,
			user_locked_deposit,
			user_withdrawable_balance
		) VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE id = id;
	`
	_, err := r.GetDB().ExecContext(ctx, query,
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

// GetAllUserDepositInfos gets all deposit info for a user
func (r *Repository) GetAllUserDepositInfos(ctx context.Context, userUUID string) ([]models.UserDepositInfo, error) {
	query := `
		SELECT user_uuid, network, currency,
		user_total_balance, user_locked_deposit, user_withdrawable_balance
		FROM user_deposit_info
		WHERE user_uuid = ?
	`

	rows, err := r.GetDB().QueryContext(ctx, query, userUUID)
	if err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("query failed: %v", err))
	}
	defer rows.Close()

	var infos []models.UserDepositInfo
	for rows.Next() {
		var info models.UserDepositInfo
		err := rows.Scan(
			&info.UserUUID,
			&info.Network,
			&info.Currency,
			&info.UserTotalBalance,
			&info.UserLockedDeposit,
			&info.UserWithdrawableBalance,
		)
		if err != nil {
			return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("scan failed: %v", err))
		}
		infos = append(infos, info)
	}

	if err := rows.Err(); err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("rows iteration failed: %v", err))
	}

	return infos, nil
}
