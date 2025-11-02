package application

import (
	"bytes"
	"encoding/json"
	"fm-go-rpc/internal/codevasp/dto"
	"fmt"
	"io"
	"net/http"
)

// 요청 바디 구조체
type EncryptRequestBody struct {
	AllianceName    string `json:"allianceName"`
	RemotePublicKey string `json:"remotePublicKey"`
	Data            string `json:"data"`
}

func EncryptCodePayload(
	remotePublicKey string,
	ivms dto.Ivms,
) (string, error) {
	url := "http://localhost:8787/api/v1/code/encrypt"

	// marshal ivms struct
	jsonBytes, err := json.Marshal(ivms)
	if err != nil {
		return "", fmt.Errorf("json marshal error: %v", err)
	}

	body := EncryptRequestBody{
		AllianceName:    "CODE",
		RemotePublicKey: remotePublicKey,
		Data:            string(jsonBytes),
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// Encrypt API 응답 파싱
	var encryptResp struct {
		Body string `json:"body"`
	}
	err = json.Unmarshal(respBody, &encryptResp)
	if err != nil {
		return "", fmt.Errorf("failed to parse encrypt response: %w", err)
	}

	return encryptResp.Body, nil
}
