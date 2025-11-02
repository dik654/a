package repository

// import (
// 	"fm-go-rpc/internal/web_facade/repository"
// 	"fm-go-rpc/types"
// 	"fmt"
// )

// func CreateBorrowTransactionRecordsTable(network, currency string) error {
// 	tableName := repository.BuildTableName(network, currency, "borrow_transaction_records")
// 	sql := fmt.Sprintf(`
// CREATE TABLE IF NOT EXISTS %s (
// 	id BIGINT AUTO_INCREMENT PRIMARY KEY,
// 	tx_uuid VARCHAR(66) NOT NULL,
// 	created_at DATETIME NOT NULL,
// 	from_address VARCHAR(64) NOT NULL,
// 	to_address VARCHAR(64) NOT NULL,
// 	requested_amount DECIMAL(65, 18) NOT NULL,
// 	executed_amount DECIMAL(65, 18) NOT NULL,
// 	borrow_buffer DECIMAL(65, 18) NOT NULL,
// 	company_fee DECIMAL(65, 18) NOT NULL,
// 	tx_fee DECIMAL(65, 18) NOT NULL,
// 	proposed_at DATETIME,
// 	proposed_tx_hash VARCHAR(66),
// 	proposed_tx_reason TEXT,
// 	confirmed_at DATETIME,
// 	confirmed_tx_hash VARCHAR(66),
// 	confirmed_tx_reason TEXT,
// 	trade_price DECIMAL(65, 18),
// 	high_value_reason VARCHAR(100),
// 	UNIQUE KEY uq_tx_uuid (tx_uuid),
// 	INDEX idx_user_to (to_address),
// 	INDEX idx_user_from (from_address)
// );`, tableName)

// 	_, err := types.DB.Exec(sql)
// 	return err
// }
