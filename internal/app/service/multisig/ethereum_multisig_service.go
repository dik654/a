package multisig

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/kms"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// EthereumMultisigService는 Ethereum (Gnosis Safe) 멀티시그 트랜잭션 생성 서비스입니다.
type EthereumMultisigService struct {
	ethereumRPCClient   *ethereum_rpc.EthereumRPCClient
	ethereumKMSSigner   *kms.AWSKMSSigner
	companyMsigRepository *repository.CompanyMsigRepository
	logger              logger.Logger
	subAdminKeyID       string
	mainAdminKeyID      string
}

// NewEthereumMultisigService는 새로운 EthereumMultisigService를 생성합니다.
func NewEthereumMultisigService(
	ethereumRPCClient *ethereum_rpc.EthereumRPCClient,
	ethereumKMSSigner *kms.AWSKMSSigner,
	companyMsigRepository *repository.CompanyMsigRepository,
	logger logger.Logger,
	subAdminKeyID string,
	mainAdminKeyID string,
) *EthereumMultisigService {
	return &EthereumMultisigService{
		ethereumRPCClient:     ethereumRPCClient,
		ethereumKMSSigner:     ethereumKMSSigner,
		companyMsigRepository: companyMsigRepository,
		logger:                logger,
		subAdminKeyID:         subAdminKeyID,
		mainAdminKeyID:        mainAdminKeyID,
	}
}

// Gnosis Safe ABI - submitETHTransaction과 confirmTransaction 메서드
const gnosisSafeABI = `[
	{
		"constant": false,
		"inputs": [
			{"name": "_to", "type": "address"},
			{"name": "_value", "type": "uint256"}
		],
		"name": "submitETHTransaction",
		"outputs": [{"name": "transactionId", "type": "uint256"}],
		"type": "function"
	},
	{
		"constant": false,
		"inputs": [
			{"name": "transactionId", "type": "uint256"}
		],
		"name": "confirmTransaction",
		"outputs": [],
		"type": "function"
	}
]`

// CreateProposeTransaction은 Ethereum Multisig Propose 트랜잭션을 생성하고 전송합니다.
func (s *EthereumMultisigService) CreateProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (string, error) {
	s.logger.Info("Ethereum Propose 트랜잭션 생성 시작", map[string]interface{}{
		"network":    network,
		"to_address": toAddress,
		"amount":     amount,
	})

	// 1. CompanyMsigInfo 조회
	companyMsigInfo, err := s.companyMsigRepository.GetByNetwork(ctx, network)
	if err != nil {
		return "", fmt.Errorf("회사 멀티시그 정보 조회 실패: %w", err)
	}

	// 2. Propose 트랜잭션 생성
	tx, err := s.createProposeTransaction(ctx, companyMsigInfo, toAddress, amount)
	if err != nil {
		return "", fmt.Errorf("Propose 트랜잭션 생성 실패: %w", err)
	}

	// 3. KMS로 서명
	s.logger.Info("Propose 트랜잭션 KMS 서명 시작", map[string]interface{}{
		"key_id": s.subAdminKeyID,
	})

	chainID := big.NewInt(companyMsigInfo.ChainID)
	signedTx, err := s.ethereumKMSSigner.SignTransaction(tx, s.subAdminKeyID, chainID)
	if err != nil {
		return "", fmt.Errorf("KMS 서명 실패: %w", err)
	}

	s.logger.Info("Propose 트랜잭션 KMS 서명 완료", nil)

	// 4. RawTransaction 인코딩
	rawTxBytes, err := signedTx.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("트랜잭션 인코딩 실패: %w", err)
	}
	rawTxHex := "0x" + common.Bytes2Hex(rawTxBytes)

	// 5. 트랜잭션 전송
	txHash, err := s.ethereumRPCClient.SendRawTransaction(ctx, rawTxHex)
	if err != nil {
		return "", fmt.Errorf("트랜잭션 전송 실패: %w", err)
	}

	s.logger.Info("Ethereum Propose 트랜잭션 생성 완료", map[string]interface{}{
		"tx_hash": txHash,
	})

	return txHash, nil
}

// CreateApproveTransaction은 Ethereum Multisig Approve 트랜잭션을 생성하고 전송합니다.
func (s *EthereumMultisigService) CreateApproveTransaction(ctx context.Context, network, currency, txID string) (string, error) {
	s.logger.Info("Ethereum Approve 트랜잭션 생성 시작", map[string]interface{}{
		"network": network,
		"tx_id":   txID,
	})

	// 1. CompanyMsigInfo 조회
	companyMsigInfo, err := s.companyMsigRepository.GetByNetwork(ctx, network)
	if err != nil {
		return "", fmt.Errorf("회사 멀티시그 정보 조회 실패: %w", err)
	}

	// 2. Approve 트랜잭션 생성
	tx, err := s.createApproveTransaction(ctx, companyMsigInfo, txID)
	if err != nil {
		return "", fmt.Errorf("Approve 트랜잭션 생성 실패: %w", err)
	}

	// 3. KMS로 서명
	s.logger.Info("Approve 트랜잭션 KMS 서명 시작", map[string]interface{}{
		"key_id": s.mainAdminKeyID,
	})

	chainID := big.NewInt(companyMsigInfo.ChainID)
	signedTx, err := s.ethereumKMSSigner.SignTransaction(tx, s.mainAdminKeyID, chainID)
	if err != nil {
		return "", fmt.Errorf("KMS 서명 실패: %w", err)
	}

	s.logger.Info("Approve 트랜잭션 KMS 서명 완료", nil)

	// 4. RawTransaction 인코딩
	rawTxBytes, err := signedTx.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("트랜잭션 인코딩 실패: %w", err)
	}
	rawTxHex := "0x" + common.Bytes2Hex(rawTxBytes)

	// 5. 트랜잭션 전송
	txHash, err := s.ethereumRPCClient.SendRawTransaction(ctx, rawTxHex)
	if err != nil {
		return "", fmt.Errorf("트랜잭션 전송 실패: %w", err)
	}

	s.logger.Info("Ethereum Approve 트랜잭션 생성 완료", map[string]interface{}{
		"tx_hash": txHash,
	})

	return txHash, nil
}

// createProposeTransaction은 Propose 트랜잭션을 생성합니다.
func (s *EthereumMultisigService) createProposeTransaction(
	ctx context.Context,
	companyMsigInfo *repository.CompanyMsigInfo,
	toAddress, amountStr string,
) (*types.Transaction, error) {
	// 1. ABI 파싱
	parsedABI, err := abi.JSON(strings.NewReader(gnosisSafeABI))
	if err != nil {
		return nil, fmt.Errorf("ABI 파싱 실패: %w", err)
	}

	// 2. Amount 파싱
	amount, ok := new(big.Int).SetString(amountStr, 10)
	if !ok {
		return nil, fmt.Errorf("invalid amount string: %s", amountStr)
	}

	// 3. 함수 호출 데이터 인코딩 (submitETHTransaction)
	inputData, err := parsedABI.Pack("submitETHTransaction", common.HexToAddress(toAddress), amount)
	if err != nil {
		return nil, fmt.Errorf("ABI 패킹 실패: %w", err)
	}

	// 4. From Address (Propose Admin)
	fromAddress := common.HexToAddress(companyMsigInfo.ProposeAdminAddress)
	contractAddress := common.HexToAddress(companyMsigInfo.HotMsigAddress)

	// 5. Nonce 조회
	nonce, err := s.ethereumRPCClient.GetTransactionCount(ctx, companyMsigInfo.ProposeAdminAddress, "pending")
	if err != nil {
		return nil, fmt.Errorf("Nonce 조회 실패: %w", err)
	}

	// 6. Gas Price 조회
	gasPrice, err := s.ethereumRPCClient.GetGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("Gas Price 조회 실패: %w", err)
	}

	// 7. Gas Limit 추정
	estimatedGas, err := s.ethereumRPCClient.EstimateGas(ctx, &ethereum_rpc.Transaction{
		From:     companyMsigInfo.ProposeAdminAddress,
		To:       companyMsigInfo.HotMsigAddress,
		Value:    "0",
		Data:     "0x" + common.Bytes2Hex(inputData),
		GasPrice: gasPrice.String(),
	})
	if err != nil {
		s.logger.Warn("Gas 추정 실패, 기본값 사용", map[string]interface{}{
			"error": err.Error(),
		})
		estimatedGas = 200000 // 기본값
	}

	// 8. Gas Limit에 버퍼 추가 (20%)
	gasLimit := estimatedGas + (estimatedGas / 5)

	// 9. 트랜잭션 생성
	tx := types.NewTransaction(
		nonce,
		contractAddress,
		big.NewInt(0), // value = 0 (함수 호출)
		gasLimit,
		gasPrice,
		inputData,
	)

	s.logger.Debug("Propose 트랜잭션 생성 완료", map[string]interface{}{
		"from":      fromAddress.Hex(),
		"to":        contractAddress.Hex(),
		"nonce":     nonce,
		"gas_limit": gasLimit,
		"gas_price": gasPrice.String(),
	})

	return tx, nil
}

// createApproveTransaction은 Approve 트랜잭션을 생성합니다.
func (s *EthereumMultisigService) createApproveTransaction(
	ctx context.Context,
	companyMsigInfo *repository.CompanyMsigInfo,
	txIDStr string,
) (*types.Transaction, error) {
	// 1. ABI 파싱
	parsedABI, err := abi.JSON(strings.NewReader(gnosisSafeABI))
	if err != nil {
		return nil, fmt.Errorf("ABI 파싱 실패: %w", err)
	}

	// 2. TxID 파싱
	txID, ok := new(big.Int).SetString(txIDStr, 10)
	if !ok {
		return nil, fmt.Errorf("invalid tx ID string: %s", txIDStr)
	}

	// 3. 함수 호출 데이터 인코딩 (confirmTransaction)
	inputData, err := parsedABI.Pack("confirmTransaction", txID)
	if err != nil {
		return nil, fmt.Errorf("ABI 패킹 실패: %w", err)
	}

	// 4. From Address (Approve Admin)
	fromAddress := common.HexToAddress(companyMsigInfo.ApproveAdminAddress)
	contractAddress := common.HexToAddress(companyMsigInfo.HotMsigAddress)

	// 5. Nonce 조회
	nonce, err := s.ethereumRPCClient.GetTransactionCount(ctx, companyMsigInfo.ApproveAdminAddress, "pending")
	if err != nil {
		return nil, fmt.Errorf("Nonce 조회 실패: %w", err)
	}

	// 6. Gas Price 조회
	gasPrice, err := s.ethereumRPCClient.GetGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("Gas Price 조회 실패: %w", err)
	}

	// 7. Gas Limit 추정
	estimatedGas, err := s.ethereumRPCClient.EstimateGas(ctx, &ethereum_rpc.Transaction{
		From:     companyMsigInfo.ApproveAdminAddress,
		To:       companyMsigInfo.HotMsigAddress,
		Value:    "0",
		Data:     "0x" + common.Bytes2Hex(inputData),
		GasPrice: gasPrice.String(),
	})
	if err != nil {
		s.logger.Warn("Gas 추정 실패, 기본값 사용", map[string]interface{}{
			"error": err.Error(),
		})
		estimatedGas = 150000 // 기본값
	}

	// 8. Gas Limit에 버퍼 추가 (20%)
	gasLimit := estimatedGas + (estimatedGas / 5)

	// 9. 트랜잭션 생성
	tx := types.NewTransaction(
		nonce,
		contractAddress,
		big.NewInt(0), // value = 0 (함수 호출)
		gasLimit,
		gasPrice,
		inputData,
	)

	s.logger.Debug("Approve 트랜잭션 생성 완료", map[string]interface{}{
		"from":      fromAddress.Hex(),
		"to":        contractAddress.Hex(),
		"nonce":     nonce,
		"gas_limit": gasLimit,
		"gas_price": gasPrice.String(),
	})

	return tx, nil
}
