package repository

import (
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
)

func GetAllDepositVestingQueues() ([]*models.DepositVestingQueue, error) {
	query := `
	SELECT tx_uuid, network, currency, tx_type, unlock_at
	FROM deposit_vesting_queue
	`

	rows, err := types.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("get all vesting queues failed: %w", err)
	}
	defer rows.Close()

	var result []*models.DepositVestingQueue
	for rows.Next() {
		var record models.DepositVestingQueue
		if err := rows.Scan(
			&record.TxUUID,
			&record.UserUUID,
			&record.Network,
			&record.Currency,
			&record.TxType,
			&record.Amount,
			&record.UnlockAt,
		); err != nil {
			return nil, fmt.Errorf("scan vesting queue row failed: %w", err)
		}
		result = append(result, &record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return result, nil
}
