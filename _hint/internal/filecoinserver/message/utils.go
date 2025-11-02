package message

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KimDaeikk/fm-go-rpc/types"
	cbg "github.com/whyrusleeping/cbor-gen"
)

func MpoolPush(signedMsg types.SignedMessage) (string, error) {
	// MpoolPush RPC request creation
	requestData := types.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.MpoolPush",
		Params:  []interface{}{signedMsg},
		ID:      1,
	}

	// JSON serialization
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return "", fmt.Errorf("JSON serialization error: %v", err)
	}

	// HTTP request creation
	req, err := http.NewRequest("POST", types.LOTUS_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("HTTP request creation error: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+types.LOTUS_API_TOKEN)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP request send error: %v", err)
	}
	defer resp.Body.Close()

	var response types.LotusAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("Response decoding error: %v", err)
	}

	if response.Error != nil {
		return "", fmt.Errorf("API error: %d - %s", response.Error.Code, response.Error.Message)
	}

	var cidObj struct {
		CID string `json:"/"`
	}
	err = json.Unmarshal(response.Result, &cidObj)
	if err != nil {
		return "", fmt.Errorf("CID unmarshaling error: %v", err)
	}

	return cidObj.CID, nil
}

func SerializeParams(i cbg.CBORMarshaler) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := i.MarshalCBOR(buf); err != nil {
		return nil, fmt.Errorf("fail to serialize params: %v", err)
	}
	return buf.Bytes(), nil
}
