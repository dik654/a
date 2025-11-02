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

func RequestCancelOnchainTransfer(beneficiaryEntityId, transferId, reasonType string) (*dto.CancelOnchainTransferResponse, error) {
	requestData := map[string]interface{}{
		"transferId": transferId,
		"status":     "canceled",
		"reasonType": reasonType,
	}

	resp, err := codecipher_application.GenerateApiPayload("CODE", "", "FINISH_TRANSFER", requestData)
	if err != nil {
		return nil, err
	}

	var apiResult dto.CodeCipherApiPayloadResponse
	err = json.Unmarshal(resp, &apiResult)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://trapi-dev.codevasp.com/v1/code/transfer/%s/status", beneficiaryEntityId)

	payload := strings.NewReader(string(apiResult.Body))

	req, err := http.NewRequest("PUT", url, payload)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	fmt.Printf("%+v", apiResult)

	req.Header.Add("accept", "application/json")
	req.Header.Add("X-Code-Req-PubKey", apiResult.PublicKey)
	req.Header.Add("X-Code-Req-Signature", apiResult.Signature)
	req.Header.Add("X-Request-Origin", "code:filmountain")
	req.Header.Add("X-Code-Req-Datetime", apiResult.DateTime)
	req.Header.Add("X-Code-Req-Nonce", fmt.Sprintf("%d", apiResult.Nonce))
	req.Header.Add("content-type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %w", err)
	}

	fmt.Println(string(body))

	var result dto.CancelOnchainTransferResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %w", err)
	}

	fmt.Printf("Cancel Result: %s\nTransferID: %s\nReasonType: %s\n", result.Result, result.TransferID, result.ReasonType)

	return &result, nil
}
