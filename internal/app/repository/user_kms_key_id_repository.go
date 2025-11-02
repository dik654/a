package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// UserKMSKeyIDInfo는 사용자 KMS 키 ID 정보를 나타내는 구조체입니다.
// 실제 DB 테이블 구조에 맞춤: user_kms_key_id_info
// 컬럼: id, user_uuid, network,
//
//	deposit_key_id, deposit_key_id_created_at, deposit_key_id_updated_at,
//	repay_key_id, repay_key_id_created_at, repay_key_id_updated_at
type UserKMSKeyIDInfo struct {
	ID                    int64      `json:"id" db:"id"`
	UserUUID              string     `json:"user_uuid" db:"user_uuid"`
	Network               string     `json:"network" db:"network"`
	DepositKeyID          *string    `json:"deposit_key_id" db:"deposit_key_id"`
	DepositKeyIDCreatedAt *time.Time `json:"deposit_key_id_created_at" db:"deposit_key_id_created_at"`
	DepositKeyIDUpdatedAt *time.Time `json:"deposit_key_id_updated_at" db:"deposit_key_id_updated_at"`
	RepayKeyID            *string    `json:"repay_key_id" db:"repay_key_id"`
	RepayKeyIDCreatedAt   *time.Time `json:"repay_key_id_created_at" db:"repay_key_id_created_at"`
	RepayKeyIDUpdatedAt   *time.Time `json:"repay_key_id_updated_at" db:"repay_key_id_updated_at"`
}

// UserKMSKeyIDRepository는 사용자 KMS 키 ID 정보 데이터베이스 작업을 담당하는 구조체입니다.
type UserKMSKeyIDRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewUserKMSKeyIDRepository는 새로운 UserKMSKeyIDRepository를 생성합니다.
func NewUserKMSKeyIDRepository(db *database.Connection, logger logger.Logger) (*UserKMSKeyIDRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &UserKMSKeyIDRepository{
		db:     db,
		logger: logger,
	}, nil
}

// UpsertDepositKeyID는 deposit key ID를 저장하거나 업데이트합니다.
func (r *UserKMSKeyIDRepository) UpsertDepositKeyID(ctx context.Context, userUUID, network, keyID string) error {
	now := time.Now()
	query := `
		INSERT INTO user_kms_key_id_info 
		(user_uuid, network, deposit_key_id, deposit_key_id_created_at, deposit_key_id_updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			deposit_key_id = VALUES(deposit_key_id),
			deposit_key_id_updated_at = VALUES(deposit_key_id_updated_at),
			deposit_key_id_created_at = IF(deposit_key_id_created_at IS NULL, VALUES(deposit_key_id_created_at), deposit_key_id_created_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		userUUID,
		network,
		keyID,
		now,
		now,
	)

	if err != nil {
		r.logger.Error("deposit key ID 저장/업데이트 실패", err, map[string]interface{}{
			"user_uuid": userUUID,
			"network":   network,
			"key_id":    keyID,
		})
		return fmt.Errorf("deposit key ID 저장/업데이트 실패: %w", err)
	}

	r.logger.Info("deposit key ID 저장/업데이트 완료", map[string]interface{}{
		"user_uuid": userUUID,
		"network":   network,
		"key_id":    keyID,
	})

	return nil
}

// UpsertRepayKeyID는 repay key ID를 저장하거나 업데이트합니다.
func (r *UserKMSKeyIDRepository) UpsertRepayKeyID(ctx context.Context, userUUID, network, keyID string) error {
	now := time.Now()
	query := `
		INSERT INTO user_kms_key_id_info 
		(user_uuid, network, repay_key_id, repay_key_id_created_at, repay_key_id_updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			repay_key_id = VALUES(repay_key_id),
			repay_key_id_updated_at = VALUES(repay_key_id_updated_at),
			repay_key_id_created_at = IF(repay_key_id_created_at IS NULL, VALUES(repay_key_id_created_at), repay_key_id_created_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		userUUID,
		network,
		keyID,
		now,
		now,
	)

	if err != nil {
		r.logger.Error("repay key ID 저장/업데이트 실패", err, map[string]interface{}{
			"user_uuid": userUUID,
			"network":   network,
			"key_id":    keyID,
		})
		return fmt.Errorf("repay key ID 저장/업데이트 실패: %w", err)
	}

	r.logger.Info("repay key ID 저장/업데이트 완료", map[string]interface{}{
		"user_uuid": userUUID,
		"network":   network,
		"key_id":    keyID,
	})

	return nil
}

// GetByUserUUIDAndNetwork는 사용자 UUID와 네트워크로 KMS 키 ID 정보를 조회합니다.
func (r *UserKMSKeyIDRepository) GetByUserUUIDAndNetwork(ctx context.Context, userUUID, network string) (*UserKMSKeyIDInfo, error) {
	query := `
		SELECT id, user_uuid, network,
		       deposit_key_id, deposit_key_id_created_at, deposit_key_id_updated_at,
		       repay_key_id, repay_key_id_created_at, repay_key_id_updated_at
		FROM user_kms_key_id_info
		WHERE user_uuid = ? AND network = ?
		LIMIT 1
	`

	var info UserKMSKeyIDInfo
	var depositKeyID sql.NullString
	var depositCreatedAt sql.NullTime
	var depositUpdatedAt sql.NullTime
	var repayKeyID sql.NullString
	var repayCreatedAt sql.NullTime
	var repayUpdatedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, userUUID, network).Scan(
		&info.ID,
		&info.UserUUID,
		&info.Network,
		&depositKeyID,
		&depositCreatedAt,
		&depositUpdatedAt,
		&repayKeyID,
		&repayCreatedAt,
		&repayUpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("KMS 키 ID 정보 조회 실패", err, map[string]interface{}{
			"user_uuid": userUUID,
			"network":   network,
		})
		return nil, fmt.Errorf("KMS 키 ID 정보 조회 실패: %w", err)
	}

	if depositKeyID.Valid {
		info.DepositKeyID = &depositKeyID.String
	}
	if depositCreatedAt.Valid {
		info.DepositKeyIDCreatedAt = &depositCreatedAt.Time
	}
	if depositUpdatedAt.Valid {
		info.DepositKeyIDUpdatedAt = &depositUpdatedAt.Time
	}
	if repayKeyID.Valid {
		info.RepayKeyID = &repayKeyID.String
	}
	if repayCreatedAt.Valid {
		info.RepayKeyIDCreatedAt = &repayCreatedAt.Time
	}
	if repayUpdatedAt.Valid {
		info.RepayKeyIDUpdatedAt = &repayUpdatedAt.Time
	}

	return &info, nil
}

// GetDepositKeyID는 deposit key ID를 조회합니다.
func (r *UserKMSKeyIDRepository) GetDepositKeyID(ctx context.Context, userUUID, network string) (string, error) {
	info, err := r.GetByUserUUIDAndNetwork(ctx, userUUID, network)
	if err != nil {
		return "", err
	}
	if info == nil || info.DepositKeyID == nil {
		return "", nil
	}
	return *info.DepositKeyID, nil
}

// GetRepayKeyID는 repay key ID를 조회합니다.
func (r *UserKMSKeyIDRepository) GetRepayKeyID(ctx context.Context, userUUID, network string) (string, error) {
	info, err := r.GetByUserUUIDAndNetwork(ctx, userUUID, network)
	if err != nil {
		return "", err
	}
	if info == nil || info.RepayKeyID == nil {
		return "", nil
	}
	return *info.RepayKeyID, nil
}
