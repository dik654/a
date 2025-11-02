package queue

import (
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/service/blockchain/ethereum"
	"new-fm-go-rpc/internal/app/service/blockchain/filecoin"
	"new-fm-go-rpc/internal/app/service/interfaces"
)

// RouterImpl은 Router 인터페이스의 구현체입니다.
type RouterImpl struct {
	filecoinPreflight *filecoin.Preflight
	filecoinExecutor  *filecoin.Executor
	filecoinFinalizer *filecoin.Finalizer
	ethereumPreflight *ethereum.Preflight
	ethereumExecutor  *ethereum.Executor
	ethereumFinalizer *ethereum.Finalizer
	logger            logger.Logger
}

// NewRouterImpl은 새로운 RouterImpl을 생성합니다.
func NewRouterImpl(
	filecoinPreflight *filecoin.Preflight,
	filecoinExecutor *filecoin.Executor,
	filecoinFinalizer *filecoin.Finalizer,
	ethereumPreflight *ethereum.Preflight,
	ethereumExecutor *ethereum.Executor,
	ethereumFinalizer *ethereum.Finalizer,
	logger logger.Logger,
) (*RouterImpl, error) {
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &RouterImpl{
		filecoinPreflight: filecoinPreflight,
		filecoinExecutor:  filecoinExecutor,
		filecoinFinalizer: filecoinFinalizer,
		ethereumPreflight: ethereumPreflight,
		ethereumExecutor:  ethereumExecutor,
		ethereumFinalizer: ethereumFinalizer,
		logger:            logger,
	}, nil
}

// Route는 네트워크와 명령어에 따라 적절한 Preflight, Executor, Finalizer를 반환합니다.
func (r *RouterImpl) Route(network string, command string) (interfaces.Preflight, interfaces.Executor, interfaces.Finalizer, error) {
	r.logger.Debug("라우터 라우팅 시작", map[string]interface{}{
		"network": network,
		"command": command,
	})

	var preflight interfaces.Preflight
	var executor interfaces.Executor
	var finalizer interfaces.Finalizer

	switch network {
	case "filecoin", "FIL":
		preflight = r.filecoinPreflight
		executor = r.filecoinExecutor
		finalizer = r.filecoinFinalizer
	case "ethereum", "ETH":
		preflight = r.ethereumPreflight
		executor = r.ethereumExecutor
		finalizer = r.ethereumFinalizer
	default:
		return nil, nil, nil, fmt.Errorf("지원하지 않는 네트워크: %s", network)
	}

	// 컴포넌트 유효성 검증
	if preflight == nil {
		return nil, nil, nil, fmt.Errorf("Preflight 컴포넌트가 nil입니다: %s", network)
	}
	if executor == nil {
		return nil, nil, nil, fmt.Errorf("Executor 컴포넌트가 nil입니다: %s", network)
	}
	if finalizer == nil {
		return nil, nil, nil, fmt.Errorf("Finalizer 컴포넌트가 nil입니다: %s", network)
	}

	r.logger.Debug("라우터 라우팅 완료", map[string]interface{}{
		"network": network,
		"command": command,
	})

	return preflight, executor, finalizer, nil
}

// GetSupportedNetworks는 지원하는 네트워크 목록을 반환합니다.
func (r *RouterImpl) GetSupportedNetworks() []string {
	return []string{"filecoin", "FIL", "ethereum", "ETH"}
}

// GetSupportedCommands는 지원하는 명령어 목록을 반환합니다.
func (r *RouterImpl) GetSupportedCommands() []string {
	return []string{
		"transfer",
		"deposit",
		"withdraw",
		"approve",
		"multisig_approve",
	}
}

// ValidateRoute는 라우트가 유효한지 확인합니다.
func (r *RouterImpl) ValidateRoute(network string, command string) error {
	// 지원하는 네트워크 확인
	supportedNetworks := r.GetSupportedNetworks()
	networkSupported := false
	for _, supportedNetwork := range supportedNetworks {
		if supportedNetwork == network {
			networkSupported = true
			break
		}
	}

	if !networkSupported {
		return fmt.Errorf("지원하지 않는 네트워크: %s", network)
	}

	// 지원하는 명령어 확인
	supportedCommands := r.GetSupportedCommands()
	commandSupported := false
	for _, supportedCommand := range supportedCommands {
		if supportedCommand == command {
			commandSupported = true
			break
		}
	}

	if !commandSupported {
		return fmt.Errorf("지원하지 않는 명령어: %s", command)
	}

	return nil
}

// GetComponentSet는 네트워크와 명령어에 따른 컴포넌트 세트를 반환합니다.
func (r *RouterImpl) GetComponentSet(network string, command string) (*interfaces.ComponentSet, error) {
	preflight, executor, finalizer, err := r.Route(network, command)
	if err != nil {
		return nil, fmt.Errorf("라우팅 실패: %w", err)
	}

	return &interfaces.ComponentSet{
		Preflight: preflight,
		Executor:  executor,
		Finalizer: finalizer,
	}, nil
}

// GetNetworkCommand는 네트워크와 명령어 조합을 반환합니다.
func (r *RouterImpl) GetNetworkCommand(network string, command string) interfaces.NetworkCommand {
	return interfaces.NetworkCommand{
		Network: network,
		Command: command,
	}
}
