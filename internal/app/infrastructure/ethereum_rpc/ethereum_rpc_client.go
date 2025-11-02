package ethereum_rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/ethclient"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// EthereumRPCClient는 Ethereum RPC 클라이언트입니다.
type EthereumRPCClient struct {
	baseURL       string
	httpClient    *http.Client
	ethClient     *ethclient.Client // go-ethereum ethclient
	logger        logger.Logger
	monitorLogger logger.Logger // 모니터링 전용 로거
}

// NewEthereumRPCClient는 새로운 Ethereum RPC 클라이언트를 생성합니다.
func NewEthereumRPCClient(config *config.EthereumConfig, logger logger.Logger, monitorLogger logger.Logger) (*EthereumRPCClient, error) {
	if config.RpcUrl == "" {
		return nil, fmt.Errorf("Ethereum RPC URL이 설정되지 않았습니다")
	}

	// ethclient 초기화
	ethClient, err := ethclient.Dial(config.RpcUrl)
	if err != nil {
		return nil, fmt.Errorf("ethclient 연결 실패: %w", err)
	}

	logger.Info("Ethereum ethclient 연결 성공", map[string]interface{}{
		"rpc_url": config.RpcUrl,
	})

	return &EthereumRPCClient{
		baseURL: config.RpcUrl,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		ethClient:     ethClient,
		logger:        logger,
		monitorLogger: monitorLogger,
	}, nil
}

// GetEthClient는 ethclient.Client를 반환합니다.
func (c *EthereumRPCClient) GetEthClient() *ethclient.Client {
	return c.ethClient
}

// Close는 ethclient 연결을 종료합니다.
func (c *EthereumRPCClient) Close() {
	if c.ethClient != nil {
		c.ethClient.Close()
		c.logger.Info("Ethereum ethclient 연결 종료", nil)
	}
}

// RPCRequest는 RPC 요청 구조체입니다.
type RPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

// RPCResponse는 RPC 응답 구조체입니다.
type RPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result"`
	Error   *RPCError   `json:"error"`
	ID      int         `json:"id"`
}

// RPCError는 RPC 에러 구조체입니다.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Transaction은 Ethereum 트랜잭션 구조체입니다.
type Transaction struct {
	From                 string `json:"from"`
	To                   string `json:"to"`
	Value                string `json:"value"`
	Gas                  string `json:"gas"`
	GasPrice             string `json:"gasPrice,omitempty"`             // Legacy 트랜잭션용
	MaxFeePerGas         string `json:"maxFeePerGas,omitempty"`         // EIP-1559 트랜잭션용
	MaxPriorityFeePerGas string `json:"maxPriorityFeePerGas,omitempty"` // EIP-1559 트랜잭션용
	Type                 string `json:"type,omitempty"`                 // 트랜잭션 타입 (0x0: Legacy, 0x2: EIP-1559)
	Data                 string `json:"data"`
	Nonce                string `json:"nonce"`
}

// TransactionReceipt는 트랜잭션 영수증 구조체입니다.
type TransactionReceipt struct {
	TransactionHash   string `json:"transactionHash"`
	TransactionIndex  string `json:"transactionIndex"`
	BlockHash         string `json:"blockHash"`
	BlockNumber       string `json:"blockNumber"`
	From              string `json:"from"`
	To                string `json:"to"`
	GasUsed           string `json:"gasUsed"`
	CumulativeGasUsed string `json:"cumulativeGasUsed"`
	ContractAddress   string `json:"contractAddress"`
	Logs              []Log  `json:"logs"`
	Status            string `json:"status"`
}

// Log는 이벤트 로그 구조체입니다.
type Log struct {
	Address          string   `json:"address"`
	Topics           []string `json:"topics"`
	Data             string   `json:"data"`
	BlockNumber      string   `json:"blockNumber"`
	TransactionHash  string   `json:"transactionHash"`
	TransactionIndex string   `json:"transactionIndex"`
	BlockHash        string   `json:"blockHash"`
	LogIndex         string   `json:"logIndex"`
	Removed          bool     `json:"removed"`
}

// Block은 블록 구조체입니다.
type Block struct {
	Number           string        `json:"number"`
	Hash             string        `json:"hash"`
	ParentHash       string        `json:"parentHash"`
	Nonce            string        `json:"nonce"`
	Sha3Uncles       string        `json:"sha3Uncles"`
	LogsBloom        string        `json:"logsBloom"`
	TransactionsRoot string        `json:"transactionsRoot"`
	StateRoot        string        `json:"stateRoot"`
	ReceiptsRoot     string        `json:"receiptsRoot"`
	Miner            string        `json:"miner"`
	Difficulty       string        `json:"difficulty"`
	TotalDifficulty  string        `json:"totalDifficulty"`
	ExtraData        string        `json:"extraData"`
	Size             string        `json:"size"`
	GasLimit         string        `json:"gasLimit"`
	GasUsed          string        `json:"gasUsed"`
	Timestamp        string        `json:"timestamp"`
	Transactions     []Transaction `json:"transactions"`
	Uncles           []string      `json:"uncles"`
}

// SendRawTransaction은 원시 트랜잭션을 전송합니다.
func (c *EthereumRPCClient) SendRawTransaction(ctx context.Context, rawTx string) (string, error) {
	params := []interface{}{rawTx}

	var result string
	err := c.callRPC(ctx, "eth_sendRawTransaction", params, &result)
	if err != nil {
		c.logger.Error("SendRawTransaction 실패", err, map[string]interface{}{
			"raw_tx": rawTx,
		})
		return "", fmt.Errorf("SendRawTransaction 실패: %w", err)
	}

	c.logger.Info("SendRawTransaction 성공", map[string]interface{}{
		"tx_hash": result,
	})

	return result, nil
}

// GetTransactionReceipt는 트랜잭션 영수증을 조회합니다.
func (c *EthereumRPCClient) GetTransactionReceipt(ctx context.Context, txHash string) (*TransactionReceipt, error) {
	params := []interface{}{txHash}

	var result TransactionReceipt
	err := c.callRPC(ctx, "eth_getTransactionReceipt", params, &result)
	if err != nil {
		c.logger.Error("GetTransactionReceipt 실패", err, map[string]interface{}{
			"tx_hash": txHash,
		})
		return nil, fmt.Errorf("GetTransactionReceipt 실패: %w", err)
	}

	c.logger.Info("GetTransactionReceipt 성공", map[string]interface{}{
		"tx_hash":      txHash,
		"status":       result.Status,
		"block_number": result.BlockNumber,
	})

	return &result, nil
}

// GetBlockByNumber는 블록 번호로 블록을 조회합니다.
func (c *EthereumRPCClient) GetBlockByNumber(ctx context.Context, blockNumber string, includeTransactions bool) (*Block, error) {
	params := []interface{}{blockNumber, includeTransactions}

	var result Block
	err := c.callRPC(ctx, "eth_getBlockByNumber", params, &result)
	if err != nil {
		c.logger.Error("GetBlockByNumber 실패", err, map[string]interface{}{
			"block_number": blockNumber,
		})
		return nil, fmt.Errorf("GetBlockByNumber 실패: %w", err)
	}

	c.logger.Info("GetBlockByNumber 성공", map[string]interface{}{
		"block_number": blockNumber,
		"block_hash":   result.Hash,
	})

	return &result, nil
}

// GetLatestBlockNumber는 최신 블록 번호를 조회합니다.
func (c *EthereumRPCClient) GetLatestBlockNumber(ctx context.Context) (*big.Int, error) {
	params := []interface{}{}

	var result string
	err := c.callRPC(ctx, "eth_blockNumber", params, &result)
	if err != nil {
		c.logger.Error("GetLatestBlockNumber 실패", err, nil)
		return nil, fmt.Errorf("GetLatestBlockNumber 실패: %w", err)
	}

	blockNumber, err := hexutil.DecodeBig(result)
	if err != nil {
		c.logger.Error("블록 번호 파싱 실패", err, map[string]interface{}{
			"result": result,
		})
		return nil, fmt.Errorf("블록 번호 파싱 실패: %w", err)
	}

	if c.monitorLogger != nil {
		c.monitorLogger.Info("GetLatestBlockNumber 성공", map[string]interface{}{
			"block_number": blockNumber.String(),
		})
	}

	return blockNumber, nil
}

// GetBalance는 주소의 잔액을 조회합니다.
func (c *EthereumRPCClient) GetBalance(ctx context.Context, address string, blockNumber string) (*big.Int, error) {
	params := []interface{}{address, blockNumber}

	var result string
	err := c.callRPC(ctx, "eth_getBalance", params, &result)
	if err != nil {
		c.logger.Error("GetBalance 실패", err, map[string]interface{}{
			"address":      address,
			"block_number": blockNumber,
		})
		return nil, fmt.Errorf("GetBalance 실패: %w", err)
	}

	balance, err := hexutil.DecodeBig(result)
	if err != nil {
		c.logger.Error("잔액 파싱 실패", err, map[string]interface{}{
			"address": address,
			"result":  result,
		})
		return nil, fmt.Errorf("잔액 파싱 실패: %w", err)
	}

	c.logger.Info("GetBalance 성공", map[string]interface{}{
		"address": address,
		"balance": balance.String(),
	})

	return balance, nil
}

// GetTransactionCount는 주소의 트랜잭션 카운트를 조회합니다.
func (c *EthereumRPCClient) GetTransactionCount(ctx context.Context, address string, blockNumber string) (uint64, error) {
	params := []interface{}{address, blockNumber}

	var result string
	err := c.callRPC(ctx, "eth_getTransactionCount", params, &result)
	if err != nil {
		c.logger.Error("GetTransactionCount 실패", err, map[string]interface{}{
			"address":      address,
			"block_number": blockNumber,
		})
		return 0, fmt.Errorf("GetTransactionCount 실패: %w", err)
	}

	count, err := hexutil.DecodeUint64(result)
	if err != nil {
		c.logger.Error("트랜잭션 카운트 파싱 실패", err, map[string]interface{}{
			"address": address,
			"result":  result,
		})
		return 0, fmt.Errorf("트랜잭션 카운트 파싱 실패: %w", err)
	}

	c.logger.Info("GetTransactionCount 성공", map[string]interface{}{
		"address": address,
		"count":   count,
	})

	return count, nil
}

// EstimateGas는 가스 사용량을 추정합니다.
func (c *EthereumRPCClient) EstimateGas(ctx context.Context, tx *Transaction) (uint64, error) {
	params := []interface{}{tx}

	var result string
	err := c.callRPC(ctx, "eth_estimateGas", params, &result)
	if err != nil {
		c.logger.Error("EstimateGas 실패", err, map[string]interface{}{
			"from":  tx.From,
			"to":    tx.To,
			"value": tx.Value,
		})
		return 0, fmt.Errorf("EstimateGas 실패: %w", err)
	}

	gas, err := hexutil.DecodeUint64(result)
	if err != nil {
		c.logger.Error("가스 추정값 파싱 실패", err, map[string]interface{}{
			"result": result,
		})
		return 0, fmt.Errorf("가스 추정값 파싱 실패: %w", err)
	}

	c.logger.Info("EstimateGas 성공", map[string]interface{}{
		"from": tx.From,
		"to":   tx.To,
		"gas":  gas,
	})

	return gas, nil
}

// GetGasPrice는 현재 가스 가격을 조회합니다.
func (c *EthereumRPCClient) GetGasPrice(ctx context.Context) (*big.Int, error) {
	params := []interface{}{}

	var result string
	err := c.callRPC(ctx, "eth_gasPrice", params, &result)
	if err != nil {
		c.logger.Error("GetGasPrice 실패", err, nil)
		return nil, fmt.Errorf("GetGasPrice 실패: %w", err)
	}

	gasPrice, err := hexutil.DecodeBig(result)
	if err != nil {
		c.logger.Error("가스 가격 파싱 실패", err, map[string]interface{}{
			"result": result,
		})
		return nil, fmt.Errorf("가스 가격 파싱 실패: %w", err)
	}

	c.logger.Info("GetGasPrice 성공", map[string]interface{}{
		"gas_price": gasPrice.String(),
	})

	return gasPrice, nil
}

// callRPC는 RPC 호출을 수행합니다.
func (c *EthereumRPCClient) callRPC(ctx context.Context, method string, params []interface{}, result interface{}) error {
	request := RPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("요청 마샬링 실패: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("응답 읽기 실패: %w", err)
	}

	var rpcResp RPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return fmt.Errorf("응답 파싱 실패: %w", err)
	}

	if rpcResp.Error != nil {
		return fmt.Errorf("RPC 에러: %s (코드: %d)", rpcResp.Error.Message, rpcResp.Error.Code)
	}

	if result != nil {
		resultBytes, err := json.Marshal(rpcResp.Result)
		if err != nil {
			return fmt.Errorf("결과 마샬링 실패: %w", err)
		}

		if err := json.Unmarshal(resultBytes, result); err != nil {
			return fmt.Errorf("결과 언마샬링 실패: %w", err)
		}
	}

	return nil
}

// HealthCheck는 Ethereum RPC 연결 상태를 확인합니다.
func (c *EthereumRPCClient) HealthCheck(ctx context.Context) error {
	_, err := c.GetLatestBlockNumber(ctx)
	if err != nil {
		c.logger.Error("Ethereum RPC 헬스체크 실패", err, nil)
		return fmt.Errorf("Ethereum RPC 헬스체크 실패: %w", err)
	}

	c.logger.Info("Ethereum RPC 헬스체크 완료", nil)
	return nil
}
