package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/model"
	"new-fm-go-rpc/proto/code_vasp"

	"google.golang.org/protobuf/types/known/wrapperspb"
)

// CodeGetVerifyAddress는 가상자산 주소를 검증합니다.
// POST /v1/beneficiary/VerifyAddress
func (h *CodeVaspHandler) CodeGetVerifyAddress(
	ctx context.Context,
	req *code_vasp.CodeGetVerifyAddressRequest,
) (*code_vasp.CodeGetVerifyAddressResponse, error) {
	h.logger.Debug("CodeVASP 주소 검증 요청", map[string]interface{}{
		"currency": req.Currency,
	})

	// 1. DB에 request 내용 전체 저장
	requestBody, _ := json.Marshal(req)
	apiRequest := &model.VaspApiRequest{
		RequestOrigin:   "verify-address",
		RequestDatetime: time.Now().Format("2006-01-02 15:04:05"),
		RequestBody:     string(requestBody),
		RequestURI:      "/v1/beneficiary/VerifyAddress",
	}
	if h.codeVaspRepo != nil {
		_ = h.codeVaspRepo.InsertVaspApiRequest(ctx, apiRequest)
	}

	// 2. _hint 패턴: 지원하는 심볼인지 확인
	currency := req.Currency
	isSupported, err := h.supportedAssetsRepo.CheckSupportedAsset(ctx, currency)
	if err != nil {
		h.logger.Error("지원 자산 확인 실패", err, map[string]interface{}{
			"currency": currency,
		})
		return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("CheckSupportedAsset error: %v", err), h.codeVaspClient.GetVaspEntityID()), nil
	}
	if !isSupported {
		return verifyAddressInvalidResp("NOT_SUPPORTED_SYMBOL", "", h.codeVaspClient.GetVaspEntityID()), nil
	}

	// 3. _hint 패턴: 페이로드 복호화 (항상 암호화되어 있다고 가정)
	// NOTE: VerifyAddress는 payload를 먼저 복호화해야 주소를 알 수 있으므로,
	// 공개키 조회를 위한 주소가 없어서 Fallback 키를 사용합니다.
	// 실제 운영 환경에서는 별도의 VASP 인증 메커니즘이 필요할 수 있습니다.
	remotePublicKey := h.getRemoteVaspPublicKey(ctx, req.Currency, "", "")
	decodedPayload, err := h.codeVaspClient.DecryptPayload(req.Payload, remotePublicKey)
	if err != nil {
		h.logger.Error("payload 복호화 실패", err, map[string]interface{}{
			"error": err.Error(),
		})
		return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("code cipher decrypt error: %v", err), h.codeVaspClient.GetVaspEntityID()), nil
	}

	// 4. 에러 응답 체크
	var errResp model.ErrorResponse
	if err := json.Unmarshal(decodedPayload, &errResp); err == nil && errResp.ErrorType != "" {
		return verifyAddressInvalidResp(errResp.ErrorType, errResp.ErrorMsg, h.codeVaspClient.GetVaspEntityID()), nil
	}

	// 5. VerifyAddressPayload 파싱
	var result model.VerifyAddressPayload
	if err := json.Unmarshal(decodedPayload, &result); err != nil {
		h.logger.Error("payload JSON 파싱 실패", err, nil)
		return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("decode json error: %v", err), h.codeVaspClient.GetVaspEntityID()), nil
	}

	beneficiary := result.Ivms101.Beneficiary

	// 6. _hint 패턴: beneficiary.AccountNumber 배열을 순회하며 각 주소 검증
	for idx, address := range beneficiary.AccountNumber {
		// 6.1. 주소로 사용자 정보 조회
		if h.userWalletAddressRepo == nil {
			return verifyAddressInvalidResp("UNKNOWN", "repository not initialized", h.codeVaspClient.GetVaspEntityID()), nil
		}

		userUUID, err := h.userWalletAddressRepo.GetUserUUIDByAddress(ctx, currency, address)
		if err != nil {
			h.logger.Error("주소 조회 DB 오류", err, map[string]interface{}{
				"address": address,
			})
			return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("db error: %v", err), h.codeVaspClient.GetVaspEntityID()), nil
		}

		if userUUID == "" {
			h.logger.Warn("주소를 찾을 수 없음", map[string]interface{}{
				"address": address,
			})
			return verifyAddressInvalidResp("NOT_FOUND_ADDRESS", "", h.codeVaspClient.GetVaspEntityID()), nil
		}

		// 6.2. _hint 패턴: 이름 검증 (optional)
		if len(beneficiary.BeneficiaryPersons) > idx {
			personData := beneficiary.BeneficiaryPersons[idx]
			if personData.NaturalPerson != nil && personData.NaturalPerson.Name != nil {
				person := personData.NaturalPerson.Name

				// LocalNameIdentifier와 NameIdentifier 추출
				var primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier string
				if len(person.NameIdentifier) > 0 {
					primaryNameIdentifier = person.NameIdentifier[0].PrimaryIdentifier
					secondaryNameIdentifier = person.NameIdentifier[0].SecondaryIdentifier
				}
				if len(person.LocalNameIdentifier) > 0 {
					primaryLocalNameIdentifier = person.LocalNameIdentifier[0].PrimaryIdentifier
					secondaryLocalNameIdentifier = person.LocalNameIdentifier[0].SecondaryIdentifier
				}

				h.logger.Debug("이름 검증 시작", map[string]interface{}{
					"primaryName":      primaryNameIdentifier,
					"secondaryName":    secondaryNameIdentifier,
					"primaryLocalName": primaryLocalNameIdentifier,
					"localSecondary":   secondaryLocalNameIdentifier,
				})

				// Java 백엔드 API로 이름 검증
				if h.javaBackendClient != nil {
					// 한글 이름 조합 (성 + 이름)
					koreanName := primaryLocalNameIdentifier + secondaryLocalNameIdentifier
					// 영문 이름 조합 (이름 + 성)
					englishName := secondaryNameIdentifier + " " + primaryNameIdentifier

					checkResp, err := h.javaBackendClient.CheckUser(ctx, koreanName, englishName)
					if err != nil {
						h.logger.Error("Java Backend 이름 검증 실패", err, map[string]interface{}{
							"address": address,
						})
						return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("name verification error: %v", err), h.codeVaspClient.GetVaspEntityID()), nil
					}

					if !checkResp.Success {
						h.logger.Warn("이름 불일치", map[string]interface{}{
							"address": address,
							"message": checkResp.Message,
						})
						return verifyAddressInvalidResp("NAME_MISMATCH", checkResp.Message, h.codeVaspClient.GetVaspEntityID()), nil
					}

					h.logger.Info("이름 검증 성공", map[string]interface{}{
						"address": address,
						"user_id": checkResp.UserID,
					})
				} else {
					h.logger.Warn("Java Backend 클라이언트가 없어 이름 검증 스킵", map[string]interface{}{
						"address": address,
					})
				}
			}
		}
	}

	// 7. 모두 정상 통과
	return &code_vasp.CodeGetVerifyAddressResponse{
		Result:                  "valid",
		BeneficiaryVaspEntityId: h.codeVaspClient.GetVaspEntityID(),
	}, nil
}

// verifyAddressInvalidResp는 invalid 응답을 생성합니다.
func verifyAddressInvalidResp(reasonType, reasonMsg, vaspEntityID string) *code_vasp.CodeGetVerifyAddressResponse {
	resp := &code_vasp.CodeGetVerifyAddressResponse{
		Result:                  "invalid",
		BeneficiaryVaspEntityId: vaspEntityID,
	}
	if reasonType != "" {
		resp.ReasonType = wrapperspb.String(reasonType)
	}
	if reasonMsg != "" {
		resp.ReasonMsg = wrapperspb.String(reasonMsg)
	}
	return resp
}

// CodeGetVerifyTxid는 트랜잭션 ID를 검증합니다.
// POST /v1/verification/tx
func (h *CodeVaspHandler) CodeGetVerifyTxid(
	ctx context.Context,
	req *code_vasp.CodeGetVerifyTxidRequest,
) (*code_vasp.CodeGetVerifyTxidResponse, error) {
	h.logger.Debug("CodeVASP 트랜잭션 ID 검증", map[string]interface{}{
		"txid": req.Txid,
	})

	// 1. DB에 request 내용 전체 저장
	requestBody, _ := json.Marshal(req)
	apiRequest := &model.VaspApiRequest{
		RequestOrigin:   "verify-txid",
		RequestDatetime: time.Now().Format("2006-01-02 15:04:05"),
		RequestBody:     string(requestBody),
		RequestURI:      "/v1/verification/tx",
	}
	if h.codeVaspRepo != nil {
		_ = h.codeVaspRepo.InsertVaspApiRequest(ctx, apiRequest)
	}

	// 2. _hint 패턴: 먼저 출금 기록에서 조회, 없으면 입금 기록에서 조회
	result := "invalid"
	if h.codeVaspRepo != nil {
		// 출금 기록 조회
		withdrawRecord, err := h.codeVaspRepo.GetVaspWithdrawRecordByTxID(ctx, req.Txid)
		if err != nil {
			h.logger.Error("출금 기록 조회 실패", err, map[string]interface{}{
				"txid": req.Txid,
			})
		}

		h.logger.Info("출금 기록 조회 결과", map[string]interface{}{
			"txid":           req.Txid,
			"withdrawRecord": withdrawRecord,
		})

		if withdrawRecord != nil {
			result = "valid"
		} else {
			// 출금 기록에 없으면 입금 기록 조회
			depositRecord, err := h.codeVaspRepo.GetVaspDepositRecordByTxID(ctx, req.Txid)
			if err != nil {
				h.logger.Error("입금 기록 조회 실패", err, map[string]interface{}{
					"txid": req.Txid,
				})
			}

			h.logger.Info("입금 기록 조회 결과", map[string]interface{}{
				"txid":          req.Txid,
				"depositRecord": depositRecord,
			})

			if depositRecord != nil {
				result = "valid"
			}
		}
	}

	h.logger.Info("트랜잭션 ID 검증 결과", map[string]interface{}{
		"txid":   req.Txid,
		"result": result,
	})

	return &code_vasp.CodeGetVerifyTxidResponse{
		Result: result,
	}, nil
}
