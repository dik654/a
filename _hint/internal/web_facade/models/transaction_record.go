package models

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

type TransactionRecord struct {
	TxUUID    string
	UserUUID  string
	CreatedAt time.Time
	TxHash    string
	Type      string
	Amount    decimal.Decimal
	Status    string
	Reason    sql.NullString
}
