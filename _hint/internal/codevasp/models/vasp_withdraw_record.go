package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type VaspWithdrawRecord struct {
	CreatedAt          time.Time
	UpdatedAt          time.Time
	TransferID         string
	BeneficiaryVASP    string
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
