package handler

import (
	"context"
	"encoding/json"
	"fm-go-rpc/internal/codevasp/application"
	code_cipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
	"fm-go-rpc/internal/codevasp/repository"
	web_facade_repository "fm-go-rpc/internal/web_facade/repository/user_wallet_address_info"
	cvpb "fm-go-rpc/pkg/code_vasp"
	"fmt"

	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

const (
	ReasonUnknown           = "UNKNOWN"
	ReasonNotFoundTxid      = "NOT_FOUND_TXID"
	ReasonLackOfInformation = "LACK_OF_INFORMATION"

	DefaultOriginatingVaspName = "filmountain"
)

func (s *CodeVaspServer) CodeGetOriginatorTransferData(
	ctx context.Context,
	req *cvpb.CodeGetOriginatorTransferDataRequest,
) (*cvpb.CodeGetOriginatorTransferDataResponse, error) {
	fmt.Println("A")
	// 1. txid 기준 출고 기록 조회
	vaspWithdrawRecord, err := repository.GetVaspWithdrawRecordByTxID(req.Txid)
	if err != nil {
		return errorResponse(ReasonUnknown, fmt.Sprintf("DB error: %v", err), req.TransferId), nil
	}
	if vaspWithdrawRecord == nil {
		return errorResponse(ReasonNotFoundTxid, "No matching TXID found", req.TransferId), nil
	}

	// 2. payload 복호화
	decodedPayload, err := code_cipher_application.DecryptCodePayload(publicKey(), req.Payload)
	if err != nil {
		return errorResponse(ReasonUnknown, fmt.Sprintf("decrypt error: %v", err), req.TransferId), nil
	}
	fmt.Printf("[DEBUG] Decoded payload: %s\n", string(decodedPayload))

	// 3. CodeRequest unmarshalling
	var codeRequest dto.CodeRequest
	if err := json.Unmarshal(decodedPayload, &codeRequest); err != nil {
		return errorResponse(ReasonUnknown, "payload JSON unmarshal error", req.TransferId), nil
	}

	ivms := codeRequest.Body.Ivms
	fmt.Printf("[DEBUG] Parsed IVMS: %+v\n", ivms)
	fmt.Println("B")
	// 4. 필수 데이터 체크
	if len(ivms.Ivms101.Beneficiary.BeneficiaryPersons) == 0 {
		return errorResponse(ReasonLackOfInformation, "No beneficiary information provided.", req.TransferId), nil
	}

	fmt.Println("C")
	// 5. Beneficiary 이름 판별
	nameValue, _, isLegalPerson := extractBeneficiaryName(ivms.Ivms101.Beneficiary.BeneficiaryPersons)
	if nameValue == "" {
		return errorResponse(ReasonLackOfInformation, "Beneficiary name missing.", req.TransferId), nil
	}

	fmt.Printf("[DEBUG] Beneficiary name: %s (legal: %v)\n", nameValue, isLegalPerson)

	// 6. Beneficiary 검증 로직
	beneficiary := ivms.Ivms101.Beneficiary
	for _, beneficiaryPerson := range beneficiary.BeneficiaryPersons {
		fmt.Println("D")
		primaryNameIdentifier := ""
		secondaryNameIdentifier := ""
		primaryLocalNameIdentifier := ""
		secondaryLocalNameIdentifier := ""

		if beneficiaryPerson.NaturalPerson != nil {
			np := beneficiaryPerson.NaturalPerson
			if len(np.Name.NameIdentifier) > 0 {
				primaryNameIdentifier = np.Name.NameIdentifier[0].PrimaryIdentifier
				secondaryNameIdentifier = np.Name.NameIdentifier[0].SecondaryIdentifier
			}
			if len(np.Name.LocalNameIdentifier) > 0 {
				primaryLocalNameIdentifier = np.Name.LocalNameIdentifier[0].PrimaryIdentifier
				secondaryLocalNameIdentifier = np.Name.LocalNameIdentifier[0].SecondaryIdentifier
			}
		}

		fmt.Println(primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier)
		if !isLegalPerson && primaryNameIdentifier == "" && secondaryNameIdentifier == "" && primaryLocalNameIdentifier == "" && secondaryLocalNameIdentifier == "" {
			return errorResponse(ReasonLackOfInformation, "", req.TransferId), nil
		}

		// 법인인 경우도 검증 필요하면 여기 추가
		// if beneficiaryPerson.LegalPerson != nil {
		// 	 // TODO
		// }

		fmt.Println(primaryNameIdentifier,
			secondaryNameIdentifier,
			primaryLocalNameIdentifier,
			secondaryLocalNameIdentifier,
			vaspWithdrawRecord.Currency,
			safeAccountNumber(beneficiary.AccountNumber))
		// t9_1 := time.Now()
		// success, reasonType, err := application.RequestCheckJavaUser(
		// 	primaryNameIdentifier,
		// 	secondaryNameIdentifier,
		// 	primaryLocalNameIdentifier,
		// 	secondaryLocalNameIdentifier,
		// 	vaspWithdrawRecord.Currency,
		// 	safeAccountNumber(beneficiary.AccountNumber),
		// 	"",
		// )
		// fmt.Println("[PERF] RequestCheckJavaUser:", time.Since(t9_1))
		// fmt.Println(success, reasonType)

		// if err != nil {
		// 	fmt.Println("!", err)
		// 	return errorResponse(ReasonUnknown, fmt.Sprintf("%v", err), req.TransferId), nil
		// }
		// if !success {
		// 	return errorResponse(reasonType, "", req.TransferId), nil
		// }
	}

	fmt.Println("E")
	// 7. Originator 생성
	// TODO: java에 지갑주소 또는 유저 uuid를 넘겨줘서 이름 받아오기
	userRecord, err := web_facade_repository.GetCurrencyAndUserUuidByAddress(vaspWithdrawRecord.FromAddress)
	if err != nil {
		fmt.Println("!!", err)
		return errorResponse(ReasonUnknown, fmt.Sprintf("%v", err), req.TransferId), nil
	}
	fmt.Println("@@", userRecord)

	koFir, koSec, enFir, enSec, err := application.GetUserNameByUuid(ctx, userRecord.UserUuid)
	if err != nil {
		return errorResponse(ReasonUnknown, fmt.Sprintf("%v", err), req.TransferId), nil
	}
	originators := createOriginator("test", koFir, koSec, enFir, enSec, isLegalPerson)
	originatingVASP := createOriginatingVASP()

	// 8. payload 재생성
	ivms.Ivms101.Originator = struct {
		OriginatorPersons []dto.Person `json:"originatorPersons"`
		AccountNumber     []string     `json:"accountNumber"`
	}{
		OriginatorPersons: originators, // ✅ legal → natural 순서 보장
		AccountNumber:     []string{vaspWithdrawRecord.FromAddress},
	}

	ivms.Ivms101.OriginatingVASP = struct {
		OriginatingVASP dto.LegalPersonHolder `json:"originatingVASP"`
	}{
		OriginatingVASP: originatingVASP,
	}

	encryptedPayload, err := code_cipher_application.EncryptCodePayload(publicKey(), ivms)
	if err != nil {
		return errorResponse(ReasonUnknown, "Failed to encrypt new payload", req.TransferId), nil
	}

	// 9. 임계값 판단
	var isExceedingThreshold string
	if vaspWithdrawRecord.TradePrice.Cmp(decimal.NewFromInt(10000)) == 1 {
		isExceedingThreshold = "true"
	} else {
		isExceedingThreshold = "false"
	}

	// 10. 응답 생성
	return &cvpb.CodeGetOriginatorTransferDataResponse{
		Result:               "normal",
		ReasonMsg:            wrapperspb.String(""),
		TransferId:           req.TransferId,
		Currency:             wrapperspb.String(vaspWithdrawRecord.Currency),
		Amount:               wrapperspb.String(vaspWithdrawRecord.Amount.String()),
		HistoricalCost:       wrapperspb.String(vaspWithdrawRecord.TradePrice.String()),
		TradePrice:           wrapperspb.String(vaspWithdrawRecord.TradePrice.String()),
		TradeCurrency:        wrapperspb.String(vaspWithdrawRecord.TradeCurrency),
		IsExceedingThreshold: wrapperspb.String(isExceedingThreshold),
		Vout:                 wrapperspb.String(vaspWithdrawRecord.Vout),
		Payload:              wrapperspb.String(encryptedPayload),
	}, nil
}

func publicKey() string {
	return "8DJomhrvr0zD11+m3nwG3ZeO9OsSY8uLHdA7WgoaX0g="
}

func errorResponse(reasonType, reasonMsg, transferId string) *cvpb.CodeGetOriginatorTransferDataResponse {
	return &cvpb.CodeGetOriginatorTransferDataResponse{
		Result:     "error",
		ReasonType: wrapperspb.String(reasonType),
		ReasonMsg:  wrapperspb.String(reasonMsg),
		TransferId: transferId,
		Payload:    nil,
	}
}

func extractBeneficiaryName(persons []dto.Person) (string, string, bool) {
	for _, person := range persons {
		if person.LegalPerson != nil {
			ids := person.LegalPerson.Name.NameIdentifier
			if len(ids) > 0 {
				return ids[0].LegalPersonName, "", true
			}
		}
		if person.NaturalPerson != nil {
			ids := person.NaturalPerson.Name.NameIdentifier
			if len(ids) > 0 {
				return ids[0].PrimaryIdentifier, ids[0].SecondaryIdentifier, false
			}
		}
	}
	return "", "", false
}

// localName, englishName 추가
// 🔁 기존 시그니처 변경
func createOriginator(
	legalName, koPrimary, koSecondary string,
	enPrimary, enSecondary string,
	isLegalPerson bool,
) []dto.Person {
	persons := []dto.Person{}

	// 1) LegalPerson 먼저 추가 (있을 때만)
	if isLegalPerson {
		lp := dto.LegalPerson{}
		lp.Name.NameIdentifier = []struct {
			LegalPersonName               string `json:"legalPersonName"`
			LegalPersonNameIdentifierType string `json:"legalPersonNameIdentifierType"`
		}{
			{LegalPersonName: legalName, LegalPersonNameIdentifierType: "LEGL"},
		}
		lp.GeographicAddress = []struct {
			AddressType string   `json:"addressType"`
			TownName    string   `json:"townName"`
			AddressLine []string `json:"addressLine"`
			Country     string   `json:"country"`
		}{
			{AddressType: "GEOG", TownName: "Seoul", AddressLine: []string{"456 Corporation Ave"}, Country: "KR"},
		}
		lp.CountryOfRegistration = "KR"

		persons = append(persons, dto.Person{LegalPerson: &lp})
	}

	// 2) NaturalPerson 뒤에 추가 (항상 생성)
	np := dto.NaturalPerson{}

	// (영문) 법적 이름
	nameId := []struct {
		PrimaryIdentifier   string `json:"primaryIdentifier"`
		SecondaryIdentifier string `json:"secondaryIdentifier,omitempty"`
		NameIdentifierType  string `json:"nameIdentifierType"`
	}{
		{
			PrimaryIdentifier:   enPrimary,
			SecondaryIdentifier: enSecondary,
			NameIdentifierType:  "LEGL",
		},
	}

	// (현지명) 한글 이름이 있으면 추가
	localNameId := []struct {
		PrimaryIdentifier   string `json:"primaryIdentifier"`
		SecondaryIdentifier string `json:"secondaryIdentifier,omitempty"`
		NameIdentifierType  string `json:"nameIdentifierType"`
	}{}
	if koPrimary != "" {
		localNameId = append(localNameId, struct {
			PrimaryIdentifier   string `json:"primaryIdentifier"`
			SecondaryIdentifier string `json:"secondaryIdentifier,omitempty"`
			NameIdentifierType  string `json:"nameIdentifierType"`
		}{
			PrimaryIdentifier:   koPrimary,
			SecondaryIdentifier: koSecondary,
			NameIdentifierType:  "LEGL",
		})
	}

	np.Name.NameIdentifier = nameId
	if len(localNameId) > 0 {
		np.Name.LocalNameIdentifier = localNameId
	}

	persons = append(persons, dto.Person{NaturalPerson: &np})

	return persons
}

func createOriginatingVASP() dto.LegalPersonHolder {
	return dto.LegalPersonHolder{
		LegalPerson: dto.LegalPerson{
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
						LegalPersonName:               DefaultOriginatingVaspName,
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
			NationalIdentification: &dto.NationalIdentification{
				NationalIdentifier:     "1234567890",
				NationalIdentifierType: "RAID",
				RegistrationAuthority:  "RA000001",
			},
			CountryOfRegistration: "KR",
		},
	}
}

func safeAccountNumber(arr []string) string {
	if len(arr) == 0 {
		return ""
	}
	return arr[0]
}
