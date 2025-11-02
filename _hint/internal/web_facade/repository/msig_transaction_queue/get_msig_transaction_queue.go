package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fmt"
)

func GetMsigTransactionQueueByTxUuid(
	ctx context.Context,
	tx *sql.Tx,
	txUUID string,
) (*models.MsigTransactionQueue, error) {
	query := `
		SELECT
			user_uuid,
			tx_uuid,
			transfer_id,
			created_at,
			network,
			currency,
			tx_type,
			opposite_vasp,
			tx_id,
			from_address,
			to_address,
			requested_amount,
			trade_price,
			approval_status,
			high_value_withdrawal_reason
		FROM msig_transaction_queue
		WHERE tx_uuid = ?
		LIMIT 1
	`

	var record models.MsigTransactionQueue
	err := tx.QueryRowContext(ctx, query, txUUID).Scan(
		&record.UserUUID,
		&record.TxUUID,
		&record.TransferId,
		&record.CreatedAt,
		&record.Network,
		&record.Currency,
		&record.TxType,
		&record.OppositeVasp,
		&record.TxID,
		&record.FromAddress,
		&record.ToAddress,
		&record.RequestedAmount,
		&record.TradePrice,
		&record.ApprovalStatus,
		&record.HighValueWithdrawalReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get msig_transaction_queue by tx_uuid failed: %w", err)
	}
	return &record, nil
}
