package repository

import (
	"database/sql"
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func GetVaspDepositRecordByTxID(txID string) (*models.VaspDepositRecord, error) {
	const q = `
SELECT
	created_at, updated_at,
	transfer_id,
	originating_vasp,   -- ★ alias로 맞춰준다
	network, currency,
	from_address, to_address,
	amount, trade_currency, trade_price,
	verification_status, transfer_status,
	tx_id, vout,
	reason_type, reason_message
FROM %s.vasp_deposit_records
WHERE tx_id = ?
LIMIT 1;
`
	query := fmt.Sprintf(q, types.DB_NAME)

	var r models.VaspDepositRecord
	err := types.DB.QueryRow(query, txID).Scan(
		&r.CreatedAt,
		&r.UpdatedAt,
		&r.TransferID,
		&r.OriginatingVASP, // alias로 채워짐
		&r.Network,
		&r.Currency,
		&r.FromAddress,
		&r.ToAddress,
		&r.Amount,
		&r.TradeCurrency,
		&r.TradePrice,
		&r.VerificationStatus,
		&r.TransferStatus,
		&r.TxID,
		&r.Vout,
		&r.ReasonType,
		&r.ReasonMessage,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("GetVaspDepositRecordByTxID failed: %v", err))
	}
	return &r, nil
}
