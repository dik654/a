package repository

import (
	"database/sql"
	"encoding/json"
	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
)

// LoadPendingTasks fetches Filecoin pending transactions from the DB
func LoadExtendedPendingTasks() ([]models.ExtendedSyncerTask, error) {
	query := fmt.Sprintf(`
		SELECT tx_type, tx_uuid, tx_message, tx_variables, receipt_block, confirmation_block
		FROM %s.syncer_task
		WHERE task_status = 1
	`, types.DB_NAME)

	rows, err := types.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.ExtendedSyncerTask

	for rows.Next() {
		var t models.ExtendedSyncerTask
		var txVarsStr string
		var receiptBlock sql.NullInt64
		var confirmationBlock sql.NullInt64

		// Scan 결과를 t에 채워 넣음
		err := rows.Scan(
			&t.TxType,
			&t.TxUuid,
			&t.TxMessage,
			&txVarsStr,
			&receiptBlock,
			&confirmationBlock,
		)
		if err != nil {
			return nil, err
		}

		// JSON → map
		err = json.Unmarshal([]byte(txVarsStr), &t.TxVariables)
		if err != nil {
			return nil, err
		}

		// nullable 처리
		if receiptBlock.Valid {
			v := uint64(receiptBlock.Int64)
			t.ReceiptBlock = &v
		}
		if confirmationBlock.Valid {
			v := uint64(confirmationBlock.Int64)
			t.ConfirmationBlock = &v
		}

		// 슬라이스에 추가
		tasks = append(tasks, t)
	}

	return tasks, nil
}
