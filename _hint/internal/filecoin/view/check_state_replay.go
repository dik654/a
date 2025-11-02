package view

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"
)

func CheckStateReplay(ctx context.Context, msgCid string) (*lotustypes.ReplayResult, error) {
	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.StateReplay",
		Params:  []interface{}{nil, map[string]string{"/": msgCid}}, // null tipset
		ID:      1,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("JSON serialization error: %v", err)
	}

	var lastErr error
	for attempt := 1; attempt <= 5; attempt++ {
		types.JsonLog.Infof("StateReplay attempt (%d): %s", attempt, msgCid)
		req, err := http.NewRequestWithContext(ctx, "POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("HTTP request creation error: %v", err)
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		// req.Header.Set("Authorization", "Bearer "+types.LOTUS_API_TOKEN)

		lotusClient := &http.Client{
			Timeout: 2 * time.Minute,
		}
		resp, err := lotusClient.Do(req)
		if err != nil {
			// ⚠️ ctx 취소가 원인일 경우 error = context.Canceled or context.DeadlineExceeded
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
			lastErr = fmt.Errorf("HTTP request error: %v", err)
			continue
		}
		defer resp.Body.Close()

		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = fmt.Errorf("read response body error: %v", err)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
			continue
		}

		var response lotustypes.LotusAPIResponse
		if err := json.Unmarshal(body, &response); err != nil {
			lastErr = fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
			continue
		}
		if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
			lastErr = fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
			continue
		}

		var replayResult lotustypes.ReplayResult
		if err := json.Unmarshal(response.Result, &replayResult); err != nil {
			lastErr = fmt.Errorf("result decoding error: %v", err)
			continue
		}

		return &replayResult, nil
	}

	return nil, fmt.Errorf("state replay failed: %v", lastErr)
}
