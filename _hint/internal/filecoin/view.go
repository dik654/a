package filecoinserver

// import (
// 	"bytes"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"math/big"
// 	"net/http"
// 	"os"
// 	"strings"

// 	lotustypes "fm-go-rpc/types/lotus"

// 	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
// 	"github.com/filecoin-project/go-address"
// 	"github.com/filecoin-project/lotus/chain/types/ethtypes"
// )

// func RemoveDotFromNumberString(number string) string {
// 	return strings.Replace(number, ".", "", -1)
// }

// func FilAddressToEthAddress(filAddress string) (ethtypes.EthAddress, error) {
// 	lotusURL := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))

// 	requestData := lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.StateLookupID",
// 		Params:  []interface{}{filAddress, nil},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", lotusURL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	lotusClient := &http.Client{}
// 	resp, err := lotusClient.Do(req)
// 	if err != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("HTTP request error: %v\n", err)
// 	}
// 	defer resp.Body.Close()

// 	var response lotustypes.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("RPC error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var fromF0Address string
// 	if err := json.Unmarshal(response.Result, &fromF0Address); err != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("Result decoding error: %v", err)
// 	}

// 	ethfromAddress, err := address.NewFromString(fromF0Address)
// 	if err != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("Error wrapping f0 address string to address.Address: %v", err)
// 	}
// 	ethFromAddress, err := ethtypes.EthAddressFromFilecoinAddress(ethfromAddress)
// 	if err != nil {
// 		return ethtypes.EthAddress{}, fmt.Errorf("error converting address.Address to ethtypes.EthAddress: %v", err)
// 	}

// 	return ethFromAddress, nil
// }

// func UserPoolBalanceOf(fromF1Address string) (string, error) {
// 	ethURL := fmt.Sprintf("%s/rpc/v1", os.Getenv("LOTUS_PROVIDER_URL"))

// 	ethFromAddress, err := FilAddressToEthAddress(fromF1Address)
// 	if err != nil {
// 		return "", fmt.Errorf("error for fil address to eth address: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/FilmountainPoolV0.json")
// 	if err != nil {
// 		return "", fmt.Errorf("error for read abi file: %v", err)
// 	}
// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return "", fmt.Errorf("error for parsing abi to json: %v", err)
// 	}
// 	params, err := contractABI.Pack("balanceOf", ethFromAddress)
// 	if err != nil {
// 		return "", fmt.Errorf("error for serialize cbor params: %v", err)
// 	}
// 	data := "0x" + hex.EncodeToString(params)

// 	callParams := lotustypes.EthCallParams{
// 		To:   os.Getenv("POOL_V0_CONTRACT"),
// 		Data: data,
// 	}

// 	requestData := lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "eth_call",
// 		Params:  []interface{}{callParams, "latest"},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return "", fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", ethURL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return "", fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	ethClient := &http.Client{}
// 	resp, err := ethClient.Do(req)
// 	if err != nil {
// 		return "", fmt.Errorf("HTTP request error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var response lotustypes.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return "", fmt.Errorf("Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return "", fmt.Errorf("RPC error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var result string
// 	if err := json.Unmarshal(response.Result, &result); err != nil {
// 		return "", fmt.Errorf("Result decoding error: %v", err)
// 	}

// 	value := new(big.Int)
// 	value.SetString(result[2:], 16)

// 	decimalResult := value.String()

// 	return decimalResult, nil
// }

// func UserPrincipal(fromF1Address string) (string, error) {
// 	ethURL := fmt.Sprintf("%s/rpc/v1", os.Getenv("LOTUS_PROVIDER_URL"))

// 	ethFromAddress, err := FilAddressToEthAddress(fromF1Address)
// 	if err != nil {
// 		return "", fmt.Errorf("error for fil address to eth address: %v", err)
// 	}

// 	abiData, err := os.ReadFile("../pkg/abi/FilmountainPoolV0.json")
// 	if err != nil {
// 		return "", fmt.Errorf("error for read abi file: %v", err)
// 	}
// 	contractABI, err := ethabi.JSON(strings.NewReader(string(abiData)))
// 	if err != nil {
// 		return "", fmt.Errorf("error for parsing abi to json: %v", err)
// 	}
// 	params, err := contractABI.Pack("balanceOf", ethFromAddress)
// 	if err != nil {
// 		return "", fmt.Errorf("error for serialize cbor params: %v", err)
// 	}
// 	data := "0x" + hex.EncodeToString(params)

// 	callParams := lotustypes.EthCallParams{
// 		To:   os.Getenv("POOL_V0_CONTRACT"),
// 		Data: data,
// 	}

// 	requestData := lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "eth_call",
// 		Params:  []interface{}{callParams, "latest"},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return "", fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", ethURL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return "", fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")

// 	ethClient := &http.Client{}
// 	resp, err := ethClient.Do(req)
// 	if err != nil {
// 		return "", fmt.Errorf("HTTP request error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var response lotustypes.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return "", fmt.Errorf("Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return "", fmt.Errorf("RPC error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var result string
// 	if err := json.Unmarshal(response.Result, &result); err != nil {
// 		return "", fmt.Errorf("Result decoding error: %v", err)
// 	}

// 	value := new(big.Int)
// 	value.SetString(result[2:], 16)

// 	decimalResult := value.String()

// 	return decimalResult, nil
// }

// func CheckMessageStatus(msgCid string) (lotustypes.MessageReceipt, error) {
// 	lotusURL := fmt.Sprintf("%s/rpc/v0", os.Getenv("LOTUS_PROVIDER_URL"))

// 	requestData := lotustypes.LotusAPIRequest{
// 		Jsonrpc: "2.0",
// 		Method:  "Filecoin.StateWaitMsg",
// 		Params:  []interface{}{map[string]string{"/": msgCid}, uint64(1)},
// 		ID:      1,
// 	}

// 	jsonData, err := json.Marshal(requestData)
// 	if err != nil {
// 		return lotustypes.MessageReceipt{}, fmt.Errorf("JSON serialization error: %v", err)
// 	}

// 	req, err := http.NewRequest("POST", lotusURL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return lotustypes.MessageReceipt{}, fmt.Errorf("HTTP request creation error: %v", err)
// 	}
// 	req.Header.Set("Content-Type", "application/json")
// 	// 인증 토큰이 필요한 경우 헤더에 추가
// 	// req.Header.Set("Authorization", "Bearer "+os.Getenv("LOTUS_API_TOKEN"))

// 	lotusClient := &http.Client{}
// 	resp, err := lotusClient.Do(req)
// 	if err != nil {
// 		return lotustypes.MessageReceipt{}, fmt.Errorf("HTTP request error: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var response lotustypes.LotusAPIResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return lotustypes.MessageReceipt{}, fmt.Errorf("Response decoding error: %v", err)
// 	}
// 	if response.Error != nil {
// 		return lotustypes.MessageReceipt{}, fmt.Errorf("RPC error: %d - %s", response.Error.Code, response.Error.Message)
// 	}

// 	var msgLookup lotustypes.MsgLookup
// 	if err := json.Unmarshal(response.Result, &msgLookup); err != nil {
// 		return lotustypes.MessageReceipt{}, fmt.Errorf("Result decoding error: %v", err)
// 	}

// 	return msgLookup.Receipt, nil
// }
