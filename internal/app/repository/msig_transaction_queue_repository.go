package repository

import (
	"context"
	"database/sql"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// MsigTransactionQueueRepository는 멀티시그 트랜잭션 큐 데이터베이스 작업을 담당하는 구조체입니다.
type MsigTransactionQueueRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewMsigTransactionQueueRepository는 새로운 MsigTransactionQueueRepository를 생성합니다.
func NewMsigTransactionQueueRepository(db *database.Connection, logger logger.Logger) (*MsigTransactionQueueRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &MsigTransactionQueueRepository{
		db:     db,
		logger: logger,
	}, nil
}

// Insert는 새로운 멀티시그 트랜잭션 큐를 삽입합니다.
// PRIMARY KEY: tx_uuid
func (r *MsigTransactionQueueRepository) Insert(ctx context.Context, queue *MsigTransactionQueue) error {
	query := `
		INSERT INTO msig_transaction_queue 
		(tx_uuid, user_uuid, transfer_id, created_at, network, currency,
		 tx_type, opposite_vasp, tx_id, from_address, to_address,
		 requested_amount, trade_price, approval_status, high_value_withdrawal_reason)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query,
		queue.TxUUID,
		queue.UserUUID,
		queue.TransferID,
		queue.CreatedAt,
		queue.Network,
		queue.Currency,
		queue.TxType,
		queue.OppositeVasp,
		queue.TxID,
		queue.FromAddress,
		queue.ToAddress,
		queue.RequestedAmount,
		queue.TradePrice,
		queue.ApprovalStatus,
		queue.HighValueWithdrawalReason,
	)

	if err != nil {
		r.logger.Error("멀티시그 트랜잭션 큐 삽입 실패", err, map[string]interface{}{
			"tx_uuid":     queue.TxUUID,
			"user_uuid":   queue.UserUUID,
			"transfer_id": queue.TransferID,
		})
		return fmt.Errorf("멀티시그 트랜잭션 큐 삽입 실패: %w", err)
	}

	r.logger.Info("멀티시그 트랜잭션 큐 삽입 완료", map[string]interface{}{
		"tx_uuid":     queue.TxUUID,
		"user_uuid":   queue.UserUUID,
		"transfer_id": queue.TransferID,
	})

	return nil
}

// Update는 멀티시그 트랜잭션 큐를 업데이트합니다.
func (r *MsigTransactionQueueRepository) Update(ctx context.Context, queue *MsigTransactionQueue) error {
	query := `
		UPDATE msig_transaction_queue 
		SET approval_status = ?, requested_amount = ?, trade_price = ?,
		    high_value_withdrawal_reason = ?
		WHERE tx_uuid = ?
	`

	_, err := r.db.ExecContext(ctx, query,
		queue.ApprovalStatus,
		queue.RequestedAmount,
		queue.TradePrice,
		queue.HighValueWithdrawalReason,
		queue.TxUUID,
	)

	if err != nil {
		r.logger.Error("멀티시그 트랜잭션 큐 업데이트 실패", err, map[string]interface{}{
			"tx_uuid":         queue.TxUUID,
			"approval_status": queue.ApprovalStatus,
		})
		return fmt.Errorf("멀티시그 트랜잭션 큐 업데이트 실패: %w", err)
	}

	r.logger.Info("멀티시그 트랜잭션 큐 업데이트 완료", map[string]interface{}{
		"tx_uuid":         queue.TxUUID,
		"approval_status": queue.ApprovalStatus,
	})

	return nil
}

// GetByTxUUID는 tx_uuid로 멀티시그 트랜잭션 큐를 조회합니다.
func (r *MsigTransactionQueueRepository) GetByTxUUID(ctx context.Context, txUUID string) (*MsigTransactionQueue, error) {
	query := `
		SELECT tx_uuid, user_uuid, transfer_id, created_at, network, currency,
		       tx_type, opposite_vasp, tx_id, from_address, to_address,
		       requested_amount, trade_price, approval_status, high_value_withdrawal_reason
		FROM msig_transaction_queue
		WHERE tx_uuid = ?
	`

	var queue MsigTransactionQueue
	err := r.db.QueryRowContext(ctx, query, txUUID).Scan(
		&queue.TxUUID,
		&queue.UserUUID,
		&queue.TransferID,
		&queue.CreatedAt,
		&queue.Network,
		&queue.Currency,
		&queue.TxType,
		&queue.OppositeVasp,
		&queue.TxID,
		&queue.FromAddress,
		&queue.ToAddress,
		&queue.RequestedAmount,
		&queue.TradePrice,
		&queue.ApprovalStatus,
		&queue.HighValueWithdrawalReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("멀티시그 트랜잭션 큐를 찾을 수 없습니다: tx_uuid=%s", txUUID)
		}
		r.logger.Error("멀티시그 트랜잭션 큐 조회 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return nil, fmt.Errorf("멀티시그 트랜잭션 큐 조회 실패: %w", err)
	}

	return &queue, nil
}

// GetByTransferID는 transfer_id로 멀티시그 트랜잭션 큐를 조회합니다.
func (r *MsigTransactionQueueRepository) GetByTransferID(ctx context.Context, transferID string) (*MsigTransactionQueue, error) {
	query := `
		SELECT tx_uuid, user_uuid, transfer_id, created_at, network, currency,
		       tx_type, opposite_vasp, tx_id, from_address, to_address,
		       requested_amount, trade_price, approval_status, high_value_withdrawal_reason
		FROM msig_transaction_queue
		WHERE transfer_id = ?
		LIMIT 1
	`

	var queue MsigTransactionQueue
	err := r.db.QueryRowContext(ctx, query, transferID).Scan(
		&queue.TxUUID,
		&queue.UserUUID,
		&queue.TransferID,
		&queue.CreatedAt,
		&queue.Network,
		&queue.Currency,
		&queue.TxType,
		&queue.OppositeVasp,
		&queue.TxID,
		&queue.FromAddress,
		&queue.ToAddress,
		&queue.RequestedAmount,
		&queue.TradePrice,
		&queue.ApprovalStatus,
		&queue.HighValueWithdrawalReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("멀티시그 트랜잭션 큐를 찾을 수 없습니다: transfer_id=%s", transferID)
		}
		r.logger.Error("멀티시그 트랜잭션 큐 조회 실패", err, map[string]interface{}{
			"transfer_id": transferID,
		})
		return nil, fmt.Errorf("멀티시그 트랜잭션 큐 조회 실패: %w", err)
	}

	return &queue, nil
}

// GetByFilter는 필터 조건에 따라 멀티시그 트랜잭션 큐 목록을 조회합니다.
func (r *MsigTransactionQueueRepository) GetByFilter(ctx context.Context, filter *MsigTransactionQueueFilter) ([]*MsigTransactionQueue, error) {
	query := `
		SELECT tx_uuid, user_uuid, transfer_id, created_at, network, currency,
		       tx_type, opposite_vasp, tx_id, from_address, to_address,
		       requested_amount, trade_price, approval_status, high_value_withdrawal_reason
		FROM msig_transaction_queue
		WHERE 1=1
	`
	args := []interface{}{}

	if filter.UserUUID != nil {
		query += " AND user_uuid = ?"
		args = append(args, *filter.UserUUID)
	}
	if filter.Network != nil {
		query += " AND network = ?"
		args = append(args, *filter.Network)
	}
	if filter.Currency != nil {
		query += " AND currency = ?"
		args = append(args, *filter.Currency)
	}
	if filter.TxType != nil {
		query += " AND tx_type = ?"
		args = append(args, *filter.TxType)
	}
	if filter.ApprovalStatus != nil {
		query += " AND approval_status = ?"
		args = append(args, *filter.ApprovalStatus)
	}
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
		r.logger.Error("멀티시그 트랜잭션 큐 목록 조회 실패", err, map[string]interface{}{
			"filter": filter,
		})
		return nil, fmt.Errorf("멀티시그 트랜잭션 큐 목록 조회 실패: %w", err)
	}
	defer rows.Close()

	var queues []*MsigTransactionQueue
	for rows.Next() {
		var queue MsigTransactionQueue
		err := rows.Scan(
			&queue.TxUUID,
			&queue.UserUUID,
			&queue.TransferID,
			&queue.CreatedAt,
			&queue.Network,
			&queue.Currency,
			&queue.TxType,
			&queue.OppositeVasp,
			&queue.TxID,
			&queue.FromAddress,
			&queue.ToAddress,
			&queue.RequestedAmount,
			&queue.TradePrice,
			&queue.ApprovalStatus,
			&queue.HighValueWithdrawalReason,
		)
		if err != nil {
			r.logger.Error("멀티시그 트랜잭션 큐 스캔 실패", err, nil)
			return nil, fmt.Errorf("멀티시그 트랜잭션 큐 스캔 실패: %w", err)
		}
		queues = append(queues, &queue)
	}

	return queues, nil
}

// UpdateApprovalStatus는 승인 상태를 업데이트합니다.
func (r *MsigTransactionQueueRepository) UpdateApprovalStatus(ctx context.Context, txUUID string, approvalStatus string) error {
	query := `
		UPDATE msig_transaction_queue 
		SET approval_status = ?
		WHERE tx_uuid = ?
	`

	_, err := r.db.ExecContext(ctx, query, approvalStatus, txUUID)

	if err != nil {
		r.logger.Error("승인 상태 업데이트 실패", err, map[string]interface{}{
			"tx_uuid":         txUUID,
			"approval_status": approvalStatus,
		})
		return fmt.Errorf("승인 상태 업데이트 실패: %w", err)
	}

	r.logger.Info("승인 상태 업데이트 완료", map[string]interface{}{
		"tx_uuid":         txUUID,
		"approval_status": approvalStatus,
	})

	return nil
}
