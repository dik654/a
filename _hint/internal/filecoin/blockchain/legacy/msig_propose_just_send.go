package message

// import (
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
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

// func MSigProposeJustSend(toAddress string, amount string) (lotustypes.Message, []byte, error) {
// 	// string 타입 주소들을 address.Address 타입으로 변환
// 	subAwsAddress, err := address.NewFromString(types.SUB_AWS_ADDRESS)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for sub aws address: %v", err)
// 	}
// 	proposeToAddress, err := address.NewFromString(toAddress)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for to address: %v", err)
// 	}
// 	msigAddress, err := address.NewFromString(types.POOL_MSIG_ADDRESS)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for msig address: %v", err)
// 	}
// 	amountBig, err := big.FromString(amount)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for amount string to big int: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	requestData := lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{subAwsAddress.String()},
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
// 		return lotustypes.Message{}, nil, fmt.Errorf("Response decoding error:", err)
// 	}
// 	if response.Error != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v\n", err)
// 	}

// 	proposeParams, err := SerializeParams(&multisig.ProposeParams{
// 		To:     proposeToAddress,
// 		Value:  abi.TokenAmount(amountBig),
// 		Method: abi.MethodNum(0),
// 		Params: nil,
// 	})
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message := lotustypes.Message{
// 		From:   subAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Propose,
// 		Params: proposeParams,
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
// 		return lotustypes.Message{}, nil, fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var gasEstimate lotustypes.GasEstimate
// 	if err := json.Unmarshal(response.Result, &gasEstimate); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("Gas estimate decoding error: %v", err)
// 	}

// 	// gas 관련 정보들의 타입을 message에 맞춰서 변환
// 	message.GasFeeCap, err = big.FromString(gasEstimate.GasFeeCap)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error cast gas fee cap string to big int: %v", err)
// 	}
// 	message.GasPremium, err = big.FromString(gasEstimate.GasPremium)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error cast gas premium string to big int: %v", err)
// 	}
// 	message.GasLimit = gasEstimate.GasLimit

// 	// fmt.Printf("Gas Fee Cap: %s\n", gasEstimate.GasFeeCap)
// 	// fmt.Printf("Gas Premium: %s\n", gasEstimate.GasPremium)
// 	// fmt.Printf("Gas Limit: %d\n", gasEstimate.GasLimit)

// 	// fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	// fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }
