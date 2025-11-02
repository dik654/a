package repository

// import (
// 	"database/sql"
// 	"fmt"
// 	"time"

// 	"fm-go-rpc/internal/filecoin/models"
// 	"fm-go-rpc/types"

// 	"github.com/shopspring/decimal"
// )

// func UpdateBorrowInfoDetails(dbTx *sql.Tx, borrowInfo *models.BorrowInfo, totalBorrowChange, totalRepaymentChange, totalFeeRepaidChange string) error {
// 	// dbTx가 nil인 경우 새로운 트랜잭션을 생성
// 	var err error
// 	if dbTx == nil {
// 		dbTx, err = types.DB.Begin()
// 		if err != nil {
// 			return fmt.Errorf("failed to begin transaction: %v", err)
// 		}
// 		defer func() {
// 			if err != nil {
// 				_ = dbTx.Rollback()
// 			} else {
// 				err = dbTx.Commit()
// 			}
// 		}()
// 	}

// 	// 현재 값 가져오기
// 	var totalBorrowAmount, totalRepaymentAmount, bpYearFeeAmount, bpWeekFeeAmount, bpTotalFeeRepaid decimal.Decimal
// 	query := fmt.Sprintf(`
// 		SELECT total_borrow_amount, total_repayment_amount, bp_year_fee_amount, bp_week_fee_amount, bp_total_fee_repaid
// 		FROM %s.borrow_info
// 		WHERE uuid = ?
// 		FOR UPDATE
// 		`, types.LEDGER_DB_NAME)
// 	err = dbTx.QueryRow(query, borrowInfo.Uuid).Scan(&totalBorrowAmount, &totalRepaymentAmount, &bpYearFeeAmount, &bpWeekFeeAmount, &bpTotalFeeRepaid)
// 	if err != nil {
// 		return fmt.Errorf("query error: %v", err)
// 	}

// 	// 변경 사항 적용
// 	if totalBorrowChange != "0" {
// 		change, _ := decimal.NewFromString(totalBorrowChange)
// 		totalBorrowAmount = totalBorrowAmount.Add(change)
// 		bpYearFeeAmount = totalBorrowAmount.Mul(decimal.NewFromFloat(0.08))
// 		bpWeekFeeAmount = bpYearFeeAmount.Div(decimal.NewFromFloat(52))
// 	}

// 	if totalRepaymentChange != "0" {
// 		change, _ := decimal.NewFromString(totalRepaymentChange)
// 		totalRepaymentAmount = totalRepaymentAmount.Add(change)
// 	}

// 	if totalFeeRepaidChange != "0" {
// 		change, _ := decimal.NewFromString(totalFeeRepaidChange)
// 		bpTotalFeeRepaid = bpTotalFeeRepaid.Add(change)
// 	}

// 	// 업데이트 쿼리 실행
// 	query = fmt.Sprintf(`
// 		UPDATE %s.borrow_info
// 		SET total_borrow_amount = ?, total_repayment_amount = ?, bp_year_fee_amount = ?, bp_week_fee_amount = ?, bp_total_fee_repaid = ?, reg_date = ?
// 		WHERE uuid = ?`, types.LEDGER_DB_NAME)
// 	_, err = dbTx.Exec(query, totalBorrowAmount, totalRepaymentAmount, bpYearFeeAmount, bpWeekFeeAmount, bpTotalFeeRepaid, time.Now().Format("2006-01-02 15:04:05"), borrowInfo.Uuid)
// 	if err != nil {
// 		return fmt.Errorf("exec update error: %v", err)
// 	}

// 	return nil
// }
