// Package repository provides data access layer for queue operations
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"fm-go-rpc/internal/config"
	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/logger"
	"fm-go-rpc/internal/queue/models"
)

// QueueRepository provides centralized data access for queue operations
type QueueRepository struct {
	dbService database.DatabaseService
	logger    logger.LoggerService
	config    config.ConfigService
}

// NewQueueRepository creates a new queue repository with injected dependencies
func NewQueueRepository(
	dbService database.DatabaseService,
	logger logger.LoggerService,
	config config.ConfigService,
) *QueueRepository {
	return &QueueRepository{
		dbService: dbService,
		logger:    logger,
		config:    config,
	}
}

// GetDB returns the database connection
func (r *QueueRepository) GetDB() *sql.DB {
	return r.dbService.GetDB()
}

// GetDBName returns the database name from configuration
func (r *QueueRepository) GetDBName() string {
	return r.config.GetDatabaseConfig().Name
}

// WithTx executes a function within a database transaction
func (r *QueueRepository) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	return r.dbService.WithTx(ctx, fn)
}

// InsertSyncerTask inserts a new syncer task
func (r *QueueRepository) InsertSyncerTask(ctx context.Context, tx *sql.Tx, txType uint8, network, currency, txUuid, txMessage, txVariables string) error {
	syncerTaskInsertQuery := fmt.Sprintf(`
		INSERT INTO %s.syncer_task (tx_type, tx_network, tx_currency, tx_uuid, tx_message, tx_variables)
		VALUES (?, ?, ?, ?, ?, ?)
	`, r.GetDBName())

	_, err := tx.ExecContext(ctx, syncerTaskInsertQuery, txType, network, currency, txUuid, txMessage, txVariables)
	if err != nil {
		return fmt.Errorf("insert syncer task failed: %w", err)
	}
	return nil
}

// UpdateTaskTxHash updates the transaction hash for a task
func (r *QueueRepository) UpdateTaskTxHash(ctx context.Context, tx *sql.Tx, txUUID, txHash string) error {
	q := fmt.Sprintf(`
		UPDATE %s.syncer_task 
		SET tx_message = ?,
		    updated_at = NOW()
		WHERE tx_uuid = ?`, r.GetDBName())

	_, err := tx.ExecContext(ctx, q, txHash, txUUID)
	return err
}

// UpdateTaskBlocks updates the included and confirmation blocks for a task
func (r *QueueRepository) UpdateTaskBlocks(ctx context.Context, tx *sql.Tx, txUUID string, included, confirm uint64) error {
	q := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET included_block = ?, confirmation_block = ?, updated_at = NOW()
		WHERE tx_uuid = ?`, r.GetDBName())

	_, err := tx.ExecContext(ctx, q, included, confirm, txUUID)
	return err
}

// UpdateTaskStatus updates the status of a task
func (r *QueueRepository) UpdateTaskStatus(ctx context.Context, tx *sql.Tx, txUUID string, status int) error {
	q := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?, updated_at = NOW()
		WHERE tx_uuid = ?`, r.GetDBName())

	_, err := tx.ExecContext(ctx, q, status, txUUID)
	return err
}

// DeleteTaskByUUID deletes a task by UUID
func (r *QueueRepository) DeleteTaskByUUID(ctx context.Context, tx *sql.Tx, txUUID string) error {
	q := fmt.Sprintf(`DELETE FROM %s.syncer_task WHERE tx_uuid = ?`, r.GetDBName())
	_, err := tx.ExecContext(ctx, q, txUUID)
	return err
}

// FetchPendingTasks fetches tasks in pending status
func (r *QueueRepository) FetchPendingTasks(ctx context.Context) ([]models.SyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_network, tx_currency, tx_uuid, tx_message, task_payload, task_status, reg_date, created_at, updated_at
		FROM %s.syncer_task
		WHERE task_status = ?
		ORDER BY syncer_task_id ASC
	`, r.GetDBName())

	rows, err := r.GetDB().QueryContext(ctx, query, models.StatusPending)
	if err != nil {
		return nil, fmt.Errorf("fail to fetch pending tasks: %v", err)
	}
	defer rows.Close()

	var tasks []models.SyncerTask
	for rows.Next() {
		var task models.SyncerTask
		err := rows.Scan(
			&task.Id, &task.TxType, &task.TxNetwork, &task.TxCurrency,
			&task.TxUuid, &task.TxMessage, &task.TaskPayload, &task.TaskStatus,
			&task.NextRunAt, &task.CreatedAt, &task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan pending task failed: %w", err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return tasks, nil
}

// ResetStalledTasks resets stalled tasks back to ready status
func (r *QueueRepository) ResetStalledTasks(ctx context.Context, maxAgeSec int) error {
	q := fmt.Sprintf(`
        UPDATE %s.syncer_task 
        SET task_status = ?
        WHERE task_status = ?
          AND updated_at < NOW() - INTERVAL ? SECOND`, r.GetDBName())

	_, err := r.GetDB().ExecContext(ctx, q, models.StatusReady, models.StatusPending, maxAgeSec)
	return err
}

// FetchConfirmedTasks fetches tasks in confirmed/watching status
func (r *QueueRepository) FetchConfirmedTasks(ctx context.Context) ([]models.SyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_network, tx_currency, tx_uuid, tx_message, task_payload, task_status, reg_date, created_at, updated_at
		FROM %s.syncer_task
		WHERE task_status = ?
		ORDER BY syncer_task_id ASC
	`, r.GetDBName())

	rows, err := r.GetDB().QueryContext(ctx, query, models.StatusWatching)
	if err != nil {
		return nil, fmt.Errorf("fail to fetch confirmed tasks: %v", err)
	}
	defer rows.Close()

	var tasks []models.SyncerTask
	for rows.Next() {
		var task models.SyncerTask
		err := rows.Scan(
			&task.Id, &task.TxType, &task.TxNetwork, &task.TxCurrency,
			&task.TxUuid, &task.TxMessage, &task.TaskPayload, &task.TaskStatus,
			&task.NextRunAt, &task.CreatedAt, &task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan confirmed task failed: %w", err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return tasks, nil
}

// FetchUnfinalizedForHydration fetches unfinalized tasks for hydration
func (r *QueueRepository) FetchUnfinalizedForHydration(ctx context.Context, limit int) ([]models.SyncerTask, error) {
	q := fmt.Sprintf(`
		SELECT syncer_task_id, tx_type, tx_network, tx_currency, tx_uuid, tx_message, task_payload, task_status, reg_date, created_at, updated_at
		FROM %s.syncer_task
		WHERE task_status IN (?, ?)
		ORDER BY syncer_task_id ASC
		LIMIT %d
	`, r.GetDBName(), limit)

	rows, err := r.GetDB().QueryContext(ctx, q, models.StatusWaitConfirm, models.StatusWatching)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.SyncerTask
	for rows.Next() {
		var task models.SyncerTask
		err := rows.Scan(
			&task.Id, &task.TxType, &task.TxNetwork, &task.TxCurrency,
			&task.TxUuid, &task.TxMessage, &task.TaskPayload, &task.TaskStatus,
			&task.NextRunAt, &task.CreatedAt, &task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan unfinalized task failed: %w", err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return tasks, nil
}
