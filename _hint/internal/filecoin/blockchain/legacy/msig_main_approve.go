package message

// import (
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	gobig "math/big"
// 	"net/http"
// 	"strconv"

// 	"fm-go-rpc/types"
// 	lotustypes "fm-go-rpc/types/lotus"

// 	"github.com/filecoin-project/go-address"
// 	"github.com/filecoin-project/go-state-types/abi"
// 	"github.com/filecoin-project/go-state-types/big"
// 	"github.com/filecoin-project/go-state-types/builtin"
// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func MSigMainApprove(msigType uint8, txId string) (lotustypes.Message, []byte, error) {
// 	var msigString string
// 	switch msigType {
// 	case 0:
// 		// pool 컨트랙트용 kms 지갑 멀티시그 주소
// 		msigString = types.POOL_MSIG_ADDRESS
// 	case 1:
// 		msigString = types.BORROW_MSIG_ADDRESS
// 	}
// 	mainAwsAddress, err := address.NewFromString(types.MAIN_AWS_ADDRESS)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for sub aws address string to Address.address: %v", err)
// 	}

// 	msigAddress, err := address.NewFromString(msigString)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for msig address string to Address.address: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	requestData := lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{mainAwsAddress.String()},
// 		ID:      1,
// 	}
// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}
// 	req, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("HTTP request send error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	// RPC call response 처리 과정
// 	var response lotustypes.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error converting nonce string to uint64: %v", err)
// 	}
// 	approveTxId, err := strconv.ParseUint(txId, 10, 64)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error converting tx id string to uint64: %v", err)
// 	}

// 	params, err := SerializeParams(&multisig.TxnIDParams{ID: multisig.TxnID(approveTxId)})
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("actors.SerializeParams &miner2.WithdrawBalanceParams failed: %v", err)
// 	}

// 	message := lotustypes.Message{
// 		From:   mainAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Approve,
// 		Params: params,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := lotustypes.RPCMessage{
// 		From:       message.From.String(),
// 		To:         message.To.String(),
// 		Value:      message.Value.String(),
// 		Method:     message.Method,
// 		Params:     message.Params,
// 		GasLimit:   0,
// 		GasFeeCap:  "0",
// 		GasPremium: "0",
// 	}

// 	// /rpc/v0 GasEstimateMessageGas RPC call request 처리 과정
// 	requestData = lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.GasEstimateMessageGas",
// 		Params:  []interface{}{rpcMessage, nil, nil},
// 		ID:      1,
// 	}

// 	jsonData, err = json.Marshal(requestData)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err = http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}

// 	req.Header.Set("Content-Type", "application/json")

// 	resp, err = client.Do(req)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("HTTP request send error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	// RPC call response 처리 과정
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("Response decoding error: %v", err)
// 	}

// 	if response.Error != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("API error: %d - %s\n", response.Error.Code, response.Error.Message)
// 	}
// 	var gasEstimate lotustypes.GasEstimate
// 	if err := json.Unmarshal(response.Result, &gasEstimate); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("Gas estimate decoding error: %v", err)
// 	}

// 	// 1. GasFeeCap을 *big.Int로 변환하고 1.3배로 증가
// 	estimateGasFeeCap := new(gobig.Int)
// 	_, success := estimateGasFeeCap.SetString(gasEstimate.GasFeeCap, 10)
// 	if !success {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error converting gasEstimate.GasFeeCap to big.Int")
// 	}

// 	// 1.3배 증가 (13을 곱하고 10으로 나누기)
// 	multiplier := gobig.NewInt(13)
// 	adjustedGasFeeCap := new(gobig.Int).Mul(estimateGasFeeCap, multiplier)
// 	adjustedGasFeeCap.Div(adjustedGasFeeCap, gobig.NewInt(10))
// 	message.GasFeeCap, err = big.FromString(adjustedGasFeeCap.String())
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error during cast bigInt gas fee cap: %v", err)
// 	}

// 	// 기존 추정된 GasPremium 값을 가져옵니다.
// 	estimateGasPremium := new(gobig.Int)
// 	_, success = estimateGasPremium.SetString(gasEstimate.GasPremium, 10)
// 	if !success {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error converting gasEstimate.GasPremium to big.Int")
// 	}

// 	// GasPremium을 1.3배로 증가시키기 위해 13을 곱하고 10으로 나눔 (정수 연산)
// 	adjustedGasPremium := new(gobig.Int).Mul(estimateGasPremium, multiplier)
// 	adjustedGasPremium.Div(adjustedGasPremium, gobig.NewInt(10))
// 	message.GasPremium, err = big.FromString(adjustedGasPremium.String())
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error during cast bigInt gas premium: %v", err)
// 	}

// 	message.GasLimit = int64(float64(gasEstimate.GasLimit) * 1.3)

// 	// fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	// fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }
