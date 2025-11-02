package blockchain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	gobig "math/big"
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

func MSigMainApprove(ctx context.Context, hotMsigAddress, txId string) (lotuschaintypes.Message, []byte, error) {
	mainAwsAddress, err := address.NewFromString(types.MAIN_AWS_FIL_ADDRESS)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error for sub aws address string to Address.address: %v", err)
	}

	msigAddress, err := address.NewFromString(hotMsigAddress)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error for msig address string to Address.address: %v", err)
	}

	// /rpc/v0 MpoolGetNonce RPC call 실행
	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.MpoolGetNonce",
		Params:  []interface{}{mainAwsAddress.String()},
		ID:      1,
	}
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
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
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error converting nonce string to uint64: %v", err)
	}
	approveTxId, err := strconv.ParseUint(txId, 10, 64)
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error converting tx id string to uint64: %v", err)
	}

	params, err := blockchain.SerializeParams(&multisig.TxnIDParams{ID: multisig.TxnID(approveTxId)})
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("actors.SerializeParams &miner2.WithdrawBalanceParams failed: %v", err)
	}

	message := lotuschaintypes.Message{
		From:   mainAwsAddress,
		To:     msigAddress,
		Value:  abi.NewTokenAmount(0),
		Method: builtin.MethodsMultisig.Approve,
		Params: params,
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

	req, err = http.NewRequestWithContext(ctx, "POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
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

	// 1. GasFeeCap을 *big.Int로 변환하고 1.3배로 증가
	estimateGasFeeCap := new(gobig.Int)
	_, success := estimateGasFeeCap.SetString(gasEstimate.GasFeeCap, 10)
	if !success {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error converting gasEstimate.GasFeeCap to big.Int")
	}

	// 1.3배 증가 (13을 곱하고 10으로 나누기)
	multiplier := gobig.NewInt(13)
	adjustedGasFeeCap := new(gobig.Int).Mul(estimateGasFeeCap, multiplier)
	adjustedGasFeeCap.Div(adjustedGasFeeCap, gobig.NewInt(10))
	message.GasFeeCap, err = big.FromString(adjustedGasFeeCap.String())
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error during cast bigInt gas fee cap: %v", err)
	}

	// 기존 추정된 GasPremium 값을 가져옵니다.
	estimateGasPremium := new(gobig.Int)
	_, success = estimateGasPremium.SetString(gasEstimate.GasPremium, 10)
	if !success {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error converting gasEstimate.GasPremium to big.Int")
	}

	// GasPremium을 1.3배로 증가시키기 위해 13을 곱하고 10으로 나눔 (정수 연산)
	adjustedGasPremium := new(gobig.Int).Mul(estimateGasPremium, multiplier)
	adjustedGasPremium.Div(adjustedGasPremium, gobig.NewInt(10))
	message.GasPremium, err = big.FromString(adjustedGasPremium.String())
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("error during cast bigInt gas premium: %v", err)
	}

	message.GasLimit = int64(float64(gasEstimate.GasLimit) * 1.3)

	// fmt.Printf("Message: %+v\n", message)
	// message CID 계산
	blk, err := message.ToStorageBlock()
	if err != nil {
		return lotuschaintypes.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
	}
	// fmt.Printf("Block: %+v\n", blk)

	return message, blk.Cid().Bytes(), nil
}
