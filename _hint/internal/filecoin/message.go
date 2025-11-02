package filecoinserver

// import (
// 	"bytes"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	gobig "math/big"
// 	"net/http"
// 	"os"
// 	"strconv"
// 	"strings"

// 	"github.com/KimDaeikk/fm-go-rpc/types"
// 	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
// 	"github.com/ethereum/go-ethereum/common"
// 	"github.com/filecoin-project/go-address"
// 	"github.com/filecoin-project/go-state-types/abi"
// 	"github.com/filecoin-project/go-state-types/big"
// 	"github.com/filecoin-project/go-state-types/builtin"
// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// 	"github.com/filecoin-project/lotus/chain/types/ethtypes"
// 	cbg "github.com/whyrusleeping/cbor-gen"
// )

// func PushToMpool(signedMsg types.SignedMessage) (string, error) {
// 	// MpoolPush RPC request creation
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolPush",
// 		Params:  []interface{}{signedMsg},
// 		ID:      1,
// 	}

// 	// JSON serialization
// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return "", fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	// HTTP request creation
// 	req, err := http.NewRequest("POST", fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL")), bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return "", fmt.Errorf("HTTP request creation error: %v", err)
// 	}

// 	req.Header.Set("Content-Type", "application/json")
// 	req.Header.Set("Authorization", "Bearer "+os.Getenv("LOTUS_API_TOKEN"))

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return "", fmt.Errorf("HTTP request send error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var response types.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return "", fmt.Errorf("Response decoding error: %v", err)
// 	}

// 	if response.Error != nil {
// 		return "", fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var cidObj struct {
// 		CID string `json:"/"`
// 	}
// 	err = json.Unmarshal(response.Result, &cidObj)
// 	if err != nil {
// 		return "", fmt.Errorf("CID unmarshaling error: %v", err)
// 	}

// 	return cidObj.CID, nil
// }

// func JustSendMessage(fromF1Address string, toAddress string, amount string) (types.Message, []byte, error) {
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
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
// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	// 갱신된 value가 0보다 작으면 revert
// 	if sendValue.Cmp(gobig.NewInt(0)) <= 0 {
// 		return types.Message{}, nil, fmt.Errorf("send value is lower than 0")
// 	}

// 	// 갱신된 value를 message에 추가
// 	message.Value = big.NewFromGo(sendValue)

// 	fmt.Printf("Gas Fee Cap: %s\n", gasEstimate.GasFeeCap)
// 	fmt.Printf("Gas Premium: %s\n", gasEstimate.GasPremium)
// 	fmt.Printf("Gas Limit: %d\n", gasEstimate.GasLimit)

// 	fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func UserPoolDepositMessage(fromF1Address string, amount string) (types.Message, []byte, error) {
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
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
// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(os.Getenv("POOL_V0_CONTRACT"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for contract address string to ethAddress: %v", err)
// 	}
// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/FilmountainPoolV0.json")
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}
// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}
// 	selectorBytes, err := hex.DecodeString("d0e30db0")
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for decode function selector: %v", err)
// 	}
// 	method, err := contractABI.MethodById(selectorBytes)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}
// 	params, err := contractABI.Pack(method.Name)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	// filecoin message 구조체 형태 선언
// 	message := types.Message{
// 		From:   fromAddr,
// 		To:     contractAddrDel,
// 		Value:  value,
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	}
// 	// message 구조체에 nonce 추가
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	// 갱신된 value가 0보다 작으면 revert
// 	if sendValue.Cmp(gobig.NewInt(0)) <= 0 {
// 		return types.Message{}, nil, fmt.Errorf("value is lower than 0")
// 	}

// 	// 갱신된 value를 message에 추가
// 	message.Value = big.NewFromGo(sendValue)

// 	fmt.Printf("Gas Fee Cap: %s\n", gasEstimate.GasFeeCap)
// 	fmt.Printf("Gas Premium: %s\n", gasEstimate.GasPremium)
// 	fmt.Printf("Gas Limit: %d\n", gasEstimate.GasLimit)

// 	fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func serializeParams(i cbg.CBORMarshaler) ([]byte, error) {
// 	buf := new(bytes.Buffer)
// 	if err := i.MarshalCBOR(buf); err != nil {
// 		return nil, fmt.Errorf("fail to serialize params: %v", err)
// 	}
// 	return buf.Bytes(), nil
// }

// func MSigProposeJustSend(toAddress string, amount string) (types.Message, []byte, error) {
// 	// string 타입 주소들을 address.Address 타입으로 변환
// 	subAwsAddress, err := address.NewFromString(os.Getenv("SUB_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for sub aws address: %v", err)
// 	}
// 	proposeToAddress, err := address.NewFromString(toAddress)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for to address: %v", err)
// 	}
// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address: %v", err)
// 	}
// 	amountBig, err := big.FromString(amount)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for amount string to big int: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{subAwsAddress.String()},
// 		ID:      1,
// 	}
// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}
// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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
// 		return types.Message{}, nil, fmt.Errorf("Response decoding error:", err)
// 	}
// 	if response.Error != nil {
// 		return types.Message{}, nil, fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v\n", err)
// 	}

// 	proposeParams, err := serializeParams(&multisig.ProposeParams{
// 		To:     proposeToAddress,
// 		Value:  abi.TokenAmount(amountBig),
// 		Method: abi.MethodNum(0),
// 		Params: nil,
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message := types.Message{
// 		From:   subAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Propose,
// 		Params: proposeParams,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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
// 		return types.Message{}, nil, fmt.Errorf("error cast gas fee cap string to big int: %v", err)
// 	}
// 	message.GasPremium, err = big.FromString(gasEstimate.GasPremium)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error cast gas premium string to big int: %v", err)
// 	}
// 	message.GasLimit = gasEstimate.GasLimit

// 	fmt.Printf("Gas Fee Cap: %s\n", gasEstimate.GasFeeCap)
// 	fmt.Printf("Gas Premium: %s\n", gasEstimate.GasPremium)
// 	fmt.Printf("Gas Limit: %d\n", gasEstimate.GasLimit)

// 	fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func MSigProposePoolWithdraw(fromFilAddress string, toFilAddress string, amount string) (types.Message, []byte, error) {
// 	subAwsAddress, err := address.NewFromString(os.Getenv("SUB_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error to sub aws address string to address.Address: %v", err)
// 	}
// 	fromEthAddress, err := FilAddressToEthAddress(fromFilAddress)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error to convert fil address to eth address: %v", err)
// 	}
// 	toEthAddress, err := FilAddressToEthAddress(toFilAddress)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for convert fil address to eth address: %v", err)
// 	}
// 	fromEthAddressSol := common.HexToAddress(fromEthAddress.String())
// 	toEthAddressSol := common.HexToAddress(toEthAddress.String())

// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address string to address.Address: %v", err)
// 	}

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(os.Getenv("POOL_V0_CONTRACT"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for contract address string to ethAddress: %v", err)
// 	}

// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/FilmountainPoolV0.json")
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	amountBig, err := big.FromString(amount)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting amount string to big.int: %v", err)
// 	}

// 	amountBigSol := new(gobig.Int)
// 	_, ok := amountBigSol.SetString(amount, 10)
// 	if !ok {
// 		return types.Message{}, nil, fmt.Errorf("error converting amount string to *big.Int")
// 	}

// 	approveGasFee := 20000000000000
// 	approveGasFeeBig := big.NewInt(int64(approveGasFee))
// 	approveGasFeeBigSol := gobig.NewInt(int64(approveGasFee))
// 	params, err := contractABI.Pack("withdraw", fromEthAddressSol, toEthAddressSol, amountBigSol, approveGasFeeBigSol)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{subAwsAddress.String()},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		fmt.Println("HTTP request send error: %v", err)
// 		return types.Message{}, nil, err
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

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v", err)
// 	}

// 	proposeParams, err := serializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message := types.Message{
// 		From:   subAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Propose,
// 		Params: proposeParams,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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
// 	gasLimitBig := big.NewInt(gasEstimate.GasLimit)
// 	proposeGasCost := new(gobig.Int).Mul(gasLimitBig.Int, message.GasFeeCap.Int)
// 	totalGasFee := new(gobig.Int).Add(proposeGasCost, approveGasFeeBig.Int)

// 	withdrawValue := new(gobig.Int).Sub(amountBig.Int, totalGasFee)
// 	// 갱신된 value가 0보다 작으면 revert
// 	if withdrawValue.Cmp(gobig.NewInt(0)) <= 0 {
// 		return types.Message{}, nil, fmt.Errorf("value is lower than 0")
// 	}

// 	params, err = contractABI.Pack("withdraw", fromEthAddressSol, toEthAddressSol, amountBigSol, totalGasFee)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	cborParams.Reset()
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	proposeParams, err = serializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message.Params = proposeParams

// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func MSigProposePoolPayBorrowed(toFilAddress string, amount string) (types.Message, []byte, error) {
// 	subAwsAddress, err := address.NewFromString(os.Getenv("SUB_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error to sub aws address string to address.Address: %v", err)
// 	}
// 	toEthAddress, err := FilAddressToEthAddress(toFilAddress)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for convert fil address to eth address: %v", err)
// 	}
// 	toEthAddressSol := common.HexToAddress(toEthAddress.String())

// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address string to address.Address: %v", err)
// 	}

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(os.Getenv("POOL_V0_CONTRACT"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for contract address string to ethAddress: %v", err)
// 	}

// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/FilmountainPoolV0.json")
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	amountBig, err := big.FromString(amount)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting amount string to big.int: %v", err)
// 	}

// 	amountBigSol := new(gobig.Int)
// 	_, ok := amountBigSol.SetString(amount, 10)
// 	if !ok {
// 		return types.Message{}, nil, fmt.Errorf("error converting amount string to *big.Int")
// 	}

// 	approveGasFee := 20000000000000
// 	approveGasFeeBig := big.NewInt(int64(approveGasFee))
// 	approveGasFeeBigSol := gobig.NewInt(int64(approveGasFee))
// 	params, err := contractABI.Pack("payBorrowed", toEthAddressSol, approveGasFeeBigSol)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{subAwsAddress.String()},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		fmt.Println("HTTP request send error: %v", err)
// 		return types.Message{}, nil, err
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

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v", err)
// 	}

// 	proposeParams, err := serializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.TokenAmount(amountBig),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message := types.Message{
// 		From:   subAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Propose,
// 		Params: proposeParams,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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
// 	gasLimitBig := big.NewInt(gasEstimate.GasLimit)
// 	proposeGasCost := new(gobig.Int).Mul(gasLimitBig.Int, message.GasFeeCap.Int)
// 	totalGasFee := new(gobig.Int).Add(proposeGasCost, approveGasFeeBig.Int)

// 	withdrawValue := new(gobig.Int).Sub(amountBig.Int, totalGasFee)
// 	// 갱신된 value가 0보다 작으면 revert
// 	if withdrawValue.Cmp(gobig.NewInt(0)) <= 0 {
// 		return types.Message{}, nil, fmt.Errorf("value is lower than 0")
// 	}

// 	params, err = contractABI.Pack("payBorrowed", toEthAddressSol, totalGasFee)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	cborParams.Reset()
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	proposeParams, err = serializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.TokenAmount(amountBig),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message.Params = proposeParams

// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func MSigProposeVaultBorrow(amount string) (types.Message, []byte, error) {
// 	subAwsAddress, err := address.NewFromString(os.Getenv("SUB_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error to sub aws address string to address.Address: %v", err)
// 	}

// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address string to address.Address: %v", err)
// 	}

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(os.Getenv("VAULT_V0_CONTRACT"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for contract address string to ethAddress: %v", err)
// 	}

// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/SPVaultV0.json")
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	amountBigSol := new(gobig.Int)
// 	_, ok := amountBigSol.SetString(amount, 10)
// 	if !ok {
// 		return types.Message{}, nil, fmt.Errorf("error converting amount string to *big.Int")
// 	}

// 	params, err := contractABI.Pack("borrow", amountBigSol)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{subAwsAddress.String()},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		fmt.Println("HTTP request send error: %v", err)
// 		return types.Message{}, nil, err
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

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v", err)
// 	}

// 	proposeParams, err := serializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message := types.Message{
// 		From:   subAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Propose,
// 		Params: proposeParams,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func MSigProposeVaultPushFund(minerId string, amount string) (types.Message, []byte, error) {
// 	subAwsAddress, err := address.NewFromString(os.Getenv("SUB_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error to sub aws address string to address.Address: %v", err)
// 	}

// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address string to address.Address: %v", err)
// 	}

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(os.Getenv("VAULT_V0_CONTRACT"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for contract address string to ethAddress: %v", err)
// 	}

// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/SPVaultV0.json")
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	minerIdInt, err := strconv.ParseUint(minerId, 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error to convert miner id string to uint64: %v", err)
// 	}

// 	amountBigSol := new(gobig.Int)
// 	_, ok := amountBigSol.SetString(amount, 10)
// 	if !ok {
// 		return types.Message{}, nil, fmt.Errorf("error converting amount string to *big.Int")
// 	}

// 	params, err := contractABI.Pack("pushFund", minerIdInt, amountBigSol)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{subAwsAddress.String()},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v", err)
// 	}

// 	proposeParams, err := serializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message := types.Message{
// 		From:   subAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Propose,
// 		Params: proposeParams,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func MSigProposeVaultPayInterest(amount string) (types.Message, []byte, error) {
// 	subAwsAddress, err := address.NewFromString(os.Getenv("SUB_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error to sub aws address string to address.Address: %v", err)
// 	}

// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address string to address.Address: %v", err)
// 	}

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(os.Getenv("VAULT_V0_CONTRACT"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for contract address string to ethAddress: %v", err)
// 	}

// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/SPVaultV0.json")
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	amountBigSol := new(gobig.Int)
// 	_, ok := amountBigSol.SetString(amount, 10)
// 	if !ok {
// 		return types.Message{}, nil, fmt.Errorf("error converting amount string to *big.Int")
// 	}

// 	params, err := contractABI.Pack("payInterest", amountBigSol)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{subAwsAddress.String()},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		fmt.Println("HTTP request send error: %v", err)
// 		return types.Message{}, nil, err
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

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v", err)
// 	}

// 	amountBig, err := big.FromString(amount)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for amount string to big int: %v", err)
// 	}

// 	proposeParams, err := serializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.TokenAmount(amountBig),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message := types.Message{
// 		From:   subAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Propose,
// 		Params: proposeParams,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func MSigMainApprove(txId string) (types.Message, []byte, error) {
// 	mainAwsAddress, err := address.NewFromString(os.Getenv("MAIN_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for sub aws address: %v", err)
// 	}

// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{mainAwsAddress.String()},
// 		ID:      1,
// 	}
// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}
// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting nonce string to uint64: %v", err)
// 	}
// 	approveTxId, err := strconv.ParseUint(txId, 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting tx id string to uint64: %v", err)
// 	}

// 	params, err := serializeParams(&multisig.TxnIDParams{ID: multisig.TxnID(approveTxId)})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("actors.SerializeParams &miner2.WithdrawBalanceParams failed: %v", err)
// 	}

// 	message := types.Message{
// 		From:   mainAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Approve,
// 		Params: params,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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
// 		return types.Message{}, nil, fmt.Errorf("API error: %d - %s\n", response.Error.Code, response.Error.Message)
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

// 	fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }

// func MSigMainCancel(txId string) (types.Message, []byte, error) {
// 	mainAwsAddress, err := address.NewFromString(os.Getenv("MAIN_AWS_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for sub aws address: %v", err)
// 	}

// 	msigAddress, err := address.NewFromString(os.Getenv("MSIG_ADDRESS"))
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error for msig address: %v", err)
// 	}

// 	// /rpc/v0 MpoolGetNonce RPC call 실행
// 	lotusUrl := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))
// 	requestData := types.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{mainAwsAddress.String()},
// 		ID:      1,
// 	}
// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("JSON serialization error: %v", err)
// 	}
// 	req, err := http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting nonce string to uint64: %v", err)
// 	}

// 	cancelTxId, err := strconv.ParseUint(txId, 10, 64)
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("error converting tx id string to uint64: %v", err)
// 	}
// 	params, err := serializeParams(&multisig.TxnIDParams{ID: multisig.TxnID(cancelTxId)})
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("actors.SerializeParams &miner2.WithdrawBalanceParams failed: %v", err)
// 	}

// 	message := types.Message{
// 		From:   mainAwsAddress,
// 		To:     msigAddress,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsMultisig.Approve,
// 		Params: params,
// 	}
// 	message.Nonce = nonce

// 	// GasEstimateMessageGas 타입에 맞춘 message 구조체 생성
// 	rpcMessage := types.RPCMessage{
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

// 	req, err = http.NewRequest("POST", lotusUrl, bytes.NewBuffer(jsonData))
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

// 	fmt.Printf("Message: %+v\n", message)
// 	// message CID 계산
// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return types.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }
