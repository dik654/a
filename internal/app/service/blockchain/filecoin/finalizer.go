package filecoin

import (
	"context"
	"fmt"
	"os"

	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// Finalizer는 Filecoin 트랜잭션 완료 처리를 담당하는 구조체입니다.
type Finalizer struct {
	rpcClient      *filecoin_rpc.FilecoinRPCClient
	logger         logger.Logger
	simulationMode bool
	blockListener  *BlockListener // 시뮬레이션 모드에서 블록 높이 조회용
}

// NewFinalizer는 새로운 Filecoin Finalizer를 생성합니다.
func NewFinalizer(rpcClient *filecoin_rpc.FilecoinRPCClient, logger logger.Logger, blockListener *BlockListener) (*Finalizer, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Filecoin RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	simulationMode := os.Getenv("SIMULATION_MODE") == "true"

	return &Finalizer{
		rpcClient:      rpcClient,
		logger:         logger,
		simulationMode: simulationMode,
		blockListener:  blockListener,
	}, nil
}

// FinalizeTransaction은 트랜잭션 완료 상태를 확인하고 최종 업데이트를 수행합니다.
func (f *Finalizer) FinalizeTransaction(ctx context.Context, task *repository.Task) error {
	if task == nil {
		return fmt.Errorf("작업이 nil입니다")
	}

	if task.TxHash == nil || *task.TxHash == "" {
		return fmt.Errorf("트랜잭션 해시가 없습니다")
	}

	f.logger.Info("Filecoin 트랜잭션 완료 처리 시작", map[string]interface{}{
		"task_id":       task.ID,
		"task_uuid":     task.UUID,
		"tx_hash":       *task.TxHash,
		"confirm_block": task.ConfirmationBlock,
	})

	// 1. 메시지 영수증 조회
	receipt, err := f.getTransactionReceipt(ctx, *task.TxHash)
	if err != nil {
		f.logger.Error("트랜잭션 영수증 조회 실패", err, map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": *task.TxHash,
		})
		return fmt.Errorf("트랜잭션 영수증 조회 실패: %w", err)
	}

	// 2. 트랜잭션 상태 확인
	if receipt.ExitCode != 0 {
		f.logger.Error("트랜잭션 실행 실패", fmt.Errorf("exit code: %d", receipt.ExitCode), map[string]interface{}{
			"task_id":   task.ID,
			"tx_hash":   *task.TxHash,
			"exit_code": receipt.ExitCode,
		})
		return fmt.Errorf("트랜잭션 실행 실패: exit code %d", receipt.ExitCode)
	}

	// 3. 확정 블록 확인
	if err := f.verifyConfirmation(ctx, task); err != nil {
		f.logger.Error("확정 블록 확인 실패", err, map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": *task.TxHash,
		})
		return fmt.Errorf("확정 블록 확인 실패: %w", err)
	}

	f.logger.Info("Filecoin 트랜잭션 완료 처리 완료", map[string]interface{}{
		"task_id":       task.ID,
		"task_uuid":     task.UUID,
		"tx_hash":       *task.TxHash,
		"exit_code":     receipt.ExitCode,
		"gas_used":      receipt.GasUsed,
		"confirm_block": task.ConfirmationBlock,
	})

	// TODO: 출금 트랜잭션인 경우 추가 처리 필요
	// 1. msig_transaction_queue에서 tx_uuid로 조회
	// 2. transfer_id가 있으면 출금 트랜잭션
	// 3. CodeVASP ReportTransferResult 호출 (txid, vout 전송)
	// 4. withdraw_records 상태 업데이트
	// 5. vasp_withdraw_record 상태 업데이트
	// 이 로직은 상위 레이어(Finalizer 완료 후 콜백)에서 처리하는 것이 더 적절함

	return nil
}

// getTransactionReceipt는 트랜잭션 영수증을 조회합니다.
func (f *Finalizer) getTransactionReceipt(ctx context.Context, txHash string) (*filecoin_rpc.MessageReceipt, error) {
	if f.simulationMode {
		// 시뮬레이션 모드: 가짜 영수증 반환
		f.logger.Info("시뮬레이션 모드: 가짜 영수증 반환", map[string]interface{}{
			"tx_hash": txHash,
		})
		return &filecoin_rpc.MessageReceipt{
			ExitCode: 0,
			Return:   "",
			GasUsed:  100000,
		}, nil
	}

	// 실제 모드: StateWaitMsg를 사용하여 메시지가 체인에 포함될 때까지 대기
	// confidence는 1로 설정 (즉시 확인)
	receipt, err := f.rpcClient.StateWaitMsg(ctx, txHash, 1)
	if err != nil {
		return nil, fmt.Errorf("StateWaitMsg 실패: %w", err)
	}

	f.logger.Debug("트랜잭션 영수증 조회 완료", map[string]interface{}{
		"tx_hash":   txHash,
		"exit_code": receipt.ExitCode,
		"gas_used":  receipt.GasUsed,
	})

	return receipt, nil
}

// verifyConfirmation은 확정 블록을 확인합니다.
func (f *Finalizer) verifyConfirmation(ctx context.Context, task *repository.Task) error {
	if task.ConfirmationBlock == nil {
		return fmt.Errorf("확정 블록이 설정되지 않았습니다")
	}

	var currentBlockHeight uint64
	var err error

	if f.simulationMode && f.blockListener != nil {
		// 시뮬레이션 모드: BlockListener의 시뮬레이션 블록 높이 사용
		currentBlockHeight, err = f.blockListener.GetCurrentBlockHeight(ctx)
		if err != nil {
			return fmt.Errorf("현재 블록 높이 조회 실패: %w", err)
		}
	} else {
		// 실제 모드: RPC로 체인 헤드 조회
		chainHead, err := f.rpcClient.ChainHead(ctx)
		if err != nil {
			return fmt.Errorf("체인 헤드 조회 실패: %w", err)
		}
		currentBlockHeight = chainHead.Height
	}

	// 확정 블록 확인 (현재 블록이 확정 블록보다 높거나 같은지 확인)
	confirmationBlock := uint64(*task.ConfirmationBlock)
	if currentBlockHeight < confirmationBlock {
		return fmt.Errorf("트랜잭션이 아직 확정되지 않음: 현재 블록=%d, 확정 블록=%d",
			currentBlockHeight, confirmationBlock)
	}

	f.logger.Debug("확정 블록 확인 완료", map[string]interface{}{
		"task_id":        task.ID,
		"current_height": currentBlockHeight,
		"confirm_block":  confirmationBlock,
		"confirmations":  currentBlockHeight - confirmationBlock + 1,
	})

	return nil
}

// WaitForConfirmation은 트랜잭션이 확정될 때까지 대기합니다.
func (f *Finalizer) WaitForConfirmation(ctx context.Context, task *repository.Task, confirmBlock uint64) error {
	if task == nil || task.TxHash == nil {
		return fmt.Errorf("작업 또는 트랜잭션 해시가 nil입니다")
	}

	f.logger.Info("트랜잭션 확정 대기 시작", map[string]interface{}{
		"task_id":       task.ID,
		"tx_hash":       *task.TxHash,
		"confirm_block": confirmBlock,
	})

	// StateWaitMsg를 사용하여 확정 블록까지 대기
	receipt, err := f.rpcClient.StateWaitMsg(ctx, *task.TxHash, confirmBlock)
	if err != nil {
		f.logger.Error("트랜잭션 확정 대기 실패", err, map[string]interface{}{
			"task_id":       task.ID,
			"tx_hash":       *task.TxHash,
			"confirm_block": confirmBlock,
		})
		return fmt.Errorf("트랜잭션 확정 대기 실패: %w", err)
	}

	// 트랜잭션 상태 확인
	if receipt.ExitCode != 0 {
		f.logger.Error("트랜잭션 실행 실패", fmt.Errorf("exit code: %d", receipt.ExitCode), map[string]interface{}{
			"task_id":   task.ID,
			"tx_hash":   *task.TxHash,
			"exit_code": receipt.ExitCode,
		})
		return fmt.Errorf("트랜잭션 실행 실패: exit code %d", receipt.ExitCode)
	}

	f.logger.Info("트랜잭션 확정 완료", map[string]interface{}{
		"task_id":       task.ID,
		"tx_hash":       *task.TxHash,
		"confirm_block": confirmBlock,
		"exit_code":     receipt.ExitCode,
		"gas_used":      receipt.GasUsed,
	})

	return nil
}

// GetTransactionStatus는 트랜잭션 상태를 조회합니다.
func (f *Finalizer) GetTransactionStatus(ctx context.Context, txHash string) (*TransactionStatus, error) {
	// 메시지 조회
	message, err := f.rpcClient.ChainGetMessage(ctx, txHash)
	if err != nil {
		return nil, fmt.Errorf("메시지 조회 실패: %w", err)
	}

	// 영수증 조회
	receipt, err := f.rpcClient.StateGetReceipt(ctx, txHash)
	if err != nil {
		// 영수증이 없는 경우는 아직 처리되지 않았음을 의미
		return &TransactionStatus{
			TxHash:  txHash,
			Status:  "pending",
			Message: message,
			Receipt: nil,
		}, nil
	}

	status := "confirmed"
	if receipt.ExitCode != 0 {
		status = "failed"
	}

	return &TransactionStatus{
		TxHash:  txHash,
		Status:  status,
		Message: message,
		Receipt: receipt,
	}, nil
}

// TransactionStatus는 트랜잭션 상태를 나타내는 구조체입니다.
type TransactionStatus struct {
	TxHash  string                       `json:"tx_hash"`
	Status  string                       `json:"status"`
	Message *filecoin_rpc.Message        `json:"message"`
	Receipt *filecoin_rpc.MessageReceipt `json:"receipt"`
}
