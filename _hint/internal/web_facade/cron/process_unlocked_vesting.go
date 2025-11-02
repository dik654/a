package cron

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fmt"
	"time"

	user_deposit_info_repository "fm-go-rpc/internal/web_facade/repository/user_deposit_info"

	"github.com/shopspring/decimal"
)

// UnlockAt <= NOW() 인 vesting queue 처리
func ProcessUnlockedVesting(
	ctx context.Context,
	tx *sql.Tx,
	now time.Time,
) error {
	// 1) 잠금 해제 대상 조회 (FOR UPDATE로 잡아두면 안전)
	selectQ := `
SELECT user_uuid, network, currency, amount
FROM deposit_vesting_queue
WHERE unlock_at <= ?
FOR UPDATE
`
	rows, err := tx.QueryContext(ctx, selectQ, now)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("select vesting queue failed: %v", err))
	}
	defer rows.Close()

	type row struct {
		userUUID string
		network  string
		currency string
		amount   decimal.Decimal
	}
	var targets []row

	for rows.Next() {
		var r row
		if err := rows.Scan(&r.userUUID, &r.network, &r.currency, &r.amount); err != nil {
			return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("scan vesting row failed: %v", err))
		}
		targets = append(targets, r)
	}
	if err := rows.Err(); err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("rows iteration error: %v", err))
	}

	// 2) 각 유저별 locked → withdrawable 이동
	for _, t := range targets {
		deltas := map[string]decimal.Decimal{
			"user_locked_deposit":       t.amount.Neg(), // 감소
			"user_withdrawable_deposit": t.amount,       // 증가
		}
		if err := user_deposit_info_repository.IncrementUserDepositFields(ctx, tx, t.userUUID, t.network, t.currency, deltas); err != nil {
			return err
		}
	}

	// 3) 처리된 queue row 삭제
	deleteQ := `
		DELETE FROM deposit_vesting_queue
		WHERE unlock_at <= ?
	`
	if _, err := tx.ExecContext(ctx, deleteQ, now); err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("delete vesting queue failed: %v", err))
	}

	return nil
}
