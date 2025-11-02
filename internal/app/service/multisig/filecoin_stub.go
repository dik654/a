package multisig

import (
	"context"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// FilecoinMultisigStub는 Filecoin 멀티시그 트랜잭션 생성 stub 구현입니다.
// TODO: 실제 구현으로 대체 필요
// 참고: _hint/internal/filecoin/application/user_pool_propose_transaction.go
// 참고: _hint/internal/filecoin/application/user_pool_approve_transaction.go
type FilecoinMultisigStub struct {
	logger logger.Logger
}

// NewFilecoinMultisigStub는 새로운 FilecoinMultisigStub을 생성합니다.
func NewFilecoinMultisigStub(logger logger.Logger) (*FilecoinMultisigStub, error) {
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &FilecoinMultisigStub{
		logger: logger,
	}, nil
}

// CreateProposeTransaction은 Filecoin Propose 트랜잭션을 생성합니다.
func (s *FilecoinMultisigStub) CreateProposeTransaction(
	ctx context.Context,
	network, currency, toAddress, amount string,
) (string, error) {
	s.logger.Warn("FilecoinMultisigStub.CreateProposeTransaction 호출 (stub 구현)", map[string]interface{}{
		"network":    network,
		"currency":   currency,
		"to_address": toAddress,
		"amount":     amount,
	})

	// TODO: 실제 구현
	// 1. supported_asset 조회 (유효성 검증)
	// 2. company_msig_info 조회 (cold/hot multisig 주소)
	// 3. MSigProposeJustSend 호출 (Filecoin 트랜잭션 생성)
	// 4. KMS로 서명 (SignMessageFilecoin)
	// 5. MpoolPush (트랜잭션 전송)
	// 6. CID 반환

	return "", fmt.Errorf("FilecoinMultisigStub: 아직 구현되지 않았습니다. _hint/internal/filecoin/application/user_pool_propose_transaction.go 참고하여 구현 필요")
}

// CreateApproveTransaction은 Filecoin Approve 트랜잭션을 생성합니다.
func (s *FilecoinMultisigStub) CreateApproveTransaction(
	ctx context.Context,
	network, currency, proposeTxID string,
) (string, error) {
	s.logger.Warn("FilecoinMultisigStub.CreateApproveTransaction 호출 (stub 구현)", map[string]interface{}{
		"network":       network,
		"currency":      currency,
		"propose_tx_id": proposeTxID,
	})

	// TODO: 실제 구현
	// 1. supported_asset 조회 (유효성 검증)
	// 2. company_msig_info 조회 (hot multisig 주소)
	// 3. MSigMainApprove 호출 (Approve 트랜잭션 생성)
	// 4. KMS로 서명 (SignMessageFilecoin, main key 사용)
	// 5. MpoolPush (트랜잭션 전송)
	// 6. CID 반환

	return "", fmt.Errorf("FilecoinMultisigStub: 아직 구현되지 않았습니다. _hint/internal/filecoin/application/user_pool_approve_transaction.go 참고하여 구현 필요")
}
