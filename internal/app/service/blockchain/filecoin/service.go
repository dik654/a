package filecoin

import (
	"context"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/kms"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// Service는 Filecoin 관련 서비스를 통합 관리하는 구조체입니다.
type Service struct {
	rpcClient     *filecoin_rpc.FilecoinRPCClient
	logger        logger.Logger
	executor      *Executor
	preflight     *Preflight
	finalizer     *Finalizer
	blockListener *BlockListener
}

// NewService는 새로운 Filecoin Service를 생성합니다.
func NewService(rpcClient *filecoin_rpc.FilecoinRPCClient, logger logger.Logger, filConfig *config.FilecoinConfig, filKmsSigner *kms.FilecoinKMSSigner) (*Service, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Filecoin RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}
	if filConfig == nil {
		return nil, fmt.Errorf("Filecoin Config가 nil입니다")
	}

	// PollInterval 파싱 (BlockListener 초기화 전에)
	pollInterval, err := time.ParseDuration(filConfig.PollInterval)
	if err != nil {
		logger.Warn("PollInterval 파싱 실패, 기본값 30s 사용", map[string]interface{}{
			"config_value": filConfig.PollInterval,
			"error":        err.Error(),
		})
		pollInterval = 30 * time.Second
	}

	blockListener, err := NewBlockListener(rpcClient, logger, pollInterval)
	if err != nil {
		return nil, fmt.Errorf("BlockListener 생성 실패: %w", err)
	}

	// 각 컴포넌트 초기화
	executor, err := NewExecutor(rpcClient, logger, filKmsSigner, blockListener)
	if err != nil {
		return nil, fmt.Errorf("Executor 생성 실패: %w", err)
	}

	preflight, err := NewPreflight(rpcClient, logger)
	if err != nil {
		return nil, fmt.Errorf("Preflight 생성 실패: %w", err)
	}

	finalizer, err := NewFinalizer(rpcClient, logger, blockListener)
	if err != nil {
		return nil, fmt.Errorf("Finalizer 생성 실패: %w", err)
	}

	return &Service{
		rpcClient:     rpcClient,
		logger:        logger,
		executor:      executor,
		preflight:     preflight,
		finalizer:     finalizer,
		blockListener: blockListener,
	}, nil
}

// GetChainHead는 현재 체인 헤드를 반환합니다.
func (s *Service) GetChainHead(ctx context.Context) (*filecoin_rpc.ChainHead, error) {
	return s.rpcClient.ChainHead(ctx)
}

// GetExecutor는 Executor를 반환합니다.
func (s *Service) GetExecutor() *Executor {
	return s.executor
}

// GetPreflight는 Preflight를 반환합니다.
func (s *Service) GetPreflight() *Preflight {
	return s.preflight
}

// GetFinalizer는 Finalizer를 반환합니다.
func (s *Service) GetFinalizer() *Finalizer {
	return s.finalizer
}

// GetBlockListener는 BlockListener를 반환합니다.
func (s *Service) GetBlockListener() *BlockListener {
	return s.blockListener
}
