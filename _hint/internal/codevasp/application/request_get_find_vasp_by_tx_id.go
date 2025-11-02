package application

import (
	"encoding/json"
	codecipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
	"fmt"
	"io"
	"net/http"
)

func RequestGetFindVaspByTxId(requestID string) (*dto.FindVaspStatusResponse, error) {
	resp, err := codecipher_application.GenerateApiPayload("CODE", "", "FETCH_TRANSACTION_ID", nil)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://trapi-dev.codevasp.com/v1/code/verification/tx/%s", requestID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	var apiResult dto.CodeCipherApiPayloadResponse
	err = json.Unmarshal(resp, &apiResult)
	if err != nil {
		return nil, err
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("X-Code-Req-PubKey", apiResult.PublicKey)
	req.Header.Add("X-Code-Req-Signature", apiResult.Signature)
	req.Header.Add("X-Request-Origin", "code:filmountain")
	req.Header.Add("X-Code-Req-Datetime", apiResult.DateTime)
	req.Header.Add("X-Code-Req-Nonce", fmt.Sprintf("%d", apiResult.Nonce))
	req.Header.Add("content-type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)

	var parsed dto.FindVaspStatusResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	fmt.Printf("Status: %s\n", parsed.Result)
	for _, r := range parsed.AnalysisResult {
		fmt.Printf("Entity: %s, Result: %s\n", r.EntityID, r.Result)
	}

	return &parsed, nil
}
