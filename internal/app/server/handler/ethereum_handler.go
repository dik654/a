package handler

import (
	"context"

	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/proto/ethereum"
)

// EthereumHandler는 EthereumService의 gRPC 핸들러입니다.
type EthereumHandler struct {
	ethereum.UnimplementedEthereumServiceServer
	logger            logger.Logger
	ethereumRpcClient ethereum_rpc.EthereumRPCClient
}

// NewEthereumHandler는 새로운 EthereumHandler를 생성합니다.
func NewEthereumHandler(
	logger logger.Logger,
	ethereumRpcClient ethereum_rpc.EthereumRPCClient,
) *EthereumHandler {
	return &EthereumHandler{
		logger:            logger,
		ethereumRpcClient: ethereumRpcClient,
	}
}

// SendTransaction은 서명된 Raw Transaction을 전송합니다.
// 주의: 이 메서드는 이미 서명된 트랜잭션을 받는 것으로 가정합니다.
// 실제로는 트랜잭션 생성과 서명은 application/service 레이어에서 처리되어야 합니다.
func (h *EthereumHandler) SendTransaction(
	ctx context.Context,
	req *ethereum.SendTransactionRequest,
) (*ethereum.SendTransactionResponse, error) {
	h.logger.Info("Ethereum 트랜잭션 전송 (단순 RPC 프록시)", map[string]interface{}{
		"from":  req.From,
		"to":    req.To,
		"value": req.Value,
	})

	// 주의: 이 핸들러는 단순 RPC 프록시입니다.
	// 실제 트랜잭션 생성/서명은 web_facade나 multisig service에서 처리됩니다.
	// 여기서는 기본적인 유효성 검사만 수행합니다.

	return &ethereum.SendTransactionResponse{
		Success: false,
		Message: "이 엔드포인트는 직접 사용할 수 없습니다. WebFacade 또는 MultisigTransaction API를 사용하세요.",
		TxHash:  "",
	}, nil
}

// GetTransactionReceipt는 트랜잭션 영수증을 조회합니다.
func (h *EthereumHandler) GetTransactionReceipt(
	ctx context.Context,
	req *ethereum.GetTransactionReceiptRequest,
) (*ethereum.GetTransactionReceiptResponse, error) {
	h.logger.Info("Ethereum 트랜잭션 영수증 조회", map[string]interface{}{
		"tx_hash": req.TxHash,
	})

	// 1. 트랜잭션 해시 검증
	if req.TxHash == "" {
		return &ethereum.GetTransactionReceiptResponse{
			Success: false,
			Message: "트랜잭션 해시가 필요합니다",
		}, nil
	}

	// 2. RPC를 통해 영수증 조회
	receipt, err := h.ethereumRpcClient.GetTransactionReceipt(ctx, req.TxHash)
	if err != nil {
		h.logger.Error("트랜잭션 영수증 조회 실패", err, map[string]interface{}{
			"tx_hash": req.TxHash,
		})
		return &ethereum.GetTransactionReceiptResponse{
			Success: false,
			Message: "트랜잭션 영수증 조회 실패: " + err.Error(),
		}, nil
	}

	// 3. 영수증이 없는 경우 (아직 마이닝되지 않음)
	if receipt == nil || receipt.BlockNumber == "" {
		return &ethereum.GetTransactionReceiptResponse{
			Success: false,
			Message: "트랜잭션이 아직 마이닝되지 않았습니다",
		}, nil
	}

	return &ethereum.GetTransactionReceiptResponse{
		Success: true,
		Message: "트랜잭션 영수증을 성공적으로 조회했습니다",
		Receipt: &ethereum.TransactionReceipt{
			TransactionHash:   receipt.TransactionHash,
			BlockNumber:       receipt.BlockNumber,
			BlockHash:         receipt.BlockHash,
			TransactionIndex:  receipt.TransactionIndex,
			From:              receipt.From,
			To:                receipt.To,
			Status:            receipt.Status,
			GasUsed:           receipt.GasUsed,
			CumulativeGasUsed: receipt.CumulativeGasUsed,
			ContractAddress:   receipt.ContractAddress,
		},
	}, nil
}

// GetBlockByNumber는 블록 번호로 블록을 조회합니다.
func (h *EthereumHandler) GetBlockByNumber(
	ctx context.Context,
	req *ethereum.GetBlockByNumberRequest,
) (*ethereum.GetBlockByNumberResponse, error) {
	h.logger.Info("Ethereum 블록 조회", map[string]interface{}{
		"block_number": req.BlockNumber,
	})

	// 1. 블록 번호 검증
	if req.BlockNumber == "" {
		req.BlockNumber = "latest" // 기본값
	}

	// 2. RPC를 통해 블록 조회
	block, err := h.ethereumRpcClient.GetBlockByNumber(ctx, req.BlockNumber, req.IncludeTransactions)
	if err != nil {
		h.logger.Error("블록 조회 실패", err, map[string]interface{}{
			"block_number": req.BlockNumber,
		})
		return &ethereum.GetBlockByNumberResponse{
			Success: false,
			Message: "블록 조회 실패: " + err.Error(),
		}, nil
	}

	// 3. 블록이 없는 경우
	if block == nil || block.Number == "" {
		return &ethereum.GetBlockByNumberResponse{
			Success: false,
			Message: "블록을 찾을 수 없습니다",
		}, nil
	}

	// 4. Transaction 변환 (필요시)
	var transactions []*ethereum.Transaction
	if req.IncludeTransactions {
		for _, tx := range block.Transactions {
			transactions = append(transactions, &ethereum.Transaction{
				From:     tx.From,
				To:       tx.To,
				Value:    tx.Value,
				Gas:      tx.Gas,
				GasPrice: tx.GasPrice,
				Data:     tx.Data,
				// Nonce는 string이므로 protobuf 정의에 따라 처리
			})
		}
	}

	return &ethereum.GetBlockByNumberResponse{
		Success: true,
		Message: "블록을 성공적으로 조회했습니다",
		Block: &ethereum.Block{
			Number:       block.Number,
			Hash:         block.Hash,
			ParentHash:   block.ParentHash,
			Timestamp:    block.Timestamp,
			GasLimit:     block.GasLimit,
			GasUsed:      block.GasUsed,
			Miner:        block.Miner,
			Difficulty:   block.Difficulty,
			Transactions: transactions,
		},
	}, nil
}

// GetLatestBlockNumber는 최신 블록 번호를 조회합니다.
func (h *EthereumHandler) GetLatestBlockNumber(
	ctx context.Context,
	req *ethereum.GetLatestBlockNumberRequest,
) (*ethereum.GetLatestBlockNumberResponse, error) {
	h.logger.Info("Ethereum 최신 블록 번호 조회", nil)

	// RPC를 통해 최신 블록 번호 조회
	blockNumber, err := h.ethereumRpcClient.GetLatestBlockNumber(ctx)
	if err != nil {
		h.logger.Error("최신 블록 번호 조회 실패", err, nil)
		return &ethereum.GetLatestBlockNumberResponse{
			Success: false,
			Message: "최신 블록 번호 조회 실패: " + err.Error(),
		}, nil
	}

	return &ethereum.GetLatestBlockNumberResponse{
		Success:     true,
		Message:     "최신 블록 번호를 성공적으로 조회했습니다",
		BlockNumber: blockNumber.String(),
	}, nil
}

// GetBalance는 주소의 잔액을 조회합니다.
func (h *EthereumHandler) GetBalance(
	ctx context.Context,
	req *ethereum.GetBalanceRequest,
) (*ethereum.GetBalanceResponse, error) {
	h.logger.Info("Ethereum 잔액 조회", map[string]interface{}{
		"address": req.Address,
	})

	// 1. 주소 검증
	if req.Address == "" {
		return &ethereum.GetBalanceResponse{
			Success: false,
			Message: "주소가 필요합니다",
		}, nil
	}

	// 2. 블록 번호 설정 (기본값: latest)
	blockNumber := "latest"
	if req.BlockNumber != "" {
		blockNumber = req.BlockNumber
	}

	// 3. RPC를 통해 잔액 조회
	balance, err := h.ethereumRpcClient.GetBalance(ctx, req.Address, blockNumber)
	if err != nil {
		h.logger.Error("잔액 조회 실패", err, map[string]interface{}{
			"address": req.Address,
		})
		return &ethereum.GetBalanceResponse{
			Success: false,
			Message: "잔액 조회 실패: " + err.Error(),
		}, nil
	}

	return &ethereum.GetBalanceResponse{
		Success: true,
		Message: "잔액을 성공적으로 조회했습니다",
		Balance: balance.String(), // Wei 단위
		Address: req.Address,
	}, nil
}

// GetTransactionCount는 주소의 트랜잭션 카운트를 조회합니다.
func (h *EthereumHandler) GetTransactionCount(
	ctx context.Context,
	req *ethereum.GetTransactionCountRequest,
) (*ethereum.GetTransactionCountResponse, error) {
	h.logger.Info("Ethereum 트랜잭션 카운트 조회", map[string]interface{}{
		"address": req.Address,
	})

	// 1. 주소 검증
	if req.Address == "" {
		return &ethereum.GetTransactionCountResponse{
			Success: false,
			Message: "주소가 필요합니다",
		}, nil
	}

	// 2. 블록 번호 설정 (기본값: latest)
	blockNumber := "latest"
	if req.BlockNumber != "" {
		blockNumber = req.BlockNumber
	}

	// 3. RPC를 통해 nonce 조회
	count, err := h.ethereumRpcClient.GetTransactionCount(ctx, req.Address, blockNumber)
	if err != nil {
		h.logger.Error("트랜잭션 카운트 조회 실패", err, map[string]interface{}{
			"address": req.Address,
		})
		return &ethereum.GetTransactionCountResponse{
			Success: false,
			Message: "트랜잭션 카운트 조회 실패: " + err.Error(),
		}, nil
	}

	return &ethereum.GetTransactionCountResponse{
		Success: true,
		Message: "트랜잭션 카운트를 성공적으로 조회했습니다",
		Count:   count,
		Address: req.Address,
	}, nil
}
