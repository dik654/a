package repository

// import (
// 	"fmt"

// 	"fm-go-rpc/types"

// 	"github.com/shopspring/decimal"
// )

// func UpdateDepositLockedFil() {
// 	//TODO syncer로 처리할 수 있도록 변경

// 	types.Log.Infof("liquidity info locked fil update start")

// 	// // 업데이트할 user_id 목록을 가져오기 위한 쿼리
// 	// selectQuery := fmt.Sprintf(`
// 	// 	SELECT lt.uuid
// 	// 	FROM %s.liquidity_tx lt
// 	// 	JOIN %s.liquidity_info li ON lt.uuid = li.uuid
// 	// 	WHERE lt.type = 'deposit_success'
// 	// 	AND lt.locked_status = '1'
// 	// 	AND DATE(lt.reg_date) <= DATE(NOW() - INTERVAL 1 SECOND)
// 	// 	FOR UPDATE
// 	// `, types.DB_NAME, types.LEDGER_DB_NAME)
// 	// rows, err := types.DB.Query(selectQuery)
// 	// if err != nil {
// 	// 	types.Log.Errorf("Failed to select rows for update: %v", err)
// 	// 	return
// 	// }
// 	// defer rows.Close()

// 	// // 업데이트할 user_id 목록 저장
// 	// var uuids []string
// 	// for rows.Next() {
// 	// 	var uuid string
// 	// 	if err := rows.Scan(&uuid); err != nil {
// 	// 		types.JsonLog.Errorf("Failed to scan row: %v", err)
// 	// 		continue
// 	// 	}
// 	// 	uuids = append(uuids, uuid)
// 	// }

// 	// // 각 user_id에 대해 독립적인 트랜잭션을 수행하여 업데이트 처리
// 	// for _, uuid := range uuids {
// 	func() {
// 		tx, err := types.DB.Begin()
// 		if err != nil {
// 			types.JsonLog.Errorf("Failed to begin transaction for update deposit locked fil: %v", err)
// 			return
// 		}
// 		defer func() {
// 			if err != nil {
// 				tx.Rollback()
// 				types.JsonLog.Errorf("Transaction rollback for update deposit locked fil: %v", err)
// 			} else {
// 				tx.Commit()
// 			}
// 		}()

// 		// 업데이트에 필요한 데이터 조회
// 		var uuid string
// 		var filAmount, enableFil, lockedFil decimal.Decimal
// 		query := fmt.Sprintf(`
// 				SELECT lt.uuid, lt.fil_amount, li.enable_fil, li.locked_fil
// 				FROM %s.liquidity_tx lt
// 				JOIN %s.liquidity_info li ON lt.uuid = li.uuid
// 				WHERE lt.locked_status = '1' AND lt.type = 'deposit_success' AND DATE(lt.reg_date) <= DATE(NOW() - INTERVAL 180 DAY)
// 			`, types.DB_NAME, types.LEDGER_DB_NAME)
// 		err = tx.QueryRow(query).Scan(&uuid, &filAmount, &enableFil, &lockedFil)
// 		if err != nil {
// 			types.JsonLog.Errorf("Failed to retrieve data for uuid %s: %v", uuid, err)
// 			return
// 		}

// 		// `locked_fil`에서 `fil_amount`를 빼고, `enable_fil`에 `fil_amount`를 더하는 연산 수행
// 		newEnableFil := enableFil.Add(filAmount)
// 		newLockedFil := lockedFil.Sub(filAmount)

// 		// Liquidity_info 및 Liquidity_tx 테이블 업데이트
// 		query = fmt.Sprintf(`
// 				UPDATE %s.liquidity_info li, %s.liquidity_tx lt
// 				SET li.enable_fil = ?, li.locked_fil = ?, lt.locked_status = '0'
// 				WHERE li.uuid = ? AND lt.uuid = ?
// 			`, types.LEDGER_DB_NAME, types.DB_NAME)
// 		_, err = tx.Exec(query, newEnableFil, newLockedFil, uuid, uuid)
// 		if err != nil {
// 			types.JsonLog.Errorf("Failed to update Liquidity_info and Liquidity_tx for uuid %s: %v", uuid, err)
// 			return
// 		}
// 	}()
// 	// }

// 	types.Log.Infof("UpdateDepositLockedFil completed")
// }
