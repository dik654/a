package message

// import (
// 	"bytes"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	gobig "math/big"
// 	"net/http"
// 	"strconv"
// 	"strings"

// 	"fm-go-rpc/pkg/jsonabi"
// 	"fm-go-rpc/types"
// 	lotustypes "fm-go-rpc/types/lotus"

// 	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
// 	"github.com/filecoin-project/go-address"
// 	"github.com/filecoin-project/go-state-types/big"
// 	"github.com/filecoin-project/go-state-types/builtin"
// 	"github.com/filecoin-project/lotus/chain/types/ethtypes"
// 	cbg "github.com/whyrusleeping/cbor-gen"
// )

// func CentralPoolPayInterestMessage(amount string) (lotustypes.Message, []byte, error) {
// 	// /rpc/v0 MpoolGetNonce RPC call request 처리 과정
// 	requestData := lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.MpoolGetNonce",
// 		Params:  []interface{}{types.MIDDLE_AWS_ADDRESS},
// 		ID:      1,
// 	}
// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("MpoolGetNonce JSON serialization error: %v", err)
// 	}
// 	req, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("MpoolGetNonce HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("MpoolGetNonce HTTP request send error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var response lotustypes.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("MpoolGetNonce HTTP Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("MpoolGetNonce Lotus API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	// string타입 nonce를 uint64로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("converting nonce string to uint64 error: %v", err)
// 	}

// 	// 보낼 양을 filecoin big.Int로 wrapping
// 	value, err := big.FromString(amount)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("converting value string to big.int error: %v", err)
// 	}

// 	// string 주소들을 address.Address 타입으로 wrapping
// 	fromAddr, err := address.NewFromString(types.MIDDLE_AWS_ADDRESS)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("wrapping from address string to address.Address error: %v", err)
// 	}

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(types.POOL_V0_CONTRACT)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("wrapping contract address string to ethtypes.EthAddress: %v", err)
// 	}
// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("wrapping contract address ethtypes.EthAddress to address.Address error: %v", err)
// 	}

// 	contractABI, err := ethabi.JSON(strings.NewReader(string(jsonabi.FilmountainABI)))
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("converting abi file to struct error: %v", err)
// 	}
// 	selectorBytes, err := hex.DecodeString("a15a211c")
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("decoding function selector error: %v", err)
// 	}
// 	method, err := contractABI.MethodById(selectorBytes)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("abi method by id error: %v", err)
// 	}
// 	params, err := contractABI.Pack(method.Name)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("abi params packing error: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("serializing abi params to cbor params error: %v", err)
// 	}

// 	// filecoin message 구조체 형태 선언
// 	message := lotustypes.Message{
// 		From:   fromAddr,
// 		To:     contractAddrDel,
// 		Value:  value,
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	}
// 	// message 구조체에 nonce 추가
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
// 		return lotustypes.Message{}, nil, fmt.Errorf("gasEstimateMessageGas request JSON serialization error: %v", err)
// 	}

// 	req, err = http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("gasEstimateMessageGas HTTP request creation error: %v", err)
// 	}

// 	req.Header.Set("Content-Type", "application/json")

// 	resp, err = client.Do(req)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("gasEstimateMessageGas HTTP request send error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	// RPC call response 처리 과정
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("gasEstimateMessageGas Response decoding error: %v", err)
// 	}

// 	if response.Error != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("gasEstimateMessageGas API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var gasEstimate lotustypes.GasEstimate
// 	if err := json.Unmarshal(response.Result, &gasEstimate); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("gasEstimateMessageGas Gas estimate decoding error: %v", err)
// 	}

// 	// gas 관련 정보들의 타입을 message에 맞춰서 변환
// 	message.GasFeeCap, err = big.FromString(gasEstimate.GasFeeCap)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("casting bigInt gas fee cap error: %v", err)
// 	}
// 	message.GasPremium, err = big.FromString(gasEstimate.GasPremium)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("casting bigInt gas premium error: %v", err)
// 	}
// 	message.GasLimit = gasEstimate.GasLimit

// 	// value에서 가스비(gasLimit * gasFeeCap)를 뺀 만큼만 보내도록 계산
// 	gasLimitBig := big.NewInt(gasEstimate.GasLimit)
// 	gasCost := new(gobig.Int).Mul(gasLimitBig.Int, message.GasFeeCap.Int)
// 	sendValue := new(gobig.Int).Sub(value.Int, gasCost)

// 	// 갱신된 value가 0보다 작으면 revert
// 	if sendValue.Cmp(gobig.NewInt(0)) <= 0 {
// 		return lotustypes.Message{}, nil, fmt.Errorf("send value is smaller than 0")
// 	}

// 	// 갱신된 value를 message에 추가
// 	message.Value = big.NewFromGo(sendValue)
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
