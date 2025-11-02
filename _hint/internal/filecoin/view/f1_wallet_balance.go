package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	gobig "math/big"
	"net/http"

	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"
)

func F1WalletBalance(f1Address string) (*gobig.Int, error) {
	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.StateLookupID",
		Params:  []interface{}{f1Address, nil},
		ID:      1,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("JSON serialization error: %v", err)
	}

	req, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("HTTP request creation error: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	lotusClient := &http.Client{}
	resp, err := lotusClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request error: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	var response lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return nil, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
	}

	var f0Address string
	if err := json.Unmarshal(response.Result, &f0Address); err != nil {
		return nil, fmt.Errorf("result decoding error: %v", err)
	}
	// Lotus API 요청 생성
	requestData = lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.WalletBalance",
		Params:  []interface{}{f0Address},
		ID:      1,
	}

	// 요청 데이터를 JSON 형식으로 직렬화
	jsonData, err = json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request data: %v", err)
	}

	// HTTP 요청 생성
	req, err = http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %v", err)
	}

	// 인증 헤더 설정
	// req.Header.Set("Authorization", "Bearer "+types.LOTUS_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")

	// HTTP 클라이언트를 사용하여 요청 보내기
	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %v", err)
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	var lotusResp lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return nil, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
	}

	var balanceStr string
	if err := json.Unmarshal(lotusResp.Result, &balanceStr); err != nil {
		return nil, fmt.Errorf("failed to unmarshal balance result: %v", err)
	}

	// balance 값을 big.Int로 변환
	balance := new(gobig.Int)
	balance, ok := balance.SetString(balanceStr, 10)
	if !ok {
		return nil, fmt.Errorf("failed to convert balance string to big.Int")
	}

	// balance 값 반환
	return balance, nil
}
