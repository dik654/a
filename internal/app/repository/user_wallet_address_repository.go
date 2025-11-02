package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// UserWalletAddress는 사용자 지갑 주소 정보를 나타내는 구조체입니다.
type UserWalletAddress struct {
	ID        int64     `json:"id" db:"id"`
	UserUUID  string    `json:"user_uuid" db:"user_uuid"`
	Network   string    `json:"network" db:"network"`
	Currency  string    `json:"currency" db:"currency"`
	Address   string    `json:"address" db:"address"`       // ETH 또는 FIL 주소
	KMSKeyID  string    `json:"kms_key_id" db:"kms_key_id"` // 메모리에만 저장 (DB에는 저장하지 않음)
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// UserWalletAddressRepository는 사용자 지갑 주소 데이터베이스 작업을 담당하는 구조체입니다.
type UserWalletAddressRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewUserWalletAddressRepository는 새로운 UserWalletAddressRepository를 생성합니다.
func NewUserWalletAddressRepository(db *database.Connection, logger logger.Logger) (*UserWalletAddressRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &UserWalletAddressRepository{
		db:     db,
		logger: logger,
	}, nil
}

// Upsert는 사용자 지갑 주소 정보를 업서트합니다.
// network에 따라 deposit_address에 저장 (ETH는 deposit_address, FIL은 deposit_address 또는 별도 처리)
func (r *UserWalletAddressRepository) Upsert(ctx context.Context, wallet *UserWalletAddress) error {
	now := time.Now()

	// network에 따라 주소를 deposit_address에 저장
	// ETH와 FIL을 구분하기 위해 currency를 사용하거나 network를 사용
	query := `
		INSERT INTO user_wallet_address_info (
			user_uuid, network, currency, deposit_address,
			deposit_address_created_at, deposit_address_updated_at
		) VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			deposit_address = VALUES(deposit_address),
			deposit_address_updated_at = VALUES(deposit_address_updated_at),
			deposit_address_created_at = IF(deposit_address_created_at IS NULL, VALUES(deposit_address_created_at), deposit_address_created_at)
	`

	// currency는 network와 동일하게 설정 (ETH 또는 FIL)
	currency := wallet.Network
	if wallet.Currency != "" {
		currency = wallet.Currency
	}

	_, err := r.db.ExecContext(ctx, query,
		wallet.UserUUID,
		wallet.Network,
		currency,
		wallet.Address,
		now,
		now,
	)

	if err != nil {
		r.logger.Error("사용자 지갑 주소 정보 업서트 실패", err, map[string]interface{}{
			"user_uuid": wallet.UserUUID,
			"network":   wallet.Network,
		})
		return fmt.Errorf("사용자 지갑 주소 정보 업서트 실패: %w", err)
	}

	r.logger.Info("사용자 지갑 주소 정보 업서트 완료", map[string]interface{}{
		"user_uuid": wallet.UserUUID,
		"network":   wallet.Network,
		"address":   wallet.Address,
	})

	return nil
}

// GetByUserUUIDAndNetwork는 사용자 UUID와 네트워크로 지갑 주소 정보를 조회합니다.
func (r *UserWalletAddressRepository) GetByUserUUIDAndNetwork(ctx context.Context, userUUID, network string) (*UserWalletAddress, error) {
	query := `
		SELECT id, user_uuid, network, currency, deposit_address,
		       deposit_address_created_at, deposit_address_updated_at
		FROM user_wallet_address_info
		WHERE user_uuid = ? AND network = ?
		LIMIT 1
	`

	var wallet UserWalletAddress
	var currency, depositAddress sql.NullString
	var depositCreatedAt, depositUpdatedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, userUUID, network).Scan(
		&wallet.ID,
		&wallet.UserUUID,
		&wallet.Network,
		&currency,
		&depositAddress,
		&depositCreatedAt,
		&depositUpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("사용자 지갑 주소 정보 조회 실패", err, map[string]interface{}{
			"user_uuid": userUUID,
			"network":   network,
		})
		return nil, fmt.Errorf("사용자 지갑 주소 정보 조회 실패: %w", err)
	}

	if currency.Valid {
		wallet.Currency = currency.String
	}
	if depositAddress.Valid {
		wallet.Address = depositAddress.String
	}
	if depositCreatedAt.Valid {
		wallet.CreatedAt = depositCreatedAt.Time
	}
	if depositUpdatedAt.Valid {
		wallet.UpdatedAt = depositUpdatedAt.Time
	}

	return &wallet, nil
}

// GetUserUUIDByAddress는 주소로 사용자 UUID를 조회합니다. (CodeVasp에서 사용)
func (r *UserWalletAddressRepository) GetUserUUIDByAddress(ctx context.Context, currency, address string) (string, error) {
	query := `
		SELECT user_uuid
		FROM user_wallet_address_info
		WHERE deposit_address = ?
		LIMIT 1
	`

	var userUUID sql.NullString
	err := r.db.QueryRowContext(ctx, query, address).Scan(&userUUID)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		r.logger.Error("주소로 사용자 UUID 조회 실패", err, map[string]interface{}{
			"address":  address,
			"currency": currency,
		})
		return "", fmt.Errorf("주소로 사용자 UUID 조회 실패: %w", err)
	}

	if !userUUID.Valid {
		return "", nil
	}

	return userUUID.String, nil
}
