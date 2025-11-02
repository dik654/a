package models

import "github.com/shopspring/decimal"

type TotalCompanyBalanceInfo struct {
	ID                int64           `json:"id"`
	Network           string          `json:"network"`
	Currency          string          `json:"currency"`
	TotalCompanyFee   decimal.Decimal `json:"total_company_fee"`
	TotalTxFee        decimal.Decimal `json:"total_tx_fee"`
	TotalProfit       decimal.Decimal `json:"total_profit"`
	TotalWithdrawable decimal.Decimal `json:"total_withdrawable"`
	TotalWithdrawn    decimal.Decimal `json:"total_withdrawn"`
}
