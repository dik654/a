package repository

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fm-go-rpc/internal/codevasp/models"
	"fmt"
	"io/ioutil"
	"math/big"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

const VASP_LOOKUP_URL = "https://trapi-dev.codevasp.com/v2/code/VerifyAddress"

func CodeVerifyAddress() {
	yourVaspEntityID := os.Getenv("CODEVASP_ENTITY_ID")
	if yourVaspEntityID == "" {
		yourVaspEntityID = "zetacube-vasp" // 기본값
		fmt.Println("CODEVASP_ENTITY_ID environment variable not set. Using default:", yourVaspEntityID)
	}

	// -------------------------------------------------------------
	// 트래블룰 관련 헤더 값 생성 (실제 구현 시 매우 중요)
	// 이 값들은 실제 서명 로직에 따라 동적으로 생성되어야 합니다.
	// 여기서는 플레이스홀더 값을 사용합니다.
	// -------------------------------------------------------------

	// X-Code-Req-PubKey: 실제 VASP의 공개 키
	// 이 값은 트래블룰 요청을 생성하는 VASP의 공개 키입니다.
	// 예를 들어 ECDSA 공개 키(압축 또는 비압축)의 Hex 인코딩 등이 될 수 있습니다.
	// CodeVASP의 SDK나 가이드라인을 참조하여 생성해야 합니다.
	reqPubKey := os.Getenv("YOUR_VASP_PUBLIC_KEY") // 실제 공개 키로 변경 (Hex 인코딩 등)

	// X-Code-Req-Signature: 요청 서명
	// 이 값은 HTTP 요청 바디, 타임스탬프, 논스 등 여러 요소로 구성된
	// 특정 데이터에 대한 디지털 서명입니다.
	// 올바른 서명 없이는 API 호출이 실패합니다.
	// CodeVASP의 서명 알고리즘 및 절차를 반드시 따르십시오.
	reqSignature := "YOUR_REQUEST_SIGNATURE" // 실제 서명 값으로 변경

	// X-Request-Origin: 요청을 보내는 VASP의 식별자
	// `code:yourVaspEntityId` 형식
	reqOrigin := fmt.Sprintf("code:%s", yourVaspEntityID)

	// X-Code-Req-Datetime: 현재 UTC 시간 (ISO 8601 형식)
	reqDatetime := time.Now().UTC().Format("2006-01-02T15:04:05Z")

	// X-Code-Req-Nonce: 고유한 32비트 정수 (재전송 공격 방지)
	// 요청마다 고유한 무작위 값 사용
	nonceBigInt, err := rand.Int(rand.Reader, big.NewInt(2147483647)) // Max int32
	if err != nil {
		fmt.Printf("Error generating nonce: %v\n", err)
		return
	}
	reqNonce := int32(nonceBigInt.Int64())

	// -------------------------------------------------------------

	// 조회할 암호화폐 주소와 관련 정보
	lookupParams := models.VaspLookupRequest{
		Currency:      "XRP",                                              // 예: XRP, BTC, ETH 등
		AddressNumber: "rHcFoo6a9qT5NHiVn1THQRhsEGcxtYCV4d:memo or tag",   // 실제 주소 + 태그/메모 (필요 시)
		Network:       "XRP",                                              // 옵션: 해당 코인의 네트워크
		RequestID:     uuid.New().String(),                                // 요청마다 고유한 ID 생성
		CallbackURL:   "https://your-callback-url.com/vasp-lookup-result", // 옵션: 결과 수신용 콜백 URL
	}

	// API 요청 실행
	vaspResponse, err := requestVaspAddressVerify(
		lookupParams,
		reqPubKey,
		reqSignature,
		reqOrigin,
		reqDatetime,
		reqNonce,
	)
	if err != nil {
		fmt.Printf("Error requesting VASP address verification: %v\n", err)
		return
	}

	// 결과 출력
	fmt.Printf("VASP Address Verification Request Sent. RequestID: %s\n", vaspResponse.RequestID)
	fmt.Printf("API Response Result: %s\n", vaspResponse.Result)

	// 비동기 API이므로, 실제 VASP 정보는 Callback URL이나 '주소로 VASP 찾기 결과 조회' API를 통해 확인해야 합니다.
	fmt.Println("\nNote: This API is asynchronous. Check your callback URL or use 'Lookup VASP Address Result' API for full VASP details.")
}

// requestVaspAddressVerify는 CodeVASP VerifyAddress API를 호출합니다.
func requestVaspAddressVerify(
	params models.VaspLookupRequest,
	reqPubKey, reqSignature, reqOrigin, reqDatetime string,
	reqNonce int32,
) (*models.VaspLookupResponse, error) {
	// 요청 바디 생성
	jsonBody, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// HTTP 클라이언트 생성
	client := &http.Client{}

	// HTTP 요청 생성
	req, err := http.NewRequest("POST", VASP_LOOKUP_URL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// 헤더 설정 (문서에 명시된 모든 필수 헤더 추가)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json") // Accept 헤더 추가

	// 트래블룰 관련 필수 헤더
	req.Header.Set("X-Code-Req-PubKey", reqPubKey)
	req.Header.Set("X-Code-Req-Signature", reqSignature)
	req.Header.Set("X-Request-Origin", reqOrigin)
	req.Header.Set("X-Code-Req-Datetime", reqDatetime)
	req.Header.Set("X-Code-Req-Nonce", fmt.Sprintf("%d", reqNonce)) // int32를 문자열로 변환

	fmt.Printf("Request Headers: %+v\n", req.Header)   // 디버깅용
	fmt.Printf("Request Body: %s\n", string(jsonBody)) // 디버깅용

	// 요청 전송
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// 응답 바디 읽기
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// HTTP 상태 코드 확인
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// 응답 JSON 파싱
	var vaspResponse models.VaspLookupResponse
	if err := json.Unmarshal(body, &vaspResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response body: %w, response body: %s", err, string(body))
	}

	return &vaspResponse, nil
}
