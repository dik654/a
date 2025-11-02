package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"fm-go-rpc/internal/web_facade/models"
	infos_repository "fm-go-rpc/internal/web_facade/repository/infos"
	user_periodic_records_repository "fm-go-rpc/internal/web_facade/repository/user_periodic_records" // UpsertUserPeriodicRecord 위치에 맞게 import

	"github.com/shopspring/decimal"
)

// createdAt: 이번 "주기"의 기준 타임스탬프(예: 일/주/월 단위로 정규화된 시각)
func DistributeIncomeProRata(
	ctx context.Context,
	tx *sql.Tx,
	network, currency string,
	incomeAmount decimal.Decimal,
) error {
	if incomeAmount.IsZero() {
		return nil
	}

	// 1) total_deposit_info 잠금
	var totalStr sql.NullString
	lockTotalQ := `
		SELECT CAST(total_balance AS CHAR)
		FROM total_deposit_info
		WHERE network = ? AND currency = ?
		FOR UPDATE
	`
	if err := tx.QueryRowContext(ctx, lockTotalQ, network, currency).Scan(&totalStr); err != nil {
		return fmt.Errorf("lock & get total_balance failed: %w", err)
	}
	totalBalance, err := decimal.NewFromString(ternaryString(totalStr.Valid, totalStr.String, "0"))
	if err != nil {
		return fmt.Errorf("parse total balance failed: %w", err)
	}
	if totalBalance.IsZero() {
		return fmt.Errorf("totalBalance is zero; nothing to distribute")
	}

	// 2) 각 user row 가져오기
	rows, err := tx.QueryContext(ctx, `
		SELECT user_uuid, CAST(user_total_balance AS CHAR)
		FROM user_deposit_info
		WHERE network = ? AND currency = ? AND user_total_balance > 0
		FOR UPDATE
	`, network, currency)
	if err != nil {
		return fmt.Errorf("select user_deposit_info failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userUUID string
		var balanceStr sql.NullString
		if err := rows.Scan(&userUUID, &balanceStr); err != nil {
			return fmt.Errorf("scan user_deposit_info failed: %w", err)
		}

		userBalance, err := decimal.NewFromString(ternaryString(balanceStr.Valid, balanceStr.String, "0"))
		if err != nil {
			return fmt.Errorf("parse user_total_deposit failed: %w", err)
		}
		if userBalance.IsZero() {
			continue
		}

		// 3) 분배량 계산
		share := incomeAmount.Mul(userBalance).Div(totalBalance)

		// 4) 보수적 업데이트 (덧셈만)
		deltas := map[string]decimal.Decimal{
			"user_total_balance":        share,
			"user_withdrawable_balance": share,
		}
		if err := IncrementUserDepositFields(ctx, tx, userUUID, network, currency, deltas); err != nil {
			return fmt.Errorf("update user rewards failed: %w", err)
		}

		// 5) 주기별 누적 기록 upsert
		upr := &models.UserPeriodicRecord{
			UserUUID:        userUUID,
			CreatedAt:       time.Now(), // 주기 기준 시각(예: 해당 일자 00:00:00)
			PeriodicRewards: share,      // 이번 분배 몫
		}
		if err := user_periodic_records_repository.UpsertUserPeriodicRecord(ctx, tx, network, currency, upr); err != nil {
			return fmt.Errorf("upsert user periodic record failed: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("rows iteration error: %w", err)
	}

	// 6) total_* 갱신 (테이블 스키마에 맞춰 키 이름 확인 필요)
	deltas := map[string]decimal.Decimal{
		"total_balance": incomeAmount,
		// 아래 키는 total 테이블에 없을 확률이 높음. 필요 시 제거/수정하세요.
		// "user_withdrawable_balance": incomeAmount,
	}
	if err := infos_repository.IncrementTotalDepositInfoFields(ctx, tx, network, currency, deltas); err != nil {
		return fmt.Errorf("update total rewards failed: %w", err)
	}

	return nil
}

func ternaryString(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
