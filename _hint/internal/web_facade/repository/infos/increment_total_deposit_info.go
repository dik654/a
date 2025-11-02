package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// 옵션 구성
type totalIncConfig struct {
	floorZero bool // total_deposit / locked_deposit / withdrawable_deposit 음수 방지
	lockRow   bool // 실행 시점에 해당 row를 FOR UPDATE로 선잠금
	upsert    bool // row 없으면 0으로 INSERT 후 재시도
}

type TotalIncOption func(*totalIncConfig)

// 음수 방지 끄기 (기본은 켜짐)
func WithAllowNegativeTotals() TotalIncOption { return func(c *totalIncConfig) { c.floorZero = false } }

// 실행 내에서 row 선잠금 (권장: 호출자가 이미 coordination lock을 잡고 있다면 생략해도 OK)
func WithRowLock() TotalIncOption { return func(c *totalIncConfig) { c.lockRow = true } }

// 행이 없으면 0으로 INSERT 후 재시도
func WithUpsertIfMissing() TotalIncOption { return func(c *totalIncConfig) { c.upsert = true } }

// 보수적 증감: 델타는 decimal.Decimal로 받아 정확히 계산된 최종 값만 더한다.
func IncrementTotalDepositInfoFields(
	ctx context.Context,
	tx *sql.Tx,
	network, currency string,
	deltas map[string]decimal.Decimal,
	opts ...TotalIncOption,
) error {
	// 옵션 기본값
	cfg := totalIncConfig{
		floorZero: true,
		lockRow:   false,
		upsert:    false,
	}
	for _, o := range opts {
		o(&cfg)
	}

	// (선택) 선잠금: 같은 트랜잭션 안에서 total_deposit_info를 먼저 잠그고 진행
	if cfg.lockRow {
		const lockQ = `
SELECT 1
FROM total_deposit_info
WHERE network = ? AND currency = ?
FOR UPDATE`
		if err := tx.QueryRowContext(ctx, lockQ, network, currency).Scan(new(int)); err != nil {
			if err == sql.ErrNoRows {
				if !cfg.upsert {
					return fmt.Errorf("no total_deposit_info row found for network=%s currency=%s", network, currency)
				}
				// upsert 허용 시 0으로 생성 후 계속
				if err := insertZeroTotalRow(ctx, tx, network, currency); err != nil {
					return fmt.Errorf("insert zero total_deposit_info failed: %w", err)
				}
			} else {
				return fmt.Errorf("lock total_deposit_info failed: %w", err)
			}
		}
	}

	// 허용 필드
	valid := map[string]bool{
		"total_balance":        true,
		"locked_deposit":       true,
		"withdrawable_balance": true,
	}

	// 음수 방지 대상 필드
	floorTargets := map[string]bool{
		"total_balance":        true,
		"locked_deposit":       true,
		"withdrawable_balance": true,
		// total_rewards 는 보통 음수 방지 X (정정/차감 가능)
	}

	setParts := make([]string, 0, len(deltas))
	args := make([]any, 0, len(deltas))

	for field, delta := range deltas {
		if !valid[field] {
			return fmt.Errorf("invalid field: %s", field)
		}
		if delta.IsZero() {
			continue // 0은 스킵
		}

		if cfg.floorZero && floorTargets[field] {
			// DECIMAL 캐스팅 + 음수 방지
			setParts = append(setParts,
				fmt.Sprintf("%s = GREATEST(%s + CAST(? AS DECIMAL(65,30)), 0)", field, field))
		} else {
			setParts = append(setParts,
				fmt.Sprintf("%s = %s + CAST(? AS DECIMAL(65,30))", field, field))
		}
		args = append(args, delta.String())
	}

	if len(setParts) == 0 {
		return fmt.Errorf("no non-zero deltas for total_deposit_info")
	}

	query := fmt.Sprintf(`
UPDATE total_deposit_info
SET %s
WHERE network = ? AND currency = ?`, strings.Join(setParts, ", "))
	args = append(args, network, currency)

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("increment total_deposit_info failed: %w", err)
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected(total_deposit_info) failed: %w", err)
	}

	if aff == 0 {
		// 행 없음 or 값 변화가 0
		var exists int
		const checkQ = `SELECT 1 FROM total_deposit_info WHERE network=? AND currency=? LIMIT 1`
		if err := tx.QueryRowContext(ctx, checkQ, network, currency).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				if !cfg.upsert {
					return fmt.Errorf("no total_deposit_info row found for network=%s currency=%s", network, currency)
				}
				// 0으로 생성 후 재시도
				if err := insertZeroTotalRow(ctx, tx, network, currency); err != nil {
					return fmt.Errorf("insert zero total_deposit_info failed: %w", err)
				}
				// 재시도(한 번)
				res2, err2 := tx.ExecContext(ctx, query, args...)
				if err2 != nil {
					return fmt.Errorf("increment retry failed: %w", err2)
				}
				if aff2, _ := res2.RowsAffected(); aff2 == 0 {
					return fmt.Errorf("no rows affected after upsert for network=%s currency=%s", network, currency)
				}
				return nil
			}
			return fmt.Errorf("existence check failed: %w", err)
		}
		// 존재하지만 결과가 0 → 델타들 합이 0에 수렴했을 가능성. 성공으로 간주.
	}
	return nil
}

func insertZeroTotalRow(
	ctx context.Context,
	tx *sql.Tx, network,
	currency string,
) error {
	const ins = `
INSERT INTO total_deposit_info (network, currency,
  total_balance, locked_deposit, withdrawable_balance)
VALUES (?, ?, 0, 0, 0)
ON DUPLICATE KEY UPDATE network = VALUES(network)`
	_, err := tx.ExecContext(ctx, ins, network, currency)
	return err
}
