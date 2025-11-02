package repository

import (
	"fm-go-rpc/types"
)

func CreateMsigTransactionQueueTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS msig_transaction_queue (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		user_uuid VARCHAR(64) NOT NULL,
		tx_uuid VARCHAR(66) NOT NULL,
		created_at DATETIME NOT NULL,
		tx_type VARCHAR(16) NOT NULL,
		beneficiary_vasp VARCHAR(64),
		from_address VARCHAR(64) NOT NULL,
		to_address VARCHAR(64) NOT NULL,
		requested_amount DECIMAL(65, 18) NOT NULL,
		trade_price DECIMAL(65, 18),
		approval_status VARCHAR(16),
		high_value_withdrawal_reason VARCHAR(100),
		UNIQUE KEY uq_tx_uuid (tx_uuid),
		INDEX idx_user_uuid (user_uuid)
	);`

	_, err := types.DB.Exec(sql)
	return err
}
