package query

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query/models"
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/shopspring/decimal"
)

func UpdateLiquidityInfoDetails(dbTx *sql.Tx, liquidityInfo *models.LiquidityInfo, totalFilChange, totalZfilChange, withdrawChange, enableFilChange, lockedFilChange, rewardChange string) error {
	// dbTx가 nil인 경우 새로운 트랜잭션을 생성
	var err error
	if dbTx == nil {
		dbTx, err = types.DB.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %v", err)
		}
		defer func() {
			if err != nil {
				dbTx.Rollback()
			} else {
				err = dbTx.Commit()
			}
		}()
	}

	// 현재 값 가져오기
	var liquidityAmount, lpUserTotalZfil, withdrawAmount, enableFil, lockedFil decimal.Decimal
	query := "SELECT liquidity_amount, lp_user_total_zfil, withdraw_amount, enable_fil, locked_fil FROM Liquidity_info WHERE user_id = ? FOR UPDATE"
	err = dbTx.QueryRow(query, liquidityInfo.UserID).Scan(&liquidityAmount, &lpUserTotalZfil, &withdrawAmount, &enableFil, &lockedFil)
	if err != nil {
		return fmt.Errorf("query error: %v", err)
	}

	// 변경 사항 적용
	if totalFilChange != "0" {
		change, _ := decimal.NewFromString(totalFilChange)
		liquidityAmount = liquidityAmount.Add(change)
	}

	if totalZfilChange != "0" {
		change, _ := decimal.NewFromString(totalZfilChange)
		lpUserTotalZfil = lpUserTotalZfil.Add(change)
	}

	if withdrawChange != "0" {
		change, _ := decimal.NewFromString(withdrawChange)
		withdrawAmount = withdrawAmount.Add(change)
	}

	if enableFilChange != "0" {
		change, _ := decimal.NewFromString(enableFilChange)
		enableFil = enableFil.Add(change)
	}

	if lockedFilChange != "0" {
		change, _ := decimal.NewFromString(lockedFilChange)
		lockedFil = lockedFil.Add(change)
	}

	// 업데이트 쿼리 실행
	query = `UPDATE Liquidity_info SET liquidity_amount = ?, lp_user_total_zfil = ?, withdraw_amount = ?, enable_fil = ?, locked_fil = ?, reg_date = ? WHERE user_id = ?`
	_, err = dbTx.Exec(query, liquidityAmount, lpUserTotalZfil, withdrawAmount, enableFil, lockedFil, time.Now().Format("2006-01-02 15:04:05"), liquidityInfo.UserID)
	if err != nil {
		return fmt.Errorf("exec update error: %v", err)
	}

	return nil
}
