package multisig

import (
	"context"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// EthereumMultisigStub는 Ethereum 멀티시그 트랜잭션 생성 stub 구현입니다.
// TODO: 실제 구현으로 대체 필요
// 참고: _hint/internal/ethereum/application/user_pool_propose_transaction.go
// 참고: _hint/internal/ethereum/application/user_pool_approve_transaction.go
type EthereumMultisigStub struct {
	logger logger.Logger
}

// NewEthereumMultisigStub는 새로운 EthereumMultisigStub을 생성합니다.
func NewEthereumMultisigStub(logger logger.Logger) (*EthereumMultisigStub, error) {
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &EthereumMultisigStub{
		logger: logger,
	}, nil
}

// CreateProposeTransaction은 Ethereum Propose 트랜잭션을 생성합니다.
func (s *EthereumMultisigStub) CreateProposeTransaction(
	ctx context.Context,
	network, currency, toAddress, amount string,
) (string, error) {
	s.logger.Warn("EthereumMultisigStub.CreateProposeTransaction 호출 (stub 구현)", map[string]interface{}{
		"network":    network,
		"currency":   currency,
		"to_address": toAddress,
		"amount":     amount,
	})

	// TODO: 실제 구현
	// 1. supported_asset 조회 (유효성 검증)
	// 2. company_msig_info 조회 (Gnosis Safe 주소)
	// 3. Gnosis Safe proposeTransaction 호출
	// 4. KMS로 서명
	// 5. 트랜잭션 전송
	// 6. TX Hash 반환

	return "", fmt.Errorf("EthereumMultisigStub: 아직 구현되지 않았습니다. _hint/internal/ethereum/application/user_pool_propose_transaction.go 참고하여 구현 필요")
}

// CreateApproveTransaction은 Ethereum Approve 트랜잭션을 생성합니다.
func (s *EthereumMultisigStub) CreateApproveTransaction(
	ctx context.Context,
	network, currency, proposeTxID string,
) (string, error) {
	s.logger.Warn("EthereumMultisigStub.CreateApproveTransaction 호출 (stub 구현)", map[string]interface{}{
		"network":       network,
		"currency":      currency,
		"propose_tx_id": proposeTxID,
	})

	// TODO: 실제 구현
	// 1. supported_asset 조회 (유효성 검증)
	// 2. company_msig_info 조회 (Gnosis Safe 주소)
	// 3. Gnosis Safe approveTransaction 호출
	// 4. KMS로 서명
	// 5. 트랜잭션 전송
	// 6. TX Hash 반환

	return "", fmt.Errorf("EthereumMultisigStub: 아직 구현되지 않았습니다. _hint/internal/ethereum/application/user_pool_approve_transaction.go 참고하여 구현 필요")
}
