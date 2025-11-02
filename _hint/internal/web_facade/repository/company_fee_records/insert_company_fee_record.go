package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fmt"
)

func InsertCompanyFeeRecord(
	ctx context.Context,
	tx *sql.Tx,
	network,
	currency string,
	record *models.CompanyFeeRecord,
) error {
	tableName := repository.BuildTableName(network, currency, "company_fee_records")

	query := fmt.Sprintf(`
		INSERT INTO %s (
			tx_uuid, tx_type, company_fee, tx_fee
		) VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			tx_type = VALUES(tx_type),
			company_fee = VALUES(company_fee),
			tx_fee = VALUES(tx_fee)
	`, tableName)

	_, err := tx.ExecContext(
		ctx,
		query,
		record.TxUUID,
		record.TxType,
		record.CompanyFee.String(),
		record.TxFee.String(),
	)
	return err
}
