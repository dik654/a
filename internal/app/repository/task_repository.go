package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// TaskRepository는 작업 데이터베이스 작업을 담당하는 구조체입니다.
type TaskRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewTaskRepository는 새로운 TaskRepository를 생성합니다.
func NewTaskRepository(db *database.Connection, logger logger.Logger) (*TaskRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &TaskRepository{
		db:     db,
		logger: logger,
	}, nil
}

// Insert는 새로운 작업을 삽입합니다.
func (r *TaskRepository) Insert(ctx context.Context, task *Task) error {
	query := `
		INSERT INTO syncer_task 
		(tx_uuid, tx_type, tx_message, task_status,
		 tx_variables, task_payload, tx_currency, tx_from, tx_network,
		 confirmation_block, started_at, completed_at, tx_hash, block_number,
		 max_retries, to_address, amount, error_msg, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		task.TxUUID,
		task.TxType,
		task.TxMessage,
		int(task.TaskStatus),
		task.TxVariables,
		task.TaskPayload,
		task.TxCurrency,
		task.TxFrom,
		task.TxNetwork,
		task.ConfirmationBlock,
		task.StartedAt,
		task.CompletedAt,
		task.TxHash,
		task.BlockNumber,
		task.MaxRetries,
		task.ToAddress,
		task.Amount,
		task.ErrorMsg,
		now,
		now,
	)

	if err != nil {
		r.logger.Error("작업 삽입 실패", err, map[string]interface{}{
			"tx_uuid":    task.TxUUID,
			"tx_type":    task.TxType.String(),
			"tx_network": task.TxNetwork,
		})
		return fmt.Errorf("작업 삽입 실패: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		r.logger.Error("작업 ID 조회 실패", err, nil)
		return fmt.Errorf("작업 ID 조회 실패: %w", err)
	}

	task.ID = id
	r.setCompatibilityFields(task)
	r.logger.Info("작업 삽입 완료", map[string]interface{}{
		"id":         task.ID,
		"tx_uuid":    task.TxUUID,
		"tx_type":    task.TxType.String(),
		"tx_network": task.TxNetwork,
	})

	return nil
}

// Update는 작업을 업데이트합니다.
// 주의: 이 메서드는 done 또는 failed 상태를 다른 상태로 변경할 수 있습니다.
// done/failed 보호가 필요한 경우 UpdateIfNotDoneOrFailed를 사용하세요.
func (r *TaskRepository) Update(ctx context.Context, task *Task) error {
	query := `
		UPDATE syncer_task 
		SET tx_uuid = ?, 
		    tx_type = ?, tx_message = ?, task_status = ?, 
		    tx_variables = ?, task_payload = ?, tx_currency = ?, tx_from = ?, 
		    tx_network = ?, confirmation_block = ?, started_at = ?, completed_at = ?,
		    tx_hash = ?, block_number = ?, max_retries = ?, to_address = ?, 
		    amount = ?, error_msg = ?, retry_count = ?, updated_at = ?
		WHERE syncer_task_id = ?
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		task.TxUUID,
		task.TxType,
		task.TxMessage,
		int(task.TaskStatus),
		task.TxVariables,
		task.TaskPayload,
		task.TxCurrency,
		task.TxFrom,
		task.TxNetwork,
		task.ConfirmationBlock,
		task.StartedAt,
		task.CompletedAt,
		task.TxHash,
		task.BlockNumber,
		task.MaxRetries,
		task.ToAddress,
		task.Amount,
		task.ErrorMsg,
		task.RetryCount,
		now,
		task.ID,
	)

	if err != nil {
		r.logger.Error("작업 업데이트 실패", err, map[string]interface{}{
			"id":          task.ID,
			"tx_uuid":     task.TxUUID,
			"task_status": task.TaskStatus.String(),
		})
		return fmt.Errorf("작업 업데이트 실패: %w", err)
	}

	r.logger.Info("작업 업데이트 완료", map[string]interface{}{
		"id":          task.ID,
		"tx_uuid":     task.TxUUID,
		"task_status": task.TaskStatus.String(),
	})

	return nil
}

// UpdateToDone은 작업을 done 상태로 안전하게 업데이트합니다.
// 이미 done 또는 failed 상태인 경우 업데이트하지 않습니다.
func (r *TaskRepository) UpdateToDone(ctx context.Context, task *Task) (bool, error) {
	query := `
		UPDATE syncer_task 
		SET tx_uuid = ?, 
		    tx_type = ?, tx_message = ?, task_status = ?, 
		    tx_variables = ?, task_payload = ?, tx_currency = ?, tx_from = ?, 
		    tx_network = ?, confirmation_block = ?, started_at = ?, completed_at = ?,
		    tx_hash = ?, block_number = ?, max_retries = ?, to_address = ?, 
		    amount = ?, error_msg = ?, retry_count = ?, updated_at = ?
		WHERE syncer_task_id = ? 
		  AND task_status NOT IN (?, ?)
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		task.TxUUID,
		task.TxType,
		task.TxMessage,
		int(task.TaskStatus),
		task.TxVariables,
		task.TaskPayload,
		task.TxCurrency,
		task.TxFrom,
		task.TxNetwork,
		task.ConfirmationBlock,
		task.StartedAt,
		task.CompletedAt,
		task.TxHash,
		task.BlockNumber,
		task.MaxRetries,
		task.ToAddress,
		task.Amount,
		task.ErrorMsg,
		task.RetryCount,
		now,
		task.ID,
		int(TaskStatusDone),
		int(TaskStatusFailed),
	)

	if err != nil {
		r.logger.Error("작업 완료 업데이트 실패", err, map[string]interface{}{
			"id":          task.ID,
			"tx_uuid":     task.TxUUID,
			"task_status": task.TaskStatus.String(),
		})
		return false, fmt.Errorf("작업 완료 업데이트 실패: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("영향받은 행 수 확인 실패: %w", err)
	}

	if rowsAffected == 0 {
		r.logger.Warn("작업이 이미 done 또는 failed 상태여서 완료 업데이트되지 않음", map[string]interface{}{
			"id":          task.ID,
			"tx_uuid":     task.TxUUID,
			"task_status": task.TaskStatus.String(),
		})
		return false, nil
	}

	r.logger.Info("작업 완료 업데이트 완료", map[string]interface{}{
		"id":          task.ID,
		"tx_uuid":     task.TxUUID,
		"task_status": task.TaskStatus.String(),
	})

	return true, nil
}

// GetByID는 ID로 작업을 조회합니다.
func (r *TaskRepository) GetByID(ctx context.Context, id int64) (*Task, error) {
	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE syncer_task_id = ?
	`

	var task Task
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.RetryCount,
		&task.TxUUID,
		&task.TxType,
		&task.TxMessage,
		&task.TaskStatus,
		&task.TxVariables,
		&task.TaskPayload,
		&task.TxCurrency,
		&task.TxFrom,
		&task.TxNetwork,
		&task.ConfirmationBlock,
		&task.StartedAt,
		&task.CompletedAt,
		&task.TxHash,
		&task.BlockNumber,
		&task.MaxRetries,
		&task.ToAddress,
		&task.Amount,
		&task.ErrorMsg,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("작업을 찾을 수 없습니다: id=%d", id)
		}
		r.logger.Error("작업 조회 실패", err, map[string]interface{}{
			"id": id,
		})
		return nil, fmt.Errorf("작업 조회 실패: %w", err)
	}

	r.setCompatibilityFields(&task)
	return &task, nil
}

// GetByUUID는 UUID로 작업을 조회합니다.
func (r *TaskRepository) GetByUUID(ctx context.Context, uuid string) (*Task, error) {
	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE tx_uuid = ?
	`

	var task Task
	err := r.db.QueryRowContext(ctx, query, uuid).Scan(
		&task.ID,
		&task.RetryCount,
		&task.TxUUID,
		&task.TxType,
		&task.TxMessage,
		&task.TaskStatus,
		&task.TxVariables,
		&task.TaskPayload,
		&task.TxCurrency,
		&task.TxFrom,
		&task.TxNetwork,
		&task.ConfirmationBlock,
		&task.StartedAt,
		&task.CompletedAt,
		&task.TxHash,
		&task.BlockNumber,
		&task.MaxRetries,
		&task.ToAddress,
		&task.Amount,
		&task.ErrorMsg,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("작업을 찾을 수 없습니다: uuid=%s", uuid)
		}
		r.logger.Error("작업 조회 실패", err, map[string]interface{}{
			"uuid": uuid,
		})
		return nil, fmt.Errorf("작업 조회 실패: %w", err)
	}

	r.setCompatibilityFields(&task)
	return &task, nil
}

// GetByFilter는 필터 조건에 따라 작업 목록을 조회합니다.
func (r *TaskRepository) GetByFilter(ctx context.Context, filter *TaskFilter) ([]*Task, error) {
	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE 1=1
	`
	args := []interface{}{}

	if filter.Status != nil {
		query += " AND task_status = ?"
		args = append(args, int(*filter.Status))
	}
	if filter.Type != nil {
		query += " AND tx_type = ?"
		args = append(args, filter.Type.String())
	}
	if filter.Network != nil {
		query += " AND tx_network = ?"
		args = append(args, *filter.Network)
	}
	if filter.FromAddress != nil {
		query += " AND tx_from = ?"
		args = append(args, *filter.FromAddress)
	}
	if filter.ToAddress != nil {
		query += " AND tx_to = ?"
		args = append(args, *filter.ToAddress)
	}

	query += " ORDER BY syncer_task_id ASC"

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
		r.logger.Error("작업 목록 조회 실패", err, map[string]interface{}{
			"filter": filter,
		})
		return nil, fmt.Errorf("작업 목록 조회 실패: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.RetryCount,
			&task.TxUUID,
			&task.TxType,
			&task.TxMessage,
			&task.TaskStatus,
			&task.TxVariables,
			&task.TaskPayload,
			&task.TxCurrency,
			&task.TxFrom,
			&task.TxNetwork,
			&task.ConfirmationBlock,
			&task.StartedAt,
			&task.CompletedAt,
			&task.TxHash,
			&task.BlockNumber,
			&task.MaxRetries,
			&task.ToAddress,
			&task.Amount,
			&task.ErrorMsg,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("작업 스캔 실패", err, nil)
			return nil, fmt.Errorf("작업 스캔 실패: %w", err)
		}
		r.setCompatibilityFields(&task)
		tasks = append(tasks, &task)
	}

	return tasks, nil
}

// GetPendingTasks는 대기 중인 작업 목록을 조회합니다.
func (r *TaskRepository) GetPendingTasks(ctx context.Context, limit int) ([]*Task, error) {
	filter := &TaskFilter{
		Status: func() *TaskStatus { s := TaskStatusPending; return &s }(),
		Limit:  limit,
	}
	return r.GetByFilter(ctx, filter)
}

// GetAndLockPendingTask는 대기 중인 작업 하나를 원자적으로 조회하고 Processing 상태로 변경합니다.
// SELECT ... FOR UPDATE SKIP LOCKED를 사용하여 동시성 문제를 방지합니다.
func (r *TaskRepository) GetAndLockPendingTask(ctx context.Context) (*Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}
	defer tx.Rollback()

	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE task_status = ? AND (retry_count = 0 OR updated_at <= DATE_SUB(NOW(), INTERVAL POW(2, retry_count - 1) SECOND))
		ORDER BY syncer_task_id ASC
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`

	var task Task
	err = tx.QueryRowContext(ctx, query, int(TaskStatusPending)).Scan(
		&task.ID,
		&task.RetryCount,
		&task.TxUUID,
		&task.TxType,
		&task.TxMessage,
		&task.TaskStatus,
		&task.TxVariables,
		&task.TaskPayload,
		&task.TxCurrency,
		&task.TxFrom,
		&task.TxNetwork,
		&task.ConfirmationBlock,
		&task.StartedAt,
		&task.CompletedAt,
		&task.TxHash,
		&task.BlockNumber,
		&task.MaxRetries,
		&task.ToAddress,
		&task.Amount,
		&task.ErrorMsg,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// 작업이 없으면 nil 반환 (에러 아님)
			return nil, nil
		}
		return nil, fmt.Errorf("작업 조회 실패: %w", err)
	}

	// 락 후 재확인: 상태가 여전히 Pending인지 확인
	if task.TaskStatus != TaskStatusPending {
		r.logger.Warn("락 후 작업 상태가 변경됨, Processing으로 변경하지 않음", map[string]interface{}{
			"task_id":     task.ID,
			"task_uuid":   task.TxUUID,
			"task_status": task.TaskStatus.String(),
		})
		return nil, nil
	}

	// Processing 상태로 변경 (현재 상태가 Pending일 때만)
	now := time.Now()
	task.TaskStatus = TaskStatusProcessing
	task.StartedAt = &now
	task.UpdatedAt = now

	updateQuery := `
		UPDATE syncer_task
		SET task_status = ?, started_at = ?, updated_at = ?
		WHERE syncer_task_id = ? 
		  AND task_status = ?
	`

	r.logger.Info("GetAndLockPendingTask: UPDATE 시도", map[string]interface{}{
		"task_id":     task.ID,
		"task_uuid":   task.TxUUID,
		"from_status": "Pending",
		"to_status":   "Processing",
	})

	result, err := tx.ExecContext(ctx, updateQuery,
		int(task.TaskStatus), task.StartedAt, task.UpdatedAt, task.ID,
		int(TaskStatusPending), // 현재 상태가 Pending일 때만 Processing으로 변경
	)
	if err != nil {
		return nil, fmt.Errorf("작업 상태 업데이트 실패: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("영향받은 행 수 확인 실패: %w", err)
	}

	r.logger.Info("GetAndLockPendingTask: UPDATE 결과", map[string]interface{}{
		"task_id":       task.ID,
		"task_uuid":     task.TxUUID,
		"rows_affected": rowsAffected,
	})

	if rowsAffected == 0 {
		// 작업이 이미 다른 상태로 변경되었음 (다른 프로세스가 먼저 처리함)
		r.logger.Warn("작업 상태가 이미 변경되어 Processing으로 업데이트되지 않음", map[string]interface{}{
			"task_id":   task.ID,
			"task_uuid": task.TxUUID,
		})
		return nil, nil
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}

	r.setCompatibilityFields(&task)
	return &task, nil
}

// GetAndLockWatchingTask는 Watching 상태의 작업을 원자적으로 락하고 조회합니다.
// 동시성 문제를 방지하기 위해 SELECT ... FOR UPDATE를 사용합니다.
func (r *TaskRepository) GetAndLockWatchingTask(ctx context.Context, taskID int64) (*Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}
	defer tx.Rollback()

	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE syncer_task_id = ? AND task_status = ?
		FOR UPDATE
	`

	var task Task
	err = tx.QueryRowContext(ctx, query, taskID, int(TaskStatusWatching)).Scan(
		&task.ID,
		&task.RetryCount,
		&task.TxUUID,
		&task.TxType,
		&task.TxMessage,
		&task.TaskStatus,
		&task.TxVariables,
		&task.TaskPayload,
		&task.TxCurrency,
		&task.TxFrom,
		&task.TxNetwork,
		&task.ConfirmationBlock,
		&task.StartedAt,
		&task.CompletedAt,
		&task.TxHash,
		&task.BlockNumber,
		&task.MaxRetries,
		&task.ToAddress,
		&task.Amount,
		&task.ErrorMsg,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// 작업이 없거나 Watching 상태가 아님
			return nil, nil
		}
		return nil, fmt.Errorf("작업 조회 실패: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}

	r.setCompatibilityFields(&task)
	return &task, nil
}

// GetAndLockStuckProcessingTask는 Processing 상태로 오래 남아있는 작업을 원자적으로 락하고 Pending으로 리셋합니다.
// 동시성 문제를 방지하기 위해 SELECT ... FOR UPDATE를 사용합니다.
func (r *TaskRepository) GetAndLockStuckProcessingTask(ctx context.Context, timeoutMinutes int) (*Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}
	defer tx.Rollback()

	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE task_status = ? 
		  AND started_at IS NOT NULL 
		  AND started_at < DATE_SUB(NOW(), INTERVAL ? MINUTE)
		  AND tx_hash IS NULL
		ORDER BY started_at ASC
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`

	var task Task
	err = tx.QueryRowContext(ctx, query, int(TaskStatusProcessing), timeoutMinutes).Scan(
		&task.ID,
		&task.RetryCount,
		&task.TxUUID,
		&task.TxType,
		&task.TxMessage,
		&task.TaskStatus,
		&task.TxVariables,
		&task.TaskPayload,
		&task.TxCurrency,
		&task.TxFrom,
		&task.TxNetwork,
		&task.ConfirmationBlock,
		&task.StartedAt,
		&task.CompletedAt,
		&task.TxHash,
		&task.BlockNumber,
		&task.MaxRetries,
		&task.ToAddress,
		&task.Amount,
		&task.ErrorMsg,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// 처리할 stuck task가 없음
			return nil, nil
		}
		return nil, fmt.Errorf("작업 조회 실패: %w", err)
	}

	// 락 후 재확인: 상태가 여전히 Processing이고, Watching/Done/Failed가 아닌지 확인
	if task.TaskStatus != TaskStatusProcessing {
		r.logger.Warn("락 후 작업 상태가 변경됨, 리셋하지 않음", map[string]interface{}{
			"task_id":     task.ID,
			"task_uuid":   task.TxUUID,
			"task_status": task.TaskStatus.String(),
		})
		return nil, nil
	}

	// Pending 상태로 리셋 (현재 상태가 Processing일 때만)
	now := time.Now()
	task.TaskStatus = TaskStatusPending
	task.StartedAt = nil
	task.UpdatedAt = now

	updateQuery := `
		UPDATE syncer_task
		SET task_status = ?, started_at = ?, updated_at = ?
		WHERE syncer_task_id = ? 
		  AND task_status = ?
	`

	r.logger.Info("GetAndLockStuckProcessingTask: UPDATE 시도", map[string]interface{}{
		"task_id":     task.ID,
		"task_uuid":   task.TxUUID,
		"from_status": "Processing",
		"to_status":   "Pending",
	})

	result, err := tx.ExecContext(ctx, updateQuery,
		int(task.TaskStatus), task.StartedAt, task.UpdatedAt, task.ID,
		int(TaskStatusProcessing), // 현재 상태가 Processing일 때만 Pending으로 리셋
	)
	if err != nil {
		return nil, fmt.Errorf("작업 상태 리셋 실패: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("영향받은 행 수 확인 실패: %w", err)
	}

	r.logger.Info("GetAndLockStuckProcessingTask: UPDATE 결과", map[string]interface{}{
		"task_id":       task.ID,
		"task_uuid":     task.TxUUID,
		"rows_affected": rowsAffected,
	})

	if rowsAffected == 0 {
		// 작업이 이미 다른 상태로 변경되었음 (다른 프로세스가 먼저 처리함)
		r.logger.Warn("작업 상태가 이미 변경되어 리셋되지 않음", map[string]interface{}{
			"task_id":   task.ID,
			"task_uuid": task.TxUUID,
		})
		return nil, nil
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}

	r.setCompatibilityFields(&task)
	return &task, nil
}

// GetStuckProcessingTasks는 Processing 상태로 오래 남아있는 작업 목록을 조회합니다.
// started_at이 timeoutMinutes 이상 경과하고 tx_hash가 NULL인 작업만 반환합니다.
// tx_hash가 있으면 이미 온체인에 전송된 것이므로 중복 실행 방지를 위해 제외합니다.
func (r *TaskRepository) GetStuckProcessingTasks(ctx context.Context, timeoutMinutes int, limit int) ([]*Task, error) {
	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE task_status = ? 
		  AND started_at IS NOT NULL 
		  AND started_at < DATE_SUB(NOW(), INTERVAL ? MINUTE)
		  AND tx_hash IS NULL
		ORDER BY started_at ASC
		LIMIT ?
	`

	rows, err := r.db.QueryContext(ctx, query, int(TaskStatusProcessing), timeoutMinutes, limit)
	if err != nil {
		r.logger.Error("처리 중인 작업 조회 실패", err, map[string]interface{}{
			"timeout_minutes": timeoutMinutes,
		})
		return nil, fmt.Errorf("처리 중인 작업 조회 실패: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.RetryCount,
			&task.TxUUID,
			&task.TxType,
			&task.TxMessage,
			&task.TaskStatus,
			&task.TxVariables,
			&task.TaskPayload,
			&task.TxCurrency,
			&task.TxFrom,
			&task.TxNetwork,
			&task.ConfirmationBlock,
			&task.StartedAt,
			&task.CompletedAt,
			&task.TxHash,
			&task.BlockNumber,
			&task.MaxRetries,
			&task.ToAddress,
			&task.Amount,
			&task.ErrorMsg,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("작업 스캔 실패", err, nil)
			return nil, fmt.Errorf("작업 스캔 실패: %w", err)
		}
		r.setCompatibilityFields(&task)
		tasks = append(tasks, &task)
	}

	return tasks, nil
}

// UpdateIfNotDoneOrFailed는 done 또는 failed 상태가 아닐 때만 작업을 업데이트합니다.
// done 또는 failed 상태로의 역행을 방지하기 위해 WHERE 절에 조건을 추가합니다.
func (r *TaskRepository) UpdateIfNotDoneOrFailed(ctx context.Context, task *Task) (bool, error) {
	query := `
		UPDATE syncer_task 
		SET tx_uuid = ?, 
		    tx_type = ?, tx_message = ?, task_status = ?, 
		    tx_variables = ?, task_payload = ?, tx_currency = ?, tx_from = ?, 
		    tx_network = ?, confirmation_block = ?, started_at = ?, completed_at = ?,
		    tx_hash = ?, block_number = ?, max_retries = ?, to_address = ?, 
		    amount = ?, error_msg = ?, retry_count = ?, updated_at = ?
		WHERE syncer_task_id = ? 
		  AND task_status NOT IN (?, ?)
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		task.TxUUID,
		task.TxType,
		task.TxMessage,
		int(task.TaskStatus),
		task.TxVariables,
		task.TaskPayload,
		task.TxCurrency,
		task.TxFrom,
		task.TxNetwork,
		task.ConfirmationBlock,
		task.StartedAt,
		task.CompletedAt,
		task.TxHash,
		task.BlockNumber,
		task.MaxRetries,
		task.ToAddress,
		task.Amount,
		task.ErrorMsg,
		task.RetryCount,
		now,
		task.ID,
		int(TaskStatusDone),
		int(TaskStatusFailed),
	)

	if err != nil {
		r.logger.Error("작업 업데이트 실패", err, map[string]interface{}{
			"id":          task.ID,
			"tx_uuid":     task.TxUUID,
			"task_status": task.TaskStatus.String(),
		})
		return false, fmt.Errorf("작업 업데이트 실패: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("영향받은 행 수 확인 실패: %w", err)
	}

	if rowsAffected == 0 {
		r.logger.Warn("작업이 이미 done 또는 failed 상태여서 업데이트되지 않음", map[string]interface{}{
			"id":          task.ID,
			"tx_uuid":     task.TxUUID,
			"task_status": task.TaskStatus.String(),
		})
		return false, nil
	}

	r.logger.Info("작업 업데이트 완료", map[string]interface{}{
		"id":          task.ID,
		"tx_uuid":     task.TxUUID,
		"task_status": task.TaskStatus.String(),
	})

	return true, nil
}

// UpdateStatus는 작업 상태를 업데이트합니다.
func (r *TaskRepository) UpdateStatus(ctx context.Context, id int64, status TaskStatus) error {
	query := `
		UPDATE syncer_task 
		SET task_status = ?, updated_at = ?
		WHERE syncer_task_id = ?
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query, int(status), now, id)

	if err != nil {
		r.logger.Error("작업 상태 업데이트 실패", err, map[string]interface{}{
			"id":     id,
			"status": status.String(),
		})
		return fmt.Errorf("작업 상태 업데이트 실패: %w", err)
	}

	r.logger.Info("작업 상태 업데이트 완료", map[string]interface{}{
		"id":     id,
		"status": status.String(),
	})

	return nil
}

// IncrementRetryCount는 재시도 횟수를 증가시킵니다.
func (r *TaskRepository) IncrementRetryCount(ctx context.Context, id int64) error {
	query := `
		UPDATE syncer_task 
		SET retry_count = retry_count + 1, updated_at = ?
		WHERE syncer_task_id = ?
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query, now, id)

	if err != nil {
		r.logger.Error("재시도 횟수 증가 실패", err, map[string]interface{}{
			"id": id,
		})
		return fmt.Errorf("재시도 횟수 증가 실패: %w", err)
	}

	r.logger.Info("재시도 횟수 증가 완료", map[string]interface{}{
		"id": id,
	})

	return nil
}

// GetTasksByConfirmBlock은 확정 블록에 도달한 작업들을 조회합니다.
func (r *TaskRepository) GetTasksByConfirmBlock(ctx context.Context, network string, currentBlockHeight uint64) ([]*Task, error) {
	query := `
		SELECT syncer_task_id, 
		       retry_count, tx_uuid, tx_type, tx_message, 
		       task_status, tx_variables, task_payload, tx_currency, 
		       tx_from, tx_network, confirmation_block, started_at, completed_at,
		       tx_hash, block_number, max_retries, to_address, amount, error_msg,
		       created_at, updated_at
		FROM syncer_task
		WHERE tx_network = ? AND task_status = ? AND confirmation_block IS NOT NULL AND confirmation_block <= ?
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, network, int(TaskStatusWatching), currentBlockHeight)
	if err != nil {
		r.logger.Error("확정된 작업 조회 실패", err, map[string]interface{}{
			"network":       network,
			"current_block": currentBlockHeight,
		})
		return nil, fmt.Errorf("확정된 작업 조회 실패: %w", err)
	}

	// 디버깅: 쿼리 파라미터 로그
	r.logger.Debug("확정된 작업 조회 파라미터", map[string]interface{}{
		"network":          network,
		"task_status":      int(TaskStatusWatching),
		"current_block":    currentBlockHeight,
		"expected_network": "ETH",
		"expected_status":  "2 (Watching)",
	})

	r.logger.Debug("확정된 작업 조회 쿼리 실행", map[string]interface{}{
		"network":       network,
		"current_block": currentBlockHeight,
	})
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.RetryCount,
			&task.TxUUID,
			&task.TxType,
			&task.TxMessage,
			&task.TaskStatus,
			&task.TxVariables,
			&task.TaskPayload,
			&task.TxCurrency,
			&task.TxFrom,
			&task.TxNetwork,
			&task.ConfirmationBlock,
			&task.StartedAt,
			&task.CompletedAt,
			&task.TxHash,
			&task.BlockNumber,
			&task.MaxRetries,
			&task.ToAddress,
			&task.Amount,
			&task.ErrorMsg,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("확정된 작업 스캔 실패", err, nil)
			return nil, fmt.Errorf("확정된 작업 스캔 실패: %w", err)
		}
		r.setCompatibilityFields(&task)

		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error("확정된 작업 행 처리 실패", err, nil)
		return nil, fmt.Errorf("확정된 작업 행 처리 실패: %w", err)
	}

	r.logger.Debug("확정된 작업 조회 완료", map[string]interface{}{
		"network":       network,
		"current_block": currentBlockHeight,
		"task_count":    len(tasks),
	})

	return tasks, nil
}

// CreateTasksTable은 작업 테이블을 생성합니다.
func (r *TaskRepository) CreateTasksTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS tasks (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			uuid VARCHAR(255) NOT NULL UNIQUE,
			type VARCHAR(100) NOT NULL,
			status VARCHAR(50) NOT NULL,
			network VARCHAR(50) NOT NULL,
			from_address VARCHAR(255) NOT NULL,
			to_address VARCHAR(255) NOT NULL,
			amount VARCHAR(100) NOT NULL,
			tx_hash VARCHAR(255) NULL,
			block_number BIGINT UNSIGNED NULL,
			retry_count INT DEFAULT 0,
			max_retries INT DEFAULT 3,
			priority INT DEFAULT 0,
			data TEXT,
			error_msg TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			started_at TIMESTAMP NULL,
			completed_at TIMESTAMP NULL,
			INDEX idx_uuid (uuid),
			INDEX idx_status (status),
			INDEX idx_type (type),
			INDEX idx_network (network),
			INDEX idx_from_address (from_address),
			INDEX idx_to_address (to_address),
			INDEX idx_priority (priority),
			INDEX idx_created_at (created_at),
			INDEX idx_status_priority (status, priority)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`

	_, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("작업 테이블 생성 실패: %w", err)
	}

	r.logger.Info("작업 테이블 생성 완료", nil)
	return nil
}

// setCompatibilityFields는 호환성을 위해 필드들을 설정합니다.
func (r *TaskRepository) setCompatibilityFields(task *Task) {
	task.UUID = task.TxUUID
	task.Network = task.TxNetwork
	task.Status = task.TaskStatus
	task.Type = task.TxType

	if task.TxFrom != nil {
		task.FromAddress = *task.TxFrom
	}

	// 새로운 필드들은 이미 직접 매핑됨
	// TxHash, BlockNumber, StartedAt, CompletedAt, ErrorMsg, MaxRetries, ToAddress, Amount
}
