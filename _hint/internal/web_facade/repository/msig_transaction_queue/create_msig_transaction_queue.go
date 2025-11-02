package repository

import "fm-go-rpc/types"

func CreateMsigTransactionQueueTable() error {
	query := `
CREATE TABLE IF NOT EXISTS msig_transaction_queue (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	user_uuid VARCHAR(64) NOT NULL,
	tx_uuid VARCHAR(66) NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	network VARCHAR(32) NOT NULL,
	currency VARCHAR(32) NOT NULL,
	tx_type VARCHAR(32) NOT NULL,
	opposite_vasp VARCHAR(64),
	tx_id VARCHAR(128),
	from_address VARCHAR(64) NOT NULL,
	to_address VARCHAR(64) NOT NULL,
	requested_amount DECIMAL(65, 18) NOT NULL,
	trade_price DECIMAL(65, 18),
	approval_status VARCHAR(32),
	high_value_withdrawal_reason VARCHAR(255),
	UNIQUE KEY uq_tx_uuid (tx_uuid),
	INDEX idx_user_uuid (user_uuid)
);`
	_, err := types.DB.Exec(query)
	return err
}
