package repository

import (
	"database/sql"
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func GetVaspWithdrawRecordByTxID(txID string) (*models.VaspWithdrawRecord, error) {
	query := `
SELECT
	created_at, updated_at,
	transfer_id, beneficiary_vasp,
	network, currency,
	from_address, to_address,
	amount, trade_currency, trade_price,
	verification_status, transfer_status,
	tx_id, vout,
	reason_type, reason_message
FROM vasp_withdraw_records
WHERE tx_id = ?
LIMIT 1;
`

	var record models.VaspWithdrawRecord
	err := types.DB.QueryRow(query, txID).Scan(
		&record.CreatedAt,
		&record.UpdatedAt,
		&record.TransferID,
		&record.BeneficiaryVASP,
		&record.Network,
		&record.Currency,
		&record.FromAddress,
		&record.ToAddress,
		&record.Amount,
		&record.TradeCurrency,
		&record.TradePrice,
		&record.VerificationStatus,
		&record.TransferStatus,
		&record.TxID,
		&record.Vout,
		&record.ReasonType,
		&record.ReasonMessage,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // not found
		}
		fmt.Println(err)
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("GetVaspWithdrawRecordByTxID failed: %v", err))
	}
	return &record, nil
}
