package core

import (
	"context"
	"database/sql"
	"fmt"

	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/logger"
	chain_executor "fm-go-rpc/internal/queue/application/chain_executor"
	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
)

// SenderWorker moves tasks from READY(0) to PENDING(1) by broadcasting the transaction.
func SenderWorker(ctx context.Context, in <-chan queue_models.SyncerTask, workerID int, executorRouter *chain_executor.Router, dbSvc database.DatabaseService, loggerSvc logger.LoggerService, addressGate *EnhancedAddressGate) {
	for task := range in {
		router := executorRouter

		fromAddr, err := router.Preflight(ctx, task)
		if err != nil {
			dbSvc.WithTx(ctx, func(tx *sql.Tx) error {
				if err2 := queue_repository.InsertFailedTask(ctx, tx, task, fmt.Sprintf("preflight failed: %v", err)); err2 != nil {
					return err2
				}
				return queue_repository.DeleteTaskByUUID(ctx, tx, task.TxUuid)
			})
			continue
		}

		var release func()
		if fromAddr != "" {
			release, err = addressGate.Acquire(ctx, task.TxNetwork, fromAddr)
			if err != nil {
				dbSvc.WithTx(ctx, func(tx *sql.Tx) error {
					return queue_repository.RequeueTaskWithDelay(ctx, tx, task.TxUuid, 5)
				})
				continue
			}
		}

		func() {
			if release != nil {
				defer release()
			}

			txHash, rawHex, execFrom, sendErr := router.Execute(ctx, task)
			if sendErr != nil {
				dbSvc.WithTx(ctx, func(tx *sql.Tx) error {
					if err2 := queue_repository.InsertFailedTask(ctx, tx, task, fmt.Sprintf("send failed: %v", sendErr)); err2 != nil {
						return err2
					}
					return queue_repository.DeleteTaskByUUID(ctx, tx, task.TxUuid)
				})
				return
			}

			if execFrom != "" {
				fromAddr = execFrom
			}

			dbSvc.WithTx(ctx, func(tx *sql.Tx) error {
				if err := queue_repository.SetTxSent(ctx, tx, task.TxUuid, txHash, rawHex); err != nil {
					return err
				}
				return queue_repository.UpdateTaskStatus(ctx, tx, task.TxUuid, queue_models.StatusPending)
			})

			loggerSvc.Info("Sender worker transaction sent",
				logger.Field{Key: "worker_id", Value: workerID},
				logger.Field{Key: "network", Value: task.TxNetwork},
				logger.Field{Key: "uuid", Value: task.TxUuid},
				logger.Field{Key: "hash", Value: txHash},
				logger.Field{Key: "from", Value: fromAddr},
			)
		}()
	}
}
