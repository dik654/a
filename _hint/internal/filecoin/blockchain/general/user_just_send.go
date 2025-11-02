package blockchain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	gobig "math/big"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"

	lotuschaintypes "github.com/filecoin-project/lotus/chain/types"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/big"
)

func JustSendMessage(txType uint8, fromF1Address string, toAddress string, amount string) (lotuschaintypes.Message, []byte, error) {
	// /rpc/v0 MpoolGetNonce RPC call request 처리 과정
	fmt.Println(toAddress)
	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.MpoolGetNonce",
		Params:  []interface{}{fromF1Address},
		ID:      1,
	}
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: json serialization error: %v", err))
	}
	req, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: http request creation error: %v", err))
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrRESTRequest, fmt.Errorf("filecoin blockchain: http request send error: %v", err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("read response body error: %v", err))
	}
	if resp.StatusCode != http.StatusOK {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body)))
	}

	var response lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body)))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg))
	}

	fmt.Println(resp)

	// string타입 nonce를 uint64로 변환
	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: error converting nonce string to uint64: %v", err))
	}

	// 보낼 양을 filecoin big.Int로 wrapping
	value, err := big.FromString(amount)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: error converting value string to big.int: %v", err))
	}

	// string 주소들을 address.Address 타입으로 wrapping
	fromAddr, err := address.NewFromString(fromF1Address)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: error wrapping address string to address.Address: %v", err))
	}
	toAddr, err := address.NewFromString(toAddress)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: error wrapping address string to address.Address: %v", err))
	}

	fmt.Println("내부값")
	fmt.Println(fromAddr)
	fmt.Println(toAddr)
	fmt.Println(value)

	// filecoin message 구조체 형태 선언
	message := lotuschaintypes.Message{
		From:   fromAddr,
		To:     toAddr,
		Value:  value,
		Method: 0,
		Params: nil,
	}
	// message 구조체에 nonce 추가
	message.Nonce = nonce

	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
	rpcMessage := lotustypes.RPCMessage{
		From:       message.From.String(),
		To:         message.To.String(),
		Value:      message.Value.String(),
		Method:     0,
		GasLimit:   0,
		GasFeeCap:  "0",
		GasPremium: "0",
	}

	// /rpc/v0 GasEstimateMessageGas RPC call request 처리 과정
	requestData = lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.GasEstimateMessageGas",
		Params:  []interface{}{rpcMessage, nil, nil},
		ID:      1,
	}

	jsonData, err = json.Marshal(requestData)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: json serialization error: %v", err))
	}

	req, err = http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: json request creation error: %v", err))
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: http request send error: %v", err))
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("read response body error: %v", err))
	}
	if resp.StatusCode != http.StatusOK {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body)))
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body)))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg))
	}

	var gasEstimate lotustypes.GasEstimate
	if err := json.Unmarshal(response.Result, &gasEstimate); err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: gas estimate decoding error: %v", err))
	}

	// gas 관련 정보들의 타입을 message에 맞춰서 변환
	message.GasFeeCap, err = big.FromString(gasEstimate.GasFeeCap)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: error during cast bigInt gas fee cap: %v", err))
	}
	message.GasPremium, err = big.FromString(gasEstimate.GasPremium)
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: error during cast bigInt gas premium: %v", err))
	}
	message.GasLimit = gasEstimate.GasLimit

	// value에서 가스비(gasLimit * gasFeeCap)를 뺀 만큼만 보내도록 계산
	gasLimitBig := big.NewInt(gasEstimate.GasLimit)
	gasCost := new(gobig.Int).Mul(gasLimitBig.Int, message.GasFeeCap.Int)
	sendValue := new(gobig.Int).Sub(value.Int, gasCost)

	switch txType {
	case 0: // 원래 보내려는 값 그대로
	case 1: // 가스비 제외한 값
		if sendValue.Cmp(gobig.NewInt(0)) <= 0 { // 갱신된 value가 0보다 작으면 revert
			return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: send value is lower than 0"))
		}
		message.Value = big.NewFromGo(sendValue)
	case 2: // f0 활성화(0.0000000000000000001 FIL 전송)
		message.Value = big.NewInt(1)
	}

	// fmt.Printf("Gas Fee Cap: %s\n", gasEstimate.GasFeeCap)
	// fmt.Printf("Gas Premium: %s\n", gasEstimate.GasPremium)
	// fmt.Printf("Gas Limit: %d\n", gasEstimate.GasLimit)

	// fmt.Printf("Message: %+v\n", message)
	// message CID 계산
	blk, err := message.ToStorageBlock()
	if err != nil {
		return lotuschaintypes.Message{}, nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: msg.ToStorageBlock() failed: %v", err))
	}
	fmt.Printf("Block: %+v\n", blk)

	fmt.Printf("CID: %+v\n", message.Cid())

	return message, blk.Cid().Bytes(), nil
}
