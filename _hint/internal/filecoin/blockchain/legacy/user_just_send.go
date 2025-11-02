package message

// import (
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"strconv"

// 	gobig "math/big"

// 	"fm-go-rpc/types"

// 	"github.com/filecoin-project/go-address"
// 	"github.com/filecoin-project/go-state-types/big"
// )

// func JustSendMessage(txType uint8, fromF1Address string, toAddress string, amount string) (types.Message, []byte, error) {
// 	// /rpc/v0 MpoolGetNonce RPC call request 처리 과정
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{fromF1Address},
// 		ID:      1,
// 	}
// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}
// 	req, err := http.NewRequest("POST", types.LOTUS_URL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request send error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	// RPC call response 처리 과정
// 	var response types.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {

// 		return types.Message{}, nil, fmt.Errorf("Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return types.Message{}, nil, fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	// string타입 nonce를 uint64로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting nonce string to uint64: %v", err)
// 	}

// 	// 보낼 양을 filecoin big.Int로 wrapping
// 	value, err := big.FromString(amount)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting value string to big.int: %v", err)
// 	}

// 	// string 주소들을 address.Address 타입으로 wrapping
// 	fromAddr, err := address.NewFromString(fromF1Address)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error wrapping address string to address.Address: %v", err)
// 	}
// 	toAddr, err := address.NewFromString(toAddress)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error wrapping address string to address.Address: %v", err)
// 	}

// 	// filecoin message 구조체 형태 선언
// 	message := types.Message{
// 		From:   fromAddr,
// 		To:     toAddr,
// 		Value:  value,
// 		Method: 0,
// 		Params: nil,
// 	}
// 	// message 구조체에 nonce 추가
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
// 		From:       message.From.String(),
// 		To:         message.To.String(),
// 		Value:      message.Value.String(),
// 		Method:     message.Method,
// 		GasLimit:   0,
// 		GasFeeCap:  "0",
// 		GasPremium: "0",
// 	}

// 	// /rpc/v0 GasEstimateMessageGas RPC call request 처리 과정
// 	requestData = types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.GasEstimateMessageGas",
// 		Params:  []interface{}{rpcMessage, nil, nil},
// 		ID:      1,
// 	}

// 	jsonData, err = json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err = http.NewRequest("POST", types.LOTUS_URL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}

// 	req.Header.Set("Content-Type", "application/json")

// 	resp, err = client.Do(req)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request send error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	// RPC call response 처리 과정
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Response decoding error: %v", err)
// 	}

// 	if response.Error != nil {
// 		return types.Message{}, nil, fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var gasEstimate types.GasEstimate
// 	if err := json.Unmarshal(response.Result, &gasEstimate); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Gas estimate decoding error: %v", err)
// 	}

// 	// gas 관련 정보들의 타입을 message에 맞춰서 변환
// 	message.GasFeeCap, err = big.FromString(gasEstimate.GasFeeCap)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error during cast bigInt gas fee cap: %v", err)
// 	}
// 	message.GasPremium, err = big.FromString(gasEstimate.GasPremium)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error during cast bigInt gas premium: %v", err)
// 	}
// 	message.GasLimit = gasEstimate.GasLimit

// 	// value에서 가스비(gasLimit * gasFeeCap)를 뺀 만큼만 보내도록 계산
// 	gasLimitBig := big.NewInt(gasEstimate.GasLimit)
// 	gasCost := new(gobig.Int).Mul(gasLimitBig.Int, message.GasFeeCap.Int)
// 	sendValue := new(gobig.Int).Sub(value.Int, gasCost)

// 	switch txType {
// 	case 0: // 원래 보내려는 값 그대로
// 	case 1: // 가스비 제외한 값
// 		if sendValue.Cmp(gobig.NewInt(0)) <= 0 { // 갱신된 value가 0보다 작으면 revert
// 			return types.Message{}, nil, fmt.Errorf("send value is lower than 0")
// 		}
// 		message.Value = big.NewFromGo(sendValue)
// 	case 2: // f0 활성화(0.0000000000000000001 FIL 전송)
// 		message.Value = big.NewInt(1)
// 	}

// 	// fmt.Printf("Gas Fee Cap: %s\n", gasEstimate.GasFeeCap)
// 	// fmt.Printf("Gas Premium: %s\n", gasEstimate.GasPremium)
// 	// fmt.Printf("Gas Limit: %d\n", gasEstimate.GasLimit)

// 	// fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	// fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }
