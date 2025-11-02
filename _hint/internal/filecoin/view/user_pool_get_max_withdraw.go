package view

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"

	"fm-go-rpc/pkg/jsonabi"
	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"

	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
)

func UserPoolMaxWithdraw(f1Address string) (string, error) {
	ethAddress, err := FilAddressToEthAddress(f1Address)
	if err != nil {
		return "", fmt.Errorf("error for fil address to eth address: %v", err)
	}

	contractABI, err := ethabi.JSON(strings.NewReader(string(jsonabi.FilmountainABI)))
	if err != nil {
		return "", fmt.Errorf("error for parsing abi to json: %v", err)
	}
	selectorBytes, err := hex.DecodeString("ce96cb77")
	if err != nil {
		return "", fmt.Errorf("decoding function selector error: %v", err)
	}
	method, err := contractABI.MethodById(selectorBytes)
	if err != nil {
		return "", fmt.Errorf("abi method by id error: %v", err)
	}
	params, err := contractABI.Pack(method.Name, ethAddress)
	if err != nil {
		return "", fmt.Errorf("abi params packing error: %v", err)
	}
	data := "0x" + hex.EncodeToString(params)

	callParams := lotustypes.EthCallParams{
		To:   types.POOL_V0_CONTRACT,
		Data: data,
	}

	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "eth_call",
		Params:  []interface{}{callParams, "latest"},
		ID:      1,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return "", fmt.Errorf("JSON serialization error: %v", err)
	}

	req, err := http.NewRequest("POST", types.LOTUS_ETH_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("HTTP request creation error: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	ethClient := &http.Client{}
	resp, err := ethClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP request error: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response body error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	var response lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return "", fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
	}

	var result string
	if err := json.Unmarshal(response.Result, &result); err != nil {
		return "", fmt.Errorf("result decoding error: %v", err)
	}
	value := new(big.Int)
	value.SetString(result[2:], 16)
	decimalResult := value.String()

	return decimalResult, nil
}
