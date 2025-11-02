package repository

import (
	"context"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"
)

func CreateCompanyFeeRecordsTable(ctx context.Context, network, currency string) error {
	tableName := repository.BuildTableName(network, currency, "company_fee_records")
	sql := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			tx_uuid VARCHAR(66) NOT NULL,
			tx_type VARCHAR(25) NOT NULL,
			company_fee DECIMAL(65, 18) NOT NULL,
			tx_fee DECIMAL(65, 18) NOT NULL,
			UNIQUE KEY uq_tx_uuid (tx_uuid)
		);
	`, tableName)
	_, err := types.DB.ExecContext(ctx, sql)
	return err
}
