package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type VaspDepositRecord struct {
	CreatedAt          time.Time
	UpdatedAt          time.Time
	TransferID         string
	OriginatingVASP    string
	Network            string
	Currency           string
	FromAddress        string
	ToAddress          string
	Amount             decimal.Decimal
	TradeCurrency      string
	TradePrice         decimal.Decimal
	VerificationStatus string
	TransferStatus     string
	TxID               string
	Vout               string
	ReasonType         string
	ReasonMessage      string
}
