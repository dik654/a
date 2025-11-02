// application/compensate.go
package application

import (
	"context"
	"fmt"
)

// transferId 기준 상태를 TIMEOUT/CANCELED로 멱등 전이 + 아웃박스 이벤트 적재 등
func CompensatePreliminary(ctx context.Context, transferId, reason string) error {
	// 예시: DB UPDATE ... WHERE transfer_id=? AND state IN ('RECEIVED','AUTHORIZED')
	// 이미 CANCELED/TIMEOUT이면 NO-OP
	fmt.Printf("[COMPENSATE] transferId=%s reason=%s\n", transferId, reason)
	return nil
}
