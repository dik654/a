package repository

// import (
// 	"fmt"

// 	"fm-go-rpc/types"
// )

// func CheckBorrowerPayInterest() {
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
// 		func() {
// 			// dbTx, err := types.DB.Begin()
// 			// if err != nil {
// 			// 	types.JsonLog.Errorf("failed to begin transaction for borrow_info_id %d: %v", borrowInfoID, err)
// 			// 	return
// 			// }
// 			// defer func() {
// 			// 	if err != nil {
// 			// 		dbTx.Rollback()
// 			// 		types.JsonLog.Errorf("Transaction rollback for borrow_info_id %d: %v", borrowInfoID, err)
// 			// 	} else {
// 			// 		dbTx.Commit()
// 			// 	}
// 			// }()

// 			// // 필요한 데이터 조회
// 			// var totalBorrowAmountStr, totalRepaymentAmountStr, bpWeekFeeAmountStr, f1Address string
// 			// var creditLevel int
// 			// err = dbTx.QueryRow(`
// 			// 	SELECT b.total_borrow_amount, b.total_repayment_amount, b.bp_week_fee_amount,
// 			// 		b.credit_level, w.bp_f1_address
// 			// 	FROM borrow_info b
// 			// 	JOIN wallet w ON b.wallet_id = w.wallet_id
// 			// 	WHERE b.borrow_info_id = ?
// 			// 	AND b.credit_level BETWEEN 0 AND 3
// 			// `, borrowInfoID).Scan(&totalBorrowAmountStr, &totalRepaymentAmountStr, &bpWeekFeeAmountStr, &creditLevel, &f1Address)
// 			// if err != nil {
// 			// 	types.JsonLog.Errorf("failed to scan data for borrow_info_id %d: %v", borrowInfoID, err)
// 			// 	return
// 			// }

// 			// // 차액 계산 및 조건에 따른 업데이트 로직 수행
// 			// totalBorrowAmount, _ := decimal.NewFromString(totalBorrowAmountStr)
// 			// totalRepaymentAmount, _ := decimal.NewFromString(totalRepaymentAmountStr)
// 			// if totalBorrowAmount.Cmp(totalRepaymentAmount) <= 0 {
// 			// 	return
// 			// }

// 			// bpWeekFeeAmount, _ := decimal.NewFromString(bpWeekFeeAmountStr)
// 			// f1WalletBalanceBig, err := view.F1WalletBalance(f1Address)
// 			// if err != nil {
// 			// 	types.JsonLog.Errorf("failed to get max withdraw amount for address %s: %v", f1Address, err)
// 			// 	return
// 			// }
// 			// f1WalletBalanceStr := view.InsertDecimalPoint(f1WalletBalanceBig.String())
// 			// f1WalletBalance, err := decimal.NewFromString(f1WalletBalanceStr)
// 			// if err != nil {
// 			// 	types.JsonLog.Errorf("failed to parse f1 wallet balance string: %v", err)
// 			// 	return
// 			// }

// 			// // creditLevel에 따라 이자 및 배수 설정
// 			// var times, interestRate decimal.Decimal
// 			// switch creditLevel {
// 			// case 0:
// 			// 	times = decimal.NewFromInt(1)
// 			// 	interestRate = decimal.NewFromInt(1)
// 			// case 1:
// 			// 	times = decimal.NewFromInt(2)
// 			// 	interestRate = decimal.NewFromFloat(1.5)
// 			// case 2:
// 			// 	times = decimal.NewFromInt(3)
// 			// 	interestRate = decimal.NewFromInt(3)
// 			// case 3:
// 			// 	times = decimal.NewFromInt(4)
// 			// 	interestRate = decimal.NewFromFloat(4.5)
// 			// }

// 			// calculatedInterest := times.Mul(bpWeekFeeAmount).Mul(interestRate)
// 			// if f1WalletBalance.Cmp(calculatedInterest) < 0 {
// 			// 	_, err = dbTx.Exec(`
// 			// 		UPDATE borrow_info
// 			// 		SET credit_level = credit_level + 1
// 			// 		WHERE borrow_info_id = ?
// 			// 	`, borrowInfoID)
// 			// 	if err != nil {
// 			// 		types.JsonLog.Errorf("failed to update credit_level for borrow_info_id %d: %v", borrowInfoID, err)
// 			// 	}
// 			// } else {
// 			// 	_, err = dbTx.Exec(`
// 			// 		UPDATE borrow_info
// 			// 		SET weekly_interest_check = '1', credit_level = '0'
// 			// 		WHERE borrow_info_id = ?
// 			// 	`, borrowInfoID)
// 			// 	if err != nil {
// 			// 		types.JsonLog.Errorf("failed to update weekly_interest_check for borrow_info_id %d: %v", borrowInfoID, err)
// 			// 	}
// 			// }
// 			var weeklyInterestCheck string

// 			// `weekly_interest_check` 값을 가져옴
// 			query := fmt.Sprintf(`
// 				SELECT weekly_interest_check
// 				FROM %s.borrow_info
// 				WHERE borrow_info_id = ?`, types.LEDGER_DB_NAME)
// 			err := types.DB.QueryRow(query, borrowInfoID).Scan(&weeklyInterestCheck)
// 			if err != nil {
// 				types.JsonLog.Errorf("failed to retrieve weekly_interest_check for borrow_info_id %d: %v", borrowInfoID, err)
// 				return
// 			}

// 			if weeklyInterestCheck == "0" {
// 				// weekly_interest_check가 0이면 credit_level을 1 증가
// 				updateQuery := fmt.Sprintf(`
// 					UPDATE %s.borrow_info
// 					SET credit_level = credit_level + 1
// 					WHERE borrow_info_id = ?`, types.LEDGER_DB_NAME)
// 				_, err = types.DB.Exec(updateQuery, borrowInfoID)
// 				if err != nil {
// 					types.JsonLog.Errorf("failed to increment credit_level for borrow_info_id %d: %v", borrowInfoID, err)
// 				}
// 			} else if weeklyInterestCheck == "1" {
// 				// weekly_interest_check가 1이면 credit_level을 0으로 설정
// 				updateQuery := fmt.Sprintf(`
// 					UPDATE %s.borrow_info
// 					SET credit_level = 0, weekly_interest_check = '0'
// 					WHERE borrow_info_id = ?`, types.LEDGER_DB_NAME)
// 				_, err = types.DB.Exec(updateQuery, borrowInfoID)
// 				if err != nil {
// 					types.JsonLog.Errorf("failed to reset credit_level for borrow_info_id %d: %v", borrowInfoID, err)
// 				}
// 			}
// 		}()
// 	}

// 	types.Log.Infof("borrower pay interest check end")
// }
