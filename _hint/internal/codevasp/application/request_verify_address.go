package application

import (
	"context"
	"encoding/json"
	codecipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func RequestVerifyAddress(ctx context.Context, beneficiaryEntityId, remotePublicKey, network, currency, beneficiaryWalletAddress string) (*dto.VerifyAddressResponse, error) {
	requestData := map[string]interface{}{
		"currency":                 currency,
		"beneficiaryWalletAddress": beneficiaryWalletAddress,
		"address":                  beneficiaryWalletAddress,
		"network":                  network,
		// "tag": "yourTag", // 필요 시 주석 해제
	}
	resp, err := codecipher_application.GenerateApiPayload("CODE", remotePublicKey, "SEARCH_ADDRESS", requestData)
	if err != nil {
		return nil, err
	}

	var result dto.CodeCipherApiPayloadResponse
	err = json.Unmarshal(resp, &result)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://trapi-dev.codevasp.com/v1/code/VerifyAddress/%s", beneficiaryEntityId)

	// JSON 문자열 생성
	payload := strings.NewReader(string(result.Body))

	req, err := http.NewRequestWithContext(ctx, "POST", url, payload)
	if err != nil {
		return nil, err
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("X-Code-Req-PubKey", result.PublicKey)
	req.Header.Add("X-Code-Req-Signature", result.Signature)
	req.Header.Add("X-Request-Origin", "code:filmountain")
	req.Header.Add("X-Code-Req-Datetime", result.DateTime)
	req.Header.Add("X-Code-Req-Nonce", fmt.Sprintf("%d", result.Nonce))
	req.Header.Add("X-Code-Req-Remote-PubKey", remotePublicKey)
	req.Header.Add("content-type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var parsed dto.VerifyAddressResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	return &parsed, nil
}
