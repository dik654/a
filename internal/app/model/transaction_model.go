package model

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// TransactionRecord는 트랜잭션 레코드를 나타냅니다.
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

// DepositTransactionRecord는 입금 트랜잭션 레코드를 나타냅니다.
type DepositTransactionRecord struct {
	TxUUID            string
	CreatedAt         time.Time
	TransferID        string
	FromAddress       string
	ToAddress         string
	RequestedAmount   decimal.Decimal
	ExecutedAmount    decimal.Decimal
	CompanyFee        decimal.Decimal
	TxFee             decimal.Decimal
	ConfirmedAt       sql.NullTime
	ConfirmedTxHash   sql.NullString
	ConfirmedTxReason sql.NullString
	TradePrice        decimal.Decimal
}
