package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
)

func FetchUnfinalizedForHydration(ctx context.Context, limit int) ([]models.ExtendedSyncerTask, error) {
	if limit <= 0 {
		limit = 10000
	}

	q := fmt.Sprintf(`
		SELECT
			syncer_task_id,
			tx_type,
			tx_uuid,
			tx_message,
			tx_variables,
			tx_network,
			tx_currency,
			receipt_block,
			confirmation_block,
			task_status
		FROM %s.syncer_task
		WHERE task_status IN (?, ?)
		  AND confirmation_block IS NOT NULL
		ORDER BY syncer_task_id ASC
		LIMIT %d
	`, types.DB_NAME, limit)

	rows, err := types.DB.QueryContext(ctx, q, models.StatusWaitConfirm, models.StatusWatching)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.ExtendedSyncerTask, 0, limit)

	for rows.Next() {
		var (
			t                 models.ExtendedSyncerTask
			txVars            string
			receiptBlock      sql.NullInt64
			confirmationBlock sql.NullInt64
			taskStatus        int
		)

		if err := rows.Scan(
			&t.Id,
			&t.TxType,
			&t.TxUuid,
			&t.TxMessage,
			&txVars,
			&t.TxNetwork,
			&t.TxCurrency,
			&receiptBlock,
			&confirmationBlock,
			&taskStatus,
		); err != nil {
			return nil, err
		}

		if err := json.Unmarshal([]byte(txVars), &t.TxVariables); err != nil {
			return nil, err
		}

		if receiptBlock.Valid {
			v := uint64(receiptBlock.Int64)
			t.ReceiptBlock = &v
		}
		if confirmationBlock.Valid {
			v := uint64(confirmationBlock.Int64)
			t.ConfirmationBlock = &v
		}

		t.TaskStatus = taskStatus
		out = append(out, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
