package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type RequestBody struct {
	AllianceName    string                 `json:"allianceName"`
	RemotePublicKey string                 `json:"remotePublicKey"`
	ApiType         string                 `json:"apiType"`
	Request         map[string]interface{} `json:"request"`
}

func GenerateApiPayload(
	allianceName string,
	remotePublicKey string,
	apiType string,
	requestData map[string]interface{},
) ([]byte, error) {
	url := "http://localhost:8787/api/v1/code/api-payloads"

	// 요청 바디 생성
	body := RequestBody{
		AllianceName:    allianceName,
		ApiType:         apiType,
		RemotePublicKey: remotePublicKey,
		Request:         requestData,
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return respBody, nil
}
