package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

//	err := UpdateCompanyFeeSelective(tx, "ETH", map[string]decimal.Decimal{
//		"withdraw": decimal.RequireFromString("0.025"),
//	})

func UpdateCompanyFee(
	tx *sql.Tx,
	currency string,
	fields map[string]decimal.Decimal,
) error {
	if len(fields) == 0 {
		return nil // 업데이트할 필드가 없음
	}

	setClauses := []string{}
	vals := []interface{}{}

	for k, v := range fields {
		col := fmt.Sprintf("current_%s_fee", k)
		setClauses = append(setClauses, fmt.Sprintf("%s = ?", col))
		vals = append(vals, v.String())
	}

	query := fmt.Sprintf(`
		UPDATE company_fee_info
		SET %s
		WHERE currency = ?`,
		strings.Join(setClauses, ", "),
	)

	vals = append(vals, currency)

	res, err := tx.Exec(query, vals...)
	if err != nil {
		return fmt.Errorf("update company_fee_info failed: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("no company_fee_info row found for currency = %s", currency)
	}

	return nil
}
