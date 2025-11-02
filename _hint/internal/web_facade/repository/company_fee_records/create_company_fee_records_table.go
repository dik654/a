package repository

import (
	"database/sql"
	"fm-go-rpc/internal/web_facade/repository"
	"fmt"
)

func CreateCompanyFeeRecordsTable(tx *sql.Tx, network, currency string) error {
	tableName := repository.BuildTableName(network, currency, "company_fee_records")

	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			tx_uuid VARCHAR(64) NOT NULL UNIQUE,
			tx_type VARCHAR(32) NOT NULL,
			company_fee DECIMAL(36, 18) NOT NULL,
			tx_fee DECIMAL(36, 18) NOT NULL
		)
	`, tableName)

	_, err := tx.Exec(query)
	return err
}
