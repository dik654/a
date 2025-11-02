package repository

import (
	"context"
	"database/sql"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// WithdrawTransactionRecordRepository는 출금 트랜잭션 기록 데이터베이스 작업을 담당하는 구조체입니다.
type WithdrawTransactionRecordRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewWithdrawTransactionRecordRepository는 새로운 WithdrawTransactionRecordRepository를 생성합니다.
func NewWithdrawTransactionRecordRepository(db *database.Connection, logger logger.Logger) (*WithdrawTransactionRecordRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &WithdrawTransactionRecordRepository{
		db:     db,
		logger: logger,
	}, nil
}

// Insert는 새로운 출금 트랜잭션 기록을 삽입합니다.
// 테이블명: {network}_{currency}_withdraw_transaction_records
func (r *WithdrawTransactionRecordRepository) Insert(ctx context.Context, network, currency string, record *WithdrawTransactionRecord) error {
	tableName := BuildTableName(network, currency, "withdraw_transaction_records")
	query := fmt.Sprintf(`
		INSERT INTO %s 
		(tx_uuid, created_at, transfer_id, from_address, to_address,
		 requested_amount, executed_amount, company_fee, tx_fee,
		 proposed_at, proposed_tx_hash, proposed_tx_reason,
		 confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price, high_value_reason)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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
		record.ProposedAt,
		record.ProposedTxHash,
		record.ProposedTxReason,
		record.ConfirmedAt,
		record.ConfirmedTxHash,
		record.ConfirmedTxReason,
		record.TradePrice,
		record.HighValueReason,
	)

	if err != nil {
		r.logger.Error("출금 트랜잭션 기록 삽입 실패", err, map[string]interface{}{
			"tx_uuid":     record.TxUUID,
			"transfer_id": record.TransferID,
			"network":     network,
			"currency":    currency,
		})
		return fmt.Errorf("출금 트랜잭션 기록 삽입 실패: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		r.logger.Error("출금 트랜잭션 기록 ID 조회 실패", err, nil)
		return fmt.Errorf("출금 트랜잭션 기록 ID 조회 실패: %w", err)
	}

	record.ID = id
	r.logger.Info("출금 트랜잭션 기록 삽입 완료", map[string]interface{}{
		"id":          record.ID,
		"tx_uuid":     record.TxUUID,
		"transfer_id": record.TransferID,
		"network":     network,
		"currency":    currency,
	})

	return nil
}

// Update는 출금 트랜잭션 기록을 업데이트합니다.
func (r *WithdrawTransactionRecordRepository) Update(ctx context.Context, network, currency string, record *WithdrawTransactionRecord) error {
	tableName := BuildTableName(network, currency, "withdraw_transaction_records")
	query := fmt.Sprintf(`
		UPDATE %s 
		SET proposed_at = ?, proposed_tx_hash = ?, proposed_tx_reason = ?,
		    confirmed_at = ?, confirmed_tx_hash = ?, confirmed_tx_reason = ?,
		    executed_amount = ?, company_fee = ?, tx_fee = ?, trade_price = ?, high_value_reason = ?
		WHERE id = ?
	`, tableName)

	_, err := r.db.ExecContext(ctx, query,
		record.ProposedAt,
		record.ProposedTxHash,
		record.ProposedTxReason,
		record.ConfirmedAt,
		record.ConfirmedTxHash,
		record.ConfirmedTxReason,
		record.ExecutedAmount,
		record.CompanyFee,
		record.TxFee,
		record.TradePrice,
		record.HighValueReason,
		record.ID,
	)

	if err != nil {
		r.logger.Error("출금 트랜잭션 기록 업데이트 실패", err, map[string]interface{}{
			"id":       record.ID,
			"tx_uuid":  record.TxUUID,
			"network":  network,
			"currency": currency,
		})
		return fmt.Errorf("출금 트랜잭션 기록 업데이트 실패: %w", err)
	}

	r.logger.Info("출금 트랜잭션 기록 업데이트 완료", map[string]interface{}{
		"id":       record.ID,
		"tx_uuid":  record.TxUUID,
		"network":  network,
		"currency": currency,
	})

	return nil
}

// GetByID는 ID로 출금 트랜잭션 기록을 조회합니다.
func (r *WithdrawTransactionRecordRepository) GetByID(ctx context.Context, network, currency string, id int64) (*WithdrawTransactionRecord, error) {
	tableName := BuildTableName(network, currency, "withdraw_transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, created_at, transfer_id, from_address, to_address,
		       requested_amount, executed_amount, company_fee, tx_fee,
		       proposed_at, proposed_tx_hash, proposed_tx_reason,
		       confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price, high_value_reason
		FROM %s
		WHERE id = ?
	`, tableName)

	var record WithdrawTransactionRecord
	var proposedAt sql.NullTime
	var proposedTxHash sql.NullString
	var proposedTxReason sql.NullString
	var confirmedAt sql.NullTime
	var confirmedTxHash sql.NullString
	var confirmedTxReason sql.NullString
	var tradePrice sql.NullString
	var highValueReason sql.NullString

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
		&proposedAt,
		&proposedTxHash,
		&proposedTxReason,
		&confirmedAt,
		&confirmedTxHash,
		&confirmedTxReason,
		&tradePrice,
		&highValueReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("출금 트랜잭션 기록을 찾을 수 없습니다: id=%d", id)
		}
		r.logger.Error("출금 트랜잭션 기록 조회 실패", err, map[string]interface{}{
			"id": id,
		})
		return nil, fmt.Errorf("출금 트랜잭션 기록 조회 실패: %w", err)
	}

	if proposedAt.Valid {
		record.ProposedAt = &proposedAt.Time
	}
	if proposedTxHash.Valid {
		record.ProposedTxHash = &proposedTxHash.String
	}
	if proposedTxReason.Valid {
		record.ProposedTxReason = &proposedTxReason.String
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
	if highValueReason.Valid {
		record.HighValueReason = &highValueReason.String
	}

	return &record, nil
}

// GetByTxUUID는 트랜잭션 UUID로 출금 트랜잭션 기록을 조회합니다.
func (r *WithdrawTransactionRecordRepository) GetByTxUUID(ctx context.Context, network, currency string, txUUID string) (*WithdrawTransactionRecord, error) {
	tableName := BuildTableName(network, currency, "withdraw_transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, created_at, transfer_id, from_address, to_address,
		       requested_amount, executed_amount, company_fee, tx_fee,
		       proposed_at, proposed_tx_hash, proposed_tx_reason,
		       confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price, high_value_reason
		FROM %s
		WHERE tx_uuid = ?
	`, tableName)

	var record WithdrawTransactionRecord
	var proposedAt sql.NullTime
	var proposedTxHash sql.NullString
	var proposedTxReason sql.NullString
	var confirmedAt sql.NullTime
	var confirmedTxHash sql.NullString
	var confirmedTxReason sql.NullString
	var tradePrice sql.NullString
	var highValueReason sql.NullString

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
		&proposedAt,
		&proposedTxHash,
		&proposedTxReason,
		&confirmedAt,
		&confirmedTxHash,
		&confirmedTxReason,
		&tradePrice,
		&highValueReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("출금 트랜잭션 기록을 찾을 수 없습니다: tx_uuid=%s", txUUID)
		}
		r.logger.Error("출금 트랜잭션 기록 조회 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return nil, fmt.Errorf("출금 트랜잭션 기록 조회 실패: %w", err)
	}

	if proposedAt.Valid {
		record.ProposedAt = &proposedAt.Time
	}
	if proposedTxHash.Valid {
		record.ProposedTxHash = &proposedTxHash.String
	}
	if proposedTxReason.Valid {
		record.ProposedTxReason = &proposedTxReason.String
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
	if highValueReason.Valid {
		record.HighValueReason = &highValueReason.String
	}

	return &record, nil
}

// GetByFilter는 필터 조건에 따라 출금 트랜잭션 기록 목록을 조회합니다.
func (r *WithdrawTransactionRecordRepository) GetByFilter(ctx context.Context, network, currency string, filter *WithdrawTransactionRecordFilter) ([]*WithdrawTransactionRecord, error) {
	tableName := BuildTableName(network, currency, "withdraw_transaction_records")
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, created_at, transfer_id, from_address, to_address,
		       requested_amount, executed_amount, company_fee, tx_fee,
		       proposed_at, proposed_tx_hash, proposed_tx_reason,
		       confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price, high_value_reason
		FROM %s
		WHERE 1=1
	`, tableName)
	args := []interface{}{}

	// Note: 실제 테이블에는 user_id와 status 필드가 없음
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
		r.logger.Error("출금 트랜잭션 기록 목록 조회 실패", err, map[string]interface{}{
			"filter": filter,
		})
		return nil, fmt.Errorf("출금 트랜잭션 기록 목록 조회 실패: %w", err)
	}
	defer rows.Close()

	var records []*WithdrawTransactionRecord
	for rows.Next() {
		var record WithdrawTransactionRecord
		var proposedAt sql.NullTime
		var proposedTxHash sql.NullString
		var proposedTxReason sql.NullString
		var confirmedAt sql.NullTime
		var confirmedTxHash sql.NullString
		var confirmedTxReason sql.NullString
		var tradePrice sql.NullString
		var highValueReason sql.NullString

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
			&proposedAt,
			&proposedTxHash,
			&proposedTxReason,
			&confirmedAt,
			&confirmedTxHash,
			&confirmedTxReason,
			&tradePrice,
			&highValueReason,
		)
		if err != nil {
			r.logger.Error("출금 트랜잭션 기록 스캔 실패", err, nil)
			return nil, fmt.Errorf("출금 트랜잭션 기록 스캔 실패: %w", err)
		}

		if proposedAt.Valid {
			record.ProposedAt = &proposedAt.Time
		}
		if proposedTxHash.Valid {
			record.ProposedTxHash = &proposedTxHash.String
		}
		if proposedTxReason.Valid {
			record.ProposedTxReason = &proposedTxReason.String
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
		if highValueReason.Valid {
			record.HighValueReason = &highValueReason.String
		}

		records = append(records, &record)
	}

	return records, nil
}

// GetByToAddress는 받는 주소로 출금 트랜잭션 기록 목록을 조회합니다.
func (r *WithdrawTransactionRecordRepository) GetByToAddress(ctx context.Context, network, currency string, toAddress string, limit int) ([]*WithdrawTransactionRecord, error) {
	filter := &WithdrawTransactionRecordFilter{
		ToAddress: &toAddress,
		Limit:     limit,
	}
	return r.GetByFilter(ctx, network, currency, filter)
}

// CreateWithdrawTransactionRecordsTable은 출금 트랜잭션 기록 테이블을 생성합니다.
func (r *WithdrawTransactionRecordRepository) CreateWithdrawTransactionRecordsTable(ctx context.Context, network, currency string) error {
	tableName := BuildTableName(network, currency, "withdraw_transaction_records")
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
			proposed_at DATETIME,
			proposed_tx_hash VARCHAR(66),
			proposed_tx_reason TEXT,
			confirmed_at DATETIME,
			confirmed_tx_hash VARCHAR(66),
			confirmed_tx_reason TEXT,
			trade_price DECIMAL(65, 18),
			high_value_reason VARCHAR(100),
			INDEX idx_tx_uuid (tx_uuid),
			INDEX idx_from_address (from_address),
			INDEX idx_to_address (to_address),
			INDEX idx_created_at (created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`, tableName)

	_, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("출금 트랜잭션 기록 테이블 생성 실패: %w", err)
	}

	r.logger.Info("출금 트랜잭션 기록 테이블 생성 완료", map[string]interface{}{
		"table_name": tableName,
	})
	return nil
}
