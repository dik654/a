package application

import (
	"encoding/json"
	codecipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func RequestPostFindVaspByTxId(requestId, txHash string) (string, error) {
	requestData := map[string]interface{}{
		"requestId": requestId,
		"txid":      txHash,
		"vout":      "",
	}

	resp, err := codecipher_application.GenerateApiPayload("CODE", "", "SEARCH_TRANSACTION_ID", requestData)
	if err != nil {
		return "", err
	}

	url := "https://trapi-dev.codevasp.com/v1/code/verification/tx"

	var result dto.CodeCipherApiPayloadResponse
	err = json.Unmarshal(resp, &result)
	if err != nil {
		return "", err
	}

	payload := strings.NewReader(string(resp))

	req, _ := http.NewRequest("POST", url, payload)

	req.Header.Add("accept", "application/json")
	req.Header.Add("X-Code-Req-PubKey", result.PublicKey)
	req.Header.Add("X-Code-Req-Signature", result.Signature)
	req.Header.Add("X-Request-Origin", "code:filmountain")
	req.Header.Add("X-Code-Req-Datetime", result.DateTime)
	req.Header.Add("X-Code-Req-Nonce", fmt.Sprintf("%d", result.Nonce))
	req.Header.Add("content-type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)

	var parsed dto.FindVaspRequestResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	fmt.Println("Request ID:", parsed.RequestID)
	return parsed.RequestID, nil
}
