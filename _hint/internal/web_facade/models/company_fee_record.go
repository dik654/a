package models

import "github.com/shopspring/decimal"

type CompanyFeeRecord struct {
	TxUUID     string
	TxType     string
	CompanyFee decimal.Decimal
	TxFee      decimal.Decimal
}
