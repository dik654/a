package java_backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// JavaBackendClient는 Java 백엔드 API와 통신하는 클라이언트입니다.
type JavaBackendClient struct {
	baseURL    string
	httpClient *http.Client
	logger     logger.Logger
	timeout    time.Duration
}

// NewJavaBackendClient는 새로운 JavaBackendClient를 생성합니다.
func NewJavaBackendClient(baseURL string, logger logger.Logger, timeout time.Duration) *JavaBackendClient {
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &JavaBackendClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		logger:  logger,
		timeout: timeout,
	}
}

// UserInfo는 사용자 정보를 담는 구조체입니다.
type UserInfo struct {
	UserUUID      string `json:"user_uuid"`
	KoreanName    string `json:"korean_name"`
	EnglishName   string `json:"english_name"`
	WalletAddress string `json:"wallet_address"`
	// IVMS101 관련 필드들
	IVMS101 *IVMS101Data `json:"ivms101,omitempty"`
}

// IVMS101Data는 IVMS101 형식의 사용자 정보입니다.
type IVMS101Data struct {
	NaturalPerson *NaturalPerson `json:"naturalPerson,omitempty"`
}

// NaturalPerson은 자연인 정보입니다.
type NaturalPerson struct {
	Name         *NameIdentifier `json:"name,omitempty"`
	NationalID   string          `json:"nationalId,omitempty"`
	CountryCode  string          `json:"countryCode,omitempty"`
	BirthDate    string          `json:"birthDate,omitempty"`
	BirthPlace   string          `json:"birthPlace,omitempty"`
	AddressLines []string        `json:"addressLines,omitempty"`
}

// NameIdentifier는 이름 정보입니다.
type NameIdentifier struct {
	PrimaryIdentifier   string `json:"primaryIdentifier"`   // 성
	SecondaryIdentifier string `json:"secondaryIdentifier"` // 이름
	NameType            string `json:"nameType"`            // LEGL (법적 이름)
}

// CheckUserRequest는 사용자 검증 요청입니다.
type CheckUserRequest struct {
	KoreanName  string `json:"korean_name"`
	EnglishName string `json:"english_name"`
}

// CheckUserResponse는 사용자 검증 응답입니다.
type CheckUserResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	UserID  string       `json:"user_id,omitempty"`
	IVMS101 *IVMS101Data `json:"ivms101,omitempty"`
}

// GetUserByUUIDResponse는 UUID로 사용자 조회 응답입니다.
type GetUserByUUIDResponse struct {
	Success  bool      `json:"success"`
	Message  string    `json:"message"`
	UserInfo *UserInfo `json:"user_info,omitempty"`
}

// GetUserByAddressResponse는 주소로 사용자 조회 응답입니다.
type GetUserByAddressResponse struct {
	Success  bool      `json:"success"`
	Message  string    `json:"message"`
	UserInfo *UserInfo `json:"user_info,omitempty"`
}

// CheckUser는 사용자 이름을 검증하고 IVMS101 정보를 반환합니다.
func (c *JavaBackendClient) CheckUser(ctx context.Context, koreanName, englishName string) (*CheckUserResponse, error) {
	c.logger.Info("Java Backend: CheckUser 요청", map[string]interface{}{
		"korean_name":  koreanName,
		"english_name": englishName,
	})

	req := CheckUserRequest{
		KoreanName:  koreanName,
		EnglishName: englishName,
	}

	var resp CheckUserResponse
	if err := c.doRequest(ctx, "POST", "/api/v1/user/check", req, &resp); err != nil {
		return nil, fmt.Errorf("CheckUser 요청 실패: %w", err)
	}

	c.logger.Info("Java Backend: CheckUser 응답", map[string]interface{}{
		"success": resp.Success,
		"user_id": resp.UserID,
	})

	return &resp, nil
}

// GetUserByUUID는 UUID로 사용자 정보를 조회합니다.
func (c *JavaBackendClient) GetUserByUUID(ctx context.Context, userUUID string) (*UserInfo, error) {
	c.logger.Info("Java Backend: GetUserByUUID 요청", map[string]interface{}{
		"user_uuid": userUUID,
	})

	var resp GetUserByUUIDResponse
	if err := c.doRequest(ctx, "GET", fmt.Sprintf("/api/v1/user/%s", userUUID), nil, &resp); err != nil {
		return nil, fmt.Errorf("GetUserByUUID 요청 실패: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("사용자 조회 실패: %s", resp.Message)
	}

	c.logger.Info("Java Backend: GetUserByUUID 응답", map[string]interface{}{
		"success":    resp.Success,
		"user_uuid":  resp.UserInfo.UserUUID,
		"has_ivms":   resp.UserInfo.IVMS101 != nil,
	})

	return resp.UserInfo, nil
}

// GetUserByAddress는 주소로 사용자 정보를 조회합니다.
func (c *JavaBackendClient) GetUserByAddress(ctx context.Context, address, network string) (*UserInfo, error) {
	c.logger.Info("Java Backend: GetUserByAddress 요청", map[string]interface{}{
		"address": address,
		"network": network,
	})

	var resp GetUserByAddressResponse
	endpoint := fmt.Sprintf("/api/v1/user/address/%s?network=%s", address, network)
	if err := c.doRequest(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, fmt.Errorf("GetUserByAddress 요청 실패: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("사용자 조회 실패: %s", resp.Message)
	}

	c.logger.Info("Java Backend: GetUserByAddress 응답", map[string]interface{}{
		"success":   resp.Success,
		"user_uuid": resp.UserInfo.UserUUID,
		"has_ivms":  resp.UserInfo.IVMS101 != nil,
	})

	return resp.UserInfo, nil
}

// doRequest는 HTTP 요청을 실행하고 응답을 파싱합니다.
func (c *JavaBackendClient) doRequest(ctx context.Context, method, endpoint string, reqBody interface{}, respBody interface{}) error {
	url := c.baseURL + endpoint

	var bodyReader io.Reader
	if reqBody != nil {
		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("요청 JSON 인코딩 실패: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	c.logger.Debug("Java Backend HTTP 요청", map[string]interface{}{
		"method":   method,
		"url":      url,
		"has_body": reqBody != nil,
	})

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("응답 읽기 실패: %w", err)
	}

	c.logger.Debug("Java Backend HTTP 응답", map[string]interface{}{
		"status_code": resp.StatusCode,
		"body_length": len(body),
	})

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP 오류 응답: status=%d, body=%s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, respBody); err != nil {
		return fmt.Errorf("응답 JSON 디코딩 실패: %w, body=%s", err, string(body))
	}

	return nil
}
