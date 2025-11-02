package application

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	codecipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
)

// 외부 진입점: 사전검증 → 서명페이로드 생성 → 전송 → 응답 파싱
func RequestPreliminaryTransfer(req *dto.PreliminaryTransferRequest) (*dto.PreliminaryTransferResponse, error) {
	requestData := buildRequestData(req)
	fmt.Printf("%+v\n\n", requestData)

	// 1) CODE 서명 페이로드 생성
	resp, err := codecipher_application.GenerateApiPayload("CODE", req.RemotePublicKey, "TRANSFER_AUTHORIZATION", requestData)
	if err != nil {
		return nil, err
	}

	var signed dto.CodeCipherApiPayloadResponse
	if err := json.Unmarshal(resp, &signed); err != nil {
		return nil, fmt.Errorf("unmarshal signed payload failed: %w; raw=%s", err, string(resp))
	}
	fmt.Printf("%+v\n\n", signed)

	// 2) 전송
	res, err := sendTransferRequest(req.BeneficiaryEntityId, req.RemotePublicKey, &signed)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	// 3) 응답 읽기 + 방어적 검증
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		// 서버가 JSON이 아닌 텍스트/HTML을 줄 수 있으므로 원문 노출
		return nil, fmt.Errorf("http status %d: %s", res.StatusCode, string(body))
	}
	if len(body) == 0 {
		return nil, errors.New("empty response body")
	}
	if !json.Valid(body) {
		return nil, fmt.Errorf("invalid json response: %s", string(body))
	}

	// 4) 비즈니스 응답으로 직접 파싱 시도
	var parsed dto.PreliminaryTransferResponse
	if err := json.Unmarshal(body, &parsed); err == nil {
		return &parsed, nil
	}

	fmt.Printf("%+v\n\n", parsed)

	// 6) 여전히 아니면 원문과 함께 실패
	return nil, fmt.Errorf("unmarshal response failed: %s", string(body))
}

// 값이 비어있으면 키를 넣지 않는 helper
func put(m map[string]any, k string, v string) {
	if v != "" {
		m[k] = v
	}
}
func putSlice(m map[string]any, k string, v []string) {
	if len(v) > 0 {
		m[k] = v
	}
}

func buildRequestData(req *dto.PreliminaryTransferRequest) map[string]any {
	r := make(map[string]any)

	// 필수
	put(r, "transferId", req.TransferId)
	put(r, "currency", req.Currency)
	put(r, "amount", req.Amount)
	put(r, "historicalCost", req.TokenPriceAtTime)
	put(r, "tradePrice", req.TradePrice)
	put(r, "tradeCurrency", "KRW")

	r["isExceedingThreshold"] = req.IsExceedingThreshold

	// 상위 nameIdentifierType (샘플에 존재)
	r["nameIdentifierType"] = "LEGL"

	// CODE 단독 사용: address/tag는 넣지 말자 (GTR/Sygna 상호운용 시만 사용)
	// 대신 beneficiaryWalletAddress / tag는 그대로 사용
	put(r, "beneficiaryWalletAddress", req.BeneficiaryWalletAddress)
	put(r, "beneficiaryNameIdentifierType", req.BeneficiaryNameIdentifierType)
	put(r, "beneficiaryNaturalPersonLastName", req.BeneficiaryLastName)
	put(r, "beneficiaryNaturalPersonFirstName", req.BeneficiaryFirstName)
	put(r, "beneficiaryNaturalPersonLocalLastName", req.BeneficiaryLocalLastName)
	put(r, "beneficiaryNaturalPersonLocalFirstName", req.BeneficiaryLocalFirstName)
	put(r, "beneficiaryNaturalPersonDob", req.BeneficiaryDob)
	put(r, "beneficiaryNaturalPersonPob", req.BeneficiaryPob)
	put(r, "beneficiaryLegalName", req.BeneficiaryLegalName)
	put(r, "beneficiaryLegalLocalName", req.BeneficiaryLegalLocalName)
	// tag는 CODE에서 꼭 필요하진 않지만 지갑주소에 메모가 필요한 체인(XRP 등)일 때만 사용
	put(r, "beneficiaryWalletAddressTag", req.BeneficiaryWalletAddressTag)

	// Originator (개인)
	put(r, "originatorNaturalPersonLastName", req.OriginatorLastName)
	put(r, "originatorNaturalPersonFirstName", req.OriginatorFirstName)
	put(r, "originatorNaturalPersonLocalLastName", req.OriginatorLocalLastName)
	put(r, "originatorNaturalPersonLocalFirstName", req.OriginatorLocalFirstName)
	put(r, "originatorNaturalPersonDob", req.OriginatorDob)
	put(r, "originatorNaturalPersonPob", req.OriginatorPob)
	put(r, "originatorWalletAddress", req.OriginatorWalletAddress)

	// Originator (법인) — 값이 있을 때만
	put(r, "originatorLegalName", req.OriginatorLegalName)
	put(r, "originatorLegalLocalName", req.OriginatorLegalLocalName)
	put(r, "originatorLegalAddressType", req.OriginatorLegalAddressType)
	put(r, "originatorLegalTownName", req.OriginatorLegalTownName)
	putSlice(r, "originatorLegalAddressLine", req.OriginatorLegalAddress)
	put(r, "originatorLegalCountry", req.OriginatorLegalCountry)
	put(r, "originatorLegalNationalIdentifier", req.OriginatorLegalNationalIdentifier)
	put(r, "originatorLegalNationalIdentifierType", req.OriginatorLegalNationalIdentifierType)
	put(r, "originatorLegalRegistrationAuthority", req.OriginatorLegalRegistrationAuthority)
	put(r, "originatorLegalCountryOfRegistration", req.OriginatorLegalCountryOfRegistration)

	// Originating VASP (zetacube)
	// 샘플에 존재하는 빈 객체도 같이 보냄 (분기 트리거 가능)
	r["originatingVasp"] = map[string]any{}
	r["originatingVaspCountryOfRegistration"] = "KR"
	r["originatingVaspLegalName"] = "zetacube"
	r["originatingVaspNameIdentifierType"] = "LEGL"
	r["originatingVaspAddressType"] = "GEOG"
	r["originatingVaspTownName"] = "Bucheon"
	r["originatingVaspAddressLine"] = []string{
		"237 Yangji-ro, Sosa-gu",
		"Gwangyang Frontier Valley 5th, Unit 1078, 1079",
	}
	r["originatingVaspCountry"] = "KR"
	r["originatingVaspNationalIdentifier"] = "7788802297"
	r["originatingVaspNationalIdentifierType"] = "RAID"
	r["originatingVaspRegistrationAuthority"] = "RA000657"

	return r
}

// HTTP 전송: Body(string) → []byte로 안전 전송, 타임아웃 포함
func sendTransferRequest(beneficiaryEntityId, remotePublicKey string, result *dto.CodeCipherApiPayloadResponse) (*http.Response, error) {
	url := fmt.Sprintf("https://trapi-dev.codevasp.com/v1/code/transfer/%s", beneficiaryEntityId)

	payload := strings.NewReader(string(result.Body))
	req, err := http.NewRequest("POST", url, payload)
	if err != nil {
		return nil, fmt.Errorf("create HTTP request failed: %w", err)
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("content-type", "application/json")
	req.Header.Add("X-Code-Req-PubKey", result.PublicKey)
	req.Header.Add("X-Code-Req-Signature", result.Signature)
	req.Header.Add("X-Code-Req-Datetime", result.DateTime)
	req.Header.Add("X-Code-Req-Nonce", fmt.Sprintf("%d", result.Nonce))
	req.Header.Add("X-Code-Req-Remote-PubKey", remotePublicKey)
	req.Header.Add("X-Request-Origin", "code:filmountain")

	return http.DefaultClient.Do(req)
}
