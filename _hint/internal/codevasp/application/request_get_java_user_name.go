package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type getUserNameByUuidApiResponse struct {
	Result        bool    `json:"result"`
	Message       string  `json:"message"`
	ReasonType    *string `json:"reasonType,omitempty"`
	UUID          string  `json:"uuid"`
	KycYn         string  `json:"kyc_yn"`
	KorFirstName  string  `json:"kor_first_name"`
	KorSecondName string  `json:"kor_second_name"`
	EngFirstName  string  `json:"eng_first_name"`
	EngSecondName string  `json:"eng_second_name"`
}

// 🔁 ctx/타임아웃/검증을 포함한 안전 버전
func GetUserNameByUuid(ctx context.Context, userUuid string) (korFirstName, korSecondName, engFirstName, engSecondName string, err error) {
	// 1) 타임아웃 (상위에서 이미 데드라인 있으면 그대로 사용)
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Second) // 1초
		defer cancel()
	}

	requestData := map[string]any{"uuid": userUuid}
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return "", "", "", "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://192.168.100.102:8082/api/getUserNameByUuid", bytes.NewReader(jsonData))
	if err != nil {
		return "", "", "", "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// 2) http.Client (타임아웃은 ctx가 주도)
	client := &http.Client{Timeout: 0}

	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", "", fmt.Errorf("http do: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1MB 한도

	// 3) 상태코드/Content-Type 검증
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if resp.StatusCode != http.StatusOK {
		return "", "", "", "", fmt.Errorf("bad status %d, content-type %q, body: %s",
			resp.StatusCode, ct, preview(body))
	}
	// 일부 서버가 content-type 안 주는 경우가 있어 JSON 패턴을 함께 허용
	if ct != "" && !strings.Contains(ct, "application/json") {
		// 그래도 본문이 JSON처럼 보이면 계속 시도, 아니면 에러
		if !looksLikeJSON(body) {
			return "", "", "", "", fmt.Errorf("unexpected content-type %q, body: %s", ct, preview(body))
		}
	}

	// 4) BOM 제거 및 문자열로 한번 더 감싼 JSON 방어
	clean := bytes.TrimSpace(dropBOM(body))
	if len(clean) >= 2 && clean[0] == '"' && clean[len(clean)-1] == '"' {
		if unq, uerr := strconv.Unquote(string(clean)); uerr == nil {
			clean = []byte(unq)
		}
	}

	var res getUserNameByUuidApiResponse
	if err := json.Unmarshal(clean, &res); err != nil {
		return "", "", "", "", fmt.Errorf("unmarshal response: %w; body: %s", err, preview(clean))
	}

	// (선택) result=false에 대한 의미 있는 에러 처리
	if !res.Result {
		reason := ""
		if res.ReasonType != nil {
			reason = *res.ReasonType
		}
		return "", "", "", "", fmt.Errorf("server result=false: reason=%q message=%q", reason, res.Message)
	}

	return res.KorFirstName, res.KorSecondName, res.EngFirstName, res.EngSecondName, nil
}

func looksLikeJSON(b []byte) bool {
	s := strings.TrimSpace(string(b))
	return strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[")
}

func dropBOM(b []byte) []byte {
	// UTF-8 BOM: 0xEF,0xBB,0xBF
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

func preview(b []byte) string {
	const n = 300
	s := strings.TrimSpace(string(b))
	if len(s) > n {
		return s[:n] + "...(truncated)"
	}
	return s
}
