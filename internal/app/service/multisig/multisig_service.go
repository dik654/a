package multisig

import (
	"context"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// MultisigService는 멀티시그 트랜잭션 생성 서비스입니다.
type MultisigService struct {
	logger                   logger.Logger
	filecoinProposerService  FilecoinProposerService
	filecoinApproverService  FilecoinApproverService
	ethereumProposerService  EthereumProposerService
	ethereumApproverService  EthereumApproverService
}

// FilecoinProposerService는 Filecoin Propose 트랜잭션 생성 인터페이스입니다.
type FilecoinProposerService interface {
	CreateProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (txCID string, err error)
}

// FilecoinApproverService는 Filecoin Approve 트랜잭션 생성 인터페이스입니다.
type FilecoinApproverService interface {
	CreateApproveTransaction(ctx context.Context, network, currency, txID string) (txCID string, err error)
}

// EthereumProposerService는 Ethereum Propose 트랜잭션 생성 인터페이스입니다.
type EthereumProposerService interface {
	CreateProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (txHash string, err error)
}

// EthereumApproverService는 Ethereum Approve 트랜잭션 생성 인터페이스입니다.
type EthereumApproverService interface {
	CreateApproveTransaction(ctx context.Context, network, currency, txID string) (txHash string, err error)
}

// NewMultisigService는 새로운 MultisigService를 생성합니다.
func NewMultisigService(
	logger logger.Logger,
	filecoinProposerService FilecoinProposerService,
	filecoinApproverService FilecoinApproverService,
	ethereumProposerService EthereumProposerService,
	ethereumApproverService EthereumApproverService,
) (*MultisigService, error) {
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &MultisigService{
		logger:                   logger,
		filecoinProposerService:  filecoinProposerService,
		filecoinApproverService:  filecoinApproverService,
		ethereumProposerService:  ethereumProposerService,
		ethereumApproverService:  ethereumApproverService,
	}, nil
}

// CreateProposeTransaction은 네트워크별로 Propose 트랜잭션을 생성합니다.
func (s *MultisigService) CreateProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (string, error) {
	s.logger.Info("Propose 트랜잭션 생성 시작", map[string]interface{}{
		"network":    network,
		"currency":   currency,
		"to_address": toAddress,
		"amount":     amount,
	})

	var txID string
	var err error

	switch network {
	case "FIL":
		if s.filecoinProposerService == nil {
			return "", fmt.Errorf("Filecoin Proposer Service가 설정되지 않았습니다")
		}
		txID, err = s.filecoinProposerService.CreateProposeTransaction(ctx, network, currency, toAddress, amount)

	case "ETH":
		if s.ethereumProposerService == nil {
			return "", fmt.Errorf("Ethereum Proposer Service가 설정되지 않았습니다")
		}
		txID, err = s.ethereumProposerService.CreateProposeTransaction(ctx, network, currency, toAddress, amount)

	default:
		return "", fmt.Errorf("지원하지 않는 네트워크입니다: %s", network)
	}

	if err != nil {
		s.logger.Error("Propose 트랜잭션 생성 실패", err, map[string]interface{}{
			"network":  network,
			"currency": currency,
		})
		return "", fmt.Errorf("Propose 트랜잭션 생성 실패: %w", err)
	}

	s.logger.Info("Propose 트랜잭션 생성 완료", map[string]interface{}{
		"network": network,
		"tx_id":   txID,
	})

	return txID, nil
}

// CreateApproveTransaction은 네트워크별로 Approve 트랜잭션을 생성합니다.
func (s *MultisigService) CreateApproveTransaction(ctx context.Context, network, currency, proposeTxID string) (string, error) {
	s.logger.Info("Approve 트랜잭션 생성 시작", map[string]interface{}{
		"network":       network,
		"currency":      currency,
		"propose_tx_id": proposeTxID,
	})

	var txID string
	var err error

	switch network {
	case "FIL":
		if s.filecoinApproverService == nil {
			return "", fmt.Errorf("Filecoin Approver Service가 설정되지 않았습니다")
		}
		txID, err = s.filecoinApproverService.CreateApproveTransaction(ctx, network, currency, proposeTxID)

	case "ETH":
		if s.ethereumApproverService == nil {
			return "", fmt.Errorf("Ethereum Approver Service가 설정되지 않았습니다")
		}
		txID, err = s.ethereumApproverService.CreateApproveTransaction(ctx, network, currency, proposeTxID)

	default:
		return "", fmt.Errorf("지원하지 않는 네트워크입니다: %s", network)
	}

	if err != nil {
		s.logger.Error("Approve 트랜잭션 생성 실패", err, map[string]interface{}{
			"network":       network,
			"currency":      currency,
			"propose_tx_id": proposeTxID,
		})
		return "", fmt.Errorf("Approve 트랜잭션 생성 실패: %w", err)
	}

	s.logger.Info("Approve 트랜잭션 생성 완료", map[string]interface{}{
		"network": network,
		"tx_id":   txID,
	})

	return txID, nil
}
