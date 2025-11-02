package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"
)

func GetFilecoinHeadHeight() (uint64, error) {
	req := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.ChainHead",
		Params:  []interface{}{},
		ID:      1,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return 0, fmt.Errorf("marshal error: %v", err)
	}

	httpReq, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("request error: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return 0, fmt.Errorf("http error: %v", err)
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("read response body error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	var response lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return 0, fmt.Errorf("response decoding error: %v; raw=%s", err, string(body))
	}
	if re, ok := lotustypes.NormalizeRPCError(response.Error); ok {
		return 0, fmt.Errorf("RPC error: %d - %s", re.Code, re.Msg)
	}

	var result lotustypes.TipSet
	if err := json.Unmarshal(response.Result, &result); err != nil {
		return 0, fmt.Errorf("unmarshal result error: %v", err)
	}

	return uint64(result.Height()), nil
}
