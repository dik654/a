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

func RequestFindVaspByTxId() (string, error) {
	url := "https://trapi-dev.codevasp.com/v1/code/verification/tx"

	bodyPayload := map[string]string{
		"txid":        "311BFF73D9B7969CCF1042186180159C724FAB59013A7A034A93E5FB9D6BAFE6",
		"vout":        "",
		"currency":    "xrp",
		"network":     "xrp",
		"requestId":   "fafd59e2-aff7-4cff-b7d8-9caa0cda70da",
		"callbackUrl": "https://endpoint.com",
	}

	jsonBody, _ := json.Marshal(bodyPayload)

	req, _ := http.NewRequest("POST", url, bytes.NewReader(jsonBody))

	req.Header.Set("accept", "application/json")
	req.Header.Set("X-Code-Req-PubKey", "YourPubkey")
	req.Header.Set("X-Code-Req-Signature", "Signature")
	req.Header.Set("X-Request-Origin", "code:yourVaspEntityId")
	req.Header.Set("X-Code-Req-Datetime", time.Now().UTC().Format("2006-01-02T15:04Z"))
	req.Header.Set("X-Code-Req-Nonce", "989166249")
	req.Header.Set("content-type", "application/json")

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
