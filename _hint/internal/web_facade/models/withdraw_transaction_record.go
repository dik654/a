package models

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

type WithdrawTransactionRecord struct {
	TxUUID            string
	CreatedAt         time.Time
	TransferID        string
	FromAddress       string
	ToAddress         string
	RequestedAmount   decimal.Decimal
	ExecutedAmount    decimal.Decimal
	CompanyFee        decimal.Decimal
	TxFee             decimal.Decimal
	ProposedAt        sql.NullTime
	ProposedTxHash    sql.NullString
	ProposedTxReason  sql.NullString
	ConfirmedAt       sql.NullTime
	ConfirmedTxHash   sql.NullString
	ConfirmedTxReason sql.NullString
	TradePrice        decimal.Decimal
	HighValueReason   string
}
