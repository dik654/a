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

func RequestGetPreliminaryTransfer(originatingVaspEntityId, transferId string) (*dto.PreliminaryTransferStatusResponse, error) {
	requestData := map[string]interface{}{
		"transferId": transferId,
	}

	resp, err := codecipher_application.GenerateApiPayload("CODE", "", "SEARCH_TRANSACTION_STATUS", requestData)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://trapi-dev.codevasp.com/v1/code/transfer/%s/status", originatingVaspEntityId)

	payload := strings.NewReader(string(resp))

	req, err := http.NewRequest("POST", url, payload)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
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

	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %w", err)
	}

	var result dto.PreliminaryTransferStatusResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %w", err)
	}

	fmt.Printf("TransferID: %s\nStatus: %s\nTxID: %s\nVout: %s\n",
		result.TransferID, result.Status, result.TxID, result.Vout)

	return &result, nil
}
