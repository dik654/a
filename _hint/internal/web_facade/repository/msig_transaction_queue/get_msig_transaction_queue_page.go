package repository

import (
	"context"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
	"strconv"
)

func GetMsigTransactionQueuePage(ctx context.Context, network, currency, txType, limitStr, offsetStr string) ([]models.MsigTransactionQueue, error) {
	// string → int 변환
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		return nil, fmt.Errorf("invalid limit: %v", err)
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		return nil, fmt.Errorf("invalid offset: %v", err)
	}

	query := `
		SELECT
			user_uuid, tx_uuid, transfer_id, created_at, network, currency, tx_type,
			opposite_vasp, tx_id, from_address, to_address,
			requested_amount, trade_price,
			approval_status, high_value_withdrawal_reason
		FROM msig_transaction_queue
		WHERE network = ? AND currency = ? AND tx_type =?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := types.DB.QueryContext(ctx, query, network, currency, txType, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.MsigTransactionQueue

	for rows.Next() {
		var item models.MsigTransactionQueue
		err := rows.Scan(
			&item.UserUUID,
			&item.TxUUID,
			&item.TransferId,
			&item.CreatedAt,
			&item.Network,
			&item.Currency,
			&item.TxType,
			&item.OppositeVasp,
			&item.TxID,
			&item.FromAddress,
			&item.ToAddress,
			&item.RequestedAmount,
			&item.TradePrice,
			&item.ApprovalStatus,
			&item.HighValueWithdrawalReason,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}

	return result, nil
}
