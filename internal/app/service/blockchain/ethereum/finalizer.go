package ethereum

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common/hexutil"

	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// Finalizer는 Ethereum 트랜잭션 완료 처리를 담당하는 구조체입니다.
type Finalizer struct {
	rpcClient      *ethereum_rpc.EthereumRPCClient
	logger         logger.Logger
	simulationMode bool
	blockListener  *BlockListener // 시뮬레이션 모드에서 블록 높이 조회용
}

// NewFinalizer는 새로운 Ethereum Finalizer를 생성합니다.
func NewFinalizer(rpcClient *ethereum_rpc.EthereumRPCClient, logger logger.Logger, blockListener *BlockListener) (*Finalizer, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Ethereum RPC 클라이언트가 nil입니다")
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

	f.logger.Info("Ethereum 트랜잭션 완료 처리 시작", map[string]interface{}{
		"task_id":       task.ID,
		"task_uuid":     task.TxUUID,
		"tx_hash":       *task.TxHash,
		"confirm_block": task.ConfirmationBlock,
	})

	// 1. 트랜잭션 영수증 조회
	receipt, err := f.getTransactionReceipt(ctx, *task.TxHash)
	if err != nil {
		f.logger.Error("트랜잭션 영수증 조회 실패", err, map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": *task.TxHash,
		})
		return fmt.Errorf("트랜잭션 영수증 조회 실패: %w", err)
	}

	// 2. 트랜잭션 상태 확인
	if receipt.Status != "0x1" {
		f.logger.Error("트랜잭션 실행 실패", fmt.Errorf("status: %s", receipt.Status), map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": *task.TxHash,
			"status":  receipt.Status,
		})
		return fmt.Errorf("트랜잭션 실행 실패: status %s", receipt.Status)
	}

	// 3. 확정 블록 확인
	if err := f.verifyConfirmation(ctx, task); err != nil {
		f.logger.Error("확정 블록 확인 실패", err, map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": *task.TxHash,
		})
		return fmt.Errorf("확정 블록 확인 실패: %w", err)
	}

	f.logger.Info("Ethereum 트랜잭션 완료 처리 완료", map[string]interface{}{
		"task_id":       task.ID,
		"task_uuid":     task.TxUUID,
		"tx_hash":       *task.TxHash,
		"status":        receipt.Status,
		"gas_used":      receipt.GasUsed,
		"block_number":  receipt.BlockNumber,
		"confirm_block": task.ConfirmationBlock,
	})

	return nil
}

// getTransactionReceipt는 트랜잭션 영수증을 조회합니다.
func (f *Finalizer) getTransactionReceipt(ctx context.Context, txHash string) (*ethereum_rpc.TransactionReceipt, error) {
	if f.simulationMode {
		// 시뮬레이션 모드: 가짜 영수증 반환
		return f.simulateTransactionReceipt(ctx, txHash)
	}

	receipt, err := f.rpcClient.GetTransactionReceipt(ctx, txHash)
	if err != nil {
		return nil, fmt.Errorf("GetTransactionReceipt 실패: %w", err)
	}

	if receipt == nil {
		return nil, fmt.Errorf("트랜잭션 영수증이 없습니다: %s", txHash)
	}

	f.logger.Debug("트랜잭션 영수증 조회 완료", map[string]interface{}{
		"tx_hash":           txHash,
		"status":            receipt.Status,
		"block_number":      receipt.BlockNumber,
		"gas_used":          receipt.GasUsed,
		"transaction_index": receipt.TransactionIndex,
	})

	return receipt, nil
}

// simulateTransactionReceipt는 시뮬레이션 모드에서 가짜 트랜잭션 영수증을 생성합니다.
func (f *Finalizer) simulateTransactionReceipt(ctx context.Context, txHash string) (*ethereum_rpc.TransactionReceipt, error) {
	f.logger.Info("트랜잭션 영수증 시뮬레이션", map[string]interface{}{
		"tx_hash": txHash,
	})

	// 가짜 영수증 생성
	receipt := &ethereum_rpc.TransactionReceipt{
		TransactionHash:  txHash,
		Status:           "0x1",      // 성공
		BlockNumber:      "0x90f8c7", // 9514183 (16진수)
		GasUsed:          "0x5208",   // 21000
		TransactionIndex: "0x0",
		Logs:             []ethereum_rpc.Log{},
	}

	f.logger.Debug("시뮬레이션 트랜잭션 영수증 생성", map[string]interface{}{
		"tx_hash":           txHash,
		"status":            receipt.Status,
		"block_number":      receipt.BlockNumber,
		"gas_used":          receipt.GasUsed,
		"transaction_index": receipt.TransactionIndex,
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
		// 실제 모드: RPC로 최신 블록 조회
		latestBlock, err := f.rpcClient.GetLatestBlockNumber(ctx)
		if err != nil {
			return fmt.Errorf("최신 블록 번호 조회 실패: %w", err)
		}
		currentBlockHeight = latestBlock.Uint64()
	}

	// 확정 블록 확인 (현재 블록이 확정 블록보다 높거나 같은지 확인)
	confirmationBlock := uint64(*task.ConfirmationBlock)
	if currentBlockHeight < confirmationBlock {
		return fmt.Errorf("트랜잭션이 아직 확정되지 않음: 현재 블록=%d, 확정 블록=%d",
			currentBlockHeight, confirmationBlock)
	}

	// 확정 수 계산 (Ethereum은 12개 블록 확정)
	confirmations := currentBlockHeight - confirmationBlock + 1
	minConfirmations := uint64(12)

	if confirmations < minConfirmations {
		return fmt.Errorf("확정 수 부족: 현재=%d, 필요=%d", confirmations, minConfirmations)
	}

	f.logger.Debug("확정 블록 확인 완료", map[string]interface{}{
		"task_id":           task.ID,
		"current_height":    currentBlockHeight,
		"confirm_block":     confirmationBlock,
		"confirmations":     confirmations,
		"min_confirmations": minConfirmations,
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

	// 최소 확정 수
	minConfirmations := uint64(12)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// 현재 블록 조회
			latestBlock, err := f.rpcClient.GetLatestBlockNumber(ctx)
			if err != nil {
				f.logger.Error("최신 블록 번호 조회 실패", err, map[string]interface{}{
					"task_id": task.ID,
				})
				return fmt.Errorf("최신 블록 번호 조회 실패: %w", err)
			}

			// 확정 수 계산
			confirmations := latestBlock.Uint64() - confirmBlock + 1

			if confirmations >= minConfirmations {
				f.logger.Info("트랜잭션 확정 완료", map[string]interface{}{
					"task_id":       task.ID,
					"tx_hash":       *task.TxHash,
					"confirm_block": confirmBlock,
					"confirmations": confirmations,
				})
				return nil
			}

			f.logger.Debug("확정 대기 중", map[string]interface{}{
				"task_id":           task.ID,
				"current_height":    latestBlock.Uint64(),
				"confirm_block":     confirmBlock,
				"confirmations":     confirmations,
				"min_confirmations": minConfirmations,
			})

			// 10초 대기
			time.Sleep(10 * time.Second)
		}
	}
}

// GetTransactionStatus는 트랜잭션 상태를 조회합니다.
func (f *Finalizer) GetTransactionStatus(ctx context.Context, txHash string) (*TransactionStatus, error) {
	// 영수증 조회
	receipt, err := f.rpcClient.GetTransactionReceipt(ctx, txHash)
	if err != nil {
		// 영수증이 없는 경우는 아직 처리되지 않았음을 의미
		return &TransactionStatus{
			TxHash:  txHash,
			Status:  "pending",
			Receipt: nil,
		}, nil
	}

	status := "confirmed"
	if receipt.Status != "0x1" {
		status = "failed"
	}

	// 블록 번호 파싱
	blockNumber, err := hexutil.DecodeUint64(receipt.BlockNumber)
	if err != nil {
		return nil, fmt.Errorf("블록 번호 파싱 실패: %w", err)
	}

	return &TransactionStatus{
		TxHash:      txHash,
		Status:      status,
		BlockNumber: blockNumber,
		Receipt:     receipt,
	}, nil
}

// GetConfirmationCount는 확정 수를 조회합니다.
func (f *Finalizer) GetConfirmationCount(ctx context.Context, txHash string) (uint64, error) {
	// 영수증 조회
	receipt, err := f.rpcClient.GetTransactionReceipt(ctx, txHash)
	if err != nil {
		return 0, fmt.Errorf("트랜잭션 영수증 조회 실패: %w", err)
	}

	// 블록 번호 파싱
	blockNumber, err := hexutil.DecodeUint64(receipt.BlockNumber)
	if err != nil {
		return 0, fmt.Errorf("블록 번호 파싱 실패: %w", err)
	}

	// 현재 블록 조회
	latestBlock, err := f.rpcClient.GetLatestBlockNumber(ctx)
	if err != nil {
		return 0, fmt.Errorf("최신 블록 번호 조회 실패: %w", err)
	}

	// 확정 수 계산
	confirmations := latestBlock.Uint64() - blockNumber + 1

	return confirmations, nil
}

// TransactionStatus는 트랜잭션 상태를 나타내는 구조체입니다.
type TransactionStatus struct {
	TxHash      string                           `json:"tx_hash"`
	Status      string                           `json:"status"`
	BlockNumber uint64                           `json:"block_number"`
	Receipt     *ethereum_rpc.TransactionReceipt `json:"receipt"`
}
