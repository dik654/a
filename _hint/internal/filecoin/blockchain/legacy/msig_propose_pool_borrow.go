package message

// import (
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	gobig "math/big"
// 	"net/http"
// 	"strconv"
// 	"strings"

// 	"fm-go-rpc/internal/chains/filecoin/view"
// 	"fm-go-rpc/pkg/jsonabi"
// 	"fm-go-rpc/types"
// 	lotustypes "fm-go-rpc/types/lotus"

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

// func MSigProposePoolBorrow(userMiddleFilAddress string, toFilAddress string, amount string) (lotustypes.Message, []byte, error) {
// 	subAwsAddress, err := address.NewFromString(types.SUB_AWS_ADDRESS)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error to sub aws address string to address.Address: %v", err)
// 	}
// 	userMiddleEthAddress, err := view.FilAddressToEthAddress(userMiddleFilAddress)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for convert user middle fil address to eth address: %v", err)
// 	}
// 	userMiddleEthAddressSol := common.HexToAddress(userMiddleEthAddress.String())
// 	toEthAddress, err := view.FilAddressToEthAddress(toFilAddress)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for convert to fil address to eth address: %v", err)
// 	}
// 	toEthAddressSol := common.HexToAddress(toEthAddress.String())

// 	msigAddress, err := address.NewFromString(types.POOL_MSIG_ADDRESS)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for msig address string to address.Address: %v", err)
// 	}

// 	contractAddrFilForm, err := ethtypes.ParseEthAddress(types.POOL_V0_CONTRACT)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for contract address string to ethAddress: %v", err)
// 	}

// 	contractAddrDel, err := contractAddrFilForm.ToFilecoinAddress()
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	contractABI, err := ethabi.JSON(strings.NewReader(string(jsonabi.FilmountainABI)))
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	amountBig, err := big.FromString(amount)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error converting amount string to big.int: %v", err)
// 	}

// 	amountBigSol := new(gobig.Int)
// 	_, ok := amountBigSol.SetString(amount, 10)
// 	if !ok {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error converting amount string to *big.Int")
// 	}

// 	approveGasFee := types.APPROVE_GAS_FEE
// 	approveGasFeeBig := big.NewInt(int64(approveGasFee))
// 	approveGasFeeBigSol := gobig.NewInt(int64(approveGasFee))
// 	params, err := contractABI.Pack("borrow", userMiddleEthAddressSol, toEthAddressSol, amountBigSol, approveGasFeeBigSol)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	var cborParams bytes.Buffer
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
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
// 		return lotustypes.Message{}, nil, fmt.Errorf("Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	// nonce를 uint64 타입으로 변환
// 	nonce, err := strconv.ParseUint(string(response.Result), 10, 64)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("Error converting string to uint64: %v", err)
// 	}

// 	proposeParams, err := SerializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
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
// 		return lotustypes.Message{}, nil, fmt.Errorf("error during cast bigInt gas fee cap: %v", err)
// 	}
// 	message.GasPremium, err = big.FromString(gasEstimate.GasPremium)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error during cast bigInt gas premium: %v", err)
// 	}
// 	message.GasLimit = gasEstimate.GasLimit
// 	gasLimitBig := big.NewInt(gasEstimate.GasLimit)
// 	proposeGasCost := new(gobig.Int).Mul(gasLimitBig.Int, message.GasFeeCap.Int)
// 	totalGasFee := new(gobig.Int).Add(proposeGasCost, approveGasFeeBig.Int)

// 	borrowValue := new(gobig.Int).Sub(amountBig.Int, totalGasFee)
// 	// 갱신된 value가 0보다 작으면 revert
// 	if borrowValue.Cmp(gobig.NewInt(0)) <= 0 {
// 		return lotustypes.Message{}, nil, fmt.Errorf("value is lower than 0")
// 	}

// 	params, err = contractABI.Pack("borrow", userMiddleEthAddressSol, toEthAddressSol, amountBigSol, totalGasFee)
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	cborParams.Reset()
// 	if err := cbg.WriteByteArray(&cborParams, params); err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize cbor params: %v", err)
// 	}

// 	proposeParams, err = SerializeParams(&multisig.ProposeParams{
// 		To:     contractAddrDel,
// 		Value:  abi.NewTokenAmount(0),
// 		Method: builtin.MethodsEVM.InvokeContract,
// 		Params: cborParams.Bytes(),
// 	})
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("error for serialize params: %v", err)
// 	}

// 	message.Params = proposeParams

// 	blk, err := message.ToStorageBlock()
// 	if err != nil {
// 		return lotustypes.Message{}, nil, fmt.Errorf("msg.ToStorageBlock() failed: %v", err)
// 	}
// 	// fmt.Printf("Block: %+v\n", blk)

// 	return message, blk.Cid().Bytes(), nil
// }
