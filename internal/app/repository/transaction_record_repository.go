package repository

import (
	"context"
	"database/sql"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// TransactionRecordRepository는 트랜잭션 기록 데이터베이스 작업을 담당하는 구조체입니다.
type TransactionRecordRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewTransactionRecordRepository는 새로운 TransactionRecordRepository를 생성합니다.
func NewTransactionRecordRepository(db *database.Connection, logger logger.Logger) (*TransactionRecordRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &TransactionRecordRepository{
		db:     db,
		logger: logger,
	}, nil
}

// Insert는 새로운 트랜잭션 기록을 삽입합니다.
// 테이블명: {network}_{currency}_transaction_records
func (r *TransactionRecordRepository) Insert(ctx context.Context, network, currency string, record *TransactionRecord) error {
	tableName := BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		INSERT INTO %s 
		(tx_uuid, user_uuid, type, status, reason, tx_hash, amount, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)

	result, err := r.db.ExecContext(ctx, query,
		record.TxUUID,
		record.UserUUID,
		record.Type,
		record.Status,
		record.Reason,
		record.TxHash,
		record.Amount,
		record.CreatedAt,
	)

	if err != nil {
		r.logger.Error("트랜잭션 기록 삽입 실패", err, map[string]interface{}{
			"tx_uuid":   record.TxUUID,
			"user_uuid": record.UserUUID,
			"type":      record.Type,
			"network":   network,
			"currency":  currency,
		})
		return fmt.Errorf("트랜잭션 기록 삽입 실패: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		r.logger.Error("트랜잭션 기록 ID 조회 실패", err, nil)
		return fmt.Errorf("트랜잭션 기록 ID 조회 실패: %w", err)
	}

	record.ID = id
	r.logger.Info("트랜잭션 기록 삽입 완료", map[string]interface{}{
		"id":        record.ID,
		"tx_uuid":   record.TxUUID,
		"user_uuid": record.UserUUID,
		"type":      record.Type,
		"network":   network,
		"currency":  currency,
	})

	return nil
}

// Update는 트랜잭션 기록을 업데이트합니다.
func (r *TransactionRecordRepository) Update(ctx context.Context, network, currency string, record *TransactionRecord) error {
	tableName := BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		UPDATE %s 
		SET tx_hash = ?, status = ?, reason = ?
		WHERE id = ?
	`, tableName)

	_, err := r.db.ExecContext(ctx, query,
		record.TxHash,
		record.Status,
		record.Reason,
		record.ID,
	)

	if err != nil {
		r.logger.Error("트랜잭션 기록 업데이트 실패", err, map[string]interface{}{
			"id":       record.ID,
			"tx_uuid":  record.TxUUID,
			"status":   record.Status,
			"network":  network,
			"currency": currency,
		})
		return fmt.Errorf("트랜잭션 기록 업데이트 실패: %w", err)
	}

	r.logger.Info("트랜잭션 기록 업데이트 완료", map[string]interface{}{
		"id":       record.ID,
		"tx_uuid":  record.TxUUID,
		"status":   record.Status,
		"network":  network,
		"currency": currency,
	})

	return nil
}

// GetByID는 ID로 트랜잭션 기록을 조회합니다.
func (r *TransactionRecordRepository) GetByID(ctx context.Context, network, currency string, id int64) (*TransactionRecord, error) {
	tableName := BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, user_uuid, type, status, reason, tx_hash, amount, created_at
		FROM %s
		WHERE id = ?
	`, tableName)

	var record TransactionRecord
	var reason sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&record.ID,
		&record.TxUUID,
		&record.UserUUID,
		&record.Type,
		&record.Status,
		&reason,
		&record.TxHash,
		&record.Amount,
		&record.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("트랜잭션 기록을 찾을 수 없습니다: id=%d", id)
		}
		r.logger.Error("트랜잭션 기록 조회 실패", err, map[string]interface{}{
			"id": id,
		})
		return nil, fmt.Errorf("트랜잭션 기록 조회 실패: %w", err)
	}

	if reason.Valid {
		record.Reason = &reason.String
	}

	return &record, nil
}

// GetByTxUUID는 트랜잭션 UUID로 트랜잭션 기록을 조회합니다.
func (r *TransactionRecordRepository) GetByTxUUID(ctx context.Context, network, currency string, txUUID string) (*TransactionRecord, error) {
	tableName := BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, user_uuid, type, status, reason, tx_hash, amount, created_at
		FROM %s
		WHERE tx_uuid = ?
	`, tableName)

	var record TransactionRecord
	var reason sql.NullString
	err := r.db.QueryRowContext(ctx, query, txUUID).Scan(
		&record.ID,
		&record.TxUUID,
		&record.UserUUID,
		&record.Type,
		&record.Status,
		&reason,
		&record.TxHash,
		&record.Amount,
		&record.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("트랜잭션 기록을 찾을 수 없습니다: tx_uuid=%s", txUUID)
		}
		r.logger.Error("트랜잭션 기록 조회 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return nil, fmt.Errorf("트랜잭션 기록 조회 실패: %w", err)
	}

	if reason.Valid {
		record.Reason = &reason.String
	}

	return &record, nil
}

// GetByFilter는 필터 조건에 따라 트랜잭션 기록 목록을 조회합니다.
func (r *TransactionRecordRepository) GetByFilter(ctx context.Context, network, currency string, filter *TransactionRecordFilter) ([]*TransactionRecord, error) {
	tableName := BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, user_uuid, type, status, reason, tx_hash, amount, created_at
		FROM %s
		WHERE 1=1
	`, tableName)
	args := []interface{}{}

	if filter.UserID != nil {
		query += " AND user_uuid = ?"
		args = append(args, *filter.UserID)
	}
	if filter.Type != nil {
		query += " AND type = ?"
		args = append(args, *filter.Type)
	}
	if filter.Status != nil {
		query += " AND status = ?"
		args = append(args, *filter.Status)
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Error("트랜잭션 기록 목록 조회 실패", err, map[string]interface{}{
			"filter": filter,
		})
		return nil, fmt.Errorf("트랜잭션 기록 목록 조회 실패: %w", err)
	}
	defer rows.Close()

	var records []*TransactionRecord
	for rows.Next() {
		var record TransactionRecord
		var reason sql.NullString
		err := rows.Scan(
			&record.ID,
			&record.TxUUID,
			&record.UserUUID,
			&record.Type,
			&record.Status,
			&reason,
			&record.TxHash,
			&record.Amount,
			&record.CreatedAt,
		)
		if err != nil {
			r.logger.Error("트랜잭션 기록 스캔 실패", err, nil)
			return nil, fmt.Errorf("트랜잭션 기록 스캔 실패: %w", err)
		}
		if reason.Valid {
			record.Reason = &reason.String
		}
		records = append(records, &record)
	}

	return records, nil
}

// GetByUserUUID는 사용자 UUID로 트랜잭션 기록 목록을 조회합니다.
func (r *TransactionRecordRepository) GetByUserUUID(ctx context.Context, network, currency string, userUUID string, limit int) ([]*TransactionRecord, error) {
	filter := &TransactionRecordFilter{
		UserID: &userUUID,
		Limit:  limit,
	}
	return r.GetByFilter(ctx, network, currency, filter)
}

// UpdateStatus는 트랜잭션 기록 상태를 업데이트합니다.
func (r *TransactionRecordRepository) UpdateStatus(ctx context.Context, network, currency string, id int64, status string) error {
	tableName := BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		UPDATE %s 
		SET status = ?
		WHERE id = ?
	`, tableName)

	_, err := r.db.ExecContext(ctx, query, status, id)

	if err != nil {
		r.logger.Error("트랜잭션 기록 상태 업데이트 실패", err, map[string]interface{}{
			"id":     id,
			"status": status,
		})
		return fmt.Errorf("트랜잭션 기록 상태 업데이트 실패: %w", err)
	}

	r.logger.Info("트랜잭션 기록 상태 업데이트 완료", map[string]interface{}{
		"id":     id,
		"status": status,
	})

	return nil
}

// CreateTransactionRecordsTable은 트랜잭션 기록 테이블을 생성합니다.
func (r *TransactionRecordRepository) CreateTransactionRecordsTable(ctx context.Context, network, currency string) error {
	tableName := BuildTableName(network, currency, "transaction_records")
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			tx_uuid VARCHAR(66) NOT NULL UNIQUE,
			user_uuid VARCHAR(64) NOT NULL,
			type VARCHAR(32) NOT NULL,
			status VARCHAR(32) NOT NULL,
			reason TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			tx_hash VARCHAR(100) NOT NULL,
			amount DECIMAL(65, 18) NOT NULL DEFAULT 0.000000000000000000,
			INDEX idx_tx_uuid (tx_uuid),
			INDEX idx_user_uuid (user_uuid),
			INDEX idx_type (type),
			INDEX idx_status (status),
			INDEX idx_created_at (created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`, tableName)

	_, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("트랜잭션 기록 테이블 생성 실패: %w", err)
	}

	r.logger.Info("트랜잭션 기록 테이블 생성 완료", map[string]interface{}{
		"table_name": tableName,
	})
	return nil
}
