package queue

import (
	"new-fm-go-rpc/internal/app/service/interfaces"
)

// ExecutionResult는 트랜잭션 실행 결과를 나타내는 구조체입니다.
type ExecutionResult = interfaces.ExecutionResult

// ComponentSet은 Preflight, Executor, Finalizer의 세트를 나타내는 구조체입니다.
type ComponentSet = interfaces.ComponentSet

// NetworkCommand는 네트워크와 명령어의 조합을 나타내는 구조체입니다.
type NetworkCommand = interfaces.NetworkCommand
