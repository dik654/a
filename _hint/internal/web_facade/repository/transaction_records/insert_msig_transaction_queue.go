package repository

import (
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
)

func InsertMsigTransactionQueue(tx *sql.Tx, item *models.MsigTransactionQueue) error {
	query := `
		INSERT INTO msig_transaction_queue (
			user_uuid, tx_uuid, transfer_id, created_at, network, currency, tx_type,
			opposite_vasp, tx_id, from_address, to_address,
			requested_amount, trade_price,
			approval_status, high_value_withdrawal_reason
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := tx.Exec(query,
		item.UserUUID,
		item.TxUUID,
		item.TransferId,
		item.CreatedAt,
		item.Network,
		item.Currency,
		item.TxType,
		item.OppositeVasp,
		item.TxID,
		item.FromAddress,
		item.ToAddress,
		item.RequestedAmount,
		item.TradePrice,
		item.ApprovalStatus,
		item.HighValueWithdrawalReason,
	)

	return err
}
