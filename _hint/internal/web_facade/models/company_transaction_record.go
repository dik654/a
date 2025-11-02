package models

import "time"

type CompanyTransactionRecord struct {
	ID     int64  `db:"id"` // auto increment index
	TxUUID string `db:"tx_uuid"`

	RequestedAt    time.Time `db:"requested_at"`
	TransferType   string    `db:"transfer_type"`   // 대분류
	TransferReason string    `db:"transfer_reason"` // 소분류

	FromAddress string `db:"from_address"`
	ToAddress   string `db:"to_address"`

	ExecutedAmount string `db:"executed_amount"` // DECIMAL 등 금액
	TxFee          string `db:"tx_fee"`

	ProposedAt       *time.Time `db:"proposed_at"` // nullable
	ProposedTxHash   *string    `db:"proposed_tx_hash"`
	ProposedTxReason *string    `db:"proposed_tx_reason"`

	ConfirmedAt       *time.Time `db:"confirmed_at"` // nullable
	ConfirmedTxHash   *string    `db:"confirmed_tx_hash"`
	ConfirmedTxReason *string    `db:"confirmed_tx_reason"`
}
