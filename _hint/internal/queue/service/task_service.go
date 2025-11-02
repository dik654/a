package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"fm-go-rpc/internal/queue/application"
	chain_finalizer "fm-go-rpc/internal/queue/application/chain_finalizer"
	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
	repo "fm-go-rpc/internal/queue/repository"
	"fm-go-rpc/types"
	"fm-go-rpc/utils"
)

// AddressGate serialises transactions per (network, fromAddress).
type AddressGate interface {
	Acquire(ctx context.Context, network, from string) (release func(), err error)
}

type Executor interface {
	Preflight(ctx context.Context, task queue_models.SyncerTask) (string, error)
	Execute(ctx context.Context, task queue_models.SyncerTask) (string, *string, string, error)
	ConfirmBlocks(network string) (uint64, error)
}

type Inspector interface {
	GetIncludedHeight(ctx context.Context, network, txHash string) (uint64, bool, error)
	GetHead(ctx context.Context, network string) (uint64, error)
}

type TaskService struct {
	db        *sql.DB
	executor  Executor
	inspector Inspector
	finalizer *chain_finalizer.Router
}

// NewTaskService wires queue dependencies together.
func NewTaskService(db *sql.DB, executor Executor, inspector Inspector, finalizer *chain_finalizer.Router) *TaskService {
	if finalizer == nil {
		finalizer = chain_finalizer.NewRouter()
	}

	return &TaskService{
		db:        db,
		executor:  executor,
		inspector: inspector,
		finalizer: finalizer,
	}
}

// HandleTask processes a single queue task (broadcast ??inclusion ??confirmation).
func (s *TaskService) HandleTask(
	parentContext context.Context,
	task queue_models.SyncerTask,
	workerID int,
	addressGate AddressGate,
) {
	confirmSpan, err := s.executor.ConfirmBlocks(task.TxNetwork)
	if err != nil {
		utils.WithTx(parentContext, func(transaction *sql.Tx) error {
			if insertError := queue_repository.InsertFailedTask(parentContext, transaction, task, err.Error()); insertError != nil {
				return insertError
			}
			return queue_repository.DeleteTaskByUUID(parentContext, transaction, task.TxUuid)
		})
		return
	}

	shouldBroadcast := !task.TxMessage.Valid || task.TxMessage.String == ""
	var releaseLock func()

	if shouldBroadcast {
		fromAddress, preflightError := s.executor.Preflight(parentContext, task)
		if preflightError != nil {
			types.JsonLog.Errorf("[worker %d] preflight error: %v", workerID, preflightError)
			s.requeueWithBackoff(parentContext, task, 15)
			return
		}

		if fromAddress != "" {
			lockRelease, acquireError := addressGate.Acquire(parentContext, task.TxNetwork, fromAddress)
			if acquireError != nil {
				types.JsonLog.Errorf("[worker %d] address gate acquire: %v", workerID, acquireError)
				s.requeueWithBackoff(parentContext, task, 10)
				return
			}
			releaseLock = lockRelease
		}

		broadcastSuccessful := true
		func() {
			if releaseLock != nil {
				defer releaseLock()
			}

			transactionHash, rawTransactionHex, broadcastFromAddress, broadcastError := s.executor.Execute(parentContext, task)
			if broadcastError != nil {
				types.JsonLog.Errorf("[worker %d] execute error: %v", workerID, broadcastError)
				s.markFailedOrBackoff(parentContext, task, broadcastError)
				broadcastSuccessful = false
				return
			}

			if broadcastFromAddress != "" {
				task.TxFrom = sqlString(broadcastFromAddress)
			}
			task.TxMessage = sqlString(transactionHash)

			utils.WithTx(parentContext, func(transaction *sql.Tx) error {
				if err := queue_repository.SetTxSent(parentContext, transaction, task.TxUuid, transactionHash, rawTransactionHex); err != nil {
					return err
				}
				return queue_repository.UpdateTaskStatus(parentContext, transaction, task.TxUuid, queue_models.StatusPending)
			})

			types.JsonLog.Infof("[worker:%d] tx sent: net=%s uuid=%s hash=%s", workerID, task.TxNetwork, task.TxUuid, transactionHash)
		}()

		if !broadcastSuccessful {
			return
		}
	}

	transactionHash := nullToString(task.TxMessage)
	if transactionHash == "" {
		s.requeueWithBackoff(parentContext, task, 10)
		return
	}

	includedBlockHeight, inclusionFound, inclusionError := s.inspector.GetIncludedHeight(parentContext, task.TxNetwork, transactionHash)
	if inclusionError != nil {
		types.JsonLog.Errorf("[worker %d] included check error: %v", workerID, inclusionError)
		s.requeueWithBackoff(parentContext, task, 15)
		return
	}
	if !inclusionFound {
		s.requeueWithBackoff(parentContext, task, 30)
		return
	}

	confirmationBlock := includedBlockHeight + confirmSpan

	if updateError := utils.WithTx(parentContext, func(transaction *sql.Tx) error {
		if blockUpdateError := repo.UpdateTaskBlocks(parentContext, transaction, task.TxUuid, includedBlockHeight, confirmationBlock); blockUpdateError != nil {
			return blockUpdateError
		}
		return repo.UpdateTaskStatus(parentContext, transaction, task.TxUuid, queue_models.StatusWaitConfirm)
	}); updateError != nil {
		types.JsonLog.Errorf("[worker %d] update blocks/status error: %v", workerID, updateError)
		s.requeueWithBackoff(parentContext, task, 10)
		return
	}

	extendedTask := queue_models.ExtendedSyncerTask{SyncerTask: task}
	extendedTask.ReceiptBlock = &includedBlockHeight
	extendedTask.ConfirmationBlock = &confirmationBlock

	currentHead, headError := s.inspector.GetHead(parentContext, task.TxNetwork)
	if headError != nil {
		types.JsonLog.Errorf("[worker %d] get head error: %v", workerID, headError)
		return
	}

	if currentHead >= confirmationBlock {
		go func(taskForConfirmation queue_models.ExtendedSyncerTask) {
			if confirmError := application.HandleConfirmFlow(parentContext, s.finalizer, taskForConfirmation); confirmError != nil {
				types.JsonLog.Errorf("[worker %d] immediate finalization failed: %v", workerID, confirmError)
			}
		}(extendedTask)
		return
	}

	if application.EnsureRegisterOnce(task.TxNetwork, task.TxUuid, confirmationBlock, func() error {
		return application.HandleConfirmFlow(parentContext, s.finalizer, extendedTask)
	}) {
		_ = repo.MarkTasksWatching(parentContext, []uint64{task.Id})
	}
}

func (s *TaskService) requeueWithBackoff(retryContext context.Context, task queue_models.SyncerTask, baseDelaySeconds int) {
	delay := baseDelaySeconds + int(time.Now().UnixNano()%3)

	if s.db == nil {
		return
	}

	transaction, beginError := s.db.BeginTx(retryContext, nil)
	if beginError != nil {
		return
	}
	defer transaction.Rollback()

	if err := repo.RequeueTaskWithDelay(retryContext, transaction, task.TxUuid, delay); err != nil {
		return
	}
	_ = transaction.Commit()
}

func (s *TaskService) markFailedOrBackoff(executionContext context.Context, task queue_models.SyncerTask, processingError error) {
	hardFailure := false

	if errors.Is(processingError, context.Canceled) {
		hardFailure = false
	}

	if hardFailure {
		_ = utils.WithTx(executionContext, func(transaction *sql.Tx) error {
			if insertError := repo.InsertFailedTask(executionContext, transaction, task, processingError.Error()); insertError != nil {
				return insertError
			}
			return repo.DeleteTaskByUUID(executionContext, transaction, task.TxUuid)
		})

		return
	}

	s.requeueWithBackoff(executionContext, task, 20)
}

func nullToString(nullable sql.NullString) string {
	if nullable.Valid {
		return nullable.String
	}
	return ""
}

func sqlString(value string) sql.NullString { return sql.NullString{String: value, Valid: true} }
