package ethereum

import (
	"context"
	"fmt"
	"math/big"
	"os"

	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"

	"github.com/ethereum/go-ethereum/common/hexutil"
)

// Preflight는 Ethereum 트랜잭션 실행 전 검증을 담당하는 구조체입니다.
type Preflight struct {
	rpcClient      *ethereum_rpc.EthereumRPCClient
	logger         logger.Logger
	simulationMode bool
}

// NewPreflight는 새로운 Ethereum Preflight를 생성합니다.
func NewPreflight(rpcClient *ethereum_rpc.EthereumRPCClient, logger logger.Logger) (*Preflight, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Ethereum RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	simulationMode := os.Getenv("SIMULATION_MODE") == "true"

	return &Preflight{
		rpcClient:      rpcClient,
		logger:         logger,
		simulationMode: simulationMode,
	}, nil
}

// ValidateTransaction은 트랜잭션 실행 가능 여부를 검증합니다.
func (p *Preflight) ValidateTransaction(ctx context.Context, task *repository.Task) error {
	if task == nil {
		return fmt.Errorf("작업이 nil입니다")
	}

	p.logger.Info("Ethereum 트랜잭션 검증 시작", map[string]interface{}{
		"task_id":      task.ID,
		"task_uuid":    task.UUID,
		"from_address": task.FromAddress,
		"to_address":   task.ToAddress,
		"amount":       task.Amount,
		"network":      task.Network,
	})

	// 1. 주소 유효성 검증
	if err := p.validateAddresses(ctx, task.FromAddress, task.ToAddress); err != nil {
		p.logger.Error("주소 유효성 검증 실패", err, map[string]interface{}{
			"task_id":      task.ID,
			"from_address": task.FromAddress,
			"to_address":   task.ToAddress,
		})
		return fmt.Errorf("주소 유효성 검증 실패: %w", err)
	}

	// 2. nonce 확인
	if err := p.validateNonce(ctx, task.FromAddress); err != nil {
		p.logger.Error("nonce 확인 실패", err, map[string]interface{}{
			"task_id":      task.ID,
			"from_address": task.FromAddress,
		})
		return fmt.Errorf("nonce 확인 실패: %w", err)
	}

	// 3. 잔액 확인
	if err := p.validateBalance(ctx, task.FromAddress, task.Amount); err != nil {
		p.logger.Error("잔액 확인 실패", err, map[string]interface{}{
			"task_id":      task.ID,
			"from_address": task.FromAddress,
			"amount":       task.Amount,
		})
		return fmt.Errorf("잔액 확인 실패: %w", err)
	}

	// 4. 가스 추정
	if err := p.validateGas(ctx, task); err != nil {
		p.logger.Error("가스 추정 실패", err, map[string]interface{}{
			"task_id": task.ID,
		})
		return fmt.Errorf("가스 추정 실패: %w", err)
	}

	p.logger.Info("Ethereum 트랜잭션 검증 완료", map[string]interface{}{
		"task_id":   task.ID,
		"task_uuid": task.UUID,
	})

	return nil
}

// validateAddresses는 주소 유효성을 검증합니다.
func (p *Preflight) validateAddresses(ctx context.Context, fromAddress, toAddress string) error {
	// 발신자 주소 검증
	if fromAddress == "" {
		return fmt.Errorf("발신자 주소가 비어있습니다")
	}

	// 수신자 주소 검증
	if toAddress == "" {
		return fmt.Errorf("수신자 주소가 비어있습니다")
	}

	// Ethereum 주소 형식 검증 (0x로 시작하고 42자리)
	if len(fromAddress) != 42 || fromAddress[:2] != "0x" {
		return fmt.Errorf("잘못된 발신자 주소 형식: %s", fromAddress)
	}

	if len(toAddress) != 42 || toAddress[:2] != "0x" {
		return fmt.Errorf("잘못된 수신자 주소 형식: %s", toAddress)
	}

	// hexutil로 주소 유효성 검증
	if !isValidHex(fromAddress) {
		return fmt.Errorf("잘못된 발신자 주소 hex 형식: %s", fromAddress)
	}

	if !isValidHex(toAddress) {
		return fmt.Errorf("잘못된 수신자 주소 hex 형식: %s", toAddress)
	}

	return nil
}

// isValidHex는 hex 문자열이 유효한지 확인합니다.
func isValidHex(s string) bool {
	if len(s) < 2 || s[:2] != "0x" {
		return false
	}

	for i := 2; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}

	return true
}

// validateNonce는 nonce를 확인합니다.
func (p *Preflight) validateNonce(ctx context.Context, fromAddress string) error {
	if p.simulationMode {
		// 시뮬레이션 모드: RPC 호출 건너뛰기
		p.logger.Debug("시뮬레이션 모드: nonce 확인 생략", map[string]interface{}{
			"from_address": fromAddress,
		})
		return nil
	}

	// 현재 nonce 조회
	nonce, err := p.rpcClient.GetTransactionCount(ctx, fromAddress, "latest")
	if err != nil {
		return fmt.Errorf("nonce 조회 실패: %w", err)
	}

	p.logger.Debug("nonce 확인 완료", map[string]interface{}{
		"from_address": fromAddress,
		"nonce":        nonce,
	})

	return nil
}

// validateBalance는 발신자 잔액을 확인합니다.
func (p *Preflight) validateBalance(ctx context.Context, fromAddress, amount string) error {
	if p.simulationMode {
		// 시뮬레이션 모드: RPC 호출 건너뛰기
		p.logger.Debug("시뮬레이션 모드: 잔액 확인 생략", map[string]interface{}{
			"from_address": fromAddress,
			"amount":       amount,
		})
		return nil
	}

	// 현재 잔액 조회
	balance, err := p.rpcClient.GetBalance(ctx, fromAddress, "latest")
	if err != nil {
		return fmt.Errorf("잔액 조회 실패: %w", err)
	}

	// 전송 금액 파싱
	transferAmount, ok := new(big.Int).SetString(amount, 10)
	if !ok {
		return fmt.Errorf("전송 금액 파싱 실패: %s", amount)
	}

	// 가스 가격 조회
	gasPrice, err := p.rpcClient.GetGasPrice(ctx)
	if err != nil {
		return fmt.Errorf("가스 가격 조회 실패: %w", err)
	}

	// 기본 가스 한도 (21000)
	gasLimit := big.NewInt(21000)

	// 가스 비용 계산
	gasCost := new(big.Int).Mul(gasPrice, gasLimit)

	// 총 필요 금액 (전송 금액 + 가스 비용)
	totalRequired := new(big.Int).Add(transferAmount, gasCost)

	// 잔액 부족 확인
	if balance.Cmp(totalRequired) < 0 {
		return fmt.Errorf("잔액 부족: 현재=%s, 필요=%s (전송=%s + 가스=%s)",
			balance.String(), totalRequired.String(), transferAmount.String(), gasCost.String())
	}

	p.logger.Debug("잔액 확인 완료", map[string]interface{}{
		"from_address":      fromAddress,
		"current_balance":   balance.String(),
		"transfer_amount":   transferAmount.String(),
		"gas_cost":          gasCost.String(),
		"total_required":    totalRequired.String(),
		"remaining_balance": new(big.Int).Sub(balance, totalRequired).String(),
	})

	return nil
}

// validateGas는 가스를 추정합니다.
func (p *Preflight) validateGas(ctx context.Context, task *repository.Task) error {
	if p.simulationMode {
		// 시뮬레이션 모드: RPC 호출 건너뛰기
		p.logger.Debug("시뮬레이션 모드: 가스 추정 생략", map[string]interface{}{
			"task_id": task.ID,
		})
		return nil
	}

	// Amount를 16진수로 변환
	amountBig, ok := new(big.Int).SetString(task.Amount, 10)
	if !ok {
		return fmt.Errorf("금액 파싱 실패: %s", task.Amount)
	}
	valueHex := hexutil.EncodeBig(amountBig)

	// 트랜잭션 객체 생성
	tx := &ethereum_rpc.Transaction{
		From:  task.FromAddress,
		To:    task.ToAddress,
		Value: valueHex,
		Data:  "0x", // 기본 전송은 데이터 없음
	}

	// 가스 추정
	estimatedGas, err := p.rpcClient.EstimateGas(ctx, tx)
	if err != nil {
		return fmt.Errorf("가스 추정 실패: %w", err)
	}

	// 가스 한도 확인 (최대 100만)
	maxGasLimit := uint64(1000000)
	if estimatedGas > maxGasLimit {
		return fmt.Errorf("추정 가스가 너무 높음: %d > %d", estimatedGas, maxGasLimit)
	}

	p.logger.Debug("가스 추정 완료", map[string]interface{}{
		"task_id":       task.ID,
		"estimated_gas": estimatedGas,
		"max_gas_limit": maxGasLimit,
	})

	return nil
}
