// internal/model/deposit_info.go
package models

import "github.com/shopspring/decimal"

type UserDepositInfo struct {
	UserUUID                string
	Network                 string
	Currency                string
	UserTotalBalance        decimal.Decimal
	UserLockedDeposit       decimal.Decimal
	UserWithdrawableBalance decimal.Decimal
}
