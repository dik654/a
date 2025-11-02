package codevasp

import (
	"context"
	"encoding/json"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/codevasp"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// VerifyAddressResponse는 주소 검증 응답입니다.
type VerifyAddressResponse struct {
	Result                  string `json:"result"`
	ReasonType              string `json:"reasonType"`
	ReasonMsg               string `json:"reasonMsg"`
	BeneficiaryVaspEntityId string `json:"beneficiaryVaspEntityId"`
}

// PreliminaryTransferResponse는 자산 이전 허가 요청 응답입니다.
type PreliminaryTransferResponse struct {
	Result          string      `json:"result"`
	ReasonType      string      `json:"reasonType"`
	ReasonMsg       string      `json:"reasonMsg"`
	TransferID      string      `json:"transferId"`
	BeneficiaryVasp interface{} `json:"beneficiaryVasp"`
	Payload         interface{} `json:"payload"` // 복호화 후에는 객체로 변환됨
}

// FinishTransferResponse는 전송 상태 업데이트 응답입니다.
type FinishTransferResponse struct {
	Result     string `json:"result"`
	ReasonType string `json:"reasonType"`
	ReasonMsg  string `json:"reasonMsg"`
}

// ReportTransferResultResponse는 TXID 전송 응답입니다.
type ReportTransferResultResponse struct {
	Result     string `json:"result"`
	ReasonType string `json:"reasonType"`
	ReasonMsg  string `json:"reasonMsg"`
}

// VaspLookupResponse는 VASP 조회 응답입니다.
type VaspLookupResponse struct {
	Result                  string `json:"result"`
	ReasonType              string `json:"reasonType"`
	ReasonMsg               string `json:"reasonMsg"`
	BeneficiaryVaspEntityId string `json:"beneficiaryVaspEntityId"`
	BeneficiaryVaspPubKey   string `json:"beneficiaryVaspPubKey"` // VASP의 공개키
}

// CodeVaspService는 CodeVASP API 호출을 처리하는 서비스입니다.
type CodeVaspService struct {
	baseURL string
	logger  logger.Logger
	client  *codevasp.CodeVASPClient // 암복호화 기능이 있는 클라이언트
}

// NewCodeVaspService는 새로운 CodeVaspService를 생성합니다.
// CodeVASPClient를 주입받아 암복호화 기능을 사용합니다.
func NewCodeVaspService(baseURL string, logger logger.Logger, client *codevasp.CodeVASPClient) *CodeVaspService {
	return &CodeVaspService{
		baseURL: baseURL,
		logger:  logger,
		client:  client,
	}
}

// RequestVerifyAddress는 주소 검증을 요청합니다.
// remotePublicKey는 상대방 VASP의 공개키입니다. 비워두면 헤더에 포함되지 않습니다.
func (s *CodeVaspService) RequestVerifyAddress(ctx context.Context, currency, address, remotePublicKey string) (*VerifyAddressResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("CodeVASP 클라이언트가 설정되지 않았습니다")
	}

	url := fmt.Sprintf("%s/v1/code/VerifyAddress/codexchange", s.baseURL)

	payload := map[string]interface{}{
		"currency": currency,
		"payload": map[string]interface{}{
			"ivms101": map[string]interface{}{
				"Beneficiary": map[string]interface{}{
					"accountNumber": []string{address},
				},
			},
		},
	}

	var response VerifyAddressResponse
	_, err := s.client.MakeSignedRequest(ctx, "POST", url, payload, &response, remotePublicKey)
	if err != nil {
		s.logger.Error("주소 검증 요청 실패", err, map[string]interface{}{
			"currency": currency,
			"address":  address,
		})
		return nil, fmt.Errorf("주소 검증 요청 실패: %w", err)
	}

	return &response, nil
}

// RequestPreliminaryTransfer는 자산 이전 허가를 요청합니다.
// remotePublicKey는 상대방 VASP의 공개키입니다. payload 암호화 및 응답 복호화에 사용됩니다.
// ivmsPayload는 암호화할 payload입니다. nil이면 기본 payload를 생성합니다.
func (s *CodeVaspService) RequestPreliminaryTransfer(
	ctx context.Context,
	transferID, network, currency, withdrawAddress, amount, tokenPriceAtTime string,
	remotePublicKey string,
	ivmsPayload map[string]interface{}, // 암호화할 payload
) (*PreliminaryTransferResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("CodeVASP 클라이언트가 설정되지 않았습니다")
	}

	if remotePublicKey == "" {
		return nil, fmt.Errorf("원격 공개키가 필요합니다")
	}

	url := fmt.Sprintf("%s/v1/code/transfer/codexchange", s.baseURL)

	// Payload 생성 (ivmsPayload가 없으면 기본값 사용)
	if ivmsPayload == nil {
		ivmsPayload = map[string]interface{}{
			"ivms101": map[string]interface{}{
				"Originator": map[string]interface{}{
					"accountNumber": []string{withdrawAddress},
				},
				"OriginatingVASP": map[string]interface{}{
					"originatingVASP": map[string]interface{}{
						"legalPerson": map[string]interface{}{
							"nationalIdentification": map[string]interface{}{
								"nationalIdentifier":     "Business registration number",
								"nationalIdentifierType": "RAID",
								"registrationAuthority":  "RA000657",
							},
							"countryOfRegistration": "KR",
						},
					},
				},
				"Beneficiary": map[string]interface{}{
					"accountNumber": []string{withdrawAddress},
				},
			},
		}
	}

	// Payload 암호화
	encryptedPayload, err := s.client.EncryptPayload(ivmsPayload, remotePublicKey)
	if err != nil {
		return nil, fmt.Errorf("payload 암호화 실패: %w", err)
	}

	reqBody := map[string]interface{}{
		"transferId":           transferID,
		"currency":             currency,
		"amount":               amount,
		"historicalCost":       tokenPriceAtTime,
		"tradePrice":           "125000",
		"tradeCurrency":        "USD",
		"isExceedingThreshold": true,
		"network":              network,
		"address":              withdrawAddress,
		"tag":                  "tag",
		"payload":              encryptedPayload, // Base64 인코딩된 암호화된 payload
	}

	var response PreliminaryTransferResponse
	_, err = s.client.MakeSignedRequest(ctx, "POST", url, reqBody, &response, remotePublicKey)
	if err != nil {
		s.logger.Error("자산 이전 허가 요청 실패", err, map[string]interface{}{
			"transfer_id": transferID,
			"network":     network,
			"currency":    currency,
		})
		return nil, fmt.Errorf("자산 이전 허가 요청 실패: %w", err)
	}

	// 응답에서 payload 복호화 (응답이 map인 경우)
	var responseMap map[string]interface{}
	responseBytes, _ := json.Marshal(response)
	json.Unmarshal(responseBytes, &responseMap)

	if responseMap != nil {
		decryptedResponse, err := s.client.DecryptResponsePayload(responseMap, remotePublicKey)
		if err != nil {
			s.logger.Warn("응답 payload 복호화 실패", map[string]interface{}{
				"error": err.Error(),
			})
			// 복호화 실패해도 응답은 반환 (payload 필드는 암호화된 상태로 남음)
		} else {
			// 복호화된 payload를 응답에 반영
			if decryptedMap, ok := decryptedResponse.(map[string]interface{}); ok {
				if payload, exists := decryptedMap["payload"]; exists {
					response.Payload = payload
				}
			}
		}
	}

	return &response, nil
}

// FinishTransfer는 전송 상태를 업데이트합니다.
func (s *CodeVaspService) FinishTransfer(
	ctx context.Context,
	transferID, status, reasonType string,
	remotePublicKey string,
) (*FinishTransferResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("CodeVASP 클라이언트가 설정되지 않았습니다")
	}

	url := fmt.Sprintf("%s/v1/code/transfer/codexchange-non-kor/status", s.baseURL)

	reqBody := map[string]interface{}{
		"transferId": transferID,
		"status":     status,
		"reasonType": reasonType,
	}

	var response FinishTransferResponse
	_, err := s.client.MakeSignedRequest(ctx, "PUT", url, reqBody, &response, remotePublicKey)
	if err != nil {
		s.logger.Error("전송 상태 업데이트 실패", err, map[string]interface{}{
			"transfer_id": transferID,
			"status":      status,
		})
		return nil, fmt.Errorf("전송 상태 업데이트 실패: %w", err)
	}

	return &response, nil
}

// ReportTransferResult는 TXID를 전송합니다.
func (s *CodeVaspService) ReportTransferResult(
	ctx context.Context,
	transferID, txid, vout string,
	remotePublicKey string,
) (*ReportTransferResultResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("CodeVASP 클라이언트가 설정되지 않았습니다")
	}

	url := fmt.Sprintf("%s/v1/code/transfer/codexchange-non-kor/txid", s.baseURL)

	reqBody := map[string]interface{}{
		"transferId": transferID,
		"txid":        txid,
		"vout":        vout,
	}

	var response ReportTransferResultResponse
	_, err := s.client.MakeSignedRequest(ctx, "POST", url, reqBody, &response, remotePublicKey)
	if err != nil {
		s.logger.Error("TXID 전송 실패", err, map[string]interface{}{
			"transfer_id": transferID,
			"txid":        txid,
		})
		return nil, fmt.Errorf("TXID 전송 실패: %w", err)
	}

	return &response, nil
}

// LookupVasp는 주소를 통해 상대방 VASP 정보(Entity ID, Public Key)를 조회합니다.
// 이 메서드는 암호화에 필요한 원격 공개키를 얻기 위해 사용됩니다.
func (s *CodeVaspService) LookupVasp(
	ctx context.Context,
	currency, address, network string,
) (*VaspLookupResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("CodeVASP 클라이언트가 설정되지 않았습니다")
	}

	url := fmt.Sprintf("%s/v1/code/FindVasp/codexchange", s.baseURL)

	payload := map[string]interface{}{
		"currency": currency,
		"network":  network,
		"payload": map[string]interface{}{
			"ivms101": map[string]interface{}{
				"Beneficiary": map[string]interface{}{
					"accountNumber": []string{address},
				},
			},
		},
	}

	var response VaspLookupResponse
	_, err := s.client.MakeSignedRequest(ctx, "POST", url, payload, &response, "")
	if err != nil {
		s.logger.Error("VASP 조회 실패", err, map[string]interface{}{
			"currency": currency,
			"address":  address,
			"network":  network,
		})
		return nil, fmt.Errorf("VASP 조회 실패: %w", err)
	}

	return &response, nil
}
