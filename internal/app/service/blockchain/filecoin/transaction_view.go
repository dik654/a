package filecoin

import (
	"context"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/service/blockchain/interfaces"

	"github.com/filecoin-project/go-state-types/big"
	"github.com/shopspring/decimal"
)

// TransactionView는 Filecoin 온체인 트랜잭션 조회를 담당하는 구조체입니다.
type TransactionView struct {
	rpcClient *filecoin_rpc.FilecoinRPCClient
	logger    logger.Logger
}

// NewTransactionView는 새로운 Filecoin TransactionView를 생성합니다.
func NewTransactionView(rpcClient *filecoin_rpc.FilecoinRPCClient, logger logger.Logger) (*TransactionView, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Filecoin RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &TransactionView{
		rpcClient: rpcClient,
		logger:    logger,
	}, nil
}

// GetTransactionByHash는 트랜잭션 해시(CID)로 온체인 트랜잭션 정보를 조회합니다.
func (v *TransactionView) GetTransactionByHash(ctx context.Context, txHash string) (*interfaces.TransactionInfo, error) {
	v.logger.Info("Filecoin 트랜잭션 조회 시작", map[string]interface{}{
		"tx_hash": txHash,
	})

	// 1. ChainGetMessage로 메시지 내용 조회
	message, err := v.rpcClient.ChainGetMessage(ctx, txHash)
	if err != nil {
		v.logger.Error("ChainGetMessage 실패", err, map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("메시지 조회 실패: %w", err)
	}

	v.logger.Debug("ChainGetMessage 성공", map[string]interface{}{
		"tx_hash": txHash,
		"from":    message.From,
		"to":      message.To,
		"value":   message.Value,
	})

	// 2. StateGetReceipt로 영수증 조회 (확정 여부 및 결과)
	receipt, err := v.rpcClient.StateGetReceipt(ctx, txHash)
	if err != nil {
		v.logger.Error("StateGetReceipt 실패", err, map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("영수증 조회 실패: %w", err)
	}

	v.logger.Debug("StateGetReceipt 성공", map[string]interface{}{
		"tx_hash":   txHash,
		"exit_code": receipt.ExitCode,
		"gas_used":  receipt.GasUsed,
	})

	// 3. Value 파싱 (attoFIL → decimal)
	valueBig, err := big.FromString(message.Value)
	if err != nil {
		v.logger.Error("Value 파싱 실패", err, map[string]interface{}{
			"tx_hash": txHash,
			"value":   message.Value,
		})
		return nil, fmt.Errorf("금액 파싱 실패: %w", err)
	}

	amount, err := decimal.NewFromString(valueBig.String())
	if err != nil {
		return nil, fmt.Errorf("decimal 변환 실패: %w", err)
	}

	// 4. 현재 블록 높이 조회 (확정 여부 판단용)
	chainHead, err := v.rpcClient.ChainHead(ctx)
	if err != nil {
		v.logger.Warn("ChainHead 조회 실패, 확정 여부 판단 불가", map[string]interface{}{
			"tx_hash": txHash,
			"error":   err.Error(),
		})
		// 확정 여부를 알 수 없으므로 false로 설정
		chainHead = &filecoin_rpc.ChainHead{Height: 0}
	}

	// 5. 트랜잭션 정보 구성
	txInfo := &interfaces.TransactionInfo{
		TxHash:      txHash,
		From:        message.From,
		To:          message.To,
		Amount:      amount,
		ExitCode:    receipt.ExitCode,
		IsConfirmed: receipt.ExitCode == 0, // ExitCode 0 = 성공
		BlockHeight: chainHead.Height,
		GasUsed:     receipt.GasUsed,
	}

	v.logger.Info("Filecoin 트랜잭션 조회 완료", map[string]interface{}{
		"tx_hash":      txHash,
		"from":         txInfo.From,
		"to":           txInfo.To,
		"amount":       txInfo.Amount.String(),
		"exit_code":    txInfo.ExitCode,
		"is_confirmed": txInfo.IsConfirmed,
	})

	return txInfo, nil
}
