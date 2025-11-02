package repository

import (
	"context"
	"encoding/json"
	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
)

func RequeueAllFailedTasks(ctx context.Context) error {
	query := `
		SELECT id, tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables
		FROM syncer_failed_task
	`

	rows, err := types.DB.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to query all failed tasks: %w", err)
	}
	defer rows.Close()

	var insertedIDs []uint64

	for rows.Next() {
		var (
			task       models.SyncerFailedTask
			txVarsJSON []byte
		)
		if err := rows.Scan(&task.ID, &task.TxUuid, &task.TxNetwork, &task.TxCurrency, &task.TxType, &task.TxMessage, &txVarsJSON); err != nil {
			return fmt.Errorf("failed to scan row: %w", err)
		}

		if err := json.Unmarshal(txVarsJSON, &task.TxVariables); err != nil {
			return fmt.Errorf("unmarshal tx_variables (id=%d) failed: %w", task.ID, err)
		}

		txVarsReencoded, err := json.Marshal(task.TxVariables)
		if err != nil {
			return fmt.Errorf("marshal tx_variables (id=%d) failed: %w", task.ID, err)
		}

		insertQuery := `
			INSERT INTO syncer_task (tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables)
			VALUES (?, ?, ?, ?, ?, ?)`

		_, err = types.DB.ExecContext(ctx, insertQuery, task.TxUuid, task.TxNetwork, task.TxCurrency, task.TxType, task.TxMessage, txVarsReencoded)
		if err != nil {
			return fmt.Errorf("failed to insert into syncer_task (id=%d): %w", task.ID, err)
		}

		insertedIDs = append(insertedIDs, task.ID)
	}

	// 삭제
	for _, id := range insertedIDs {
		_, err := types.DB.Exec(`DELETE FROM syncer_failed_task WHERE id = ?`, id)
		if err != nil {
			return fmt.Errorf("failed to delete failed task (id=%d): %w", id, err)
		}
	}

	return nil
}
