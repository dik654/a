package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type DepositVestingQueue struct {
	CreatedAt time.Time
	TxUUID    string
	UserUUID  string
	Network   string
	Currency  string
	TxType    string
	Amount    decimal.Decimal
	UnlockAt  time.Time // DATE형으로 매핑
}
