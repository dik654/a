package repository

import (
	"context"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"
)

func CreateTransactionRecordsTable(ctx context.Context, network, currency string) error {
	tableName := repository.BuildTableName(network, currency, "transaction_records")

	sql := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			tx_uuid VARCHAR(66) NOT NULL,
			user_uuid VARCHAR(64) NOT NULL,
			created_at DATETIME NOT NULL,
			tx_hash VARCHAR(100),
			type VARCHAR(32) NOT NULL,
			amount DECIMAL(65,18) DEFAULT 0,
			status VARCHAR(32) NOT NULL,
			reason TEXT,
			UNIQUE KEY uq_tx_uuid (tx_uuid),
			INDEX idx_user_uuid_id (user_uuid, id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`, tableName)

	_, err := types.DB.ExecContext(ctx, sql)
	return err
}
