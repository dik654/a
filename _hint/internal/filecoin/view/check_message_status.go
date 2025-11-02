package view

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"
)

func CheckMessageStatus(ctx context.Context, msgCid string) (lotustypes.MessageReceipt, error) {
	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.StateWaitMsg",
		Params:  []interface{}{map[string]string{"/": msgCid}, uint64(1)},
		ID:      1,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return lotustypes.MessageReceipt{}, fmt.Errorf("JSON serialization error: %v", err)
	}

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		types.JsonLog.Infof("StateWaitMsg attempt (%d): %s", attempt, msgCid)
		req, err := http.NewRequestWithContext(ctx, "POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("HTTP request creation error: %v", err)
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		// 인증 토큰이 필요한 경우 헤더에 추가
		// req.Header.Set("Authorization", "Bearer "+types.LOTUS_API_TOKEN)

		lotusClient := &http.Client{
			Timeout: 30 * time.Second,
		}
		resp, err := lotusClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("HTTP request error: %v", err)
			continue
		}
		defer resp.Body.Close()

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

		var msgLookup lotustypes.MsgLookup
		if err := json.Unmarshal(response.Result, &msgLookup); err != nil {
			lastErr = fmt.Errorf("result decoding error: %v", err)
			continue
		}

		return msgLookup.Receipt, nil // 요청 성공 시 결과 반환
	}

	// 모든 시도가 실패한 경우 마지막 오류 반환
	return lotustypes.MessageReceipt{}, fmt.Errorf("check msg status failed: %v", lastErr)
}
