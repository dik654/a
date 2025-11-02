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

func GetPreliminaryTransfer(transferId string) (*dto.PreliminaryTransferStatusResponse, error) {
	url := "https://trapi-dev.codevasp.com/v1/code/transfer/originVasp/status"

	reqBody := map[string]string{
		"transferId": transferId,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal failed: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyBytes))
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
