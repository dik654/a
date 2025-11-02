package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type DepositTransactionRecord struct {
	TxUUID            string
	CreatedAt         time.Time
	TransferID        string
	FromAddress       string
	ToAddress         string
	RequestedAmount   decimal.Decimal
	ExecutedAmount    decimal.Decimal
	CompanyFee        decimal.Decimal
	TxFee             decimal.Decimal
	ConfirmedAt       time.Time
	ConfirmedTxHash   string
	ConfirmedTxReason string
	TradePrice        decimal.Decimal
}
