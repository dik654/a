package handler

import (
	"context"
	code_vasp_application "fm-go-rpc/internal/codevasp/application"

	// "fm-go-rpc/internal/codevasp/dto"
	code_vasp_repository "fm-go-rpc/internal/codevasp/repository"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	company_fee_info_repository "fm-go-rpc/internal/web_facade/repository/company_fee_info"
	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
	"time"

	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"

	"github.com/shopspring/decimal"
)

func (s *WebFacadeServer) PostUserWithdrawRequest(ctx context.Context, req *cvpb.PostUserWithdrawRequestRequest) (*cvpb.PostUserWithdrawRequestResponse, error) {
	// 유저 대출 요청
	// request로 받은 network, currency, 거래소, 지갑주소, 한글 이름, 영문 이름, 현재 가격
	now := time.Now()
	txUuid := s.utility.GenerateUUIDv4()
	transferId := s.utility.GenerateUUIDv4()
	// 출금할 양
	requestedAmount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to amount string to decimal")))
	}
	fmt.Println(req.Amount, requestedAmount)

	supportedAssetInfo, err := supported_asset_repository.GetSupportedAsset(ctx, req.Network, req.Currency)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
	}

	tokenPriceAtTime, err := decimal.NewFromString(req.TokenPriceAtTime)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to token price at time string to decimal")))
	}

	getCompanyMsigInfoByNetwork, err := company_msig_info_repository.GetCompanyMsigInfoByNetwork(ctx, req.Network)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get company msig info by network: %v", err)))
	}

	companyFeeInfo, err := company_fee_info_repository.GetCompanyFeeByCurrency(req.Currency)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get company fee info by currency: %v", err)))
	}

	// TODO: 출금하려는 양이 가진 balanace보다 작으면 revert
	vaspListInfo, err := code_vasp_repository.GetVaspEntityIdAndPubKeyByVaspName(ctx, req.VaspName)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get vasp entity id and pubkey by vasp name: %v", err)))
	}

	// 가상 자산 주소 조회
	requestVerifyAddressResponse, err := code_vasp_application.RequestVerifyAddress(ctx, vaspListInfo.VaspEntityId, vaspListInfo.Pubkey, supportedAssetInfo.Network, req.Currency, req.ToWalletAddress)
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrRESTRequest, fmt.Errorf("fail to request verify address: %v", err)))
	}

	// 요청 실패 처리
	if requestVerifyAddressResponse.Result == "invalid" {
		return &cvpb.PostUserWithdrawRequestResponse{
			Result:     "invalid",
			ReasonType: requestVerifyAddressResponse.ReasonType,
			ReasonMsg:  requestVerifyAddressResponse.ReasonMsg,
		}, nil
	}

	// 출금 총액 = 출금 deposit + rewards - 고정수수료
	executedAmount := requestedAmount.Sub(companyFeeInfo.CurrentWithdrawFee)

	// var isExceedingThreshold bool
	// // 100만원 이상 트래블룰
	// threshold := decimal.NewFromInt(1000000)
	// if executedAmount.Mul(tokenPriceAtTime).GreaterThan(threshold) {
	// 	isExceedingThreshold = true
	// } else {
	// 	isExceedingThreshold = false
	// }

	// code vasp 자산 이전 허가 요청
	// Originator (자연인)
	if req.EngLastName == "" {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("english last name required")))
	}
	if req.EngFirstName == "" {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("english first name required")))
	}
	// Beneficiary (자연인)
	if req.KorLastName == "" {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("korea last name required")))
	}
	if req.KorFirstName == "" {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("korea first name required")))
	}
	if req.FromWalletAddress == "" {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("from wallet address required")))
	}
	if req.ToWalletAddress == "" {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("to wallet address required")))
	}

	// // ===== (B) CODE PreliminaryTransferRequest 작성 =====
	// preliminaryTransferRequest := &dto.PreliminaryTransferRequest{
	// 	// ───── 기본 정보 ─────
	// 	BeneficiaryEntityId:  vaspListInfo.VaspEntityId,
	// 	RemotePublicKey:      vaspListInfo.Pubkey,
	// 	TransferId:           transferId,
	// 	Currency:             req.Currency,
	// 	Amount:               executedAmount.String(),
	// 	TokenPriceAtTime:     req.TokenPriceAtTime,
	// 	TradePrice:           executedAmount.Mul(tokenPriceAtTime).String(),
	// 	IsExceedingThreshold: isExceedingThreshold,

	// 	// ───── Originator(자연인만) ─────
	// 	OriginatorLastName:       req.EngLastName,       // 영문 성
	// 	OriginatorFirstName:      req.EngFirstName,      // 영문 이름
	// 	OriginatorLocalLastName:  req.KorLastName,       // 현지 성
	// 	OriginatorLocalFirstName: req.KorFirstName,      // 현지 이름
	// 	OriginatorDob:            req.Dob,               // YYYY-MM-DD
	// 	OriginatorPob:            "KR",                  // 출생지(선택)
	// 	OriginatorWalletAddress:  req.FromWalletAddress, // 우리 쪽 출금 지갑

	// 	// ───── Beneficiary(자연인만) ─────
	// 	BeneficiaryWalletAddress:      req.ToWalletAddress,
	// 	BeneficiaryNameIdentifierType: "LEGL", // 기본 LEGL

	// 	// 이름 (영문/현지어)
	// 	BeneficiaryLastName:       req.EngLastName,
	// 	BeneficiaryFirstName:      req.EngFirstName,
	// 	BeneficiaryLocalLastName:  req.KorLastName,
	// 	BeneficiaryLocalFirstName: req.KorFirstName,

	// 	// 선택 정보(있으면 전달)
	// 	BeneficiaryDob: req.Dob,
	// 	BeneficiaryPob: "KR",
	// }
	// requestPreliminaryTransferResponse, err := code_vasp_application.RequestPreliminaryTransfer(preliminaryTransferRequest)
	// if err != nil {
	// 	return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrRESTRequest, fmt.Errorf("fail to request preliminary transfer: %v", err)))
	// }

	// // 요청 실패 처리
	// if requestPreliminaryTransferResponse.Result == "invalid" {
	// 	return &cvpb.PostUserWithdrawRequestResponse{
	// 		Result:     "invalid",
	// 		ReasonType: requestVerifyAddressResponse.ReasonType,
	// 		ReasonMsg:  requestVerifyAddressResponse.ReasonMsg,
	// 	}, nil
	// }

	tx, err := s.repository.GetDB().Begin()
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to start db transaction: %v", err)))
	}

	transactionRecord := models.TransactionRecord{
		UserUUID:  req.UserUuid,
		TxUUID:    txUuid,
		CreatedAt: time.Now(),
		TxHash:    "",
		Type:      "withdraw",
		Amount:    requestedAmount,
		Status:    "verified",
	}
	err = transaction_records_repository.InsertTransactionRecord(ctx, tx, req.Network, req.Currency, &transactionRecord)
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert transaction record: %v", err)))
	}

	withdrawTransactionRecord := models.WithdrawTransactionRecord{
		TxUUID:          txUuid,
		CreatedAt:       now,
		TransferID:      transferId,
		FromAddress:     getCompanyMsigInfoByNetwork.HotMsigAddress,
		ToAddress:       req.ToWalletAddress,
		RequestedAmount: requestedAmount,
		ExecutedAmount:  executedAmount,
		CompanyFee:      companyFeeInfo.CurrentWithdrawFee,
		TxFee:           decimal.New(0, 0),
		TradePrice:      executedAmount.Mul(tokenPriceAtTime),
		HighValueReason: req.HighValueReason,
	}
	err = transaction_records_repository.InsertWithdrawTransactionRecord(ctx, tx, req.Network, req.Currency, &withdrawTransactionRecord)
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert withdraw transaction record: %v", err)))
	}

	companyMsigInfo, err := company_msig_info_repository.GetCompanyMsigInfoByNetwork(ctx, req.Network)
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get company msig info by network: %v", err)))
	}

	msigTransactionQueue := models.MsigTransactionQueue{
		UserUUID:                  req.UserUuid,
		TxUUID:                    txUuid,
		TransferId:                transferId,
		CreatedAt:                 now,
		Network:                   req.Network,
		Currency:                  req.Currency,
		TxID:                      "",
		TxType:                    "withdraw",
		OppositeVasp:              req.VaspName,
		FromAddress:               companyMsigInfo.HotMsigAddress,
		ToAddress:                 req.ToWalletAddress,
		RequestedAmount:           executedAmount,
		TradePrice:                executedAmount.Mul(tokenPriceAtTime),
		ApprovalStatus:            "verified",
		HighValueWithdrawalReason: req.HighValueReason,
	}
	err = transaction_records_repository.InsertMsigTransactionQueue(tx, &msigTransactionQueue)
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert msig transaction queue: %v", err)))
	}

	// admin에서 1차 허가 과정에서 code_post_preliminary_transfer DB 넣기 및 실행
	// 2차 허가 실행 후 code_post_on_chain_transfer 실행

	// 문제 없으면 db 적용
	err = tx.Commit()
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to commit db transaction: %v", err)))
	}
	return &cvpb.PostUserWithdrawRequestResponse{
		Result:     "valid",
		ReasonType: "",
		ReasonMsg:  "",
	}, nil
}
