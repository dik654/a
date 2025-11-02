package repository

import (
	"context"
	"database/sql"

	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
)

// Repository exposes the DB interactions required by the Filecoin domain service.
// This interface extends the standardized ChainRepository with Filecoin-specific operations.
type Repository interface {
	queue_repository.ChainRepository

	// Filecoin-specific operations
	InsertFailedTask(ctx context.Context, tx *sql.Tx, task queue_models.SyncerTask, reason string) error
	DeleteTaskByMessage(ctx context.Context, tx *sql.Tx, txHash string) error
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

func (r *repository) InsertFailedTask(ctx context.Context, tx *sql.Tx, task queue_models.SyncerTask, reason string) error {
	return r.taskRepo.InsertFailedTask(ctx, tx, task, reason)
}

func (r *repository) DeleteTaskByMessage(ctx context.Context, tx *sql.Tx, txHash string) error {
	return r.taskRepo.DeleteTaskByMessage(ctx, tx, txHash)
}
