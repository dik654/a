package application

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type checkJavaUserApiResponse struct {
	Result     bool   `json:"result"`
	Message    string `json:"message"`
	ReasonType string `json:"reasonType"`
}

var httpClient = &http.Client{
	// 전체 요청(연결, 리다이렉트, 바디 읽기) 데드라인
	Timeout: 10 * time.Second,

	Transport: &http.Transport{
		// 세부 타임아웃(연결/핸드셰이크/헤더)
		DialContext: (&net.Dialer{
			Timeout:   1 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   3 * time.Second,
		ResponseHeaderTimeout: 5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxConnsPerHost:       0,
		MaxIdleConnsPerHost:   10,
	},
}

func RequestCheckJavaUser(
	primaryNameIdentifier, secondaryNameIdentifier,
	primaryLocalNameIdentifier, secondaryLocalNameIdentifier,
	network, address, dob string,
) (bool, string, error) {

	reqBody := map[string]any{
		"primaryNameIdentifier":        primaryNameIdentifier,
		"secondaryNameIdentifier":      secondaryNameIdentifier,
		"primaryLocalNameIdentifier":   primaryLocalNameIdentifier,
		"secondaryLocalNameIdentifier": secondaryLocalNameIdentifier,
		"network":                      network,
		"address":                      address,
		"dob":                          dob,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return false, "", fmt.Errorf("marshal request: %w", err)
	}

	// 요청별 타임아웃 (필요 시 조절)
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx,
		"POST",
		"http://192.168.100.102:8082/api/depositverify",
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return false, "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		// 타임아웃/컨텍스트 만료 감지
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return false, "TIMEOUT", fmt.Errorf("request timeout: %w", err)
		}
		var nErr net.Error
		if errors.As(err, &nErr) && nErr.Timeout() {
			return false, "TIMEOUT", fmt.Errorf("network timeout: %w", err)
		}
		return false, "", fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, "", fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, "", fmt.Errorf("http %d: %s", resp.StatusCode, string(body))
	}

	var res checkJavaUserApiResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return false, "", fmt.Errorf("decode response: %w", err)
	}

	reasonType := mapReason(res.ReasonType)
	return res.Result, reasonType, nil
}

func mapReason(rt string) string {
	switch rt {
	case "DOB_MISMATCH":
		return "DOB_MISMATCHED"
	case "BLOCKED_NAME_COMBINATION":
		return "SANCTION_LIST"
	case "NOT_USER_UUID":
		return "NOT_FOUND_ADDRESS"
	case "USER_NOT_FOUND":
		return "UNKNOWN"
	case "NOT_KYC_USER":
		return "NOT_KYC_USER"
	case "INPUT_NAME_MISMATCHED":
		return "INPUT_NAME_MISMATCHED"
	default:
		return rt
	}
}
