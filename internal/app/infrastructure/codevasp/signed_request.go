package codevasp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	codevasp_crypto "new-fm-go-rpc/internal/app/infrastructure/codevasp/crypto"
	"github.com/agl/ed25519/extra25519"
	"golang.org/x/crypto/ed25519"
)

// buildRequestHeaders는 CodeVASP API 요청을 위한 서명된 헤더를 생성합니다.
func (c *CodeVASPClient) buildRequestHeaders(requestBodyJSON []byte, remotePublicKey string) (http.Header, error) {
	if c.privateKey == "" {
		return nil, fmt.Errorf("개인키가 설정되지 않았습니다")
	}

	if c.publicKey == "" {
		return nil, fmt.Errorf("공개키가 생성되지 않았습니다")
	}

	if c.vaspEntityId == "" {
		return nil, fmt.Errorf("VASP Entity ID가 설정되지 않았습니다")
	}

	// 요청 body를 문자열로 변환 (압축 없음)
	requestBodyStr := string(requestBodyJSON)

	// 서명 생성
	signature, err := codevasp_crypto.GenerateSignature(requestBodyStr, c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("서명 생성 실패: %w", err)
	}

	// 헤더 생성
	headers := http.Header{
		"X-Code-Req-PubKey":        {c.publicKey},
		"X-Code-Req-Signature":     {signature.Signature},
		"X-Request-Origin":         {fmt.Sprintf("code:%s", c.vaspEntityId)},
		"X-Code-Req-Datetime":      {signature.DateTime},
		"X-Code-Req-Nonce":         {strconv.Itoa(signature.Nonce)},
		"Content-Type":             {"application/json"},
		"Accept":                   {"application/json"},
	}

	// 원격 공개키가 제공된 경우 추가
	if remotePublicKey != "" {
		headers.Set("X-Code-Req-Remote-PubKey", remotePublicKey)
	}

	return headers, nil
}

// MakeSignedRequest는 서명된 HTTP 요청을 수행합니다.
// CodeVASP API 규격에 맞는 헤더를 자동으로 생성합니다.
func (c *CodeVASPClient) MakeSignedRequest(
	ctx context.Context,
	method, url string,
	requestBody interface{},
	responseBody interface{},
	remotePublicKey string,
) (interface{}, error) {
	var bodyBytes []byte
	var err error

	if requestBody != nil {
		bodyBytes, err = json.Marshal(requestBody)
		if err != nil {
			c.logger.Error("요청 데이터 마샬링 실패", err, map[string]interface{}{
				"url":    url,
				"method": method,
			})
			return nil, fmt.Errorf("요청 데이터 마샬링 실패: %w", err)
		}
	}

	// 헤더 생성
	headers, err := c.buildRequestHeaders(bodyBytes, remotePublicKey)
	if err != nil {
		c.logger.Error("헤더 생성 실패", err, map[string]interface{}{
			"url":    url,
			"method": method,
		})
		return nil, fmt.Errorf("헤더 생성 실패: %w", err)
	}

	var body io.Reader
	if bodyBytes != nil {
		body = bytes.NewBuffer(bodyBytes)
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
	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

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

// DecryptResponsePayload는 응답 body에서 암호화된 payload를 복호화합니다.
func (c *CodeVASPClient) DecryptResponsePayload(
	responseBody map[string]interface{},
	remotePublicKeyBase64 string,
) (interface{}, error) {
	// payload 필드 확인
	payloadField, ok := responseBody["payload"]
	if !ok {
		// payload가 없으면 그대로 반환
		return responseBody, nil
	}

	payloadStr, ok := payloadField.(string)
	if !ok {
		// payload가 문자열이 아니면 그대로 반환
		return responseBody, nil
	}

	// Base64 디코딩
	encryptedPayload, err := base64.StdEncoding.DecodeString(payloadStr)
	if err != nil {
		return nil, fmt.Errorf("payload Base64 디코딩 실패: %w", err)
	}

	if c.privateKey == "" {
		return nil, fmt.Errorf("개인키가 설정되지 않아 복호화할 수 없습니다")
	}

	if remotePublicKeyBase64 == "" {
		return nil, fmt.Errorf("원격 공개키가 제공되지 않아 복호화할 수 없습니다")
	}

	// Ed25519 키를 Curve25519로 변환
	privateKeyBytes, err := base64.StdEncoding.DecodeString(c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("개인키 디코딩 실패: %w", err)
	}

	var ed25519PrivateKey ed25519.PrivateKey
	switch len(privateKeyBytes) {
	case ed25519.SeedSize:
		ed25519PrivateKey = ed25519.NewKeyFromSeed(privateKeyBytes)
	case ed25519.PrivateKeySize:
		ed25519PrivateKey = privateKeyBytes
	default:
		return nil, fmt.Errorf("잘못된 개인키 길이: %d", len(privateKeyBytes))
	}

	remotePublicKeyBytes, err := base64.StdEncoding.DecodeString(remotePublicKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("원격 공개키 디코딩 실패: %w", err)
	}

	if len(remotePublicKeyBytes) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("잘못된 원격 공개키 길이: %d", len(remotePublicKeyBytes))
	}

	// Ed25519 → Curve25519 변환
	var curve25519PrivateKey [32]byte
	var curve25519RemotePublicKey [32]byte
	ed25519PrivateKeyArray := (*[64]byte)(ed25519PrivateKey)
	remotePublicKeyArray := (*[32]byte)(remotePublicKeyBytes)
	extra25519.PrivateKeyToCurve25519(&curve25519PrivateKey, ed25519PrivateKeyArray)
	extra25519.PublicKeyToCurve25519(&curve25519RemotePublicKey, remotePublicKeyArray)

	// Curve25519 키 페어 생성
	curve25519PrivateKeyBase64 := base64.StdEncoding.EncodeToString(curve25519PrivateKey[:])
	curve25519RemotePublicKeyBase64 := base64.StdEncoding.EncodeToString(curve25519RemotePublicKey[:])

	keyPair, err := codevasp_crypto.NewCurve25519KeyPair(
		curve25519PrivateKeyBase64,
		curve25519RemotePublicKeyBase64,
	)
	if err != nil {
		return nil, fmt.Errorf("Curve25519 키 페어 생성 실패: %w", err)
	}

	// 복호화
	decrypted, err := keyPair.Decrypt(encryptedPayload)
	if err != nil {
		return nil, fmt.Errorf("복호화 실패: %w", err)
	}

	// JSON 파싱
	var decryptedPayload interface{}
	if err := json.Unmarshal(decrypted, &decryptedPayload); err != nil {
		return nil, fmt.Errorf("복호화된 payload JSON 파싱 실패: %w", err)
	}

	// 원본 응답의 payload를 복호화된 값으로 교체
	responseBody["payload"] = decryptedPayload

	return responseBody, nil
}

