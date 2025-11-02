package filecoin

import (
	"context"
	"fmt"
	"math/big"
	"os"

	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// Preflight는 Filecoin 트랜잭션 실행 전 검증을 담당하는 구조체입니다.
type Preflight struct {
	rpcClient      *filecoin_rpc.FilecoinRPCClient
	logger         logger.Logger
	simulationMode bool
}

// NewPreflight는 새로운 Filecoin Preflight를 생성합니다.
func NewPreflight(rpcClient *filecoin_rpc.FilecoinRPCClient, logger logger.Logger) (*Preflight, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Filecoin RPC 클라이언트가 nil입니다")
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

	p.logger.Info("Filecoin 트랜잭션 검증 시작", map[string]interface{}{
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

	// 2. 발신자 액터 상태 확인
	if err := p.validateSenderActor(ctx, task.FromAddress); err != nil {
		p.logger.Error("발신자 액터 상태 확인 실패", err, map[string]interface{}{
			"task_id":      task.ID,
			"from_address": task.FromAddress,
		})
		return fmt.Errorf("발신자 액터 상태 확인 실패: %w", err)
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

	// 4. 수신자 주소 확인
	if err := p.validateReceiverAddress(ctx, task.ToAddress); err != nil {
		p.logger.Error("수신자 주소 확인 실패", err, map[string]interface{}{
			"task_id":    task.ID,
			"to_address": task.ToAddress,
		})
		return fmt.Errorf("수신자 주소 확인 실패: %w", err)
	}

	p.logger.Info("Filecoin 트랜잭션 검증 완료", map[string]interface{}{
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

	// 주소 형식 검증 (Filecoin 주소는 f1, f2, f3, f4로 시작)
	if len(fromAddress) < 2 || fromAddress[0] != 'f' {
		return fmt.Errorf("잘못된 발신자 주소 형식: %s", fromAddress)
	}

	if len(toAddress) < 2 || toAddress[0] != 'f' {
		return fmt.Errorf("잘못된 수신자 주소 형식: %s", toAddress)
	}

	return nil
}

// validateSenderActor는 발신자 액터 상태를 확인합니다.
func (p *Preflight) validateSenderActor(ctx context.Context, fromAddress string) error {
	// 시뮬레이션 모드에서는 RPC 호출을 스킵합니다
	if p.simulationMode {
		p.logger.Debug("시뮬레이션 모드: 발신자 액터 상태 확인 스킵", map[string]interface{}{
			"from_address": fromAddress,
		})
		return nil
	}

	actor, err := p.rpcClient.StateGetActor(ctx, fromAddress)
	if err != nil {
		return fmt.Errorf("발신자 액터 조회 실패: %w", err)
	}

	if actor == nil {
		return fmt.Errorf("발신자 액터가 존재하지 않습니다: %s", fromAddress)
	}

	// 액터 상태 확인
	if code, ok := actor["Code"].(string); ok && code == "" {
		return fmt.Errorf("발신자 액터 코드가 비어있습니다: %s", fromAddress)
	}

	p.logger.Debug("발신자 액터 상태 확인 완료", map[string]interface{}{
		"from_address": fromAddress,
		"actor":        actor,
	})

	return nil
}

// validateBalance는 발신자 잔액을 확인합니다.
func (p *Preflight) validateBalance(ctx context.Context, fromAddress, amount string) error {
	// 시뮬레이션 모드에서는 RPC 호출을 스킵합니다
	if p.simulationMode {
		p.logger.Debug("시뮬레이션 모드: 잔액 확인 스킵", map[string]interface{}{
			"from_address": fromAddress,
			"amount":       amount,
		})
		return nil
	}

	// 액터 정보 조회
	actor, err := p.rpcClient.StateGetActor(ctx, fromAddress)
	if err != nil {
		return fmt.Errorf("액터 정보 조회 실패: %w", err)
	}

	// 잔액 추출
	balance, ok := actor["Balance"].(string)
	if !ok {
		return fmt.Errorf("잔액 정보를 찾을 수 없습니다: %s", fromAddress)
	}

	// 잔액 파싱 (big.Int 사용 - Filecoin은 attoFIL 단위로 매우 큰 숫자)
	currentBalance := new(big.Int)
	currentBalance, ok = currentBalance.SetString(balance, 10)
	if !ok {
		return fmt.Errorf("잔액 파싱 실패: %s", balance)
	}

	// 전송 금액 파싱 (big.Int 사용)
	transferAmount := new(big.Int)
	transferAmount, ok = transferAmount.SetString(amount, 10)
	if !ok {
		return fmt.Errorf("전송 금액 파싱 실패: %s", amount)
	}

	// 잔액 부족 확인
	if currentBalance.Cmp(transferAmount) < 0 {
		return fmt.Errorf("잔액 부족: 현재=%s, 필요=%s", currentBalance.String(), transferAmount.String())
	}

	// 남은 잔액 계산
	remainingBalance := new(big.Int).Sub(currentBalance, transferAmount)

	p.logger.Debug("잔액 확인 완료", map[string]interface{}{
		"from_address":      fromAddress,
		"current_balance":   currentBalance.String(),
		"transfer_amount":   transferAmount.String(),
		"remaining_balance": remainingBalance.String(),
	})

	return nil
}

// validateReceiverAddress는 수신자 주소를 확인합니다.
func (p *Preflight) validateReceiverAddress(ctx context.Context, toAddress string) error {
	// 시뮬레이션 모드에서는 RPC 호출을 스킵합니다
	if p.simulationMode {
		p.logger.Debug("시뮬레이션 모드: 수신자 주소 확인 스킵", map[string]interface{}{
			"to_address": toAddress,
		})
		return nil
	}

	// 수신자 액터 존재 여부 확인
	actor, err := p.rpcClient.StateGetActor(ctx, toAddress)
	if err != nil {
		// 액터가 존재하지 않는 경우도 유효할 수 있음 (새로운 주소)
		p.logger.Debug("수신자 액터 조회 실패 (새로운 주소일 수 있음)", map[string]interface{}{
			"to_address": toAddress,
			"error":      err.Error(),
		})
		return nil
	}

	if actor != nil {
		p.logger.Debug("수신자 액터 확인 완료", map[string]interface{}{
			"to_address": toAddress,
			"actor":      actor,
		})
	}

	return nil
}
