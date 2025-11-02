package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/KimDaeikk/fm-go-rpc/types"
)

func CheckMessageStatus(msgCid string) (types.MessageReceipt, error) {
	requestData := types.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.StateWaitMsg",
		Params:  []interface{}{map[string]string{"/": msgCid}, uint64(1)},
		ID:      1,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return types.MessageReceipt{}, fmt.Errorf("JSON serialization error: %v", err)
	}

	var lastErr error
	for attempt := 1; attempt <= 5; attempt++ {
		types.JsonLog.Infof("StateWaitMsg attempt (%d): %s", attempt, msgCid)
		req, err := http.NewRequest("POST", types.LOTUS_URL, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("HTTP request creation error: %v", err)
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		// 인증 토큰이 필요한 경우 헤더에 추가
		// req.Header.Set("Authorization", "Bearer "+types.LOTUS_API_TOKEN)

		lotusClient := &http.Client{
			Timeout: 2 * time.Minute,
		}
		resp, err := lotusClient.Do(req)

		if err != nil {
			lastErr = fmt.Errorf("HTTP request error: %v", err)
			continue
		}
		defer resp.Body.Close()

		var response types.LotusAPIResponse
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			lastErr = fmt.Errorf("response decoding error: %v", err)
			continue
		}
		if response.Error != nil {
			lastErr = fmt.Errorf("RPC error: %d - %s", response.Error.Code, response.Error.Message)
			continue
		}

		var msgLookup types.MsgLookup
		if err := json.Unmarshal(response.Result, &msgLookup); err != nil {
			lastErr = fmt.Errorf("result decoding error: %v", err)
			continue
		}

		return msgLookup.Receipt, nil // 요청 성공 시 결과 반환
	}

	// 모든 시도가 실패한 경우 마지막 오류 반환
	return types.MessageReceipt{}, fmt.Errorf("check msg status failed: %v", lastErr)
}
