package repository

import (
	"context"
	"database/sql"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// DepositTransactionRecordRepository는 입금 트랜잭션 기록 데이터베이스 작업을 담당하는 구조체입니다.
type DepositTransactionRecordRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewDepositTransactionRecordRepository는 새로운 DepositTransactionRecordRepository를 생성합니다.
func NewDepositTransactionRecordRepository(db *database.Connection, logger logger.Logger) (*DepositTransactionRecordRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &DepositTransactionRecordRepository{
		db:     db,
		logger: logger,
	}, nil
}

// Insert는 새로운 입금 트랜잭션 기록을 삽입합니다.
// 테이블명: {network}_{currency}_deposit_transaction_records
func (r *DepositTransactionRecordRepository) Insert(ctx context.Context, network, currency string, record *DepositTransactionRecord) error {
	tableName := BuildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
		INSERT INTO %s 
		(tx_uuid, created_at, transfer_id, from_address, to_address, 
		 requested_amount, executed_amount, company_fee, tx_fee,
		 confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)

	result, err := r.db.ExecContext(ctx, query,
		record.TxUUID,
		record.CreatedAt,
		record.TransferID,
		record.FromAddress,
		record.ToAddress,
		record.RequestedAmount,
		record.ExecutedAmount,
		record.CompanyFee,
		record.TxFee,
		record.ConfirmedAt,
		record.ConfirmedTxHash,
		record.ConfirmedTxReason,
		record.TradePrice,
	)

	if err != nil {
		r.logger.Error("입금 트랜잭션 기록 삽입 실패", err, map[string]interface{}{
			"tx_uuid":     record.TxUUID,
			"transfer_id": record.TransferID,
			"network":     network,
			"currency":    currency,
		})
		return fmt.Errorf("입금 트랜잭션 기록 삽입 실패: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		r.logger.Error("입금 트랜잭션 기록 ID 조회 실패", err, nil)
		return fmt.Errorf("입금 트랜잭션 기록 ID 조회 실패: %w", err)
	}

	record.ID = id
	r.logger.Info("입금 트랜잭션 기록 삽입 완료", map[string]interface{}{
		"id":          record.ID,
		"tx_uuid":     record.TxUUID,
		"transfer_id": record.TransferID,
		"network":     network,
		"currency":    currency,
	})

	return nil
}

// Update는 입금 트랜잭션 기록을 업데이트합니다.
func (r *DepositTransactionRecordRepository) Update(ctx context.Context, network, currency string, record *DepositTransactionRecord) error {
	tableName := BuildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
		UPDATE %s 
		SET confirmed_at = ?, confirmed_tx_hash = ?, confirmed_tx_reason = ?,
		    executed_amount = ?, company_fee = ?, tx_fee = ?, trade_price = ?
		WHERE id = ?
	`, tableName)

	_, err := r.db.ExecContext(ctx, query,
		record.ConfirmedAt,
		record.ConfirmedTxHash,
		record.ConfirmedTxReason,
		record.ExecutedAmount,
		record.CompanyFee,
		record.TxFee,
		record.TradePrice,
		record.ID,
	)

	if err != nil {
		r.logger.Error("입금 트랜잭션 기록 업데이트 실패", err, map[string]interface{}{
			"id":       record.ID,
			"tx_uuid":  record.TxUUID,
			"network":  network,
			"currency": currency,
		})
		return fmt.Errorf("입금 트랜잭션 기록 업데이트 실패: %w", err)
	}

	r.logger.Info("입금 트랜잭션 기록 업데이트 완료", map[string]interface{}{
		"id":       record.ID,
		"tx_uuid":  record.TxUUID,
		"network":  network,
		"currency": currency,
	})

	return nil
}

// GetByID는 ID로 입금 트랜잭션 기록을 조회합니다.
func (r *DepositTransactionRecordRepository) GetByID(ctx context.Context, network, currency string, id int64) (*DepositTransactionRecord, error) {
	tableName := BuildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, created_at, transfer_id, from_address, to_address,
		       requested_amount, executed_amount, company_fee, tx_fee,
		       confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price
		FROM %s
		WHERE id = ?
	`, tableName)

	var record DepositTransactionRecord
	var confirmedAt sql.NullTime
	var confirmedTxHash sql.NullString
	var confirmedTxReason sql.NullString
	var tradePrice sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&record.ID,
		&record.TxUUID,
		&record.CreatedAt,
		&record.TransferID,
		&record.FromAddress,
		&record.ToAddress,
		&record.RequestedAmount,
		&record.ExecutedAmount,
		&record.CompanyFee,
		&record.TxFee,
		&confirmedAt,
		&confirmedTxHash,
		&confirmedTxReason,
		&tradePrice,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("입금 트랜잭션 기록을 찾을 수 없습니다: id=%d", id)
		}
		r.logger.Error("입금 트랜잭션 기록 조회 실패", err, map[string]interface{}{
			"id": id,
		})
		return nil, fmt.Errorf("입금 트랜잭션 기록 조회 실패: %w", err)
	}

	if confirmedAt.Valid {
		record.ConfirmedAt = &confirmedAt.Time
	}
	if confirmedTxHash.Valid {
		record.ConfirmedTxHash = &confirmedTxHash.String
	}
	if confirmedTxReason.Valid {
		record.ConfirmedTxReason = &confirmedTxReason.String
	}
	if tradePrice.Valid {
		record.TradePrice = &tradePrice.String
	}

	return &record, nil
}

// GetByTxUUID는 트랜잭션 UUID로 입금 트랜잭션 기록을 조회합니다.
func (r *DepositTransactionRecordRepository) GetByTxUUID(ctx context.Context, network, currency string, txUUID string) (*DepositTransactionRecord, error) {
	tableName := BuildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, created_at, transfer_id, from_address, to_address,
		       requested_amount, executed_amount, company_fee, tx_fee,
		       confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price
		FROM %s
		WHERE tx_uuid = ?
	`, tableName)

	var record DepositTransactionRecord
	var confirmedAt sql.NullTime
	var confirmedTxHash sql.NullString
	var confirmedTxReason sql.NullString
	var tradePrice sql.NullString

	err := r.db.QueryRowContext(ctx, query, txUUID).Scan(
		&record.ID,
		&record.TxUUID,
		&record.CreatedAt,
		&record.TransferID,
		&record.FromAddress,
		&record.ToAddress,
		&record.RequestedAmount,
		&record.ExecutedAmount,
		&record.CompanyFee,
		&record.TxFee,
		&confirmedAt,
		&confirmedTxHash,
		&confirmedTxReason,
		&tradePrice,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("입금 트랜잭션 기록을 찾을 수 없습니다: tx_uuid=%s", txUUID)
		}
		r.logger.Error("입금 트랜잭션 기록 조회 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return nil, fmt.Errorf("입금 트랜잭션 기록 조회 실패: %w", err)
	}

	if confirmedAt.Valid {
		record.ConfirmedAt = &confirmedAt.Time
	}
	if confirmedTxHash.Valid {
		record.ConfirmedTxHash = &confirmedTxHash.String
	}
	if confirmedTxReason.Valid {
		record.ConfirmedTxReason = &confirmedTxReason.String
	}
	if tradePrice.Valid {
		record.TradePrice = &tradePrice.String
	}

	return &record, nil
}

// GetByFilter는 필터 조건에 따라 입금 트랜잭션 기록 목록을 조회합니다.
func (r *DepositTransactionRecordRepository) GetByFilter(ctx context.Context, network, currency string, filter *DepositTransactionRecordFilter) ([]*DepositTransactionRecord, error) {
	tableName := BuildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, created_at, transfer_id, from_address, to_address,
		       requested_amount, executed_amount, company_fee, tx_fee,
		       confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price
		FROM %s
		WHERE 1=1
	`, tableName)
	args := []interface{}{}

	// Note: 실제 테이블에는 user_id와 status 필드가 없음
	// 하지만 필터는 유지하여 호환성 유지 (실제로는 동작하지 않음)
	if filter.FromAddress != nil {
		query += " AND from_address = ?"
		args = append(args, *filter.FromAddress)
	}
	if filter.ToAddress != nil {
		query += " AND to_address = ?"
		args = append(args, *filter.ToAddress)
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
		r.logger.Error("입금 트랜잭션 기록 목록 조회 실패", err, map[string]interface{}{
			"filter": filter,
		})
		return nil, fmt.Errorf("입금 트랜잭션 기록 목록 조회 실패: %w", err)
	}
	defer rows.Close()

	var records []*DepositTransactionRecord
	for rows.Next() {
		var record DepositTransactionRecord
		var confirmedAt sql.NullTime
		var confirmedTxHash sql.NullString
		var confirmedTxReason sql.NullString
		var tradePrice sql.NullString

		err := rows.Scan(
			&record.ID,
			&record.TxUUID,
			&record.CreatedAt,
			&record.TransferID,
			&record.FromAddress,
			&record.ToAddress,
			&record.RequestedAmount,
			&record.ExecutedAmount,
			&record.CompanyFee,
			&record.TxFee,
			&confirmedAt,
			&confirmedTxHash,
			&confirmedTxReason,
			&tradePrice,
		)
		if err != nil {
			r.logger.Error("입금 트랜잭션 기록 스캔 실패", err, nil)
			return nil, fmt.Errorf("입금 트랜잭션 기록 스캔 실패: %w", err)
		}

		if confirmedAt.Valid {
			record.ConfirmedAt = &confirmedAt.Time
		}
		if confirmedTxHash.Valid {
			record.ConfirmedTxHash = &confirmedTxHash.String
		}
		if confirmedTxReason.Valid {
			record.ConfirmedTxReason = &confirmedTxReason.String
		}
		if tradePrice.Valid {
			record.TradePrice = &tradePrice.String
		}

		records = append(records, &record)
	}

	return records, nil
}

// GetByToAddress는 받는 주소로 입금 트랜잭션 기록 목록을 조회합니다.
func (r *DepositTransactionRecordRepository) GetByToAddress(ctx context.Context, network, currency string, toAddress string, limit int) ([]*DepositTransactionRecord, error) {
	filter := &DepositTransactionRecordFilter{
		ToAddress: &toAddress,
		Limit:     limit,
	}
	return r.GetByFilter(ctx, network, currency, filter)
}

// CreateDepositTransactionRecordsTable은 입금 트랜잭션 기록 테이블을 생성합니다.
func (r *DepositTransactionRecordRepository) CreateDepositTransactionRecordsTable(ctx context.Context, network, currency string) error {
	tableName := BuildTableName(network, currency, "deposit_transaction_records")
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			tx_uuid VARCHAR(66) NOT NULL UNIQUE,
			created_at DATETIME NOT NULL,
			transfer_id VARCHAR(128) NOT NULL,
			from_address VARCHAR(64) NOT NULL,
			to_address VARCHAR(64) NOT NULL,
			requested_amount DECIMAL(65, 18) NOT NULL,
			executed_amount DECIMAL(65, 18) NOT NULL,
			company_fee DECIMAL(65, 18) NOT NULL,
			tx_fee DECIMAL(65, 18) NOT NULL,
			confirmed_at DATETIME,
			confirmed_tx_hash VARCHAR(66),
			confirmed_tx_reason TEXT,
			trade_price DECIMAL(65, 18),
			INDEX idx_tx_uuid (tx_uuid),
			INDEX idx_from_address (from_address),
			INDEX idx_to_address (to_address),
			INDEX idx_created_at (created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`, tableName)

	_, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("입금 트랜잭션 기록 테이블 생성 실패: %w", err)
	}

	r.logger.Info("입금 트랜잭션 기록 테이블 생성 완료", map[string]interface{}{
		"table_name": tableName,
	})
	return nil
}
