package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fm-go-rpc/internal/queue/models"
	"fmt"
)

func InsertFailedTask(ctx context.Context, tx *sql.Tx, task models.SyncerTask, reason string) error {
	query := `
		INSERT INTO syncer_failed_task (tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables, reason)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	txVarsJSON, err := json.Marshal(task.TxVariables)
	if err != nil {
		return fmt.Errorf("marshal tx_variables: %v", err)
	}

	_, err = tx.ExecContext(ctx, query,
		task.TxUuid,
		task.TxNetwork,
		task.TxCurrency,
		task.TxType,
		task.TxMessage,
		txVarsJSON,
		reason,
	)
	if err != nil {
		return fmt.Errorf("insert failed task: %v", err)
	}
	return nil
}
