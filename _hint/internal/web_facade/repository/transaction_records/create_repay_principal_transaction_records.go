package repository

// import (
// 	"fm-go-rpc/internal/web_facade/repository"
// 	"fm-go-rpc/types"
// 	"fmt"
// )

// func CreateRepayPrincipalTransactionRecordsTable(network, currency string) error {
// 	tableName := repository.BuildTableName(network, currency, "repay_principal_transaction_records")
// 	sql := fmt.Sprintf(`
// CREATE TABLE IF NOT EXISTS %s (
// 	id BIGINT AUTO_INCREMENT PRIMARY KEY,
// 	tx_uuid VARCHAR(66) NOT NULL,
// 	from_address VARCHAR(64) NOT NULL,
// 	to_address VARCHAR(64) NOT NULL,
// 	requested_amount DECIMAL(65, 18) NOT NULL,
// 	executed_amount DECIMAL(65, 18) NOT NULL,
// 	company_fee DECIMAL(65, 18) NOT NULL,
// 	tx_fee DECIMAL(65, 18) NOT NULL,
// 	confirmed_at DATETIME,
// 	confirmed_tx_hash VARCHAR(66),
// 	confirmed_tx_reason TEXT,
// 	trade_price DECIMAL(65, 18),
// 	UNIQUE KEY uq_tx_uuid (tx_uuid),
// 	INDEX idx_from_address (from_address),
// 	INDEX idx_to_address (to_address)
// );`, tableName)

// 	_, err := types.DB.Exec(sql)
// 	return err
// }
