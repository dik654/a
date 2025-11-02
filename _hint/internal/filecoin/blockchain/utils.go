package blockchain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"

	lotuschaintypes "github.com/filecoin-project/lotus/chain/types"
	cbg "github.com/whyrusleeping/cbor-gen"
)

func MpoolPush(ctx context.Context, signedMsg lotuschaintypes.SignedMessage) (string, error) {
	reqPayload := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  "Filecoin.MpoolPush",
		Params:  []interface{}{signedMsg},
		ID:      1,
	}

	jsonData, err := json.Marshal(reqPayload)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: json serialization error: %v", err))
	}

	req, err := http.NewRequestWithContext(ctx, "POST", types.LOTUS_FIL_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: http request creation error: %v", err))
	}
	req.Header.Set("Content-Type", "application/json")
	// req.Header.Set("Authorization", "Bearer "+types.LOTUS_API_TOKEN)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: http request send error: %v", err))
	}
	defer resp.Body.Close()

	// 1) 원문 읽기 (상태/본문 방어적 검사)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: read response body error: %v", err))
	}
	if resp.StatusCode != http.StatusOK {
		// JSON-RPC가 아닌 일반 에러 가능 → 원문 그대로 노출
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: http status %d: %s", resp.StatusCode, string(body)))
	}

	// 2) JSON-RPC 2.0으로 시도
	var rpc lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &rpc); err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: response decoding error (not JSON-RPC?): %v; raw=%s", err, string(body)))
	}

	// 3) error 처리 (문자열/객체/null 모두 처리)
	if len(rpc.Error) != 0 && string(rpc.Error) != "null" {
		// 3-1) 객체 형태일 수 있음
		var apiErr lotustypes.APIError
		if err := json.Unmarshal(rpc.Error, &apiErr); err == nil && apiErr.Message != "" {
			return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: api error: %d - %s", apiErr.Code, apiErr.Message))
		}
		// 3-2) 문자열일 수 있음
		var errStr string
		if err := json.Unmarshal(rpc.Error, &errStr); err == nil && errStr != "" {
			return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: api error: %s", errStr))
		}
		// 3-3) 그 외 포맷
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: api error (unknown format): %s", string(rpc.Error)))
	}

	// 4) result에서 CID 추출
	//   Lotus는 {"result":{"\/":"bafy2bzace..."}} 형식
	var cidObj struct {
		CID string `json:"/"`
	}
	if err := json.Unmarshal(rpc.Result, &cidObj); err == nil && cidObj.CID != "" {
		return cidObj.CID, nil
	}

	// 혹시 result가 그냥 문자열로 오는 경우 대비
	var cidStr string
	if err := json.Unmarshal(rpc.Result, &cidStr); err == nil && cidStr != "" {
		return cidStr, nil
	}

	return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: unexpected result format: %s", string(rpc.Result)))
}

func SerializeParams(i cbg.CBORMarshaler) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := i.MarshalCBOR(buf); err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("filecoin blockchain: fail to serialize params: %v", err))
	}
	return buf.Bytes(), nil
}
