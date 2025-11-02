package repository

import (
	"database/sql"
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/errs"
	"fmt"
)

func UpsertVaspDepositRecord(tx *sql.Tx, info *models.VaspDepositRecord) error {
	query := `
	INSERT INTO vasp_deposit_records (
		created_at, updated_at,
		transfer_id, originating_vasp,
		network, currency,
		from_address, to_address,
		amount, trade_currency, trade_price,
		verification_status, transfer_status,
		tx_id, vout,
		reason_type, reason_message
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON DUPLICATE KEY UPDATE
		updated_at = VALUES(updated_at),
		trade_currency = VALUES(trade_currency),
		trade_price = VALUES(trade_price),
		verification_status = VALUES(verification_status),
		transfer_status = VALUES(transfer_status),
		tx_id = VALUES(tx_id),
		vout = VALUES(vout),
		reason_type = VALUES(reason_type),
		reason_message = VALUES(reason_message);
	`

	res, err := tx.Exec(query,
		info.CreatedAt,
		info.UpdatedAt,
		info.TransferID,
		info.OriginatingVASP,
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
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("UpsertVaspDepositRecord failed: %v", err))
	}

	n, _ := res.RowsAffected()
	fmt.Println("RowsAffected:", n)
	return nil
}
