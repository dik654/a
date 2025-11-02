package ethereum

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/kms"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// Service는 Ethereum 관련 서비스를 통합 관리하는 구조체입니다.
type Service struct {
	rpcClient     *ethereum_rpc.EthereumRPCClient
	logger        logger.Logger
	executor      *Executor
	preflight     *Preflight
	finalizer     *Finalizer
	blockListener *BlockListener
	taskRepo      *repository.TaskRepository
	kmsSigner     *kms.AWSKMSSigner
	config        *config.EthereumConfig
}

// NewService는 새로운 Ethereum Service를 생성합니다.
func NewService(
	rpcClient *ethereum_rpc.EthereumRPCClient,
	logger logger.Logger,
	taskRepo *repository.TaskRepository,
	kmsSigner *kms.AWSKMSSigner,
	ethConfig *config.EthereumConfig,
) (*Service, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Ethereum RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}
	if ethConfig == nil {
		return nil, fmt.Errorf("Ethereum Config가 nil입니다")
	}

	// PollInterval 파싱 (BlockListener 초기화 전에)
	pollInterval, err := time.ParseDuration(ethConfig.PollInterval)
	if err != nil {
		logger.Warn("PollInterval 파싱 실패, 기본값 12s 사용", map[string]interface{}{
			"config_value": ethConfig.PollInterval,
			"error":        err.Error(),
		})
		pollInterval = 12 * time.Second
	}

	blockListener, err := NewBlockListener(rpcClient, logger, pollInterval)
	if err != nil {
		return nil, fmt.Errorf("BlockListener 생성 실패: %w", err)
	}

	// 각 컴포넌트 초기화
	executor, err := NewExecutor(rpcClient, logger, taskRepo, kmsSigner, ethConfig, blockListener)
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
		taskRepo:      taskRepo,
		kmsSigner:     kmsSigner,
		config:        ethConfig,
	}, nil
}

// GetLatestBlockNumber는 최신 블록 번호를 반환합니다.
func (s *Service) GetLatestBlockNumber(ctx context.Context) (*big.Int, error) {
	return s.rpcClient.GetLatestBlockNumber(ctx)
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
