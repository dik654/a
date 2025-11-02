package interfaces

import (
	"context"

	"new-fm-go-rpc/internal/app/repository"
)

// Preflight는 트랜잭션 실행 전 검증을 담당하는 인터페이스입니다.
type Preflight interface {
	// ValidateTransaction은 트랜잭션 실행 가능 여부를 검증합니다.
	ValidateTransaction(ctx context.Context, task *repository.Task) error
}

// Executor는 트랜잭션 실행을 담당하는 인터페이스입니다.
type Executor interface {
	// ExecuteTransaction은 트랜잭션을 실행하고 결과를 반환합니다.
	ExecuteTransaction(ctx context.Context, task *repository.Task) (*ExecutionResult, error)
}

// Finalizer는 트랜잭션 완료 처리를 담당하는 인터페이스입니다.
type Finalizer interface {
	// FinalizeTransaction은 트랜잭션 완료 상태를 확인하고 최종 업데이트를 수행합니다.
	FinalizeTransaction(ctx context.Context, task *repository.Task) error
}

// Router는 네트워크와 명령어에 따라 적절한 컴포넌트를 선택하는 인터페이스입니다.
type Router interface {
	// Route는 네트워크와 명령어에 따라 적절한 Preflight, Executor, Finalizer를 반환합니다.
	Route(network string, command string) (Preflight, Executor, Finalizer, error)
}

// ExecutionResult는 트랜잭션 실행 결과를 나타내는 구조체입니다.
type ExecutionResult struct {
	TxHash       string `json:"tx_hash"`
	BlockNumber  uint64 `json:"block_number"`
	ConfirmBlock uint64 `json:"confirm_block"`
	Success      bool   `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// ComponentSet은 Preflight, Executor, Finalizer의 세트를 나타내는 구조체입니다.
type ComponentSet struct {
	Preflight Preflight
	Executor  Executor
	Finalizer Finalizer
}

// NetworkCommand는 네트워크와 명령어의 조합을 나타내는 구조체입니다.
type NetworkCommand struct {
	Network string
	Command string
}

// String은 NetworkCommand를 문자열로 변환합니다.
func (nc NetworkCommand) String() string {
	return nc.Network + ":" + nc.Command
}
