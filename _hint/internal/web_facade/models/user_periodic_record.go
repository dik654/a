package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type UserPeriodicRecord struct {
	UserUUID        string
	CreatedAt       time.Time
	PeriodicRewards decimal.Decimal
}
