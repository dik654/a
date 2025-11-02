package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"fm-go-rpc/internal/queue/models"
)

// taskRepository implements the TaskRepository interface with standardized error handling
type taskRepository struct {
	db             *sql.DB
	transactionMgr *TransactionManager
	stmtCache      *PreparedStatementCache
	dbName         string
}

// NewTaskRepository creates a new task repository instance
func NewTaskRepository(db *sql.DB, dbName string, metrics TransactionMetrics) TaskRepository {
	if metrics == nil {
		metrics = NewNoOpTransactionMetrics()
	}

	return &taskRepository{
		db:             db,
		transactionMgr: NewTransactionManager(db, metrics),
		stmtCache:      NewPreparedStatementCache(db),
		dbName:         dbName,
	}
}

// BeginTx starts a new database transaction
func (r *taskRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, WrapDatabaseError("begin_transaction", "syncer_task", err)
	}
	return tx, nil
}

// FetchReadyTasks retrieves tasks that are ready for processing
func (r *taskRepository) FetchReadyTasks(ctx context.Context, limit int) ([]models.SyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency,
		       raw_tx_hex, reg_date, lease_expires_at, retry_count, version, created_at, updated_at,
		       task_payload, tx_from, applied_at, last_error, last_tried_at
		FROM %s.syncer_task
		WHERE task_status = ?
		AND (reg_date IS NULL OR reg_date <= NOW())
		ORDER BY syncer_task_id ASC
		LIMIT ?
	`, r.dbName)

	rows, err := r.db.QueryContext(ctx, query, models.StatusReady, limit)
	if err != nil {
		return nil, WrapDatabaseError("fetch_ready_tasks", "syncer_task", err)
	}
	defer rows.Close()

	var tasks []models.SyncerTask
	for rows.Next() {
		var task models.SyncerTask
		var txVariables string

		err := rows.Scan(
			&task.Id, &task.TxType, &task.TxUuid, &task.TxMessage, &txVariables,
			&task.TxNetwork, &task.TxCurrency, &task.RawTxHex, &task.NextRunAt,
			&task.LeaseExpiresAt, &task.RetryCount, &task.Version, &task.CreatedAt,
			&task.UpdatedAt, &task.TaskPayload, &task.TxFrom, &task.AppliedAt,
			&task.LastError, &task.LastTriedAt,
		)
		if err != nil {
			return nil, WrapDatabaseError("scan_ready_task", "syncer_task", err)
		}

		// Parse JSON variables
		if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
			return nil, NewValidationError("parse_tx_variables", "syncer_task",
				fmt.Sprintf("failed to parse tx_variables for task %s", task.TxUuid), err)
		}

		task.TaskStatus = models.StatusReady
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, WrapDatabaseError("iterate_ready_tasks", "syncer_task", err)
	}

	return tasks, nil
}

// FetchPendingTasks retrieves tasks that are pending confirmation
func (r *taskRepository) FetchPendingTasks(ctx context.Context, limit int) ([]models.SyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency,
		       raw_tx_hex, reg_date, lease_expires_at, retry_count, version, created_at, updated_at,
		       task_payload, tx_from, applied_at, last_error, last_tried_at
		FROM %s.syncer_task
		WHERE task_status = ?
		ORDER BY syncer_task_id ASC
		LIMIT ?
	`, r.dbName)

	rows, err := r.db.QueryContext(ctx, query, models.StatusPending, limit)
	if err != nil {
		return nil, WrapDatabaseError("fetch_pending_tasks", "syncer_task", err)
	}
	defer rows.Close()

	var tasks []models.SyncerTask
	for rows.Next() {
		var task models.SyncerTask
		var txVariables string

		err := rows.Scan(
			&task.Id, &task.TxType, &task.TxUuid, &task.TxMessage, &txVariables,
			&task.TxNetwork, &task.TxCurrency, &task.RawTxHex, &task.NextRunAt,
			&task.LeaseExpiresAt, &task.RetryCount, &task.Version, &task.CreatedAt,
			&task.UpdatedAt, &task.TaskPayload, &task.TxFrom, &task.AppliedAt,
			&task.LastError, &task.LastTriedAt,
		)
		if err != nil {
			return nil, WrapDatabaseError("scan_pending_task", "syncer_task", err)
		}

		// Parse JSON variables
		if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
			return nil, NewValidationError("parse_tx_variables", "syncer_task",
				fmt.Sprintf("failed to parse tx_variables for task %s", task.TxUuid), err)
		}

		task.TaskStatus = models.StatusPending
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, WrapDatabaseError("iterate_pending_tasks", "syncer_task", err)
	}

	return tasks, nil
}

// FetchWaitConfirmTasks retrieves tasks waiting for confirmation
func (r *taskRepository) FetchWaitConfirmTasks(ctx context.Context, limit int) ([]models.ExtendedSyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency,
		       raw_tx_hex, reg_date, lease_expires_at, retry_count, version, created_at, updated_at,
		       task_payload, tx_from, applied_at, last_error, last_tried_at,
		       included_block, confirmation_block
		FROM %s.syncer_task
		WHERE task_status = ?
		ORDER BY syncer_task_id ASC
		LIMIT ?
	`, r.dbName)

	rows, err := r.db.QueryContext(ctx, query, models.StatusWaitConfirm, limit)
	if err != nil {
		return nil, WrapDatabaseError("fetch_wait_confirm_tasks", "syncer_task", err)
	}
	defer rows.Close()

	var tasks []models.ExtendedSyncerTask
	for rows.Next() {
		var task models.ExtendedSyncerTask
		var txVariables string

		err := rows.Scan(
			&task.Id, &task.TxType, &task.TxUuid, &task.TxMessage, &txVariables,
			&task.TxNetwork, &task.TxCurrency, &task.RawTxHex, &task.NextRunAt,
			&task.LeaseExpiresAt, &task.RetryCount, &task.Version, &task.CreatedAt,
			&task.UpdatedAt, &task.TaskPayload, &task.TxFrom, &task.AppliedAt,
			&task.LastError, &task.LastTriedAt, &task.ReceiptBlock, &task.ConfirmationBlock,
		)
		if err != nil {
			return nil, WrapDatabaseError("scan_wait_confirm_task", "syncer_task", err)
		}

		// Parse JSON variables
		if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
			return nil, NewValidationError("parse_tx_variables", "syncer_task",
				fmt.Sprintf("failed to parse tx_variables for task %s", task.TxUuid), err)
		}

		task.TaskStatus = models.StatusWaitConfirm
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, WrapDatabaseError("iterate_wait_confirm_tasks", "syncer_task", err)
	}

	return tasks, nil
}

// FetchSendableTasks retrieves tasks that are ready to be sent
func (r *taskRepository) FetchSendableTasks(ctx context.Context, limit int) ([]models.SyncerTask, error) {
	// This implementation would depend on the specific business logic for "sendable" tasks
	// For now, treating it similar to ready tasks
	return r.FetchReadyTasks(ctx, limit)
}

// FetchUnfinalizedForHydration retrieves tasks that need hydration
func (r *taskRepository) FetchUnfinalizedForHydration(ctx context.Context, limit int) ([]models.ExtendedSyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency,
		       raw_tx_hex, reg_date, lease_expires_at, retry_count, version, created_at, updated_at,
		       task_payload, tx_from, applied_at, last_error, last_tried_at,
		       included_block, confirmation_block
		FROM %s.syncer_task
		WHERE task_status IN (?, ?)
		ORDER BY syncer_task_id ASC
		LIMIT ?
	`, r.dbName)

	rows, err := r.db.QueryContext(ctx, query, models.StatusWaitConfirm, models.StatusWatching, limit)
	if err != nil {
		return nil, WrapDatabaseError("fetch_unfinalized_tasks", "syncer_task", err)
	}
	defer rows.Close()

	var tasks []models.ExtendedSyncerTask
	for rows.Next() {
		var task models.ExtendedSyncerTask
		var txVariables string

		err := rows.Scan(
			&task.Id, &task.TxType, &task.TxUuid, &task.TxMessage, &txVariables,
			&task.TxNetwork, &task.TxCurrency, &task.RawTxHex, &task.NextRunAt,
			&task.LeaseExpiresAt, &task.RetryCount, &task.Version, &task.CreatedAt,
			&task.UpdatedAt, &task.TaskPayload, &task.TxFrom, &task.AppliedAt,
			&task.LastError, &task.LastTriedAt, &task.ReceiptBlock, &task.ConfirmationBlock,
		)
		if err != nil {
			return nil, WrapDatabaseError("scan_unfinalized_task", "syncer_task", err)
		}

		// Parse JSON variables
		if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
			return nil, NewValidationError("parse_tx_variables", "syncer_task",
				fmt.Sprintf("failed to parse tx_variables for task %s", task.TxUuid), err)
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, WrapDatabaseError("iterate_unfinalized_tasks", "syncer_task", err)
	}

	return tasks, nil
}

// GetTaskByUUID retrieves a specific task by its UUID
func (r *taskRepository) GetTaskByUUID(ctx context.Context, uuid string) (*models.SyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency,
		       raw_tx_hex, reg_date, lease_expires_at, retry_count, version, created_at, updated_at,
		       task_payload, tx_from, applied_at, last_error, last_tried_at, task_status
		FROM %s.syncer_task
		WHERE tx_uuid = ?
	`, r.dbName)

	var task models.SyncerTask
	var txVariables string

	err := r.db.QueryRowContext(ctx, query, uuid).Scan(
		&task.Id, &task.TxType, &task.TxUuid, &task.TxMessage, &txVariables,
		&task.TxNetwork, &task.TxCurrency, &task.RawTxHex, &task.NextRunAt,
		&task.LeaseExpiresAt, &task.RetryCount, &task.Version, &task.CreatedAt,
		&task.UpdatedAt, &task.TaskPayload, &task.TxFrom, &task.AppliedAt,
		&task.LastError, &task.LastTriedAt, &task.TaskStatus,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, NewValidationError("get_task_by_uuid", "syncer_task",
				fmt.Sprintf("task not found: %s", uuid), err)
		}
		return nil, WrapDatabaseError("get_task_by_uuid", "syncer_task", err)
	}

	// Parse JSON variables
	if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
		return nil, NewValidationError("parse_tx_variables", "syncer_task",
			fmt.Sprintf("failed to parse tx_variables for task %s", task.TxUuid), err)
	}

	return &task, nil
}

// GetFailedTasks retrieves failed tasks with pagination
func (r *taskRepository) GetFailedTasks(ctx context.Context, limit, offset int) ([]models.SyncerFailedTask, error) {
	query := `
		SELECT id, tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables, reason, created_at
		FROM syncer_failed_task
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, WrapDatabaseError("get_failed_tasks", "syncer_failed_task", err)
	}
	defer rows.Close()

	var tasks []models.SyncerFailedTask
	for rows.Next() {
		var task models.SyncerFailedTask
		var txVariables string
		err := rows.Scan(
			&task.ID, &task.TxUuid, &task.TxNetwork, &task.TxCurrency,
			&task.TxType, &task.TxMessage, &txVariables, &task.Reason, &task.CreatedAt,
		)
		if err != nil {
			return nil, WrapDatabaseError("scan_failed_task", "syncer_failed_task", err)
		}

		// Parse JSON variables
		if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
			return nil, NewValidationError("parse_tx_variables", "syncer_failed_task",
				fmt.Sprintf("failed to parse tx_variables for failed task %d", task.ID), err)
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, WrapDatabaseError("iterate_failed_tasks", "syncer_failed_task", err)
	}

	return tasks, nil
}

// InsertTask inserts a new task using prepared statements
func (r *taskRepository) InsertTask(ctx context.Context, tx *sql.Tx, txType uint8, network, currency, txUuid, txMessage, txVariables string) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.syncer_task (tx_type, tx_network, tx_currency, tx_uuid, tx_message, tx_variables)
		VALUES (?, ?, ?, ?, ?, ?)
	`, r.dbName)

	_, err := tx.ExecContext(ctx, query, txType, network, currency, txUuid, txMessage, txVariables)
	if err != nil {
		return WrapDatabaseError("insert_task", "syncer_task", err)
	}

	return nil
}

// UpdateTaskStatus updates the status of a task
func (r *taskRepository) UpdateTaskStatus(ctx context.Context, tx *sql.Tx, uuid string, status int) error {
	query := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?, updated_at = NOW()
		WHERE tx_uuid = ?
	`, r.dbName)

	result, err := tx.ExecContext(ctx, query, status, uuid)
	if err != nil {
		return WrapDatabaseError("update_task_status", "syncer_task", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return WrapDatabaseError("check_update_task_status", "syncer_task", err)
	}

	if rowsAffected == 0 {
		return NewValidationError("update_task_status", "syncer_task",
			fmt.Sprintf("no task found with uuid: %s", uuid), nil)
	}

	return nil
}

// UpdateTaskBlocks updates the block information for a task
func (r *taskRepository) UpdateTaskBlocks(ctx context.Context, tx *sql.Tx, uuid string, included, confirm uint64) error {
	query := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET included_block = ?, confirmation_block = ?, updated_at = NOW()
		WHERE tx_uuid = ?
	`, r.dbName)

	result, err := tx.ExecContext(ctx, query, included, confirm, uuid)
	if err != nil {
		return WrapDatabaseError("update_task_blocks", "syncer_task", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return WrapDatabaseError("check_update_task_blocks", "syncer_task", err)
	}

	if rowsAffected == 0 {
		return NewValidationError("update_task_blocks", "syncer_task",
			fmt.Sprintf("no task found with uuid: %s", uuid), nil)
	}

	return nil
}

// SetTxSent updates task with transaction hash and raw hex
func (r *taskRepository) SetTxSent(ctx context.Context, tx *sql.Tx, txUUID, txHash string, rawHex *string) error {
	var query string
	var args []interface{}

	if rawHex != nil {
		query = fmt.Sprintf(`
			UPDATE %s.syncer_task
			SET tx_message = ?, raw_tx_hex = ?, updated_at = NOW()
			WHERE tx_uuid = ?
		`, r.dbName)
		args = []interface{}{txHash, *rawHex, txUUID}
	} else {
		query = fmt.Sprintf(`
			UPDATE %s.syncer_task
			SET tx_message = ?, updated_at = NOW()
			WHERE tx_uuid = ?
		`, r.dbName)
		args = []interface{}{txHash, txUUID}
	}

	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return WrapDatabaseError("set_tx_sent", "syncer_task", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return WrapDatabaseError("check_set_tx_sent", "syncer_task", err)
	}

	if rowsAffected == 0 {
		return NewValidationError("set_tx_sent", "syncer_task",
			fmt.Sprintf("no task found with uuid: %s", txUUID), nil)
	}

	return nil
}

// DeleteTask deletes a task by UUID
func (r *taskRepository) DeleteTask(ctx context.Context, tx *sql.Tx, uuid string) error {
	query := fmt.Sprintf(`DELETE FROM %s.syncer_task WHERE tx_uuid = ?`, r.dbName)

	result, err := tx.ExecContext(ctx, query, uuid)
	if err != nil {
		return WrapDatabaseError("delete_task", "syncer_task", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return WrapDatabaseError("check_delete_task", "syncer_task", err)
	}

	if rowsAffected == 0 {
		return NewValidationError("delete_task", "syncer_task",
			fmt.Sprintf("no task found with uuid: %s", uuid), nil)
	}

	return nil
}

// DeleteTaskByMessage deletes a task by transaction hash
func (r *taskRepository) DeleteTaskByMessage(ctx context.Context, tx *sql.Tx, txHash string) error {
	query := fmt.Sprintf(`DELETE FROM %s.syncer_task WHERE tx_message = ?`, r.dbName)

	result, err := tx.ExecContext(ctx, query, txHash)
	if err != nil {
		return WrapDatabaseError("delete_task_by_message", "syncer_task", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return WrapDatabaseError("check_delete_task_by_message", "syncer_task", err)
	}

	if rowsAffected == 0 {
		return NewValidationError("delete_task_by_message", "syncer_task",
			fmt.Sprintf("no task found with tx_message: %s", txHash), nil)
	}

	return nil
}

// RequeueFailedTasks requeues specific failed tasks by their IDs
func (r *taskRepository) RequeueFailedTasks(ctx context.Context, taskIDs []uint64) error {
	if len(taskIDs) == 0 {
		return nil
	}

	return r.transactionMgr.WithTransaction(ctx, DefaultTransactionOptions(), func(tx *sql.Tx) error {
		// First, fetch the failed tasks
		placeholders := make([]string, len(taskIDs))
		args := make([]interface{}, len(taskIDs))
		for i, id := range taskIDs {
			placeholders[i] = "?"
			args[i] = id
		}

		query := fmt.Sprintf(`
			SELECT tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables
			FROM syncer_failed_task
			WHERE id IN (%s)
		`, strings.Join(placeholders, ","))

		rows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return WrapDatabaseError("fetch_failed_tasks_for_requeue", "syncer_failed_task", err)
		}
		defer rows.Close()

		for rows.Next() {
			var task models.SyncerFailedTask
			err := rows.Scan(&task.TxUuid, &task.TxNetwork, &task.TxCurrency,
				&task.TxType, &task.TxMessage, &task.TxVariables)
			if err != nil {
				return WrapDatabaseError("scan_failed_task_for_requeue", "syncer_failed_task", err)
			}

			// Insert back into syncer_task
			insertQuery := fmt.Sprintf(`
				INSERT INTO %s.syncer_task (tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables)
				VALUES (?, ?, ?, ?, ?, ?)
			`, r.dbName)

			_, err = tx.ExecContext(ctx, insertQuery, task.TxUuid, task.TxNetwork,
				task.TxCurrency, task.TxType, task.TxMessage, task.TxVariables)
			if err != nil {
				return WrapDatabaseError("requeue_failed_task", "syncer_task", err)
			}
		}

		if err := rows.Err(); err != nil {
			return WrapDatabaseError("iterate_failed_tasks_for_requeue", "syncer_failed_task", err)
		}

		// Delete from failed tasks table
		deleteQuery := fmt.Sprintf(`DELETE FROM syncer_failed_task WHERE id IN (%s)`,
			strings.Join(placeholders, ","))
		_, err = tx.ExecContext(ctx, deleteQuery, args...)
		if err != nil {
			return WrapDatabaseError("delete_requeued_failed_tasks", "syncer_failed_task", err)
		}

		return nil
	})
}

// RequeueAllFailedTasks requeues all failed tasks
func (r *taskRepository) RequeueAllFailedTasks(ctx context.Context) error {
	return r.transactionMgr.WithTransaction(ctx, DefaultTransactionOptions(), func(tx *sql.Tx) error {
		// Fetch all failed tasks
		query := `
			SELECT id, tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables
			FROM syncer_failed_task
		`

		rows, err := tx.QueryContext(ctx, query)
		if err != nil {
			return WrapDatabaseError("fetch_all_failed_tasks", "syncer_failed_task", err)
		}
		defer rows.Close()

		var taskCount int
		for rows.Next() {
			var task models.SyncerFailedTask
			err := rows.Scan(&task.ID, &task.TxUuid, &task.TxNetwork, &task.TxCurrency,
				&task.TxType, &task.TxMessage, &task.TxVariables)
			if err != nil {
				return WrapDatabaseError("scan_all_failed_tasks", "syncer_failed_task", err)
			}

			// Insert back into syncer_task
			insertQuery := fmt.Sprintf(`
				INSERT INTO %s.syncer_task (tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables)
				VALUES (?, ?, ?, ?, ?, ?)
			`, r.dbName)

			_, err = tx.ExecContext(ctx, insertQuery, task.TxUuid, task.TxNetwork,
				task.TxCurrency, task.TxType, task.TxMessage, task.TxVariables)
			if err != nil {
				return WrapDatabaseError("requeue_all_failed_task", "syncer_task", err)
			}

			taskCount++
		}

		if err := rows.Err(); err != nil {
			return WrapDatabaseError("iterate_all_failed_tasks", "syncer_failed_task", err)
		}

		// Delete all from failed tasks table
		if taskCount > 0 {
			_, err = tx.ExecContext(ctx, `DELETE FROM syncer_failed_task`)
			if err != nil {
				return WrapDatabaseError("delete_all_requeued_failed_tasks", "syncer_failed_task", err)
			}
		}

		return nil
	})
}

// RequeueTaskWithDelay requeues a task with a specified delay
func (r *taskRepository) RequeueTaskWithDelay(ctx context.Context, tx *sql.Tx, txUUID string, delaySec int) error {
	query := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?, reg_date = DATE_ADD(NOW(), INTERVAL ? SECOND), updated_at = NOW()
		WHERE tx_uuid = ?
	`, r.dbName)

	result, err := tx.ExecContext(ctx, query, models.StatusReady, delaySec, txUUID)
	if err != nil {
		return WrapDatabaseError("requeue_task_with_delay", "syncer_task", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return WrapDatabaseError("check_requeue_task_with_delay", "syncer_task", err)
	}

	if rowsAffected == 0 {
		return NewValidationError("requeue_task_with_delay", "syncer_task",
			fmt.Sprintf("no task found with uuid: %s", txUUID), nil)
	}

	return nil
}

// MarkTasksWatching marks multiple tasks as watching
func (r *taskRepository) MarkTasksWatching(ctx context.Context, taskIDs []uint64) error {
	if len(taskIDs) == 0 {
		return nil
	}

	placeholders := make([]string, len(taskIDs))
	args := make([]interface{}, len(taskIDs)+1)
	args[0] = models.StatusWatching

	for i, id := range taskIDs {
		placeholders[i] = "?"
		args[i+1] = id
	}

	query := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?
		WHERE syncer_task_id IN (%s)
	`, r.dbName, strings.Join(placeholders, ","))

	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return WrapDatabaseError("mark_tasks_watching", "syncer_task", err)
	}

	return nil
}

// ResetStalledTasks resets tasks that have been stalled for too long
func (r *taskRepository) ResetStalledTasks(ctx context.Context, maxAgeSec int) error {
	query := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?
		WHERE task_status = ?
		AND updated_at < NOW() - INTERVAL ? SECOND
	`, r.dbName)

	_, err := r.db.ExecContext(ctx, query, models.StatusReady, models.StatusPending, maxAgeSec)
	if err != nil {
		return WrapDatabaseError("reset_stalled_tasks", "syncer_task", err)
	}

	return nil
}

// InsertFailedTask inserts a task into the failed tasks table
func (r *taskRepository) InsertFailedTask(ctx context.Context, tx *sql.Tx, task models.SyncerTask, reason string) error {
	query := `
		INSERT INTO syncer_failed_task (tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables, reason)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	txVarsJSON, err := json.Marshal(task.TxVariables)
	if err != nil {
		return NewValidationError("marshal_tx_variables", "syncer_failed_task",
			"failed to marshal tx_variables", err)
	}

	_, err = tx.ExecContext(ctx, query,
		task.TxUuid, task.TxNetwork, task.TxCurrency, task.TxType,
		task.TxMessage, txVarsJSON, reason)
	if err != nil {
		return WrapDatabaseError("insert_failed_task", "syncer_failed_task", err)
	}

	return nil
}
