package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
	"strings"
)

// id 리스트로 일괄 큐 재삽입
func RequeueFailedTasksBatch(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return errors.New("no ids provided for requeue")
	}

	// id IN (?, ?, ...) 쿼리 구성
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	query := fmt.Sprintf(`
		SELECT id, tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables
		FROM syncer_failed_task
		WHERE id IN (%s)
	`, strings.Join(placeholders, ","))
	rows, err := types.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to query failed tasks: %w", err)
	}
	defer rows.Close()

	var (
		insertedIDs []uint64
	)
	for rows.Next() {
		var (
			task       models.SyncerFailedTask
			txVarsJSON []byte
		)
		if err := rows.Scan(&task.ID, &task.TxUuid, &task.TxNetwork, &task.TxCurrency, &task.TxType, &task.TxMessage, &txVarsJSON); err != nil {
			return fmt.Errorf("row scan error: %w", err)
		}
		if err := json.Unmarshal(txVarsJSON, &task.TxVariables); err != nil {
			return fmt.Errorf("unmarshal tx_variables failed (id=%d): %w", task.ID, err)
		}
		reencoded, err := json.Marshal(task.TxVariables)
		if err != nil {
			return fmt.Errorf("marshal tx_variables failed (id=%d): %w", task.ID, err)
		}
		// 큐에 삽입
		insertQuery := `
			INSERT INTO syncer_task (tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables)
			VALUES (?, ?, ?, ?, ?, ?)
		`
		_, err = types.DB.ExecContext(ctx, insertQuery, task.TxUuid, task.TxNetwork, task.TxCurrency, task.TxType, task.TxMessage, reencoded)
		if err != nil {
			return fmt.Errorf("insert to syncer_task failed (id=%d): %w", task.ID, err)
		}
		insertedIDs = append(insertedIDs, task.ID)
	}

	// 일괄 삭제
	if len(insertedIDs) > 0 {
		placeholders = make([]string, len(insertedIDs))
		args = make([]interface{}, len(insertedIDs))
		for i, id := range insertedIDs {
			placeholders[i] = "?"
			args[i] = id
		}
		deleteQuery := fmt.Sprintf(`DELETE FROM syncer_failed_task WHERE id IN (%s)`, strings.Join(placeholders, ","))
		_, err := types.DB.ExecContext(ctx, deleteQuery, args...)
		if err != nil {
			return fmt.Errorf("failed to delete from syncer_failed_task: %w", err)
		}
	}

	return nil
}
