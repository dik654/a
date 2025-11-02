package handler

import (
	"context"
	"fmt"

	"new-fm-go-rpc/internal/app/model"
	"new-fm-go-rpc/internal/app/service/vasp"

	"github.com/shopspring/decimal"
)

// getRemoteVaspPublicKey는 원격 VASP의 공개키를 조회합니다.
// VASP Registry를 통해 주소 기반으로 공개키를 조회하며,
// 조회 실패 시 Fallback 공개키를 반환합니다.
//
// 파라미터:
//   - ctx: 컨텍스트
//   - currency: 통화 코드 (예: "BTC", "ETH")
//   - address: 조회할 주소 (비어있으면 Registry 조회 스킵)
//   - network: 네트워크 (예: "ETH", "FIL")
//
// 반환값:
//   - 공개키 문자열 (Base64 인코딩)
//
// NOTE: VerifyAddress, PreliminaryTransfer 등에서는 payload를 복호화해야
// 주소를 알 수 있는 chicken-and-egg 문제가 있어 Fallback 키를 사용합니다.
// OriginatorTransferData에서는 DB의 ToAddress를 사용하여 조회 가능합니다.
func (h *CodeVaspHandler) getRemoteVaspPublicKey(ctx context.Context, currency, address, network string) string {
	const fallbackPublicKey = "8DJomhrvr0zD11+m3nwG3ZeO9OsSY8uLHdA7WgoaX0g="

	// VASP Registry가 있고 주소가 있는 경우 조회 시도
	if h.vaspRegistry != nil && address != "" {
		vaspInfo, err := h.vaspRegistry.LookupVaspByAddress(ctx, currency, address, network)
		if err == nil {
			if vaspData, ok := vaspInfo.(*vasp.VaspInfo); ok && vaspData.PublicKey != "" {
				h.logger.Debug("VASP 공개키 조회 성공 (Registry)", map[string]interface{}{
					"address":    address,
					"currency":   currency,
					"network":    network,
					"public_key": vaspData.PublicKey[:20] + "...",
				})
				return vaspData.PublicKey
			}
		}
		h.logger.Debug("VASP Registry 조회 실패, Fallback 키 사용", map[string]interface{}{
			"address":  address,
			"currency": currency,
			"network":  network,
			"error":    err,
		})
	}

	// Fallback: 테스트용 하드코딩 키 사용
	h.logger.Debug("Fallback 공개키 사용", map[string]interface{}{
		"reason": "Registry 없음 또는 주소 없음",
	})
	return fallbackPublicKey
}

// verifyOnChainTransaction은 온체인 트랜잭션을 검증합니다.
// TransactionView를 사용하여 실제 블록체인에서 트랜잭션 정보를 조회하고,
// 요청된 from, to, amount가 일치하는지 확인합니다.
//
// 파라미터:
//   - ctx: 컨텍스트
//   - network: 네트워크 (예: "ETH", "FIL")
//   - txHash: 트랜잭션 해시
//   - expectedFrom: 예상 발신 주소
//   - expectedTo: 예상 수신 주소
//   - expectedAmount: 예상 금액
//
// 반환값:
//   - 검증 성공 시 nil, 실패 시 error
func (h *CodeVaspHandler) verifyOnChainTransaction(
	ctx context.Context,
	network string,
	txHash string,
	expectedFrom string,
	expectedTo string,
	expectedAmount decimal.Decimal,
) error {
	// TransactionView 조회
	txView, ok := h.transactionViews[network]
	if !ok {
		h.logger.Warn("지원하지 않는 네트워크", map[string]interface{}{
			"network": network,
		})
		return fmt.Errorf("unsupported network: %s", network)
	}

	// 온체인 트랜잭션 정보 조회
	txInfo, err := txView.GetTransactionByHash(ctx, txHash)
	if err != nil {
		h.logger.Error("온체인 트랜잭션 조회 실패", err, map[string]interface{}{
			"network": network,
			"tx_hash": txHash,
		})
		return fmt.Errorf("failed to get transaction: %w", err)
	}

	// 트랜잭션이 성공했는지 확인
	if txInfo.ExitCode != 0 {
		h.logger.Warn("트랜잭션이 실패함", map[string]interface{}{
			"tx_hash":   txHash,
			"exit_code": txInfo.ExitCode,
		})
		return fmt.Errorf("transaction failed with exit code: %d", txInfo.ExitCode)
	}

	// From 주소 검증
	if txInfo.From != expectedFrom {
		h.logger.Warn("From 주소 불일치", map[string]interface{}{
			"tx_hash":       txHash,
			"expected_from": expectedFrom,
			"actual_from":   txInfo.From,
		})
		return fmt.Errorf("from address mismatch: expected %s, got %s", expectedFrom, txInfo.From)
	}

	// To 주소 검증
	if txInfo.To != expectedTo {
		h.logger.Warn("To 주소 불일치", map[string]interface{}{
			"tx_hash":     txHash,
			"expected_to": expectedTo,
			"actual_to":   txInfo.To,
		})
		return fmt.Errorf("to address mismatch: expected %s, got %s", expectedTo, txInfo.To)
	}

	// Amount 검증
	// NOTE: 온체인 금액은 wei 또는 attoFIL 단위이므로, 비교 전 단위 변환이 필요할 수 있음
	if txInfo.Amount.Cmp(expectedAmount) != 0 {
		h.logger.Warn("금액 불일치", map[string]interface{}{
			"tx_hash":         txHash,
			"expected_amount": expectedAmount.String(),
			"actual_amount":   txInfo.Amount.String(),
		})
		return fmt.Errorf("amount mismatch: expected %s, got %s", expectedAmount.String(), txInfo.Amount.String())
	}

	h.logger.Info("온체인 트랜잭션 검증 성공", map[string]interface{}{
		"tx_hash": txHash,
		"from":    txInfo.From,
		"to":      txInfo.To,
		"amount":  txInfo.Amount.String(),
	})

	return nil
}

// userPoolDeposit는 사용자 풀 입금 트랜잭션 메시지를 생성합니다.
// 네트워크별로 적절한 서비스를 호출하여 트랜잭션 메시지를 생성합니다.
//
// 파라미터:
//   - ctx: 컨텍스트
//   - userUUID: 사용자 UUID
//   - network: 네트워크 (예: "ETH", "FIL")
//   - currency: 통화 코드
//   - amount: 금액 (최소 단위, 예: wei, attoFIL)
//
// 반환값:
//   - 트랜잭션 메시지 문자열
//   - 에러
func (h *CodeVaspHandler) userPoolDeposit(
	ctx context.Context,
	userUUID string,
	network string,
	currency string,
	amount string,
) (string, error) {
	// TODO: 실제 구현은 프로젝트의 blockchain 서비스 레이어를 통해 처리
	// 현재는 기본 구현만 제공
	h.logger.Debug("사용자 풀 입금 트랜잭션 메시지 생성", map[string]interface{}{
		"user_uuid": userUUID,
		"network":   network,
		"currency":  currency,
		"amount":    amount,
	})

	// 네트워크별 처리 로직
	// 실제 구현에서는 각 네트워크별 서비스를 호출해야 합니다
	// 예: ethereum_application.UserPoolDepositTransaction 등
	switch network {
	case "ETH":
		// Ethereum 네트워크 처리
		// TODO: 실제 Ethereum 서비스 호출
		txMessage := fmt.Sprintf(`{"userUuid":"%s","network":"%s","currency":"%s","amount":"%s"}`,
			userUUID, network, currency, amount)
		return txMessage, nil

	case "FIL":
		// Filecoin 네트워크 처리
		// TODO: 실제 Filecoin 서비스 호출
		txMessage := fmt.Sprintf(`{"userUuid":"%s","network":"%s","currency":"%s","amount":"%s"}`,
			userUUID, network, currency, amount)
		return txMessage, nil

	default:
		h.logger.Error("지원하지 않는 네트워크", nil, map[string]interface{}{
			"network": network,
		})
		return "", fmt.Errorf("unsupported network: %s", network)
	}
}

// extractBeneficiaryName은 Person 배열에서 수취인 이름을 추출합니다.
// LegalPerson(법인)이 있으면 법인명을 우선 반환하고,
// 없으면 NaturalPerson(자연인)의 이름을 반환합니다.
//
// 파라미터:
//   - persons: Person 배열
//
// 반환값:
//   - primaryName: 주 이름 (법인명 또는 성)
//   - secondaryName: 부 이름 (자연인의 경우 이름)
//   - isLegalPerson: 법인 여부
func extractBeneficiaryName(persons []model.Person) (string, string, bool) {
	for _, person := range persons {
		// 법인인 경우
		if person.LegalPerson != nil {
			ids := person.LegalPerson.Name.NameIdentifier
			if len(ids) > 0 {
				return ids[0].LegalPersonName, "", true
			}
		}
		// 자연인인 경우
		if person.NaturalPerson != nil && person.NaturalPerson.Name != nil {
			ids := person.NaturalPerson.Name.NameIdentifier
			if len(ids) > 0 {
				return ids[0].PrimaryIdentifier, ids[0].SecondaryIdentifier, false
			}
		}
	}
	return "", "", false
}

// createOriginator는 송신자(Originator) IVMS101 데이터를 생성합니다.
// 법인과 자연인 정보를 모두 포함할 수 있습니다.
//
// 파라미터:
//   - legalName: 법인명 (법인인 경우)
//   - koPrimary: 한글 성
//   - koSecondary: 한글 이름
//   - enPrimary: 영문 성 (Last Name)
//   - enSecondary: 영문 이름 (First Name)
//   - isLegalPerson: 법인 여부
//
// 반환값:
//   - Person 배열 (법인이면 LegalPerson + NaturalPerson, 아니면 NaturalPerson만)
func createOriginator(
	legalName, koPrimary, koSecondary string,
	enPrimary, enSecondary string,
	isLegalPerson bool,
) []model.Person {
	persons := []model.Person{}

	// 1) LegalPerson 먼저 추가 (있을 때만)
	if isLegalPerson {
		lp := model.LegalPerson{}
		lp.Name.NameIdentifier = []struct {
			LegalPersonName               string `json:"legalPersonName"`
			LegalPersonNameIdentifierType string `json:"legalPersonNameIdentifierType"`
		}{
			{
				LegalPersonName:               legalName,
				LegalPersonNameIdentifierType: "LEGL",
			},
		}
		lp.GeographicAddress = []struct {
			AddressType string   `json:"addressType"`
			TownName    string   `json:"townName"`
			AddressLine []string `json:"addressLine"`
			Country     string   `json:"country"`
		}{
			{
				AddressType: "GEOG",
				TownName:    "Seoul",
				AddressLine: []string{"456 Corporation Ave"},
				Country:     "KR",
			},
		}
		lp.CountryOfRegistration = "KR"

		persons = append(persons, model.Person{LegalPerson: &lp})
	}

	// 2) NaturalPerson 뒤에 추가 (항상 생성)
	np := model.NaturalPerson{}

	// (영문) 법적 이름
	nameId := []model.NameIdentifier{
		{
			PrimaryIdentifier:   enPrimary,
			SecondaryIdentifier: enSecondary,
			NameIdentifierType:  "LEGL",
		},
	}

	// (현지명) 한글 이름이 있으면 추가
	var localNameId []model.NameIdentifier
	if koPrimary != "" {
		localNameId = append(localNameId, model.NameIdentifier{
			PrimaryIdentifier:   koPrimary,
			SecondaryIdentifier: koSecondary,
			NameIdentifierType:  "LEGL",
		})
	}

	np.Name = &model.Name{
		NameIdentifier:      nameId,
		LocalNameIdentifier: localNameId,
	}

	persons = append(persons, model.Person{NaturalPerson: &np})

	return persons
}

// createOriginatingVASP는 송신 VASP(OriginatingVASP) IVMS101 데이터를 생성합니다.
// 하드코딩된 filmountain VASP 정보를 반환합니다.
//
// 반환값:
//   - LegalPersonHolder (filmountain VASP 정보)
func createOriginatingVASP() model.LegalPersonHolder {
	return model.LegalPersonHolder{
		LegalPerson: model.LegalPersonDetail{
			Name: struct {
				NameIdentifier []struct {
					LegalPersonName               string `json:"legalPersonName"`
					LegalPersonNameIdentifierType string `json:"legalPersonNameIdentifierType"`
				} `json:"nameIdentifier"`
			}{
				NameIdentifier: []struct {
					LegalPersonName               string `json:"legalPersonName"`
					LegalPersonNameIdentifierType string `json:"legalPersonNameIdentifierType"`
				}{
					{
						LegalPersonName:               "filmountain",
						LegalPersonNameIdentifierType: "LEGL",
					},
				},
			},
			GeographicAddress: []struct {
				AddressType string   `json:"addressType"`
				TownName    string   `json:"townName"`
				AddressLine []string `json:"addressLine"`
				Country     string   `json:"country"`
			}{
				{
					AddressType: "GEOG",
					TownName:    "Seoul",
					AddressLine: []string{"123 Street"},
					Country:     "KR",
				},
			},
			NationalIdentification: &struct {
				NationalIdentifier     string `json:"nationalIdentifier"`
				NationalIdentifierType string `json:"nationalIdentifierType"`
				RegistrationAuthority  string `json:"registrationAuthority"`
			}{
				NationalIdentifier:     "1234567890",
				NationalIdentifierType: "RAID",
				RegistrationAuthority:  "RA000001",
			},
			CountryOfRegistration: "KR",
		},
	}
}
