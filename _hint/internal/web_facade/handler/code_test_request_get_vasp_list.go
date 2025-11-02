package handler

import (
	"context"
	"fm-go-rpc/internal/codevasp/application"
	"fm-go-rpc/internal/codevasp/dto"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) CodeTestRequestGetVaspList(ctx context.Context, req *cvpb.CodeTestRequestGetVaspListRequest) (*cvpb.CodeTestRequestGetVaspListResponse, error) {
	// _, err := application.RequestGetVaspList()
	// if err != nil {
	// 	return nil, err
	// }

	// verifyAddressResponse, err := application.RequestVerifyAddress("codexchange-kor", "BgazvHFl7cErCxkbsrt2Icci0wb8Umb2JkQTnT47k1Y=", "BTC", "BTC", "", "1D2tEroxckvHfAfv9MUqkjeM8Y1tJ3z1xs")
	// if err != nil {
	// 	return nil, err
	// }
	// fmt.Printf("%+v", verifyAddressResponse)

	request := &dto.PreliminaryTransferRequest{
		// ───────── 기본 정보 ─────────
		BeneficiaryEntityId:  "codexchange-kor",
		RemotePublicKey:      "BgazvHFl7cErCxkbsrt2Icci0wb8Umb2JkQTnT47k1Y=",
		TransferId:           "783849e7-628a-44b8-8ad0-a3e66f247bc4",
		Currency:             "BTC",
		Amount:               "100",
		TokenPriceAtTime:     "100",
		TradePrice:           "125000",
		IsExceedingThreshold: true,

		// ───────── Originator (자연인: 김민수) ─────────
		OriginatorLastName:       "Kim",
		OriginatorFirstName:      "Minsu",
		OriginatorLocalLastName:  "김",
		OriginatorLocalFirstName: "민수",
		OriginatorDob:            "1985-07-01",
		OriginatorPob:            "Seoul",
		OriginatorWalletAddress:  "012345678900",

		// ───────── Beneficiary (자연인: Donghyun Kim) ─────────
		BeneficiaryWalletAddress:      "1D2tEroxckvHfAfv9MUqkjeM8Y1tJ3z1xs", // BTC Wallet
		BeneficiaryWalletAddressTag:   "12345",                              // Tag 값
		BeneficiaryNameIdentifierType: "LEGL",

		// 이름 (영문)
		BeneficiaryLastName:  "Kim",      // 성
		BeneficiaryFirstName: "Donghyun", // 이름

		// 이름 (현지어)
		BeneficiaryLocalLastName:  "김",
		BeneficiaryLocalFirstName: "동현",
	}

	preliminaryTransferResponse, err := application.RequestPreliminaryTransfer(request)
	if err != nil {
		return nil, err
	}
	fmt.Printf("%+v", preliminaryTransferResponse)

	// payload, err := code_cipher_application.DecryptCodePayload("BgazvHFl7cErCxkbsrt2Icci0wb8Umb2JkQTnT47k1Y", preliminaryTransferResponse.Payload)
	// if err != nil {
	// 	return nil, err
	// }

	// fmt.Printf("%+v", string(payload))

	// onchainTransferResponse, err := application.RequestOnchainTransfer("codexchange-kor", "783849e7-628a-44b8-8ad0-a3e66f247bc4", "bafy2bzaceb5lsapxntboyu3u2s77xaiscmcrcthym2ckcu6e4ul4edec5wxzu")
	// if err != nil {
	// 	return nil, err
	// }
	// fmt.Printf("%+v", onchainTransferResponse)

	// requestCancelOnchainTransfer, err := application.RequestCancelOnchainTransfer("codexchange-kor", "783849e7-628a-44b8-8ad0-a3e66f247bc4", "SANCTION_LIST")
	// if err != nil {
	// 	return nil, err
	// }
	// fmt.Printf("%+v", requestCancelOnchainTransfer)

	// koFir, koSec, enFir, enSec, err := application.GetUserNameByUuid("80411297-2896-4d54-bebd-dc0f8aaf7f0e")
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// fmt.Println(koFir, koSec, enFir, enSec)

	return nil, nil
}
