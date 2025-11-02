package models

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

type FullTransaction struct {
	// Main transaction record (transaction_records)
	TxUUID            string
	UserUUID          string
	CreatedAt         time.Time
	TransferID        string
	TxType            string
	Status            string
	FromAddress       string
	ToAddress         string
	RequestedAmount   decimal.Decimal
	ExecutedAmount    decimal.Decimal
	BorrowBuffer      sql.NullFloat64
	CompanyFee        sql.NullFloat64
	TxFee             sql.NullFloat64
	ProposedAt        sql.NullTime
	ProposedTxHash    sql.NullString
	ProposedTxReason  sql.NullString
	ConfirmedAt       time.Time
	ConfirmedTxHash   string
	ConfirmedTxReason string
	HighValueReason   sql.NullString
	Reason            sql.NullString
	TradePrice        sql.NullFloat64
}
