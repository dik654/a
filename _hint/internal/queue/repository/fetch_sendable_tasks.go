// internal/queue/repository/fetch_sender.go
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

func FetchSendableTasks(ctx context.Context, out chan<- models.SyncerTask) {
	for {
		tx, err := types.DB.Begin()
		if err != nil {
			types.JsonLog.Errorf("begin failed: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		// 아직 tx_message가 없는 status=0만 선점
		q := fmt.Sprintf(`
            SELECT syncer_task_id, tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency
            FROM %s.syncer_task
            WHERE task_status = 0
              AND tx_message IS NULL
              AND (reg_date IS NULL OR reg_date <= NOW())
            ORDER BY syncer_task_id ASC
            LIMIT 128
            FOR UPDATE
        `, types.DB_NAME)

		rows, err := tx.QueryContext(ctx, q)
		if err != nil {
			types.JsonLog.Errorf("fetch sendable failed: %v", err)
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		var ids []uint64
		var tasks []models.SyncerTask

		for rows.Next() {
			var t models.SyncerTask
			var txVars string
			if err := rows.Scan(&t.Id, &t.TxType, &t.TxUuid, &t.TxMessage, &txVars, &t.TxNetwork, &t.TxCurrency); err != nil {
				types.JsonLog.Errorf("scan failed: %v", err)
				continue
			}
			if err := json.Unmarshal([]byte(txVars), &t.TxVariables); err != nil {
				types.JsonLog.Errorf("tx_vars json decode failed: %v", err)
				continue
			}
			ids = append(ids, t.Id)
			tasks = append(tasks, t)
		}
		rows.Close()

		if len(ids) == 0 {
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		// 선점 표시: task_status = 10(SENDING)
		ph := make([]string, len(ids))
		args := make([]any, len(ids))
		for i, id := range ids {
			ph[i] = "?"
			args[i] = id
		}
		uq := fmt.Sprintf(`
            UPDATE %s.syncer_task
            SET task_status = 10, updated_at = NOW()
            WHERE syncer_task_id IN (%s)
        `, types.DB_NAME, strings.Join(ph, ","))
		if _, err := tx.ExecContext(ctx, uq, args...); err != nil {
			types.JsonLog.Errorf("mark sending failed: %v", err)
			tx.Rollback()
			time.Sleep(2 * time.Second)
			continue
		}

		if err := tx.Commit(); err != nil {
			types.JsonLog.Errorf("commit failed: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		for _, t := range tasks {
			out <- t
		}

		time.Sleep(500 * time.Millisecond)
	}
}
