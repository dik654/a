package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/protobuf/types/known/wrapperspb"

	web_facade_repository "fm-go-rpc/internal/web_facade/repository/user_wallet_address_info"
	"fm-go-rpc/types"

	"fm-go-rpc/internal/codevasp/application"
	code_cipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	cvpb "fm-go-rpc/pkg/code_vasp"
)

func (s *CodeVaspServer) CodeGetVerifyAddress(ctx context.Context, req *cvpb.CodeGetVerifyAddressRequest) (*cvpb.CodeGetVerifyAddressResponse, error) {
	// 1. 심볼 유효성 확인
	currency := strings.ToUpper(req.Currency)
	exists, err := supported_assets_repository.CheckSupportedAsset(currency)
	if err != nil {
		return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("%v", err)), nil
	}
	if !exists {
		return verifyAddressInvalidResp("NOT_SUPPORTED_SYMBOL", ""), nil
	}

	// 2. 페이로드 복호화
	decodedPayload, err := code_cipher_application.DecryptCodePayload(types.CODE_PUB_KEY, req.Payload)
	if err != nil {
		return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("code cipher decrypt error: %v", err)), nil
	}

	var errResp dto.ErrorResponse
	if err := json.Unmarshal(decodedPayload, &errResp); err == nil && errResp.ErrorType != "" {
		return verifyAddressInvalidResp(errResp.ErrorType, errResp.ErrorMsg), nil
	}

	var result dto.VerifyAddressPayload
	if err := json.Unmarshal(decodedPayload, &result); err != nil {
		return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("decode json error: %v", err)), nil
	}

	beneficiary := result.Body.Ivms101.Beneficiary

	for idx, address := range beneficiary.AccountNumber {
		currencyUserUuidRecord, err := web_facade_repository.GetCurrencyAndUserUuidByAddress(address)
		if err != nil {
			return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("db error: %v", err)), nil
		}
		if currencyUserUuidRecord == nil {
			return verifyAddressInvalidResp("NOT_FOUND_ADDRESS", ""), nil
		}

		if currencyUserUuidRecord.Currency != currency {
			return verifyAddressInvalidResp("NOT_SUPPORTED_SYMBOL", ""), nil
		}

		// 이름 검증 파트 (optional)
		if len(beneficiary.BeneficiaryPersons) > idx {
			person := beneficiary.BeneficiaryPersons[idx].NaturalPerson.Name

			// 우선 LocalNameIdentifier 우선 사용
			var primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier string
			if len(person.NameIdentifier) > 0 {
				primaryNameIdentifier = person.NameIdentifier[0].PrimaryIdentifier
				secondaryNameIdentifier = person.NameIdentifier[0].SecondaryIdentifier
			} else {
				primaryNameIdentifier = ""
				secondaryNameIdentifier = ""
			}
			if len(person.LocalNameIdentifier) > 0 {
				primaryLocalNameIdentifier = person.LocalNameIdentifier[0].PrimaryIdentifier
				secondaryLocalNameIdentifier = person.LocalNameIdentifier[0].SecondaryIdentifier
			} else {
				primaryLocalNameIdentifier = ""
				secondaryLocalNameIdentifier = ""
			}

			fmt.Println(primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier, currency, address)

			success, reasonType, err := application.RequestCheckJavaUser(primaryNameIdentifier, secondaryNameIdentifier, primaryLocalNameIdentifier, secondaryLocalNameIdentifier, currency, address, "")
			if err != nil {
				return verifyAddressInvalidResp("UNKNOWN", fmt.Sprintf("%v", err)), nil
			}
			if !success {
				return verifyAddressInvalidResp(reasonType, ""), nil
			}

		}
	}

	// 모두 정상 통과
	return &cvpb.CodeGetVerifyAddressResponse{
		Result:                  "valid",
		ReasonType:              nil,
		ReasonMsg:               nil,
		BeneficiaryVaspEntityId: "filmountain",
	}, nil
}

func verifyAddressInvalidResp(reasonType, reasonMsg string) *cvpb.CodeGetVerifyAddressResponse {
	return &cvpb.CodeGetVerifyAddressResponse{
		Result:                  "invalid",
		ReasonType:              wrapperspb.String(reasonType),
		ReasonMsg:               wrapperspb.String(reasonMsg),
		BeneficiaryVaspEntityId: "filmountain",
	}
}
