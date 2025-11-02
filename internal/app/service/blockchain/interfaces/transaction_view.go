package interfaces

import (
	"context"

	"github.com/shopspring/decimal"
)

// TransactionInfo는 온체인 트랜잭션 정보를 나타냅니다.
type TransactionInfo struct {
	// 트랜잭션 해시
	TxHash string
	// 발신 주소
	From string
	// 수신 주소
	To string
	// 전송 금액 (attoFIL 또는 wei)
	Amount decimal.Decimal
	// 트랜잭션 상태 (0 = 성공, 그 외 = 실패)
	ExitCode int64
	// 확정 여부
	IsConfirmed bool
	// 블록 높이
	BlockHeight uint64
	// 가스 사용량
	GasUsed int64
}

// TransactionView는 온체인 트랜잭션 조회 인터페이스입니다.
type TransactionView interface {
	// GetTransactionByHash는 트랜잭션 해시로 온체인 트랜잭션 정보를 조회합니다.
	GetTransactionByHash(ctx context.Context, txHash string) (*TransactionInfo, error)
}
