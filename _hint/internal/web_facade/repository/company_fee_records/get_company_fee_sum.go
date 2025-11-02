package repository

import (
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"

	"github.com/shopspring/decimal"
)

func GetCompanyFeeSums(network, currency string) (decimal.Decimal, decimal.Decimal, error) {
	tableName := repository.BuildTableName(network, currency, "company_fee_records")

	query := fmt.Sprintf(`
		SELECT
			IFNULL(SUM(company_fee), 0),
			IFNULL(SUM(tx_fee), 0)
		FROM %s
	`, tableName)

	var companyFeeSumStr, txFeeSumStr string
	err := types.DB.QueryRow(query).Scan(&companyFeeSumStr, &txFeeSumStr)
	if err != nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("query failed: %v", err)
	}

	companyFeeSum, err := decimal.NewFromString(companyFeeSumStr)
	if err != nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("invalid company_fee sum: %v", err)
	}

	txFeeSum, err := decimal.NewFromString(txFeeSumStr)
	if err != nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("invalid tx_fee sum: %v", err)
	}

	return companyFeeSum, txFeeSum, nil
}
