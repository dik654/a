package models

import (
	"database/sql"

	"github.com/shopspring/decimal"
)

// CREATE TABLE company_fee_info (
//     id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
//     currency VARCHAR(20) NOT NULL,

//     current_deposit_fee DECIMAL(36, 18) NOT NULL,
//     current_borrow_fee DECIMAL(36, 18) NOT NULL,
//     current_withdraw_fee DECIMAL(36, 18) NOT NULL,
//     current_repay_fee DECIMAL(36, 18) NOT NULL,

//     start_at DATETIME NULL,

//     future_deposit_fee VARCHAR(64) DEFAULT NULL,
//     future_borrow_fee VARCHAR(64) DEFAULT NULL,
//     future_withdraw_fee VARCHAR(64) DEFAULT NULL,
//     future_repay_fee VARCHAR(64) DEFAULT NULL,

//     created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
//     updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
// ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

type CompanyFeeInfo struct {
	ID                 int64
	Currency           string
	CurrentDepositFee  decimal.Decimal
	CurrentBorrowFee   decimal.Decimal
	CurrentWithdrawFee decimal.Decimal
	CurrentRepayFee    decimal.Decimal
	StartAt            sql.NullTime
	FutureDepositFee   sql.NullString
	FutureBorrowFee    sql.NullString
	FutureWithdrawFee  sql.NullString
	FutureRepayFee     sql.NullString
}
