package processor

// import (
// 	"fmt"

// 	"fm-go-rpc/types"
// )

// func CheckBpPayInterest() {
// 	types.Log.Infof("borrower pay interest check start")

// 	// 업데이트할 borrow_info_id 목록을 가져오기 위한 쿼리
// 	selectQuery := fmt.Sprintf(`
// 		SELECT borrow_info_id
// 		FROM %s.borrow_info
// 		WHERE weekly_interest_check = '0'
// 		AND credit_level BETWEEN 0 AND 3
// 		FOR UPDATE
// 	`, types.LEDGER_DB_NAME)
// 	rows, err := types.DB.Query(selectQuery)
// 	if err != nil {
// 		types.JsonLog.Errorf("Failed to select rows for update: %v", err)
// 		return
// 	}
// 	defer rows.Close()

// 	// 업데이트할 borrow_info_id 목록 저장
// 	var borrowInfoIDs []int64
// 	for rows.Next() {
// 		var borrowInfoID int64
// 		if err := rows.Scan(&borrowInfoID); err != nil {
// 			types.JsonLog.Errorf("Failed to scan row: %v", err)
// 			continue
// 		}
// 		borrowInfoIDs = append(borrowInfoIDs, borrowInfoID)
// 	}

// 	// 각 borrow_info_id에 대해 독립적인 트랜잭션을 수행하여 업데이트 처리
// 	for _, borrowInfoID := range borrowInfoIDs {
// 		var weeklyInterestCheck string

// 		// `weekly_interest_check` 값을 가져옴
// 		query := fmt.Sprintf(`
// 				SELECT weekly_interest_check
// 				FROM %s.borrow_info
// 				WHERE borrow_info_id = ?`, types.LEDGER_DB_NAME)
// 		err := types.DB.QueryRow(query, borrowInfoID).Scan(&weeklyInterestCheck)
// 		if err != nil {
// 			types.JsonLog.Errorf("failed to retrieve weekly_interest_check for borrow_info_id %d: %v", borrowInfoID, err)
// 			return
// 		}

// 		if weeklyInterestCheck == "0" {
// 			// weekly_interest_check가 0이면 credit_level을 1 증가
// 			updateQuery := fmt.Sprintf(`
// 					UPDATE %s.borrow_info
// 					SET credit_level = credit_level + 1
// 					WHERE borrow_info_id = ?`, types.LEDGER_DB_NAME)
// 			_, err = types.DB.Exec(updateQuery, borrowInfoID)
// 			if err != nil {
// 				types.JsonLog.Errorf("failed to increment credit_level for borrow_info_id %d: %v", borrowInfoID, err)
// 			}
// 		} else if weeklyInterestCheck == "1" {
// 			// weekly_interest_check가 1이면 credit_level을 0으로 설정
// 			updateQuery := fmt.Sprintf(`
// 					UPDATE %s.borrow_info
// 					SET credit_level = 0, weekly_interest_check = '0'
// 					WHERE borrow_info_id = ?`, types.LEDGER_DB_NAME)
// 			_, err = types.DB.Exec(updateQuery, borrowInfoID)
// 			if err != nil {
// 				types.JsonLog.Errorf("failed to reset credit_level for borrow_info_id %d: %v", borrowInfoID, err)
// 			}
// 		}
// 	}
// }
