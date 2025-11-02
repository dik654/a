package repository

import (
	"context"
	"database/sql"

	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
)

// Repository exposes the DB mutations required by the Ethereum domain service.
// This interface extends the standardized ChainRepository with Ethereum-specific operations.
type Repository interface {
	queue_repository.ChainRepository

	// Ethereum-specific operations
	MarkTaskDone(ctx context.Context, tx *sql.Tx, txUUID string) error
	InsertFailedTask(ctx context.Context, tx *sql.Tx, task queue_models.SyncerTask, reason string) error
	DeleteTask(ctx context.Context, tx *sql.Tx, txUUID string) error
}

type repository struct {
	queue_repository.ChainRepository
	taskRepo queue_repository.TaskRepository
}

func New(db *sql.DB, dbName string) Repository {
	metrics := queue_repository.NewDefaultTransactionMetrics()
	chainRepo := queue_repository.NewChainRepository(db, dbName, metrics)
	taskRepo := queue_repository.NewTaskRepository(db, dbName, metrics)

	return &repository{
		ChainRepository: chainRepo,
		taskRepo:        taskRepo,
	}
}

func (r *repository) MarkTaskDone(ctx context.Context, tx *sql.Tx, txUUID string) error {
	return r.taskRepo.UpdateTaskStatus(ctx, tx, txUUID, queue_models.StatusDone)
}

func (r *repository) InsertFailedTask(ctx context.Context, tx *sql.Tx, task queue_models.SyncerTask, reason string) error {
	return r.taskRepo.InsertFailedTask(ctx, tx, task, reason)
}

func (r *repository) DeleteTask(ctx context.Context, tx *sql.Tx, txUUID string) error {
	return r.taskRepo.DeleteTask(ctx, tx, txUUID)
}
