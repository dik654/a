package models

import (
	"github.com/shopspring/decimal"
)

type TotalDepositInfo struct {
	Network             string
	Currency            string
	TotalBalance        decimal.Decimal
	LockedDeposit       decimal.Decimal
	WithdrawableBalance decimal.Decimal
}
