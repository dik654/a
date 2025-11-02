package models

import "database/sql"

type UserKmsKeyIdInfo struct {
	UserUuid string
	Network  string

	DepositKeyID          sql.NullString
	DepositKeyIDCreatedAt sql.NullTime
	DepositKeyIDUpdatedAt sql.NullTime

	RepayKeyID          sql.NullString
	RepayKeyIDCreatedAt sql.NullTime
	RepayKeyIDUpdatedAt sql.NullTime
}
