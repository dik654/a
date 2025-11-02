package application

import (
	"encoding/json"
	"fm-go-rpc/internal/codevasp/dto"
	"fmt"
	"io"
	"net/http"
	"time"
)

func GetFindVaspByTxId(requestID string) (*dto.FindVaspStatusResponse, error) {
	url := fmt.Sprintf("https://trapi-dev.codevasp.com/v1/code/verification/tx/%s", requestID)

	req, _ := http.NewRequest("GET", url, nil)

	req.Header.Set("accept", "application/json")
	req.Header.Set("X-Code-Req-PubKey", "YourPubkey")
	req.Header.Set("X-Code-Req-Signature", "Signature")
	req.Header.Set("X-Request-Origin", "code:yourVaspEntityId")
	req.Header.Set("X-Code-Req-Datetime", time.Now().UTC().Format("2006-01-02T15:04Z"))
	req.Header.Set("X-Code-Req-Nonce", "989166249")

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
