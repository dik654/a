package repository

import (
	"fm-go-rpc/internal/database"
	"fmt"
)

type UserRecord struct {
	UserUuid string
	Currency string
}

func GetCurrencyAndUserUuidByAddress(dbSvc database.DatabaseService, address string) (*UserRecord, error) {
	query := `
        SELECT currency, user_uuid
        FROM user_wallet_address_info
        WHERE deposit_address = ? OR repay_address = ? OR borrower_address = ?
    `

	rows, err := dbSvc.GetDB().Query(query, address, address, address)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	userUuidSet := make(map[string]string) // user_uuid -> currency

	for rows.Next() {
		var currency string
		var userUuid string
		if err := rows.Scan(&currency, &userUuid); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		userUuidSet[userUuid] = currency
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if len(userUuidSet) == 0 {
		return nil, nil // 아무 것도 없음
	}

	if len(userUuidSet) > 1 {
		uuids := ""
		for uuid := range userUuidSet {
			uuids += uuid + ", "
		}
		return nil, fmt.Errorf("address collision: multiple user_uuid found: %s", uuids)
	}

	// 유일한 결과 반환
	for uuid, currency := range userUuidSet {
		return &UserRecord{
			UserUuid: uuid,
			Currency: currency,
		}, nil
	}

	// 이론상 여기 올 일 없음
	return nil, fmt.Errorf("unexpected logic error")
}
