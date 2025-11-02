package blockchain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"fm-go-rpc/internal/chains/filecoin/blockchain"
	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	"github.com/filecoin-project/go-state-types/big"
	"github.com/filecoin-project/go-state-types/builtin"
	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
	lotuschaintypes "github.com/filecoin-project/lotus/chain/types"
)

func MSigProposeJustSend(network, hotMsigAddress, toAddress string, amount string) (lotuschaintypes.Message, []byte, error) {
	fromAddress, err := address.NewFromString(types.SUB_AWS_FIL_ADDRESS)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error for sub aws address: %v", err)
	}
	msigAddress, err := address.NewFromString(hotMsigAddress)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error for msig address: %v", err)
	}
	proposeToAddress, err := address.NewFromString(toAddress)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error for to address: %v", err)
	}
	amountBig, err := big.FromString(amount)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error for amount string to big int: %v", err)
	}

	// /rpc/v0 MpoolGetNonce RPC call 실행
	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.MpoolGetNonce",
		Params:  []interface{}{fromAddress.String()},
		ID:      1,
	}
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
	}
	req, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("HTTP request send error: %v", err)
	}
	defer resp.Body.Close()

	// RPC call response 처리 과정
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("read response body error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	var response lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
	}

	// nonce를 uint64 타입으로 변환
	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error converting string to uint64: %v", err)
	}

	proposeParams, err := blockchain.SerializeParams(&multisig.ProposeParams{
		To:     proposeToAddress,
		Value:  abi.TokenAmount(amountBig),
		Method: abi.MethodNum(0),
		Params: nil,
	})
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
	}

	message := lotuschaintypes.Message{
		From:   fromAddress,
		To:     msigAddress,
		Value:  abi.NewTokenAmount(0),
		Method: builtin.MethodsMultisig.Propose,
		Params: proposeParams,
	}
	message.Nonce = nonce

	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
	rpcMessage := lotustypes.RPCMessage{
		From:       message.From.String(),
		To:         message.To.String(),
		Value:      message.Value.String(),
		Method:     message.Method,
		Params:     message.Params,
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
		return lotuschaintypes.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
	}

	req, err = http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("HTTP request send error: %v", err)
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("read response body error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
	}

	var gasEstimate lotustypes.GasEstimate
	if err := json.Unmarshal(response.Result, &gasEstimate); err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("gas estimate decoding error: %v", err)
	}

	// gas 관련 정보들의 타입을 message에 맞춰서 변환
	message.GasFeeCap, err = big.FromString(gasEstimate.GasFeeCap)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error cast gas fee cap string to big int: %v", err)
	}
	message.GasPremium, err = big.FromString(gasEstimate.GasPremium)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error cast gas premium string to big int: %v", err)
	}
	message.GasLimit = gasEstimate.GasLimit

	// fmt.Printf("Gas Fee Cap: %s\n", gasEstimate.GasFeeCap)
	// fmt.Printf("Gas Premium: %s\n", gasEstimate.GasPremium)
	// fmt.Printf("Gas Limit: %d\n", gasEstimate.GasLimit)

	// fmt.Printf("Message: %+v\n", message)
	// message CID 계산
	blk, err := message.ToStorageBlock()
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
	}
	fmt.Printf("Block: %+v\n", blk)

	return message, blk.Cid().Bytes(), nil
}
