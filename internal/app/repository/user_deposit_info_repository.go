package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/shopspring/decimal"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// UserDepositInfo는 사용자 입금 정보를 나타내는 구조체입니다.
type UserDepositInfo struct {
	UserUUID             string          `json:"user_uuid" db:"user_uuid"`
	Network              string          `json:"network" db:"network"`
	Currency             string          `json:"currency" db:"currency"`
	UserTotalBalance     decimal.Decimal `json:"user_total_balance" db:"user_total_balance"`
	UserLockedBalance    decimal.Decimal `json:"user_locked_balance" db:"user_locked_balance"`
	UserWithdrawable     decimal.Decimal `json:"user_withdrawable_balance" db:"user_withdrawable_balance"`
	UserWithdrawnBalance decimal.Decimal `json:"user_withdrawn_balance" db:"user_withdrawn_balance"`
	UserTotalRewards     decimal.Decimal `json:"user_total_rewards" db:"user_total_rewards"`
}

// UserDepositInfoRepository는 사용자 입금 정보 데이터베이스 작업을 담당하는 구조체입니다.
type UserDepositInfoRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewUserDepositInfoRepository는 새로운 UserDepositInfoRepository를 생성합니다.
func NewUserDepositInfoRepository(db *database.Connection, logger logger.Logger) (*UserDepositInfoRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}
	return &UserDepositInfoRepository{
		db:     db,
		logger: logger,
	}, nil
}

// GetByUserUUIDAndNetworkAndCurrency는 사용자 UUID, 네트워크, 통화로 입금 정보를 조회합니다.
func (r *UserDepositInfoRepository) GetByUserUUIDAndNetworkAndCurrency(ctx context.Context, userUUID, network, currency string) (*UserDepositInfo, error) {
	query := `
		SELECT user_uuid, network, currency,
		       user_total_balance, user_locked_balance,
		       user_withdrawable_balance, user_withdrawn_balance, user_total_rewards
		FROM user_deposit_info
		WHERE user_uuid = ? AND network = ? AND currency = ?
		LIMIT 1
	`

	var info UserDepositInfo
	err := r.db.QueryRowContext(ctx, query, userUUID, network, currency).Scan(
		&info.UserUUID,
		&info.Network,
		&info.Currency,
		&info.UserTotalBalance,
		&info.UserLockedBalance,
		&info.UserWithdrawable,
		&info.UserWithdrawnBalance,
		&info.UserTotalRewards,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("사용자 입금 정보 조회 실패", err, map[string]interface{}{
			"user_uuid": userUUID,
			"network":   network,
			"currency":  currency,
		})
		return nil, fmt.Errorf("사용자 입금 정보 조회 실패: %w", err)
	}

	return &info, nil
}

// Upsert는 사용자 입금 정보를 삽입하거나 업데이트합니다.
func (r *UserDepositInfoRepository) Upsert(ctx context.Context, info *UserDepositInfo) error {
	query := `
		INSERT INTO user_deposit_info (
			user_uuid, network, currency,
			user_total_balance,
			user_locked_balance,
			user_withdrawable_balance,
			user_withdrawn_balance,
			user_total_rewards
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE 
			user_total_balance = VALUES(user_total_balance),
			user_locked_balance = VALUES(user_locked_balance),
			user_withdrawable_balance = VALUES(user_withdrawable_balance),
			user_withdrawn_balance = VALUES(user_withdrawn_balance),
			user_total_rewards = VALUES(user_total_rewards)
	`

	_, err := r.db.ExecContext(ctx, query,
		info.UserUUID,
		info.Network,
		info.Currency,
		info.UserTotalBalance,
		info.UserLockedBalance,
		info.UserWithdrawable,
		info.UserWithdrawnBalance,
		info.UserTotalRewards,
	)

	if err != nil {
		r.logger.Error("사용자 입금 정보 저장 실패", err, map[string]interface{}{
			"user_uuid": info.UserUUID,
			"network":   info.Network,
			"currency":  info.Currency,
		})
		return fmt.Errorf("사용자 입금 정보 저장 실패: %w", err)
	}

	r.logger.Info("사용자 입금 정보 저장 완료", map[string]interface{}{
		"user_uuid": info.UserUUID,
		"network":   info.Network,
		"currency":  info.Currency,
	})

	return nil
}
