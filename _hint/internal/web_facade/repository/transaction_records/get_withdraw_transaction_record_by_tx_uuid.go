package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"
)

func GetWithdrawTransactionByTxUuid(
	ctx context.Context,
	network,
	currency,
	txUUID string,
) (*models.WithdrawTransactionRecord, string, error) {
	withdrawTable := repository.BuildTableName(network, currency, "withdraw_transaction_records")
	transactionTable := repository.BuildTableName(network, currency, "transaction_records")

	query := fmt.Sprintf(`
		SELECT
			w.tx_uuid, w.created_at, w.transfer_id, w.from_address, w.to_address,
			w.requested_amount, w.executed_amount, w.company_fee, w.tx_fee,
			w.proposed_at, w.proposed_tx_hash, w.proposed_tx_reason,
			w.confirmed_at, w.confirmed_tx_hash, w.confirmed_tx_reason,
			w.trade_price, w.high_value_reason,
			t.user_uuid
		FROM %s AS w
		LEFT JOIN %s AS t ON w.tx_uuid = t.tx_uuid
		WHERE w.tx_uuid = ?
	`, withdrawTable, transactionTable)

	row := types.DB.QueryRowContext(ctx, query, txUUID)

	var record models.WithdrawTransactionRecord
	var userUUID sql.NullString

	err := row.Scan(
		&record.TxUUID,
		&record.CreatedAt,
		&record.TransferID,
		&record.FromAddress,
		&record.ToAddress,
		&record.RequestedAmount,
		&record.ExecutedAmount,
		&record.CompanyFee,
		&record.TxFee,
		&record.ProposedAt,
		&record.ProposedTxHash,
		&record.ProposedTxReason,
		&record.ConfirmedAt,
		&record.ConfirmedTxHash,
		&record.ConfirmedTxReason,
		&record.TradePrice,
		&record.HighValueReason,
		&userUUID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", nil
		}
		return nil, "", fmt.Errorf("get withdraw tx + user_uuid by tx_uuid failed: %w", err)
	}

	return &record, userUUID.String, nil
}
