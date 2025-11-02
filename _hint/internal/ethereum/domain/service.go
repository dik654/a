package domain

import (
	"context"
	"fmt"

	ethmodels "fm-go-rpc/internal/chains/ethereum/models"
	"fm-go-rpc/internal/chains/ethereum/repository"
	queue_models "fm-go-rpc/internal/queue/models"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

// HandlerRegistry wires queue transaction types to the corresponding success/failure handlers.
type HandlerRegistry map[queue_models.TxType]handlerEntry

type handlerEntry struct {
	op       string
	handlers ethmodels.EthTxHandlerSet
}

// Service orchestrates Ethereum-specific receipt processing. It coordinates DB mutations
// via the repository and dispatches to the pre-existing queue application handlers.
type Service struct {
	repo     repository.Repository
	handlers HandlerRegistry
}

func NewService(repo repository.Repository, handlers HandlerRegistry) *Service {
	return &Service{
		repo:     repo,
		handlers: handlers,
	}
}

// ProcessReceipt persists the effects of a mined transaction. It invokes the handler set
// registered for the task type and marks the task as DONE on success or pushes to the failure
// bucket when the receipt indicates a revert.
func (s *Service) ProcessReceipt(ctx context.Context, task queue_models.SyncerTask, receipt *ethtypes.Receipt) error {
	entry, ok := s.handlers[queue_models.TxType(task.TxType)]
	if !ok {
		return fmt.Errorf("ethereum domain: no handler registered for tx type %d", task.TxType)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("ethereum domain: %s begin failed: %w", entry.op, err)
	}

	if receipt.Status == ethtypes.ReceiptStatusSuccessful {
		if _, err := entry.handlers.OnSuccess(ctx, tx, receipt, task); err != nil {
			tx.Rollback()
			return fmt.Errorf("ethereum domain: %s success handler failed: %w", entry.op, err)
		}
		if err := s.repo.MarkTaskDone(ctx, tx, task.TxUuid); err != nil {
			tx.Rollback()
			return fmt.Errorf("ethereum domain: %s update status failed: %w", entry.op, err)
		}
	} else {
		reason, handlerErr := entry.handlers.OnFailure(ctx, tx, receipt, task)
		if handlerErr != nil {
			tx.Rollback()
			return fmt.Errorf("ethereum domain: %s failure handler failed: %w", entry.op, handlerErr)
		}
		if err := s.repo.InsertFailedTask(ctx, tx, task, reason); err != nil {
			tx.Rollback()
			return fmt.Errorf("ethereum domain: %s insert failed task: %w", entry.op, err)
		}
		if err := s.repo.DeleteTask(ctx, tx, task.TxUuid); err != nil {
			tx.Rollback()
			return fmt.Errorf("ethereum domain: %s delete task failed: %w", entry.op, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ethereum domain: %s commit failed: %w", entry.op, err)
	}
	return nil
}

// HandleReceiptLookupFailure captures RPC / view layer failures when locating a receipt.
// The task is moved to the failed bucket while propagating the original error for logging.
func (s *Service) HandleReceiptLookupFailure(ctx context.Context, task queue_models.SyncerTask, cause error) error {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	if err := s.repo.InsertFailedTask(ctx, tx, task, cause.Error()); err != nil {
		tx.Rollback()
		return err
	}
	if err := s.repo.DeleteTask(ctx, tx, task.TxUuid); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return cause
}
