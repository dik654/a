package repository

import (
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func UpsertVaspWithdrawRecord(info *models.VaspWithdrawRecord) error {
	query := `
INSERT INTO vasp_withdraw_records (
	created_at, updated_at,
	transfer_id, beneficiary_vasp,
	network, currency,
	from_address, to_address,
	amount, trade_currency, trade_price,
	verification_status, transfer_status,
	tx_id, vout,
	reason_type, reason_message
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
	updated_at = VALUES(updated_at),
	beneficiary_vasp = VALUES(beneficiary_vasp),
	network = VALUES(network),
	currency = VALUES(currency),
	from_address = VALUES(from_address),
	to_address = VALUES(to_address),
	amount = VALUES(amount),
	trade_currency = VALUES(trade_currency),
	trade_price = VALUES(trade_price),
	verification_status = VALUES(verification_status),
	transfer_status = VALUES(transfer_status),
	tx_id = VALUES(tx_id),
	vout = VALUES(vout),
	reason_type = VALUES(reason_type),
	reason_message = VALUES(reason_message);
`

	_, err := types.DB.Exec(query,
		info.CreatedAt,
		info.UpdatedAt,
		info.TransferID,
		info.BeneficiaryVASP,
		info.Network,
		info.Currency,
		info.FromAddress,
		info.ToAddress,
		info.Amount,
		info.TradeCurrency,
		info.TradePrice,
		info.VerificationStatus,
		info.TransferStatus,
		info.TxID,
		info.Vout,
		info.ReasonType,
		info.ReasonMessage,
	)

	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("UpsertVaspWithdrawRecord failed: %v", err))
	}
	return nil
}
