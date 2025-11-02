package models

import "database/sql"

type UserWalletAddressInfo struct {
	UserUuid string
	Network  string
	Currency string

	DepositAddress   sql.NullString
	DepositCreatedAt sql.NullTime
	DepositUpdatedAt sql.NullTime

	RepayAddress   sql.NullString
	RepayCreatedAt sql.NullTime
	RepayUpdatedAt sql.NullTime

	BorrowerAddress   sql.NullString
	BorrowerCreatedAt sql.NullTime
	BorrowerUpdatedAt sql.NullTime
}
