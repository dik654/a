package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// 요청 바디 구조체
type DecryptRequestBody struct {
	AllianceName    string `json:"allianceName"`
	RemotePublicKey string `json:"remotePublicKey"`
	Data            string `json:"data"`
}

func DecryptCodePayload(
	remotePublicKey string,
	data string,
) ([]byte, error) {
	url := "http://localhost:8787/api/v1/code/decrypt"

	body := DecryptRequestBody{
		AllianceName:    "CODE",
		RemotePublicKey: remotePublicKey,
		Data:            data,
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
