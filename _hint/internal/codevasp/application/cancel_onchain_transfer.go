package application

import (
	"bytes"
	"encoding/json"
	"fm-go-rpc/internal/codevasp/dto"
	"fmt"
	"io"
	"net/http"
	"time"
)

func CancelOnchainTransfer(transferId, reasonType string) (*dto.CancelOnchainTransferResponse, error) {
	url := "https://trapi-dev.codevasp.com/v1/code/transfer/codexchange/status"

	reqBody := map[string]string{
		"transferId": transferId,
		"status":     "canceled",
		"reasonType": reasonType,
	}

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewReader(jsonPayload))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("X-Code-Req-PubKey", "YourPubkey")
	req.Header.Add("X-Code-Req-Signature", "Signature")
	req.Header.Add("X-Request-Origin", "code:yourVaspEntityId")
	req.Header.Add("X-Code-Req-Datetime", time.Now().UTC().Format("2006-01-02T15:04Z"))
	req.Header.Add("X-Code-Req-Nonce", "989166249")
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

	var result dto.CancelOnchainTransferResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %w", err)
	}

	fmt.Printf("Cancel Result: %s\nTransferID: %s\nReasonType: %s\n", result.Result, result.TransferID, result.ReasonType)

	return &result, nil
}
