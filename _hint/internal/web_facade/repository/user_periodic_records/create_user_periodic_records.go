package repository

import (
	"context"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"
)

func CreateUserPeriodicRecordsTable(ctx context.Context, network, currency string) error {
	tableName := repository.BuildTableName(network, currency, "user_periodic_records")
	sql := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			user_uuid VARCHAR(64) NOT NULL,
			created_at DATETIME NOT NULL,
			periodic_rewards DECIMAL(65, 18) NOT NULL DEFAULT 0,
			UNIQUE KEY uq_user_network_currency (user_uuid),
			INDEX idx_user_uuid (user_uuid)
		);
	`, tableName)

	_, err := types.DB.ExecContext(ctx, sql)
	return err
}
