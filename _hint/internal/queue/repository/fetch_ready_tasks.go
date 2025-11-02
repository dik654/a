package repository

import (
	"context"
	"encoding/json"
	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
	"strings"
	"time"
)

func FetchReadyTasks(ctx context.Context, taskChan chan models.SyncerTask) {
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

		// syncer_task_id 포함하여 조회
		selectTaskQuery := fmt.Sprintf(`
			SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency
			FROM %s.syncer_task
			WHERE task_status = ?
			AND (reg_date IS NULL OR reg_date <= NOW())
			ORDER BY syncer_task_id ASC
			LIMIT 128
			FOR UPDATE;
		`, types.DB_NAME)

		rows, err := tx.QueryContext(ctx, selectTaskQuery, models.StatusReady)
		if err != nil {
			types.Log.Errorf("작업 감지 실패: %v", err)
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		var taskIDs []uint64
		var tasks []models.SyncerTask

		for rows.Next() {
			var task models.SyncerTask
			var txVariables string
			if err := rows.Scan(&task.Id, &task.TxType, &task.TxUuid, &task.TxMessage, &txVariables, &task.TxNetwork, &task.TxCurrency); err != nil {
				types.Log.Errorf("작업 스캔 실패: %v", err)
				continue
			}

			if err := json.Unmarshal([]byte(txVariables), &task.TxVariables); err != nil {
				types.Log.Errorf("JSON 디코딩 실패: %v", err)
				continue
			}

			taskIDs = append(taskIDs, task.Id)
			tasks = append(tasks, task)
		}
		rows.Close()

		if len(taskIDs) == 0 {
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		// ID 기반 상태 업데이트
		placeholders := make([]string, len(taskIDs))
		args := make([]interface{}, len(taskIDs))
		for i, id := range taskIDs {
			placeholders[i] = "?"
			args[i] = id
		}

		query := fmt.Sprintf(`
			UPDATE %s.syncer_task
			SET task_status = ?
			WHERE syncer_task_id IN (%s);
		`, types.DB_NAME, strings.Join(placeholders, ","))

		argsWithStatus := append([]interface{}{models.StatusPending}, args...)
		if _, err := tx.Exec(query, argsWithStatus...); err != nil {
			types.Log.Errorf("작업 상태 업데이트 실패: %v", err)
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		if err := tx.Commit(); err != nil {
			types.Log.Errorf("트랜잭션 커밋 실패: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		for _, task := range tasks {
			taskChan <- task
		}

		time.Sleep(2 * time.Second)
	}
}
