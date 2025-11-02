package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
	"strings"
	"time"
)

func FetchWaitConfirmTasks(ctx context.Context, confirmChan chan models.ExtendedSyncerTask) {
	defer func() {
		if r := recover(); r != nil {
			types.Log.Errorf("Recovered in FetchConfirmedTasks: %v", r)
		}
	}()

	for {
		tx, err := types.DB.Begin()
		if err != nil {
			types.Log.Errorf("트랜잭션 시작 실패: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		query := fmt.Sprintf(`
			SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency, receipt_block, confirmation_block
			FROM %s.syncer_task
			WHERE task_status = ?
			ORDER BY syncer_task_id ASC
			LIMIT 128
			FOR UPDATE;
		`, types.DB_NAME)

		rows, err := tx.QueryContext(ctx, query, models.StatusWaitConfirm)
		if err != nil {
			types.Log.Errorf("confirm tx fetch 실패: %v", err)
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		var tasks []models.ExtendedSyncerTask
		var taskIDs []uint64

		for rows.Next() {
			var task models.ExtendedSyncerTask
			var txVariables string
			var receiptBlock, confirmationBlock sql.NullInt64

			if err := rows.Scan(
				&task.Id,
				&task.TxType,
				&task.TxUuid,
				&task.TxMessage,
				&txVariables,
				&task.TxNetwork,
				&task.TxCurrency,
				&receiptBlock,
				&confirmationBlock,
			); err != nil {
				types.Log.Errorf("confirm task 스캔 실패: %v", err)
				continue
			}

			if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
				types.Log.Errorf("json decoding 실패: %v", err)
				continue
			}

			if receiptBlock.Valid {
				task.ReceiptBlock = uint64Ptr(uint64(receiptBlock.Int64))
			}
			if confirmationBlock.Valid {
				task.ConfirmationBlock = uint64Ptr(uint64(confirmationBlock.Int64))
			}

			tasks = append(tasks, task)
			taskIDs = append(taskIDs, task.Id)
		}
		rows.Close()

		if len(taskIDs) == 0 {
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		// status = 3 으로 업데이트
		placeholders := make([]string, len(taskIDs))
		args := make([]interface{}, len(taskIDs))
		for i, id := range taskIDs {
			placeholders[i] = "?"
			args[i] = id
		}
		updateQuery := fmt.Sprintf(`
			UPDATE %s.syncer_task
			SET task_status = ?
			WHERE syncer_task_id IN (%s)
		`, types.DB_NAME, strings.Join(placeholders, ","))

		argsWithStatus := append([]any{models.StatusWatching}, args...)
		if _, err := tx.ExecContext(ctx, updateQuery, argsWithStatus...); err != nil {
			types.Log.Errorf("confirm task status 업데이트 실패: %v", err)
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		if err := tx.Commit(); err != nil {
			types.Log.Errorf("confirm 트랜잭션 커밋 실패: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		for _, task := range tasks {
			confirmChan <- task
		}

		time.Sleep(2 * time.Second)
	}
}
