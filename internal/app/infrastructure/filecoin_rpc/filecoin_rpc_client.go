package filecoin_rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// FilecoinRPCClient는 Filecoin RPC 클라이언트입니다.
type FilecoinRPCClient struct {
	baseURL       string
	httpClient    *http.Client
	logger        logger.Logger
	monitorLogger logger.Logger // 모니터링 전용 로거
}

// NewFilecoinRPCClient는 새로운 Filecoin RPC 클라이언트를 생성합니다.
func NewFilecoinRPCClient(config *config.FilecoinConfig, logger logger.Logger, monitorLogger logger.Logger) (*FilecoinRPCClient, error) {
	if config.RpcUrl == "" {
		return nil, fmt.Errorf("Filecoin RPC URL이 설정되지 않았습니다")
	}

	return &FilecoinRPCClient{
		baseURL: config.RpcUrl,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger:        logger,
		monitorLogger: monitorLogger,
	}, nil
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

// Message는 Filecoin 메시지 구조체입니다.
type Message struct {
	To         string `json:"To"`
	From       string `json:"From"`
	Value      string `json:"Value"`
	Method     uint64 `json:"Method"`
	Params     string `json:"Params"`
	GasLimit   int64  `json:"GasLimit"`
	GasFeeCap  string `json:"GasFeeCap"`
	GasPremium string `json:"GasPremium"`
	Nonce      uint64 `json:"Nonce"`
}

// SignedMessage는 서명된 메시지 구조체입니다.
type SignedMessage struct {
	Message   Message   `json:"Message"`
	Signature Signature `json:"Signature"`
}

// Signature는 Filecoin 서명 구조체입니다.
type Signature struct {
	Type int    `json:"Type"` // 1 = secp256k1
	Data string `json:"Data"` // base64 인코딩된 서명 데이터
}

// RPCMessage는 GasEstimateMessageGas RPC 호출용 메시지 구조체입니다.
type RPCMessage struct {
	From       string `json:"From"`
	To         string `json:"To"`
	Value      string `json:"Value"`
	Method     uint64 `json:"Method"`
	Params     string `json:"Params"`
	GasLimit   int64  `json:"GasLimit"`
	GasFeeCap  string `json:"GasFeeCap"`
	GasPremium string `json:"GasPremium"`
}

// GasEstimate는 가스 추정 결과 구조체입니다.
type GasEstimate struct {
	GasLimit   int64  `json:"GasLimit"`
	GasFeeCap  string `json:"GasFeeCap"`
	GasPremium string `json:"GasPremium"`
}

// ChainHead는 체인 헤드 구조체입니다.
type ChainHead struct {
	Height uint64 `json:"Height"`
	Cids   []struct {
		CID string `json:"/"`
	} `json:"Cids"`
}

// MessageReceipt는 메시지 영수증 구조체입니다.
type MessageReceipt struct {
	ExitCode int64  `json:"ExitCode"`
	Return   string `json:"Return"`
	GasUsed  int64  `json:"GasUsed"`
}

// MpoolPushMessage는 메시지를 메모리 풀에 푸시합니다.
func (c *FilecoinRPCClient) MpoolPushMessage(ctx context.Context, message *Message) (*SignedMessage, error) {
	params := []interface{}{message, nil}

	var result SignedMessage
	err := c.callRPC(ctx, "Filecoin.MpoolPushMessage", params, &result)
	if err != nil {
		c.logger.Error("MpoolPushMessage 실패", err, map[string]interface{}{
			"to":    message.To,
			"from":  message.From,
			"value": message.Value,
		})
		return nil, fmt.Errorf("MpoolPushMessage 실패: %w", err)
	}

	c.logger.Info("MpoolPushMessage 성공", map[string]interface{}{
		"to":    message.To,
		"from":  message.From,
		"value": message.Value,
	})

	return &result, nil
}

// MpoolPush는 서명된 메시지를 메모리 풀에 푸시합니다.
func (c *FilecoinRPCClient) MpoolPush(ctx context.Context, signedMessage *SignedMessage) (string, error) {
	params := []interface{}{signedMessage}

	var result struct {
		CID string `json:"/"`
	}
	err := c.callRPC(ctx, "Filecoin.MpoolPush", params, &result)
	if err != nil {
		c.logger.Error("MpoolPush 실패", err, map[string]interface{}{
			"from": signedMessage.Message.From,
			"to":   signedMessage.Message.To,
		})
		return "", fmt.Errorf("MpoolPush 실패: %w", err)
	}

	c.logger.Info("MpoolPush 성공", map[string]interface{}{
		"cid":   result.CID,
		"from":  signedMessage.Message.From,
		"to":    signedMessage.Message.To,
		"value": signedMessage.Message.Value,
	})

	return result.CID, nil
}

// MpoolGetNonce는 주소의 nonce를 조회합니다.
func (c *FilecoinRPCClient) MpoolGetNonce(ctx context.Context, address string) (uint64, error) {
	params := []interface{}{address}

	var result uint64
	err := c.callRPC(ctx, "Filecoin.MpoolGetNonce", params, &result)
	if err != nil {
		c.logger.Error("MpoolGetNonce 실패", err, map[string]interface{}{
			"address": address,
		})
		return 0, fmt.Errorf("MpoolGetNonce 실패: %w", err)
	}

	c.logger.Debug("MpoolGetNonce 성공", map[string]interface{}{
		"address": address,
		"nonce":   result,
	})

	return result, nil
}

// StateWaitMsg는 메시지가 체인에 포함될 때까지 대기합니다.
func (c *FilecoinRPCClient) StateWaitMsg(ctx context.Context, cid string, confidence uint64) (*MessageReceipt, error) {
	// Filecoin Lotus API v1.23.0+ requires 4 parameters:
	// StateWaitMsg(cid, confidence, lookbackLimit, allowReplaced)
	params := []interface{}{
		map[string]interface{}{"/": cid}, // CID
		confidence,                       // confidence (number of blocks)
		10101,                            // lookbackLimit (ChainEpoch, -1 for unlimited, 10101 for reasonable limit)
		true,                             // allowReplaced (allow replaced messages)
	}

	var result MessageReceipt
	err := c.callRPC(ctx, "Filecoin.StateWaitMsg", params, &result)
	if err != nil {
		c.logger.Error("StateWaitMsg 실패", err, map[string]interface{}{
			"cid":        cid,
			"confidence": confidence,
		})
		return nil, fmt.Errorf("StateWaitMsg 실패: %w", err)
	}

	c.logger.Info("StateWaitMsg 성공", map[string]interface{}{
		"cid":        cid,
		"confidence": confidence,
		"exit_code":  result.ExitCode,
	})

	return &result, nil
}

// ChainHead는 현재 체인 헤드를 조회합니다.
func (c *FilecoinRPCClient) ChainHead(ctx context.Context) (*ChainHead, error) {
	params := []interface{}{}

	var result ChainHead
	err := c.callRPC(ctx, "Filecoin.ChainHead", params, &result)
	if err != nil {
		c.logger.Error("ChainHead 실패", err, nil)
		return nil, fmt.Errorf("ChainHead 실패: %w", err)
	}

	if c.monitorLogger != nil {
		c.monitorLogger.Info("ChainHead 성공", map[string]interface{}{
			"height": result.Height,
		})
	}

	return &result, nil
}

// ChainGetMessage는 메시지를 조회합니다.
func (c *FilecoinRPCClient) ChainGetMessage(ctx context.Context, cid string) (*Message, error) {
	params := []interface{}{map[string]interface{}{
		"/": cid,
	}}

	var result Message
	err := c.callRPC(ctx, "Filecoin.ChainGetMessage", params, &result)
	if err != nil {
		c.logger.Error("ChainGetMessage 실패", err, map[string]interface{}{
			"cid": cid,
		})
		return nil, fmt.Errorf("ChainGetMessage 실패: %w", err)
	}

	c.logger.Info("ChainGetMessage 성공", map[string]interface{}{
		"cid":  cid,
		"to":   result.To,
		"from": result.From,
	})

	return &result, nil
}

// StateGetReceipt는 메시지 영수증을 조회합니다.
func (c *FilecoinRPCClient) StateGetReceipt(ctx context.Context, cid string) (*MessageReceipt, error) {
	params := []interface{}{map[string]interface{}{
		"/": cid,
	}}

	var result MessageReceipt
	err := c.callRPC(ctx, "Filecoin.StateGetReceipt", params, &result)
	if err != nil {
		c.logger.Error("StateGetReceipt 실패", err, map[string]interface{}{
			"cid": cid,
		})
		return nil, fmt.Errorf("StateGetReceipt 실패: %w", err)
	}

	c.logger.Info("StateGetReceipt 성공", map[string]interface{}{
		"cid":       cid,
		"exit_code": result.ExitCode,
	})

	return &result, nil
}

// StateLookupID는 주소의 ID를 조회합니다.
func (c *FilecoinRPCClient) StateLookupID(ctx context.Context, address string) (string, error) {
	params := []interface{}{address, nil}

	var result string
	err := c.callRPC(ctx, "Filecoin.StateLookupID", params, &result)
	if err != nil {
		c.logger.Error("StateLookupID 실패", err, map[string]interface{}{
			"address": address,
		})
		return "", fmt.Errorf("StateLookupID 실패: %w", err)
	}

	c.logger.Info("StateLookupID 성공", map[string]interface{}{
		"address": address,
		"id":      result,
	})

	return result, nil
}

// StateGetActor는 액터 정보를 조회합니다.
func (c *FilecoinRPCClient) StateGetActor(ctx context.Context, address string) (map[string]interface{}, error) {
	params := []interface{}{address, nil}

	var result map[string]interface{}
	err := c.callRPC(ctx, "Filecoin.StateGetActor", params, &result)
	if err != nil {
		c.logger.Error("StateGetActor 실패", err, map[string]interface{}{
			"address": address,
		})
		return nil, fmt.Errorf("StateGetActor 실패: %w", err)
	}

	c.logger.Info("StateGetActor 성공", map[string]interface{}{
		"address": address,
	})

	return result, nil
}

// callRPC는 RPC 호출을 수행합니다.
func (c *FilecoinRPCClient) callRPC(ctx context.Context, method string, params []interface{}, result interface{}) error {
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

// GasEstimateMessageGas는 메시지의 가스를 추정합니다.
func (c *FilecoinRPCClient) GasEstimateMessageGas(ctx context.Context, msg RPCMessage) (*GasEstimate, error) {
	params := []interface{}{msg, nil, nil}

	var result GasEstimate
	err := c.callRPC(ctx, "Filecoin.GasEstimateMessageGas", params, &result)
	if err != nil {
		c.logger.Error("GasEstimateMessageGas 실패", err, map[string]interface{}{
			"from": msg.From,
			"to":   msg.To,
		})
		return nil, fmt.Errorf("GasEstimateMessageGas 실패: %w", err)
	}

	c.logger.Debug("GasEstimateMessageGas 성공", map[string]interface{}{
		"from":        msg.From,
		"to":          msg.To,
		"gas_limit":   result.GasLimit,
		"gas_fee_cap": result.GasFeeCap,
		"gas_premium": result.GasPremium,
	})

	return &result, nil
}

// HealthCheck는 Filecoin RPC 연결 상태를 확인합니다.
func (c *FilecoinRPCClient) HealthCheck(ctx context.Context) error {
	_, err := c.ChainHead(ctx)
	if err != nil {
		c.logger.Error("Filecoin RPC 헬스체크 실패", err, nil)
		return fmt.Errorf("Filecoin RPC 헬스체크 실패: %w", err)
	}

	c.logger.Info("Filecoin RPC 헬스체크 완료", nil)
	return nil
}

// Close는 클라이언트를 종료합니다.
func (c *FilecoinRPCClient) Close() error {
	c.logger.Info("Filecoin RPC 클라이언트 종료", nil)
	return nil
}
