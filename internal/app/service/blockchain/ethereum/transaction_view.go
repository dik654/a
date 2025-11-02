package ethereum

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/service/blockchain/interfaces"
)

// TransactionView는 Ethereum 온체인 트랜잭션 조회를 담당하는 구조체입니다.
type TransactionView struct {
	rpcClient *ethereum_rpc.EthereumRPCClient
	logger    logger.Logger
	config    *config.EthereumConfig
}

// NewTransactionView는 새로운 Ethereum TransactionView를 생성합니다.
func NewTransactionView(
	rpcClient *ethereum_rpc.EthereumRPCClient,
	logger logger.Logger,
	ethConfig *config.EthereumConfig,
) (*TransactionView, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Ethereum RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}
	if ethConfig == nil {
		return nil, fmt.Errorf("Ethereum Config가 nil입니다")
	}

	return &TransactionView{
		rpcClient: rpcClient,
		logger:    logger,
		config:    ethConfig,
	}, nil
}

// GetTransactionByHash는 트랜잭션 해시로 온체인 트랜잭션 정보를 조회합니다.
func (v *TransactionView) GetTransactionByHash(ctx context.Context, txHash string) (*interfaces.TransactionInfo, error) {
	v.logger.Info("Ethereum 트랜잭션 조회 시작", map[string]interface{}{
		"tx_hash": txHash,
	})

	// 1. 트랜잭션 해시 파싱
	hash := common.HexToHash(txHash)

	// 2. TransactionByHash로 트랜잭션 조회
	tx, isPending, err := v.rpcClient.GetEthClient().TransactionByHash(ctx, hash)
	if err != nil {
		v.logger.Error("TransactionByHash 실패", err, map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("트랜잭션 조회 실패: %w", err)
	}

	if isPending {
		v.logger.Warn("트랜잭션이 아직 Pending 상태입니다", map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("트랜잭션이 아직 확정되지 않았습니다 (Pending)")
	}

	v.logger.Debug("TransactionByHash 성공", map[string]interface{}{
		"tx_hash": txHash,
		"to":      tx.To(),
		"value":   tx.Value().String(),
	})

	// 3. ChainID 조회 (From 주소 복구용)
	chainID, err := v.rpcClient.GetEthClient().ChainID(ctx)
	if err != nil {
		v.logger.Error("ChainID 조회 실패", err, map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("ChainID 조회 실패: %w", err)
	}

	// 4. From 주소 복구
	fromAddr, err := types.Sender(types.NewEIP155Signer(chainID), tx)
	if err != nil {
		v.logger.Error("From 주소 복구 실패", err, map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("From 주소 복구 실패: %w", err)
	}

	// 5. 영수증 조회 (확정 여부 및 상태 확인)
	receipt, err := v.rpcClient.GetEthClient().TransactionReceipt(ctx, hash)
	if err != nil {
		v.logger.Error("TransactionReceipt 조회 실패", err, map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("영수증 조회 실패: %w", err)
	}

	v.logger.Debug("TransactionReceipt 성공", map[string]interface{}{
		"tx_hash":      txHash,
		"status":       receipt.Status,
		"block_number": receipt.BlockNumber.Uint64(),
		"gas_used":     receipt.GasUsed,
	})

	// 6. To 주소 처리 (컨트랙트 생성 트랜잭션일 경우 nil일 수 있음)
	toAddr := ""
	if tx.To() != nil {
		toAddr = tx.To().Hex()
	}

	// 7. Amount 변환 (wei → decimal)
	amount := decimal.NewFromBigInt(tx.Value(), 0)

	// 8. 현재 블록 높이 조회 (확정 블록 수 확인용)
	currentBlock, err := v.rpcClient.GetLatestBlockNumber(ctx)
	if err != nil {
		v.logger.Warn("현재 블록 높이 조회 실패", map[string]interface{}{
			"tx_hash": txHash,
			"error":   err.Error(),
		})
		currentBlock = big.NewInt(0)
	}

	// 9. 확정 여부 판단 (설정된 confirm block 이상 지났는지)
	confirmations := new(big.Int).Sub(currentBlock, receipt.BlockNumber).Int64()
	isConfirmed := confirmations >= int64(v.config.ConfirmBlock) && receipt.Status == types.ReceiptStatusSuccessful

	// 10. ExitCode 변환 (Ethereum은 Status 사용: 1=성공, 0=실패)
	exitCode := int64(1) // 실패
	if receipt.Status == types.ReceiptStatusSuccessful {
		exitCode = 0 // 성공
	}

	// 11. 트랜잭션 정보 구성
	txInfo := &interfaces.TransactionInfo{
		TxHash:      txHash,
		From:        fromAddr.Hex(),
		To:          toAddr,
		Amount:      amount,
		ExitCode:    exitCode,
		IsConfirmed: isConfirmed,
		BlockHeight: receipt.BlockNumber.Uint64(),
		GasUsed:     int64(receipt.GasUsed),
	}

	v.logger.Info("Ethereum 트랜잭션 조회 완료", map[string]interface{}{
		"tx_hash":        txHash,
		"from":           txInfo.From,
		"to":             txInfo.To,
		"amount":         txInfo.Amount.String(),
		"exit_code":      txInfo.ExitCode,
		"is_confirmed":   txInfo.IsConfirmed,
		"confirmations":  confirmations,
		"block_height":   txInfo.BlockHeight,
	})

	return txInfo, nil
}
