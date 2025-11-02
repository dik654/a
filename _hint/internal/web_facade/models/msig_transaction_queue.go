package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type MsigTransactionQueue struct {
	UserUUID                  string
	TxUUID                    string
	TransferId                string
	CreatedAt                 time.Time
	Network                   string
	Currency                  string
	TxType                    string
	OppositeVasp              string
	TxID                      string
	FromAddress               string
	ToAddress                 string
	RequestedAmount           decimal.Decimal
	TradePrice                decimal.Decimal
	ApprovalStatus            string
	HighValueWithdrawalReason string
}
