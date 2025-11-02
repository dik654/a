package processor

// import (
// 	"fmt"

// 	"fm-go-rpc/types"

// 	"github.com/shopspring/decimal"
// )

// func CheckLpLockedToEnable() {
// 	types.Log.Infof("liquidity info locked fil update start")

// 	tx, err := types.DB.Begin()
// 	if err != nil {
// 		types.JsonLog.Errorf("Failed to begin transaction for update deposit locked fil: %v", err)
// 		return
// 	}
// 	defer func() {
// 		if err != nil {
// 			tx.Rollback()
// 			types.JsonLog.Errorf("Transaction rollback for update deposit locked fil: %v", err)
// 		} else {
// 			tx.Commit()
// 		}
// 	}()

// 	// 업데이트에 필요한 데이터 조회
// 	var uuid string
// 	var filAmount, enableFil, lockedFil decimal.Decimal
// 	query := fmt.Sprintf(`
// 				SELECT lt.uuid, lt.fil_amount, li.enable_fil, li.locked_fil
// 				FROM %s.liquidity_tx lt
// 				JOIN %s.liquidity_info li ON lt.uuid = li.uuid
// 				WHERE lt.locked_status = '1' AND lt.type = 'deposit_success' AND DATE(lt.reg_date) <= DATE(NOW() - INTERVAL 180 DAY)
// 			`, types.DB_NAME, types.LEDGER_DB_NAME)
// 	err = tx.QueryRow(query).Scan(&uuid, &filAmount, &enableFil, &lockedFil)
// 	if err != nil {
// 		types.JsonLog.Errorf("Failed to retrieve data for uuid %s: %v", uuid, err)
// 		return
// 	}

// 	// `locked_fil`에서 `fil_amount`를 빼고, `enable_fil`에 `fil_amount`를 더하는 연산 수행
// 	newEnableFil := enableFil.Add(filAmount)
// 	newLockedFil := lockedFil.Sub(filAmount)

// 	// Liquidity_info 및 Liquidity_tx 테이블 업데이트
// 	query = fmt.Sprintf(`
// 				UPDATE %s.liquidity_info li, %s.liquidity_tx lt
// 				SET li.enable_fil = ?, li.locked_fil = ?, lt.locked_status = '0'
// 				WHERE li.uuid = ? AND lt.uuid = ?
// 			`, types.LEDGER_DB_NAME, types.DB_NAME)
// 	_, err = tx.Exec(query, newEnableFil, newLockedFil, uuid, uuid)
// 	if err != nil {
// 		types.JsonLog.Errorf("Failed to update Liquidity_info and Liquidity_tx for uuid %s: %v", uuid, err)
// 		return
// 	}

// 	types.Log.Infof("UpdateDepositLockedFil completed")
// }
