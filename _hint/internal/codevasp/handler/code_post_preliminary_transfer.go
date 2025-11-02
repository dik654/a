package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	// web_facade_repository "fm-go-rpc/internal/web_facade/repository/user_wallet_address_info"
	// "fm-go-rpc/internal/codevasp/repository"

	code_cipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/codevasp/repository"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	cvpb "fm-go-rpc/pkg/code_vasp"
	"fm-go-rpc/types"

	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (s *CodeVaspServer) CodePostPreliminaryTransfer(ctx context.Context, req *cvpb.CodePostPreliminaryTransferRequest) (*cvpb.CodePostPreliminaryTransferResponse, error) {
	start := time.Now()
	defer func() {
		fmt.Println("[PERF] TOTAL duration:", time.Since(start))
	}()

	t0 := time.Now()
	tx, err := types.DB.Begin()
	fmt.Println("[PERF] tx.Begin:", time.Since(t0))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("code cipher decrypt error: %v", err), "", ""), nil
	}

	t1 := time.Now()
	decodedPayload, err := code_cipher_application.DecryptCodePayload(types.CODE_PUB_KEY, req.Payload)
	fmt.Println("[PERF] decrypt payload:", time.Since(t1))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("code cipher decrypt error: %v", err), "", ""), nil
	}

	t2 := time.Now()
	var errResp dto.ErrorResponse
	_ = json.Unmarshal(decodedPayload, &errResp)
	fmt.Println("[PERF] unmarshal errResp:", time.Since(t2))

	t3 := time.Now()
	var codeRequest dto.CodeRequest
	_ = json.Unmarshal(decodedPayload, &codeRequest)
	fmt.Println("[PERF] unmarshal codeRequest:", time.Since(t3))

	t4 := time.Now()
	ivms := codeRequest.Body.Ivms
	fmt.Println("[PERF] ivms assign:", time.Since(t4))

	ivms.Ivms101.BeneficiaryVASP = struct {
		BeneficiaryVASP dto.LegalPersonHolder `json:"beneficiaryVASP"`
	}{
		BeneficiaryVASP: dto.LegalPersonHolder{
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
						TownName:    "Bucheon",
						AddressLine: []string{
							"237 Yangji-ro, Sosa-gu",
							"Gwangyang Frontier Valley 5th, Unit 1078, 1079",
						},
						Country: "KR",
					},
				},
				NationalIdentification: &dto.NationalIdentification{
					NationalIdentifier:     "7788802297",
					NationalIdentifierType: "RAID",
					RegistrationAuthority:  "RA000657",
				},
				CountryOfRegistration: "KR",
			},
		},
	}

	t5 := time.Now()
	encryptedPayload, err := code_cipher_application.EncryptCodePayload(types.CODE_PUB_KEY, ivms)
	fmt.Println("[PERF] encrypt payload:", time.Since(t5))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("code cipher encrypt error: %v", err), req.TransferId, ""), nil
	}

	t6 := time.Now()
	if req.Amount == "0" && req.TradePrice == "0" {
		fmt.Println("[PERF] check amount/tradeprice zero:", time.Since(t6))
		return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
	}

	t7 := time.Now()
	currency := strings.ToUpper(req.Currency)
	exists, err := supported_assets_repository.CheckSupportedAsset(currency)
	fmt.Println("[PERF] CheckSupportedAsset:", time.Since(t7))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}
	if !exists {
		return preliminaryTransferInvalidResp("NOT_SUPPORTED_SYMBOL", "", req.TransferId, encryptedPayload), nil
	}

	t8 := time.Now()
	originator := ivms.Ivms101.Originator
	fmt.Printf("%+v", originator)
	if len(originator.OriginatorPersons) == 0 {
		return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
	}
	for _, originatorPerson := range originator.OriginatorPersons {
		if originatorPerson.NaturalPerson == nil {
			return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
		} else {
			var primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier string
			if len(originatorPerson.NaturalPerson.Name.NameIdentifier) > 0 {
				primaryNameIdentifier = originatorPerson.NaturalPerson.Name.NameIdentifier[0].PrimaryIdentifier
				secondaryNameIdentifier = originatorPerson.NaturalPerson.Name.NameIdentifier[0].SecondaryIdentifier
			} else {
				primaryNameIdentifier = ""
				secondaryNameIdentifier = ""
			}
			if len(originatorPerson.NaturalPerson.Name.LocalNameIdentifier) > 0 {
				primaryLocalNameIdentifier = originatorPerson.NaturalPerson.Name.LocalNameIdentifier[0].PrimaryIdentifier
				secondaryLocalNameIdentifier = originatorPerson.NaturalPerson.Name.LocalNameIdentifier[0].SecondaryIdentifier
			} else {
				primaryLocalNameIdentifier = ""
				secondaryLocalNameIdentifier = ""
			}
			if primaryNameIdentifier == "" && secondaryNameIdentifier == "" && primaryLocalNameIdentifier == "" && secondaryLocalNameIdentifier == "" {
				return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
			}
			fmt.Println("!!", primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier)
		}
	}
	fmt.Println("[PERF] originator check:", time.Since(t8))

	// t9 := time.Now()
	beneficiary := ivms.Ivms101.Beneficiary
	if len(beneficiary.BeneficiaryPersons) > 0 {
		for _, beneficiaryPerson := range beneficiary.BeneficiaryPersons {
			primaryNameIdentifier := ""
			secondaryNameIdentifier := ""
			primaryLocalNameIdentifier := ""
			secondaryLocalNameIdentifier := ""

			if len(beneficiaryPerson.NaturalPerson.Name.NameIdentifier) > 0 {
				primaryNameIdentifier = beneficiaryPerson.NaturalPerson.Name.NameIdentifier[0].PrimaryIdentifier
				secondaryNameIdentifier = beneficiaryPerson.NaturalPerson.Name.NameIdentifier[0].SecondaryIdentifier
			} else {
				primaryNameIdentifier = ""
				secondaryNameIdentifier = ""
			}
			if len(beneficiaryPerson.NaturalPerson.Name.LocalNameIdentifier) > 0 {
				primaryLocalNameIdentifier = beneficiaryPerson.NaturalPerson.Name.LocalNameIdentifier[0].PrimaryIdentifier
				secondaryLocalNameIdentifier = beneficiaryPerson.NaturalPerson.Name.LocalNameIdentifier[0].SecondaryIdentifier
			} else {
				primaryLocalNameIdentifier = ""
				secondaryLocalNameIdentifier = ""
			}
			if primaryNameIdentifier == "" && secondaryNameIdentifier == "" && primaryLocalNameIdentifier == "" && secondaryLocalNameIdentifier == "" {
				return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
			}
			fmt.Println("!!!", primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier)

			// t9_1 := time.Now()
			// var dob string
			// if ivms.Ivms101.Beneficiary.BeneficiaryPersons[0].NaturalPerson.DateAndPlaceOfBirth != nil {
			// 	dob = ivms.Ivms101.Beneficiary.BeneficiaryPersons[0].NaturalPerson.DateAndPlaceOfBirth.DateOfBirth
			// } else {
			// 	dob = ""
			// }
			// success, reasonType, err := application.RequestCheckJavaUser(
			// 	primaryNameIdentifier,
			// 	secondaryNameIdentifier,
			// 	primaryLocalNameIdentifier,
			// 	secondaryLocalNameIdentifier,
			// 	req.Currency,
			// 	ivms.Ivms101.Beneficiary.AccountNumber[0],
			// 	dob,
			// )
			// fmt.Println("[PERF] RequestCheckJavaUser:", time.Since(t9_1))

			// fmt.Println(success, reasonType, err)

			// if err != nil {
			// 	return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
			// }
			// if !success {
			// 	return preliminaryTransferInvalidResp(reasonType, "", req.TransferId, encryptedPayload), nil
			// }
		}
	} else {
		return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
	}
	// fmt.Println("[PERF] beneficiary check:", time.Since(t9))

	t10 := time.Now()
	now := time.Now()
	fmt.Println(now)
	amount, err := decimal.NewFromString(req.Amount)
	fmt.Println("[PERF] decimal amount parse:", time.Since(t10))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}

	t11 := time.Now()
	tradePrice, err := decimal.NewFromString(req.TradePrice)
	fmt.Println("[PERF] decimal tradePrice parse:", time.Since(t11))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}

	t12 := time.Now()
	network, err := supported_assets_repository.GetNetworkByCurrency(currency)
	fmt.Println("[PERF] GetNetworkByCurrency:", time.Since(t12))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}

	t13 := time.Now()
	vaspDepositRecord := models.VaspDepositRecord{
		CreatedAt:          now,
		UpdatedAt:          now,
		TransferID:         req.TransferId,
		OriginatingVASP:    ivms.Ivms101.OriginatingVASP.OriginatingVASP.LegalPerson.Name.NameIdentifier[0].LegalPersonName,
		Network:            network,
		Currency:           req.Currency,
		FromAddress:        ivms.Ivms101.Originator.AccountNumber[0],
		ToAddress:          ivms.Ivms101.Beneficiary.AccountNumber[0],
		Amount:             amount,
		TradeCurrency:      req.TradeCurrency,
		TradePrice:         tradePrice,
		VerificationStatus: "verified",
		TransferStatus:     "verified",
		TxID:               "",
		Vout:               "",
		ReasonType:         "",
		ReasonMessage:      "",
	}
	fmt.Println("[PERF] vaspDepositRecord creation:", time.Since(t13))

	t14 := time.Now()
	err = repository.UpsertVaspDepositRecord(tx, &vaspDepositRecord)
	fmt.Println("[PERF] UpsertVaspDepositRecord:", time.Since(t14))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}

	t15 := time.Now()
	err = tx.Commit()
	fmt.Println("[PERF] tx.Commit:", time.Since(t15))
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}

	return &cvpb.CodePostPreliminaryTransferResponse{
		Result:     "verified",
		TransferId: req.TransferId,
		Payload:    encryptedPayload,
	}, nil
}

func preliminaryTransferInvalidResp(rt, rm, transferId, payload string) *cvpb.CodePostPreliminaryTransferResponse {
	var reasonType *wrapperspb.StringValue
	if rt != "" {
		reasonType = wrapperspb.String(rt)
	}
	var reasonMsg *wrapperspb.StringValue
	if rm != "" {
		reasonMsg = wrapperspb.String(rm)
	}
	return &cvpb.CodePostPreliminaryTransferResponse{
		Result:     "invalid",
		ReasonType: reasonType,
		ReasonMsg:  reasonMsg,
		TransferId: transferId,
		Payload:    payload,
	}
}
