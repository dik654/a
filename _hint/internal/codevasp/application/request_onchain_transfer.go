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

func RequestOnchainTransfer(beneficiaryEntityId, transferId, txHash string) (*dto.OnchainTransferResponse, error) {
	requestData := map[string]interface{}{
		"transferId": transferId,
		"txid":       txHash,
		"vout":       "",
	}

	resp, err := codecipher_application.GenerateApiPayload("CODE", "", "REPORT_TRANSFER_RESULT", requestData)
	if err != nil {
		return nil, err
	}

	var apiResult dto.CodeCipherApiPayloadResponse
	err = json.Unmarshal(resp, &apiResult)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://trapi-dev.codevasp.com/v1/code/transfer/%s/txid", beneficiaryEntityId)

	payload := strings.NewReader(string(apiResult.Body))

	req, err := http.NewRequest("POST", url, payload)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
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
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	var parsed dto.OnchainTransferResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	// 필요 시 출력
	fmt.Printf("transferId: %s\nresult: %s\nreasonType: %s\n", parsed.TransferID, parsed.Result, parsed.ReasonType)

	// vasp withdraw record update
	// vasp status records update

	return &parsed, nil
}
