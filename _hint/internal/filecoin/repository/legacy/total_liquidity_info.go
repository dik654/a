package repository

// import (
// 	"database/sql"
// 	"fmt"
// 	"strings"

// 	"fm-go-rpc/internal/filecoin/models"
// 	"fm-go-rpc/types"

// 	"github.com/shopspring/decimal"
// )

// func UpdateTotalLiquidityInfo(dbTx *sql.Tx, totalLiquidityInfo *models.TotalLiquidityInfo, hotChange, coldChange, zfilChange, borrowedChange, middleChange string) error {
// 	// dbTx가 nil인 경우 새로운 트랜잭션을 생성
// 	var err error
// 	if dbTx == nil {
// 		dbTx, err = types.DB.Begin()
// 		if err != nil {
// 			return fmt.Errorf("failed to begin transaction: %v", err)
// 		}
// 		defer func() {
// 			if err != nil {
// 				dbTx.Rollback()
// 			} else {
// 				err = dbTx.Commit()
// 			}
// 		}()
// 	}

// 	// 현재 값 가져오기
// 	var totalHot, totalCold, totalZfil, totalBorrowed, companyMiddleWalletBalance decimal.Decimal
// 	query := fmt.Sprintf(`SELECT total_hot, total_cold, total_zfil, total_borrowed, company_middle_wallet_balance
// 			  FROM %s.total_liquidity_info
// 			  FOR UPDATE`, types.LEDGER_DB_NAME)
// 	err = dbTx.QueryRow(query).Scan(&totalHot, &totalCold, &totalZfil, &totalBorrowed, &companyMiddleWalletBalance)
// 	if err != nil {
// 		return fmt.Errorf("query error: %v", err)
// 	}

// 	// 변경 사항 적용
// 	if hotChange != "0" {
// 		change, _ := decimal.NewFromString(hotChange)
// 		totalHot = totalHot.Add(change)
// 	}

// 	if coldChange != "0" {
// 		change, _ := decimal.NewFromString(coldChange)
// 		totalCold = totalCold.Add(change)
// 	}

// 	if zfilChange != "0" {
// 		change, _ := decimal.NewFromString(zfilChange)
// 		totalZfil = totalZfil.Add(change)
// 	}

// 	if borrowedChange != "0" {
// 		change, _ := decimal.NewFromString(borrowedChange)
// 		totalBorrowed = totalBorrowed.Add(change)
// 	}

// 	if middleChange != "0" {
// 		change, _ := decimal.NewFromString(middleChange)
// 		companyMiddleWalletBalance = companyMiddleWalletBalance.Add(change)
// 	}

// 	// 업데이트할 필드 구성
// 	fields := []string{}
// 	params := []interface{}{}

// 	if totalLiquidityInfo.LiquidityAPY != nil {
// 		fields = append(fields, "liquidity_apy = ?")
// 		params = append(params, totalLiquidityInfo.LiquidityAPY)
// 	}

// 	if totalLiquidityInfo.BorrowAPY != nil {
// 		fields = append(fields, "borrow_apy = ?")
// 		params = append(params, totalLiquidityInfo.BorrowAPY)
// 	}

// 	// 필드 및 연산된 값 추가
// 	fields = append(fields, "total_hot = ?", "total_cold = ?", "total_zfil = ?", "total_borrowed = ?", "company_middle_wallet_balance = ?")
// 	params = append(params, totalHot, totalCold, totalZfil, totalBorrowed, companyMiddleWalletBalance)

// 	// 최종 업데이트 쿼리
// 	query = fmt.Sprintf("UPDATE %s.total_liquidity_info SET %s", types.LEDGER_DB_NAME, strings.Join(fields, ", "))

// 	// 쿼리 실행
// 	_, err = dbTx.Exec(query, params...)
// 	if err != nil {
// 		return fmt.Errorf("exec update error: %v", err)
// 	}

// 	return nil
// }
