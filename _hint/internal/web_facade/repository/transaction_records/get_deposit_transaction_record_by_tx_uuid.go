package repository

import (
	"context"
	"database/sql"
	"errors"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"
)

func GetDepositTransactionByTxUuid(
	ctx context.Context,
	network, currency, txUUID string,
) (*models.DepositTransactionRecord, string, error) {
	depositTable := repository.BuildTableName(network, currency, "deposit_transaction_records")
	transactionTable := repository.BuildTableName(network, currency, "transaction_records")

	query := fmt.Sprintf(`
		SELECT
			d.tx_uuid, d.created_at, d.transfer_id, d.from_address, d.to_address,
			d.requested_amount, d.executed_amount, d.company_fee, d.tx_fee,
			d.confirmed_at, d.confirmed_tx_hash, d.confirmed_tx_reason,
			d.trade_price,
			t.user_uuid
		FROM %s AS d
		LEFT JOIN %s AS t ON d.tx_uuid = t.tx_uuid
		WHERE d.tx_uuid = ?
	`, depositTable, transactionTable)

	row := types.DB.QueryRowContext(ctx, query, txUUID)

	var record models.DepositTransactionRecord
	var userUUID sql.NullString

	if err := row.Scan(
		&record.TxUUID,
		&record.CreatedAt,
		&record.TransferID,
		&record.FromAddress,
		&record.ToAddress,
		&record.RequestedAmount,
		&record.ExecutedAmount,
		&record.CompanyFee,
		&record.TxFee,
		&record.ConfirmedAt,
		&record.ConfirmedTxHash,
		&record.ConfirmedTxReason,
		&record.TradePrice,
		&userUUID,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", sql.ErrNoRows // ← 행 없음은 명시적으로 반환
		}
		return nil, "", fmt.Errorf("get deposit tx + user_uuid by tx_uuid failed: %w", err)
	}

	return &record, userUUID.String, nil
}
