package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/lotus/chain/types/ethtypes"
)

func FilAddressToEthAddress(filAddress string) (ethtypes.EthAddress, error) {
	requestData := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.StateLookupID",
		Params:  []interface{}{filAddress, nil},
		ID:      1,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("json serialization error: %v", err)
	}

	req, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("http request creation error: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	lotusClient := &http.Client{}
	resp, err := lotusClient.Do(req)
	if err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("http request error: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("read response body error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return ethtypes.EthAddress{}, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	var response lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return ethtypes.EthAddress{}, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
	}

	var fromF0Address string
	if err := json.Unmarshal(response.Result, &fromF0Address); err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("result decoding error: %v", err)
	}

	ethfromAddress, err := address.NewFromString(fromF0Address)
	if err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("error wrapping f0 address string to address.Address: %v", err)
	}
	ethFromAddress, err := ethtypes.EthAddressFromFilecoinAddress(ethfromAddress)
	if err != nil {
		return ethtypes.EthAddress{}, fmt.Errorf("error converting address.Address to ethtypes.EthAddress: %v", err)
	}

	return ethFromAddress, nil
}
