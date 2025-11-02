package view

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"
)

// 내부 공통 RPC 호출
func callLotus(method string, params []any) (lotustypes.LotusAPIResponse, []byte, error) {
	reqBody := lotustypes.LotusAPIRequest{
		Jsonrpc: "2.0",
		Method:  method,
		Params:  params,
		ID:      int(time.Now().UnixNano()),
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return lotustypes.LotusAPIResponse{}, nil, fmt.Errorf("encode request failed: %w", err)
	}

	req, err := http.NewRequest("POST", types.LOTUS_FIL_URL, bytes.NewReader(raw))
	if err != nil {
		return lotustypes.LotusAPIResponse{}, nil, fmt.Errorf("create http request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return lotustypes.LotusAPIResponse{}, nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return lotustypes.LotusAPIResponse{}, nil, fmt.Errorf("read body failed: %w", readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return lotustypes.LotusAPIResponse{}, body, fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	var out lotustypes.LotusAPIResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return lotustypes.LotusAPIResponse{}, body, fmt.Errorf("decode response failed: %w; raw=%s", err, string(body))
	}
	return out, body, nil
}

// -32602 / wrong param count 감지
func isParamCountError(e *lotustypes.APIError) bool {
	if e == nil {
		return false
	}
	if e.Code == -32602 {
		return true
	}
	msg := strings.ToLower(e.Message)
	return strings.Contains(msg, "wrong param count") ||
		(strings.Contains(msg, "expected") && strings.Contains(msg, "params"))
}

// RPC Error 정규화 & 즉시 리턴 여부 결정
func handleRPCError(resp lotustypes.LotusAPIResponse) (shouldReturn bool, err error) {
	if resp.Error == nil {
		return false, nil
	}
	// NormalizeRPCError가 (code, message)를 표준화한다고 가정
	if re, ok := lotustypes.NormalizeRPCError(resp.Error); ok {
		// 파라미터 카운트 오류면 폴백 기회를 주고, 그 외엔 즉시 에러 반환
		if isParamCountError(&lotustypes.APIError{Code: re.Code, Message: re.Msg}) {
			return false, fmt.Errorf("rpc wrong param count: %d - %s", re.Code, re.Msg)
		}
		return true, fmt.Errorf("rpc error: %d - %s", re.Code, re.Msg)
	}
	// Error가 있는데 Normalize가 실패하는 경우도 즉시 반환
	return true, fmt.Errorf("rpc error (raw): %+v", resp.Error)
}

// JSON 결과를 주어진 타입으로 디코드
func decodeResult[T any](resp lotustypes.LotusAPIResponse) (*T, error) {
	var result T
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		// raw를 찍고 싶다면 여기서 적절히 잘라서 로깅
		return nil, fmt.Errorf("decode result failed: %w", err)
	}
	return &result, nil
}

// CheckStateSearchMsg는 msgCid가 포함된 TipSet 정보를 반환한다.
// 다양한 노드(버전/구성) 간 시그니처 차이를 흡수하기 위해 "정식 4파라미터" → "2파라미터(구버전)" → "1파라미터(게이트웨이 커스텀)" → "StateSearchMsgLimited" 순서로 폴백한다.
func CheckStateSearchMsg(msgCid string) (*lotustypes.SearchMsgResult, error) {
	cidParam := map[string]string{"/": msgCid}
	var lastErr error

	// 시도 #1: 정식 Lotus 시그니처
	// StateSearchMsg(TipSetKey, CID, limit, allowReplaced)
	types.JsonLog.Infof("StateSearchMsg try#1 (tipset=nil, cid, limit=0, allowReplaced=false)")
	if resp, _, err := callLotus("Filecoin.StateSearchMsg", []any{nil, cidParam, 0, false}); err == nil {
		if ret, rpcErr := handleRPCError(resp); !ret {
			if rpcErr == nil {
				return decodeResult[lotustypes.SearchMsgResult](resp)
			}
			// 파라미터 카운트 등 폴백 가능 오류 → 다음 시도
			lastErr = rpcErr
		} else {
			// 즉시 반환해야 하는 RPC 오류
			return nil, rpcErr
		}
	} else {
		lastErr = err
	}

	// 시도 #2: 구버전/일부 게이트웨이 호환 (TipSetKey, CID)
	types.JsonLog.Infof("StateSearchMsg try#2 (tipset=nil, cid)")
	if resp, _, err := callLotus("Filecoin.StateSearchMsg", []any{nil, cidParam}); err == nil {
		if ret, rpcErr := handleRPCError(resp); !ret {
			if rpcErr == nil {
				return decodeResult[lotustypes.SearchMsgResult](resp)
			}
			lastErr = rpcErr
		} else {
			return nil, rpcErr
		}
	} else {
		lastErr = err
	}

	// 시도 #3: 더 오래된/특수 프록시 (CID 단독)
	types.JsonLog.Infof("StateSearchMsg try#3 (cid)")
	if resp, _, err := callLotus("Filecoin.StateSearchMsg", []any{cidParam}); err == nil {
		if ret, rpcErr := handleRPCError(resp); !ret {
			if rpcErr == nil {
				return decodeResult[lotustypes.SearchMsgResult](resp)
			}
			lastErr = rpcErr
		} else {
			return nil, rpcErr
		}
	} else {
		lastErr = err
	}

	// 시도 #4: 확장 메서드 (게이트웨이 커스텀/일부 배포체)
	// StateSearchMsgLimited(CID, limit, allowReplaced)
	types.JsonLog.Infof("StateSearchMsgLimited try#4 (cid, limit=10000, allowReplaced=true)")
	if resp, _, err := callLotus("Filecoin.StateSearchMsgLimited", []any{cidParam, 10000, true}); err == nil {
		if ret, rpcErr := handleRPCError(resp); !ret {
			if rpcErr == nil {
				return decodeResult[lotustypes.SearchMsgResult](resp)
			}
			lastErr = rpcErr
		} else {
			return nil, rpcErr
		}
	} else {
		lastErr = err
	}

	if lastErr == nil {
		lastErr = errors.New("unknown error")
	}
	return nil, fmt.Errorf("state search msg failed: %v", lastErr)
}
