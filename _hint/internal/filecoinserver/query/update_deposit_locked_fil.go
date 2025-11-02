package query

import (
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/shopspring/decimal"
)

func UpdateDepositLockedFil() {
	types.Log.Infof("liquidity info locked fil update start")

	// 업데이트할 user_id 목록을 가져오기 위한 쿼리
	selectQuery := `
		SELECT lt.user_id
		FROM Liquidity_tx lt
		JOIN Liquidity_info li ON lt.user_id = li.user_id
		WHERE lt.type = 'deposit_success' 
		AND lt.locked_status = '1'
		AND DATE(lt.reg_date) <= DATE(NOW() - INTERVAL 180 DAY)
		FOR UPDATE
	`
	rows, err := types.DB.Query(selectQuery)
	if err != nil {
		types.Log.Errorf("Failed to select rows for update: %v", err)
		return
	}
	defer rows.Close()

	// 업데이트할 user_id 목록 저장
	var userIDs []int64
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			types.JsonLog.Errorf("Failed to scan row: %v", err)
			continue
		}
		userIDs = append(userIDs, userID)
	}

	// 각 user_id에 대해 독립적인 트랜잭션을 수행하여 업데이트 처리
	for _, userID := range userIDs {
		func() {
			tx, err := types.DB.Begin()
			if err != nil {
				types.JsonLog.Errorf("Failed to begin transaction for user_id %d: %v", userID, err)
				return
			}
			defer func() {
				if err != nil {
					tx.Rollback()
					types.JsonLog.Errorf("Transaction rollback for user_id %d: %v", userID, err)
				} else {
					tx.Commit()
				}
			}()

			// 업데이트에 필요한 데이터 조회
			var filAmount, enableFil, lockedFil decimal.Decimal
			err = tx.QueryRow(`
				SELECT lt.fil_amount, li.enable_fil, li.locked_fil
				FROM Liquidity_tx lt
				JOIN Liquidity_info li ON lt.user_id = li.user_id
				WHERE lt.user_id = ? AND lt.locked_status = '1' AND lt.type = 'deposit_success'
			`, userID).Scan(&filAmount, &enableFil, &lockedFil)
			if err != nil {
				types.JsonLog.Errorf("Failed to retrieve data for user_id %d: %v", userID, err)
				return
			}

			// `locked_fil`에서 `fil_amount`를 빼고, `enable_fil`에 `fil_amount`를 더하는 연산 수행
			newEnableFil := enableFil.Add(filAmount)
			newLockedFil := lockedFil.Sub(filAmount)

			// Liquidity_info 및 Liquidity_tx 테이블 업데이트
			_, err = tx.Exec(`
				UPDATE Liquidity_info li, Liquidity_tx lt
				SET li.enable_fil = ?, li.locked_fil = ?, lt.locked_status = '0'
				WHERE li.user_id = ? AND lt.user_id = ?
			`, newEnableFil, newLockedFil, userID, userID)
			if err != nil {
				types.JsonLog.Errorf("Failed to update Liquidity_info and Liquidity_tx for user_id %d: %v", userID, err)
				return
			}
		}()
	}

	types.Log.Infof("UpdateDepositLockedFil completed")
}
