package repository

import (
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
)

func InsertMsigTransactionQueue(tx *sql.Tx, record *models.MsigTransactionQueue) error {
	query := `
INSERT INTO msig_transaction_queue (
	user_uuid, tx_uuid, tx_type, network, currency, opposite_vasp, tx_id,
	from_address, to_address, requested_amount, trade_price,
	approval_status, high_value_withdrawal_reason
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
	approval_status = VALUES(approval_status),
	high_value_reason = VALUES(high_value_reason)
`
	_, err := tx.Exec(query,
		record.UserUUID,
		record.TxUUID,
		record.TxType,
		record.Network,
		record.Currency,
		record.OppositeVasp,
		record.TxID,
		record.FromAddress,
		record.ToAddress,
		record.RequestedAmount,
		record.TradePrice,
		record.ApprovalStatus,
		record.HighValueWithdrawalReason,
	)
	return err
}
