package repository

import (
	"fmt"

	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/errs"
)

func GetUserUuidByDepositAddress(dbSvc database.DatabaseService, currency, depositAddress string) (string, error) {
	query := `
		SELECT user_uuid
		FROM user_wallet_address_info
		WHERE deposit_address = ? AND currency = ?
		`

	rows, err := dbSvc.GetDB().Query(query, depositAddress, currency)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("web_facade repository: query failed: %v", err))
	}
	defer rows.Close()

	userUuidSet := make(map[string]struct{})

	for rows.Next() {
		var userUuid string
		if err := rows.Scan(&userUuid); err != nil {
			return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("web_facade repository: scan failed: %v", err))
		}
		userUuidSet[userUuid] = struct{}{}
	}

	if err := rows.Err(); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("web_facade repository: rows iteration failed: %v", err))
	}

	if len(userUuidSet) == 0 {
		return "", nil // 존재하지 않음
	}

	if len(userUuidSet) > 1 {
		// 중복 user_uuid 존재 → 에러 리턴
		uuids := ""
		for uuid := range userUuidSet {
			uuids += uuid + ", "
		}
		return "", errs.Wrap(errs.ErrDBDuplicate, fmt.Errorf("web_facade repository: multiple user_uuid found for address=%s currency=%s : [%s]", depositAddress, currency, uuids))
	}

	// 정상 케이스: 유일한 user_uuid 리턴
	for uuid := range userUuidSet {
		return uuid, nil
	}

	// 이론상 절대 도달하지 않음
	return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("web_facade repository: unexpected logic error"))
}
