package codevasp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/config"
	codevasp_crypto "new-fm-go-rpc/internal/app/infrastructure/codevasp/crypto"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// VaspPublicKeyCache는 VASP의 공개키를 캐시하는 구조체입니다.
type VaspPublicKeyCache struct {
	EntityID  string
	PublicKey string
	ExpiresAt time.Time
}

// CodeVASPClient는 CodeVASP API 클라이언트입니다.
type CodeVASPClient struct {
	baseURL      string
	apiKey       string
	timeout      time.Duration
	retryCount   int
	httpClient   *http.Client
	logger       logger.Logger
	// 암복호화 관련 필드
	privateKey   string // Ed25519 개인키 (Base64)
	vaspEntityId string // VASP Entity ID
	publicKey    string // Ed25519 공개키 (Base64, 캐시)
	// 원격 VASP 공개키 캐시
	publicKeyCache map[string]*VaspPublicKeyCache // key: address
	cacheMutex     sync.RWMutex
	cacheTTL       time.Duration // 캐시 유지 시간 (기본: 24시간)
}

// NewCodeVASPClient는 새로운 CodeVASP 클라이언트를 생성합니다.
func NewCodeVASPClient(config *config.CodeVASPConfig, logger logger.Logger) (*CodeVASPClient, error) {
	if config.BaseUrl == "" {
		return nil, fmt.Errorf("CodeVASP Base URL이 설정되지 않았습니다")
	}

	timeout, err := time.ParseDuration(config.Timeout)
	if err != nil {
		timeout = 30 * time.Second
	}

	client := &CodeVASPClient{
		baseURL:        config.BaseUrl,
		apiKey:         config.ApiKey,
		timeout:        timeout,
		retryCount:     config.RetryCount,
		privateKey:     config.PrivateKey,
		vaspEntityId:   config.VaspEntityId,
		publicKeyCache: make(map[string]*VaspPublicKeyCache),
		cacheTTL:       24 * time.Hour, // 기본 24시간
		httpClient: &http.Client{
			Timeout: timeout,
		},
		logger: logger,
	}

	// 개인키가 설정된 경우 공개키 생성 및 캐싱
	if config.PrivateKey != "" {
		publicKey, err := codevasp_crypto.GetPublicKey(config.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("공개키 생성 실패: %w", err)
		}
		client.publicKey = publicKey
	}

	return client, nil
}

// TransferRequest는 전송 요청 구조체입니다.
type TransferRequest struct {
	TransferID    string `json:"transfer_id"`
	FromAddress   string `json:"from_address"`
	ToAddress     string `json:"to_address"`
	Amount        string `json:"amount"`
	Network       string `json:"network"`
	TransactionID string `json:"transaction_id"`
	TxHash        string `json:"tx_hash"`
	BlockNumber   uint64 `json:"block_number"`
	Status        string `json:"status"`
}

// TransferResponse는 전송 응답 구조체입니다.
type TransferResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		TransferID string `json:"transfer_id"`
		Status     string `json:"status"`
	} `json:"data"`
}

// BalanceRequest는 잔액 조회 요청 구조체입니다.
type BalanceRequest struct {
	Address string `json:"address"`
	Network string `json:"network"`
}

// BalanceResponse는 잔액 조회 응답 구조체입니다.
type BalanceResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Address string `json:"address"`
		Balance string `json:"balance"`
		Network string `json:"network"`
	} `json:"data"`
}

// PostOnChainTransfer는 온체인 전송을 CodeVASP에 알립니다.
func (c *CodeVASPClient) PostOnChainTransfer(ctx context.Context, req *TransferRequest) (*TransferResponse, error) {
	url := fmt.Sprintf("%s/api/v1/transfers/on-chain", c.baseURL)

	result, err := c.makeRequest(ctx, "POST", url, req, &TransferResponse{})
	if err != nil {
		return nil, err
	}
	return result.(*TransferResponse), nil
}

// PostOffChainTransfer는 오프체인 전송을 CodeVASP에 알립니다.
func (c *CodeVASPClient) PostOffChainTransfer(ctx context.Context, req *TransferRequest) (*TransferResponse, error) {
	url := fmt.Sprintf("%s/api/v1/transfers/off-chain", c.baseURL)

	result, err := c.makeRequest(ctx, "POST", url, req, &TransferResponse{})
	if err != nil {
		return nil, err
	}
	return result.(*TransferResponse), nil
}

// GetBalance는 잔액을 조회합니다.
func (c *CodeVASPClient) GetBalance(ctx context.Context, req *BalanceRequest) (*BalanceResponse, error) {
	url := fmt.Sprintf("%s/api/v1/balance", c.baseURL)

	result, err := c.makeRequest(ctx, "GET", url, req, &BalanceResponse{})
	if err != nil {
		return nil, err
	}
	return result.(*BalanceResponse), nil
}

// PostTransferStatus는 전송 상태를 업데이트합니다.
func (c *CodeVASPClient) PostTransferStatus(ctx context.Context, transferID string, status string) (*TransferResponse, error) {
	url := fmt.Sprintf("%s/api/v1/transfers/%s/status", c.baseURL, transferID)

	req := map[string]string{
		"status": status,
	}

	result, err := c.makeRequest(ctx, "POST", url, req, &TransferResponse{})
	if err != nil {
		return nil, err
	}
	return result.(*TransferResponse), nil
}

// makeRequest는 HTTP 요청을 수행합니다.
func (c *CodeVASPClient) makeRequest(ctx context.Context, method, url string, requestBody interface{}, responseBody interface{}) (interface{}, error) {
	var body io.Reader

	if requestBody != nil {
		jsonData, err := json.Marshal(requestBody)
		if err != nil {
			c.logger.Error("요청 데이터 마샬링 실패", err, map[string]interface{}{
				"url":    url,
				"method": method,
			})
			return nil, fmt.Errorf("요청 데이터 마샬링 실패: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		c.logger.Error("HTTP 요청 생성 실패", err, map[string]interface{}{
			"url":    url,
			"method": method,
		})
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}

	// 헤더 설정
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", "fm-go-rpc/1.0")

	// 재시도 로직
	var lastErr error
	for i := 0; i <= c.retryCount; i++ {
		if i > 0 {
			// 재시도 전 대기
			time.Sleep(time.Duration(i) * time.Second)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			c.logger.Warn("HTTP 요청 실패", map[string]interface{}{
				"url":     url,
				"method":  method,
				"attempt": i + 1,
				"error":   err.Error(),
			})
			continue
		}

		defer resp.Body.Close()

		// 응답 읽기
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			c.logger.Warn("응답 읽기 실패", map[string]interface{}{
				"url":     url,
				"method":  method,
				"attempt": i + 1,
				"error":   err.Error(),
			})
			continue
		}

		// 응답 파싱
		if err := json.Unmarshal(respBody, responseBody); err != nil {
			lastErr = err
			c.logger.Warn("응답 파싱 실패", map[string]interface{}{
				"url":      url,
				"method":   method,
				"attempt":  i + 1,
				"error":    err.Error(),
				"response": string(respBody),
			})
			continue
		}

		// 성공 로그
		c.logger.Info("CodeVASP 요청 성공", map[string]interface{}{
			"url":         url,
			"method":      method,
			"status_code": resp.StatusCode,
			"attempt":     i + 1,
		})

		return responseBody, nil
	}

	c.logger.Error("CodeVASP 요청 최종 실패", lastErr, map[string]interface{}{
		"url":         url,
		"method":      method,
		"retry_count": c.retryCount,
	})

	return nil, fmt.Errorf("CodeVASP 요청 실패 (재시도 %d회): %w", c.retryCount, lastErr)
}

// HealthCheck는 CodeVASP 연결 상태를 확인합니다.
func (c *CodeVASPClient) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/api/v1/health", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("헬스체크 요청 생성 실패: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("CodeVASP 헬스체크 실패", err, map[string]interface{}{
			"url": url,
		})
		return fmt.Errorf("CodeVASP 헬스체크 실패: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.Error("CodeVASP 헬스체크 실패", nil, map[string]interface{}{
			"url":         url,
			"status_code": resp.StatusCode,
		})
		return fmt.Errorf("CodeVASP 헬스체크 실패: status_code=%d", resp.StatusCode)
	}

	c.logger.Info("CodeVASP 헬스체크 완료", map[string]interface{}{
		"url":         url,
		"status_code": resp.StatusCode,
	})

	return nil
}

// GetCachedPublicKey는 캐시에서 주소에 해당하는 공개키를 조회합니다.
func (c *CodeVASPClient) GetCachedPublicKey(address string) (string, bool) {
	c.cacheMutex.RLock()
	defer c.cacheMutex.RUnlock()

	cache, exists := c.publicKeyCache[address]
	if !exists {
		return "", false
	}

	// 캐시 만료 확인
	if time.Now().After(cache.ExpiresAt) {
		return "", false
	}

	return cache.PublicKey, true
}

// SetCachedPublicKey는 주소에 해당하는 공개키를 캐시에 저장합니다.
func (c *CodeVASPClient) SetCachedPublicKey(address, entityID, publicKey string) {
	c.cacheMutex.Lock()
	defer c.cacheMutex.Unlock()

	c.publicKeyCache[address] = &VaspPublicKeyCache{
		EntityID:  entityID,
		PublicKey: publicKey,
		ExpiresAt: time.Now().Add(c.cacheTTL),
	}

	c.logger.Info("VASP 공개키 캐시 저장", map[string]interface{}{
		"address":   address,
		"entity_id": entityID,
		"expires_at": time.Now().Add(c.cacheTTL).Format(time.RFC3339),
	})
}

// ClearPublicKeyCache는 공개키 캐시를 초기화합니다.
func (c *CodeVASPClient) ClearPublicKeyCache() {
	c.cacheMutex.Lock()
	defer c.cacheMutex.Unlock()

	c.publicKeyCache = make(map[string]*VaspPublicKeyCache)
	c.logger.Info("VASP 공개키 캐시 초기화", nil)
}

// GetVaspEntityID는 VASP Entity ID를 반환합니다.
func (c *CodeVASPClient) GetVaspEntityID() string {
	return c.vaspEntityId
}

// GetPublicKey는 공개키를 반환합니다.
func (c *CodeVASPClient) GetPublicKey() string {
	return c.publicKey
}

// Close는 클라이언트를 종료합니다.
func (c *CodeVASPClient) Close() error {
	c.logger.Info("CodeVASP 클라이언트 종료", nil)
	return nil
}
