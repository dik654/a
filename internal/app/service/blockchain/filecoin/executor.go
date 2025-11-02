package filecoin

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	gobig "math/big"
	"os"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/kms"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/internal/app/service/interfaces"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	"github.com/filecoin-project/go-state-types/big"
	lotustypes "github.com/filecoin-project/lotus/chain/types"
)

// Executor는 Filecoin 트랜잭션 실행을 담당하는 구조체입니다.
type Executor struct {
	rpcClient      *filecoin_rpc.FilecoinRPCClient
	logger         logger.Logger
	simulationMode bool
	kmsSigner      *kms.FilecoinKMSSigner
	blockListener  *BlockListener // 시뮬레이션 모드에서 블록 높이 조회용
}

// Filecoin 메시지는 lotustypes.Message를 직접 사용합니다

// NewExecutor는 새로운 Filecoin Executor를 생성합니다.
func NewExecutor(rpcClient *filecoin_rpc.FilecoinRPCClient, logger logger.Logger, kmsSigner *kms.FilecoinKMSSigner, blockListener *BlockListener) (*Executor, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Filecoin RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	simulationMode := os.Getenv("SIMULATION_MODE") == "true"

	return &Executor{
		rpcClient:      rpcClient,
		logger:         logger,
		simulationMode: simulationMode,
		kmsSigner:      kmsSigner,
		blockListener:  blockListener,
	}, nil
}

// ExecuteTransaction은 트랜잭션을 실행하고 결과를 반환합니다.
func (e *Executor) ExecuteTransaction(ctx context.Context, task *repository.Task) (*interfaces.ExecutionResult, error) {
	if task == nil {
		return nil, fmt.Errorf("작업이 nil입니다")
	}

	e.logger.Info("Filecoin 트랜잭션 실행 시작", map[string]interface{}{
		"task_id":      task.ID,
		"task_uuid":    task.UUID,
		"from_address": task.FromAddress,
		"to_address":   task.ToAddress,
		"amount":       task.Amount,
		"network":      task.Network,
		"simulation":   e.simulationMode,
	})

	var txHash string
	var blockNumber uint64
	var err error

	if e.simulationMode {
		// 시뮬레이션 모드: 가짜 트랜잭션 생성
		txHash, blockNumber, err = e.simulateTransaction(ctx, task)
		if err != nil {
			return nil, fmt.Errorf("시뮬레이션 실패: %w", err)
		}

		e.logger.Info("Filecoin 트랜잭션 시뮬레이션 완료", map[string]interface{}{
			"task_id":      task.ID,
			"tx_hash":      txHash,
			"block_number": blockNumber,
		})
	} else {
		// 실제 모드: hint 방식으로 트랜잭션 전송
		if e.kmsSigner == nil {
			return nil, fmt.Errorf("실제 모드에서 KMS Signer가 필요합니다. SIMULATION_MODE=true로 실행하거나 KMS 자격 증명을 설정하세요")
		}

		txHash, blockNumber, err = e.executeRealTransaction(ctx, task)
		if err != nil {
			return nil, fmt.Errorf("실제 트랜잭션 전송 실패: %w", err)
		}

		e.logger.Info("Filecoin 트랜잭션 전송 완료", map[string]interface{}{
			"task_id":      task.ID,
			"tx_hash":      txHash,
			"block_number": blockNumber,
		})
	}

	// 확정 블록 계산 (현재 블록 + 5)
	confirmBlock := blockNumber + 5

	e.logger.Info("Filecoin 트랜잭션 실행 완료", map[string]interface{}{
		"task_id":       task.ID,
		"task_uuid":     task.UUID,
		"tx_hash":       txHash,
		"block_number":  blockNumber,
		"confirm_block": confirmBlock,
	})

	return &interfaces.ExecutionResult{
		TxHash:       txHash,
		BlockNumber:  blockNumber,
		ConfirmBlock: confirmBlock,
		Success:      true,
	}, nil
}

// simulateTransaction은 시뮬레이션 모드에서 가짜 트랜잭션을 생성합니다.
func (e *Executor) simulateTransaction(ctx context.Context, task *repository.Task) (string, uint64, error) {
	// 현재 블록 높이 조회
	var blockNumber uint64
	var err error

	if e.simulationMode && e.blockListener != nil {
		// 시뮬레이션 모드: BlockListener의 시뮬레이션 블록 높이 사용
		blockNumber, err = e.blockListener.GetCurrentBlockHeight(ctx)
		if err != nil {
			return "", 0, fmt.Errorf("블록 높이 조회 실패: %w", err)
		}
	} else {
		// 실제 모드 또는 BlockListener가 없는 경우: RPC 호출
		chainHead, err := e.rpcClient.ChainHead(ctx)
		if err != nil {
			// 시뮬레이션 모드에서는 RPC 실패 시 가짜 블록 높이 사용
			e.logger.Warn("체인 헤드 조회 실패, 가짜 블록 높이 사용", map[string]interface{}{
				"error": err.Error(),
			})
			chainHead = &filecoin_rpc.ChainHead{
				Height: 3149138, // 기본 블록 높이
			}
		}
		blockNumber = chainHead.Height
	}

	// 가짜 트랜잭션 해시 생성 (Filecoin CID 형식)
	hashInput := fmt.Sprintf("%s:%s:%s:%d:%d",
		task.FromAddress,
		task.ToAddress,
		task.Amount,
		task.ID,
		time.Now().UnixNano(),
	)
	hash := sha256.Sum256([]byte(hashInput))
	txHash := "bafy" + hex.EncodeToString(hash[:])[:58] // Filecoin CID 형식

	e.logger.Info("Filecoin 트랜잭션 시뮬레이션", map[string]interface{}{
		"task_id":      task.ID,
		"from":         task.FromAddress,
		"to":           task.ToAddress,
		"amount":       task.Amount,
		"tx_hash":      txHash,
		"block_number": blockNumber,
		"simulation":   e.simulationMode,
	})

	return txHash, blockNumber, nil
}

// executeRealTransaction은 실제 Filecoin 트랜잭션을 전송합니다.
func (e *Executor) executeRealTransaction(ctx context.Context, task *repository.Task) (string, uint64, error) {
	e.logger.Info("실제 Filecoin 트랜잭션 전송 시작", map[string]interface{}{
		"task_id": task.ID,
		"from":    task.FromAddress,
		"to":      task.ToAddress,
		"amount":  task.Amount,
	})

	// 1. Nonce 조회
	nonce, err := e.rpcClient.MpoolGetNonce(ctx, task.FromAddress)
	if err != nil {
		return "", 0, fmt.Errorf("nonce 조회 실패: %w", err)
	}

	e.logger.Debug("Nonce 조회 완료", map[string]interface{}{
		"task_id": task.ID,
		"from":    task.FromAddress,
		"nonce":   nonce,
	})

	// 2. 주소 파싱
	toAddr, err := address.NewFromString(task.ToAddress)
	if err != nil {
		return "", 0, fmt.Errorf("수신 주소 파싱 실패: %w", err)
	}

	fromAddr, err := address.NewFromString(task.FromAddress)
	if err != nil {
		return "", 0, fmt.Errorf("발신 주소 파싱 실패: %w", err)
	}

	// 3. 금액 파싱
	value, err := big.FromString(task.Amount)
	if err != nil {
		return "", 0, fmt.Errorf("금액 파싱 실패: %w", err)
	}

	// 4. GasEstimateMessageGas RPC 호출하여 적절한 가스 값 가져오기
	rpcMessage := filecoin_rpc.RPCMessage{
		From:       task.FromAddress,
		To:         task.ToAddress,
		Value:      task.Amount,
		Method:     0, // 기본 전송
		Params:     "",
		GasLimit:   0,
		GasFeeCap:  "0",
		GasPremium: "0",
	}

	gasEstimate, err := e.rpcClient.GasEstimateMessageGas(ctx, rpcMessage)
	if err != nil {
		return "", 0, fmt.Errorf("가스 추정 실패: %w", err)
	}

	e.logger.Info("가스 추정 완료", map[string]interface{}{
		"task_id":     task.ID,
		"gas_limit":   gasEstimate.GasLimit,
		"gas_fee_cap": gasEstimate.GasFeeCap,
		"gas_premium": gasEstimate.GasPremium,
	})

	// 5. 가스 값 파싱 및 조정 (ENVIRONMENT가 test가 아닐 때만 1.3배 증가)
	var gasFeeCap, gasPremium big.Int
	environment := os.Getenv("ENVIRONMENT")
	isTestEnv := environment == "test"

	if isTestEnv {
		// 테스트 환경: 배수 적용 없이 추정값 그대로 사용
		var err error
		gasFeeCap, err = big.FromString(gasEstimate.GasFeeCap)
		if err != nil {
			return "", 0, fmt.Errorf("GasFeeCap 파싱 실패: %w", err)
		}

		gasPremium, err = big.FromString(gasEstimate.GasPremium)
		if err != nil {
			return "", 0, fmt.Errorf("GasPremium 파싱 실패: %w", err)
		}

		e.logger.Info("가스 값 설정 완료 (테스트 환경, 배수 적용 없음)", map[string]interface{}{
			"task_id":     task.ID,
			"gas_fee_cap": gasFeeCap.String(),
			"gas_premium": gasPremium.String(),
			"environment": environment,
		})
	} else {
		// 프로덕션 환경: 1.3배 증가 (mainnet 안정성 확보)
		estimateGasFeeCap := new(gobig.Int)
		_, success := estimateGasFeeCap.SetString(gasEstimate.GasFeeCap, 10)
		if !success {
			return "", 0, fmt.Errorf("GasFeeCap 변환 실패")
		}

		// 1.3배 증가 (13을 곱하고 10으로 나누기)
		multiplier := gobig.NewInt(13)
		adjustedGasFeeCap := new(gobig.Int).Mul(estimateGasFeeCap, multiplier)
		adjustedGasFeeCap.Div(adjustedGasFeeCap, gobig.NewInt(10))
		var err error
		gasFeeCap, err = big.FromString(adjustedGasFeeCap.String())
		if err != nil {
			return "", 0, fmt.Errorf("GasFeeCap 변환 실패: %w", err)
		}

		// GasPremium도 1.3배 증가
		estimateGasPremium := new(gobig.Int)
		_, success = estimateGasPremium.SetString(gasEstimate.GasPremium, 10)
		if !success {
			return "", 0, fmt.Errorf("GasPremium 변환 실패")
		}

		adjustedGasPremium := new(gobig.Int).Mul(estimateGasPremium, multiplier)
		adjustedGasPremium.Div(adjustedGasPremium, gobig.NewInt(10))
		gasPremium, err = big.FromString(adjustedGasPremium.String())
		if err != nil {
			return "", 0, fmt.Errorf("GasPremium 변환 실패: %w", err)
		}

		e.logger.Info("가스 값 조정 완료 (프로덕션 환경 1.3배)", map[string]interface{}{
			"task_id":              task.ID,
			"original_gas_fee_cap": gasEstimate.GasFeeCap,
			"adjusted_gas_fee_cap": gasFeeCap.String(),
			"original_gas_premium": gasEstimate.GasPremium,
			"adjusted_gas_premium": gasPremium.String(),
			"environment":          environment,
		})
	}

	// 6. Lotus Message 생성
	message := &lotustypes.Message{
		Version:    0,
		To:         toAddr,
		From:       fromAddr,
		Nonce:      nonce,
		Value:      value,
		GasLimit:   gasEstimate.GasLimit,
		GasFeeCap:  gasFeeCap,
		GasPremium: gasPremium,
		Method:     abi.MethodNum(0), // 기본 전송
		Params:     []byte{},
	}

	// 7. ToStorageBlock()으로 CBOR 인코딩 및 CID 생성
	blk, err := message.ToStorageBlock()
	if err != nil {
		return "", 0, fmt.Errorf("메시지 ToStorageBlock 실패: %w", err)
	}

	messageCID := blk.Cid().Bytes()

	e.logger.Debug("메시지 CID 생성 완료", map[string]interface{}{
		"task_id":    task.ID,
		"cid_length": len(messageCID),
	})

	// 8. KMS 서명
	keyId := os.Getenv("MAIN_AWS_KEY_ID")
	if keyId == "" {
		return "", 0, fmt.Errorf("MAIN_AWS_KEY_ID 환경변수가 설정되지 않았습니다")
	}

	signature, err := e.kmsSigner.SignMessage(keyId, messageCID)
	if err != nil {
		return "", 0, fmt.Errorf("KMS 서명 실패: %w", err)
	}

	e.logger.Info("KMS 서명 완료", map[string]interface{}{
		"task_id":          task.ID,
		"signature_type":   signature.Type,
		"signature_length": len(signature.Data),
	})

	// 9. 서명된 메시지 생성
	signedMessage := &filecoin_rpc.SignedMessage{
		Message: filecoin_rpc.Message{
			To:         task.ToAddress,
			From:       task.FromAddress,
			Value:      task.Amount,
			Method:     uint64(message.Method),
			Params:     "",
			GasLimit:   message.GasLimit,
			GasFeeCap:  message.GasFeeCap.String(),
			GasPremium: message.GasPremium.String(),
			Nonce:      nonce,
		},
		Signature: filecoin_rpc.Signature{
			Type: int(signature.Type),
			Data: base64.StdEncoding.EncodeToString(signature.Data),
		},
	}

	// 10. MpoolPush로 전송
	txHash, err := e.rpcClient.MpoolPush(ctx, signedMessage)
	if err != nil {
		return "", 0, fmt.Errorf("MpoolPush 실패: %w", err)
	}

	e.logger.Info("MpoolPush 성공", map[string]interface{}{
		"task_id": task.ID,
		"tx_hash": txHash,
	})

	// 11. 현재 블록 높이 조회
	chainHead, err := e.rpcClient.ChainHead(ctx)
	if err != nil {
		e.logger.Warn("ChainHead 조회 실패, 기본 블록 높이 사용", map[string]interface{}{
			"error": err.Error(),
		})
		chainHead = &filecoin_rpc.ChainHead{
			Height: 3149138,
		}
	}

	return txHash, chainHead.Height, nil
}
