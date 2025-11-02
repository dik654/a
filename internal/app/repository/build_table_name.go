package repository

import (
	"fmt"
	"strings"
)

// BuildTableName은 네트워크와 통화를 기반으로 테이블 이름을 생성합니다.
// 형식: {network}_{currency}_{suffix}
// 예: fil_fil_transaction_records, eth_eth_transaction_records
func BuildTableName(network, currency, suffix string) string {
	return fmt.Sprintf("%s_%s_%s", strings.ToLower(network), strings.ToLower(currency), suffix)
}
