package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fmt"

	"github.com/shopspring/decimal"
)

// 보수적 버전: 델타는 decimal.Decimal로 받아서 정확히 계산 후 전달
func IncrementUserDepositFields(
	ctx context.Context,
	tx *sql.Tx,
	userUUID, network, currency string,
	deltas map[string]decimal.Decimal,
) error {
	validFields := map[string]bool{
		"user_total_balance":        true,
		"user_locked_deposit":       true,
		"user_withdrawable_balance": true,
	}

	setClause := ""
	args := []any{}
	for field, delta := range deltas {
		if !validFields[field] {
			return errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("invalid field name: %s", field))
		}
		if delta.IsZero() {
			// 0은 업데이트할 필요 없음
			continue
		}
		if setClause != "" {
			setClause += ", "
		}
		setClause += fmt.Sprintf("%s = %s + CAST(? AS DECIMAL(65,30))", field, field)
		args = append(args, delta.String()) // 소수점 자리수까지 정확히 string 변환
	}
	if setClause == "" {
		return errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("user_deposit_info: no valid fields to update"))
	}

	query := fmt.Sprintf(`
		UPDATE user_deposit_info
		SET %s
		WHERE user_uuid = ? AND network = ? AND currency = ?
	`, setClause)
	args = append(args, userUUID, network, currency)

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("increment user_deposit_info failed: %v", err))
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("get rows affected failed: %v", err))
	}
	if aff == 0 {
		// 변경이 없어서 0인지, 행이 없어서 0인지 구분
		var exists int
		checkQ := `SELECT 1 FROM user_deposit_info WHERE user_uuid=? AND network=? AND currency=? LIMIT 1`
		if err := tx.QueryRowContext(ctx, checkQ, userUUID, network, currency).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				return errs.Wrap(errs.ErrDBNotFound,
					fmt.Errorf(
						"no user_deposit_info row found for uuid=%s, network=%s, currency=%s",
						userUUID, network, currency,
					))
			}
			return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("existence check failed: %v", err))
		}
		// 행은 있는데 변경이 없었음 → 성공으로 간주
	}
	return nil
}
