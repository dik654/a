package ethereum

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/kms"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/internal/app/service/interfaces"
)

// Executor는 Ethereum 트랜잭션 실행을 담당하는 구조체입니다.
type Executor struct {
	rpcClient     *ethereum_rpc.EthereumRPCClient
	kmsSigner     *kms.AWSKMSSigner
	logger        logger.Logger
	taskRepo      *repository.TaskRepository
	config        *config.EthereumConfig
	blockListener *BlockListener // 시뮬레이션 모드에서 블록 높이 조회용
}

// NewExecutor는 새로운 Ethereum Executor를 생성합니다.
func NewExecutor(
	rpcClient *ethereum_rpc.EthereumRPCClient,
	logger logger.Logger,
	taskRepo *repository.TaskRepository,
	kmsSigner *kms.AWSKMSSigner,
	ethConfig *config.EthereumConfig,
	blockListener *BlockListener,
) (*Executor, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Ethereum RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}
	if ethConfig == nil {
		return nil, fmt.Errorf("Ethereum Config가 nil입니다")
	}

	return &Executor{
		rpcClient:     rpcClient,
		kmsSigner:     kmsSigner,
		logger:        logger,
		taskRepo:      taskRepo,
		config:        ethConfig,
		blockListener: blockListener,
	}, nil
}

// ExecuteTransaction은 트랜잭션을 실행하고 결과를 반환합니다.
func (e *Executor) ExecuteTransaction(ctx context.Context, task *repository.Task) (*interfaces.ExecutionResult, error) {
	if task == nil {
		return nil, fmt.Errorf("작업이 nil입니다")
	}

	e.logger.Info("Ethereum 트랜잭션 실행 시작", map[string]interface{}{
		"task_id":      task.ID,
		"task_uuid":    task.UUID,
		"from_address": task.FromAddress,
		"to_address":   task.ToAddress,
		"amount":       task.Amount,
		"network":      task.TxNetwork,
	})

	// 1. 트랜잭션 생성
	tx, err := e.buildTransaction(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("트랜잭션 생성 실패: %w", err)
	}

	// 2. 현재 블록 번호 조회
	simulationMode := os.Getenv("SIMULATION_MODE") == "true"
	var currentBlock *big.Int

	if simulationMode && e.blockListener != nil {
		// 시뮬레이션 모드: BlockListener의 시뮬레이션 블록 높이 사용
		blockHeight, err := e.blockListener.GetCurrentBlockHeight(ctx)
		if err != nil {
			return nil, fmt.Errorf("블록 높이 조회 실패: %w", err)
		}
		currentBlock = new(big.Int).SetUint64(blockHeight)
	} else {
		// 실제 모드: RPC 호출
		var err error
		currentBlock, err = e.rpcClient.GetLatestBlockNumber(ctx)
		if err != nil {
			return nil, fmt.Errorf("현재 블록 번호 조회 실패: %w", err)
		}
	}

	// 3. 확정 블록 계산
	confirmations := int64(e.config.ConfirmBlock)
	confirmBlock := currentBlock.Int64() + confirmations

	// 4. 시뮬레이션 모드 체크
	var txHash string

	if simulationMode {
		// 시뮬레이션 모드: 가짜 트랜잭션 해시 생성
		txHash = e.simulateTransactionSend(ctx, tx, task)
		e.logger.Info("트랜잭션 전송 시뮬레이션 완료", map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": txHash,
		})
	} else {
		// 실제 모드: KMS로 서명 후 전송
		if e.kmsSigner == nil {
			return nil, fmt.Errorf("실제 모드에서 KMS Signer가 필요합니다. SIMULATION_MODE=true로 실행하거나 KMS 자격 증명을 설정하세요")
		}

		// 5. KMS로 서명
		chainID := big.NewInt(e.config.ChainId)
		keyId := os.Getenv("MAIN_AWS_KEY_ID")
		if keyId == "" {
			return nil, fmt.Errorf("MAIN_AWS_KEY_ID 환경변수가 설정되지 않았습니다")
		}

		signedTx, err := e.kmsSigner.SignTransaction(tx, keyId, chainID)
		if err != nil {
			return nil, fmt.Errorf("트랜잭션 서명 실패: %w", err)
		}

		e.logger.Info("트랜잭션 서명 완료", map[string]interface{}{
			"task_id":  task.ID,
			"chain_id": chainID.String(),
		})

		// 6. 트랜잭션 전송
		err = e.rpcClient.GetEthClient().SendTransaction(ctx, signedTx)
		if err != nil {
			return nil, fmt.Errorf("트랜잭션 전송 실패: %w", err)
		}

		txHash = signedTx.Hash().Hex()
		e.logger.Info("트랜잭션 전송 완료", map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": txHash,
		})
	}

	// 7. 트랜잭션 해시 즉시 저장 (idempotency 보장)
	if e.taskRepo != nil {
		blockNum := uint64(currentBlock.Int64())
		task.TxHash = &txHash
		task.BlockNumber = &blockNum
		// 상태 역행 방지를 위해 UpdateIfNotDoneOrFailed 사용
		updated, err := e.taskRepo.UpdateIfNotDoneOrFailed(ctx, task)
		if err != nil {
			e.logger.Error("트랜잭션 해시 저장 실패", err, map[string]interface{}{
				"task_id": task.ID,
				"tx_hash": txHash,
			})
			// 트랜잭션은 이미 전송되었으므로 에러를 반환하지 않음
		} else if !updated {
			e.logger.Warn("작업이 이미 완료되었거나 실패하여 tx_hash 업데이트되지 않음", map[string]interface{}{
				"task_id": task.ID,
				"tx_hash": txHash,
			})
		}
	}

	// 8. 결과 반환
	return &interfaces.ExecutionResult{
		TxHash:       txHash,
		BlockNumber:  uint64(currentBlock.Int64()),
		ConfirmBlock: uint64(confirmBlock),
	}, nil
}

// buildTransaction은 트랜잭션을 생성합니다.
func (e *Executor) buildTransaction(ctx context.Context, task *repository.Task) (*types.Transaction, error) {
	// 1. 주소 변환
	fromAddress := common.HexToAddress(task.FromAddress)
	toAddress := common.HexToAddress(task.ToAddress)

	// 2. Nonce 조회
	nonce, err := e.rpcClient.GetEthClient().PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return nil, fmt.Errorf("Nonce 조회 실패: %w", err)
	}

	e.logger.Debug("Nonce 조회 완료", map[string]interface{}{
		"task_id":      task.ID,
		"from_address": task.FromAddress,
		"nonce":        nonce,
	})

	// 3. Amount 파싱
	value, ok := new(big.Int).SetString(task.Amount, 10)
	if !ok {
		return nil, fmt.Errorf("금액 파싱 실패: %s", task.Amount)
	}

	// 4. Gas Price 조회
	gasPrice, err := e.rpcClient.GetEthClient().SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("가스 가격 조회 실패: %w", err)
	}

	e.logger.Debug("가스 가격 조회 완료", map[string]interface{}{
		"task_id":   task.ID,
		"gas_price": gasPrice.String(),
	})

	// 5. Gas Limit 추정
	// 간단한 ETH 전송의 경우 기본값 21000 사용
	gasLimit := uint64(21000)

	e.logger.Debug("가스 한도 설정", map[string]interface{}{
		"task_id":   task.ID,
		"gas_limit": gasLimit,
	})

	// 6. Legacy 트랜잭션 생성 (types.NewTransaction 사용)
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

	e.logger.Info("트랜잭션 생성 완료", map[string]interface{}{
		"task_id":   task.ID,
		"from":      task.FromAddress,
		"to":        task.ToAddress,
		"value":     value.String(),
		"gas_limit": gasLimit,
		"gas_price": gasPrice.String(),
		"nonce":     nonce,
	})

	return tx, nil
}

// simulateTransactionSend는 개발 환경에서 트랜잭션 전송을 시뮬레이션합니다.
func (e *Executor) simulateTransactionSend(ctx context.Context, tx *types.Transaction, task *repository.Task) string {
	// 시뮬레이션용 트랜잭션 해시 생성
	timestamp := time.Now().UnixNano()
	txHash := fmt.Sprintf("0x%x", timestamp)

	e.logger.Debug("시뮬레이션 트랜잭션 생성", map[string]interface{}{
		"task_id": task.ID,
		"tx_hash": txHash,
		"nonce":   tx.Nonce(),
		"value":   tx.Value().String(),
		"gas":     tx.Gas(),
	})

	return txHash
}
