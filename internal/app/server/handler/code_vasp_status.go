package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"new-fm-go-rpc/internal/app/model"
	"new-fm-go-rpc/proto/code_vasp"

	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// CodeGetOriginatorTransferStatus는 송신 VASP의 이전 상태를 조회합니다.
// POST /v1/vasp/transfer/status
func (h *CodeVaspHandler) CodeGetOriginatorTransferStatus(
	ctx context.Context,
	req *code_vasp.CodeGetOriginatorTransferStatusRequest,
) (*code_vasp.CodeGetOriginatorTransferStatusResponse, error) {
	h.logger.Debug("CodeVASP 송신자 이전 상태 조회", map[string]interface{}{
		"transfer_id": req.TransferId,
	})

	if h.codeVaspRepo == nil {
		return &code_vasp.CodeGetOriginatorTransferStatusResponse{
			TransferId: req.TransferId,
			Status:     "pending",
		}, nil
	}

	// 1. transfer_id로 DB에서 이전 정보 조회 (출금 기록)
	withdrawRecord, err := h.codeVaspRepo.GetVaspWithdrawRecordByTransferID(ctx, req.TransferId)
	if err != nil {
		h.logger.Error("출금 기록 조회 실패", err, map[string]interface{}{
			"transfer_id": req.TransferId,
		})
		return &code_vasp.CodeGetOriginatorTransferStatusResponse{
			TransferId: req.TransferId,
			Status:     "error",
		}, nil
	}

	if withdrawRecord == nil {
		return &code_vasp.CodeGetOriginatorTransferStatusResponse{
			TransferId: req.TransferId,
			Status:     "not_found",
		}, nil
	}

	// 2. 현재 상태 반환
	resp := &code_vasp.CodeGetOriginatorTransferStatusResponse{
		TransferId: req.TransferId,
		Status:     withdrawRecord.TransferStatus,
	}

	if withdrawRecord.TxID != "" {
		resp.Txid = wrapperspb.String(withdrawRecord.TxID)
		if vout, err := strconv.ParseUint(withdrawRecord.Vout, 10, 32); err == nil {
			resp.Vout = wrapperspb.UInt32(uint32(vout))
		}
	}

	return resp, nil
}

// CodePutBeneficiaryTransferStatus는 수취인 전송 상태를 업데이트합니다.
// PUT /v1/vasp/transfer/status
func (h *CodeVaspHandler) CodePutBeneficiaryTransferStatus(
	ctx context.Context,
	req *code_vasp.CodePutBeneficiaryTransferStatusRequest,
) (*code_vasp.CodePutBeneficiaryTransferStatusResponse, error) {
	h.logger.Info("CodeVASP 수취인 전송 상태 업데이트", map[string]interface{}{
		"transfer_id": req.TransferId,
		"status":      req.Status,
	})

	// 1. _hint 패턴: transferId에 해당하는 자산 이전 내역 찾기
	vaspDepositRecord, err := h.codeVaspRepo.GetVaspDepositRecordByTransferID(ctx, req.TransferId)
	if err != nil {
		h.logger.Error("입금 기록 조회 실패", err, map[string]interface{}{
			"transfer_id": req.TransferId,
		})
		return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
	}

	if vaspDepositRecord == nil {
		h.logger.Warn("입금 기록을 찾을 수 없음", map[string]interface{}{
			"transfer_id": req.TransferId,
		})
		return beneficiaryTransferStatusInvalidResp("UNKNOWN_TRANSFER_ID", req.TransferId), nil
	}

	// 2. _hint 패턴: 상태에 따라 처리
	switch vaspDepositRecord.TransferStatus {
	case "pending":
		// 자산 이전 허가 요청만 완료한 transferId를 이용하여 자산 이전 종료
		vaspDepositRecord.VerificationStatus = req.Status
		vaspDepositRecord.TransferStatus = req.Status
		vaspDepositRecord.ReasonType = req.ReasonType
		// TODO: view.GetTransactionByHash(txId)으로 from, to, amount 확실한지 확인

		if err := h.codeVaspRepo.UpsertVaspDepositRecord(ctx, vaspDepositRecord); err != nil {
			h.logger.Error("입금 기록 업데이트 실패", err, map[string]interface{}{
				"transfer_id": req.TransferId,
			})
			return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
		}

	case "failed":
		// 블록체인 상에서 자산 이전 트랜잭션이 진행 중 실패한 경우
		vaspDepositRecord.VerificationStatus = req.Status
		vaspDepositRecord.TransferStatus = req.Status
		vaspDepositRecord.ReasonType = req.ReasonType

		if err := h.codeVaspRepo.UpsertVaspDepositRecord(ctx, vaspDepositRecord); err != nil {
			h.logger.Error("입금 기록 업데이트 실패", err, map[string]interface{}{
				"transfer_id": req.TransferId,
			})
			return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
		}

	case "processing", "wait-confirm", "confirmed":
		// 상태를 변경할 수 없는 transferId에 대해 송신 VASP 측에서 종료(취소) 요청을 보낸 경우
		h.logger.Warn("상태 변경 불가", map[string]interface{}{
			"transfer_id":    req.TransferId,
			"current_status": vaspDepositRecord.TransferStatus,
			"requested_status": req.Status,
		})
		return beneficiaryTransferStatusInvalidResp("ILLEGAL_STATEFLOW", req.TransferId), nil

	case "canceled":
		// 이미 취소된 경우 중복된 자산 이전 종료
		return &code_vasp.CodePutBeneficiaryTransferStatusResponse{
			Result:     "normal",
			TransferId: req.TransferId,
		}, nil
	}

	return &code_vasp.CodePutBeneficiaryTransferStatusResponse{
		Result:     "normal",
		TransferId: req.TransferId,
	}, nil
}

// beneficiaryTransferStatusInvalidResp는 beneficiary transfer status 에러 응답을 생성합니다.
func beneficiaryTransferStatusInvalidResp(reasonType, transferId string) *code_vasp.CodePutBeneficiaryTransferStatusResponse {
	return &code_vasp.CodePutBeneficiaryTransferStatusResponse{
		Result:     "error",
		ReasonType: wrapperspb.String(reasonType),
		TransferId: transferId,
	}
}

// CodeGetOriginatorTransferData는 송신 VASP의 이전 정보를 조회합니다.
// PUT /v1/verification/tx
func (h *CodeVaspHandler) CodeGetOriginatorTransferData(
	ctx context.Context,
	req *code_vasp.CodeGetOriginatorTransferDataRequest,
) (*code_vasp.CodeGetOriginatorTransferDataResponse, error) {
	h.logger.Debug("CodeVASP 송신자 이전 정보 조회", map[string]interface{}{
		"transfer_id": req.TransferId,
		"txid":        req.Txid,
		"vout":        req.Vout,
	})

	// 1. _hint 패턴: txid 기준으로 출금 기록 조회
	withdrawRecord, err := h.codeVaspRepo.GetVaspWithdrawRecordByTxID(ctx, req.Txid)
	if err != nil {
		h.logger.Error("출금 기록 조회 실패", err, map[string]interface{}{
			"txid": req.Txid,
		})
		return originatorTransferDataErrorResp("UNKNOWN", fmt.Sprintf("DB error: %v", err), req.TransferId), nil
	}
	if withdrawRecord == nil {
		return originatorTransferDataErrorResp("NOT_FOUND_TXID", "No matching TXID found", req.TransferId), nil
	}

	// 2. _hint 패턴: payload 복호화
	// ToAddress(수신자 주소)를 사용하여 VASP Registry에서 공개키 조회
	remotePublicKey := h.getRemoteVaspPublicKey(ctx, withdrawRecord.Currency, withdrawRecord.ToAddress, withdrawRecord.Network)
	decodedPayload, err := h.codeVaspClient.DecryptPayload(req.Payload, remotePublicKey)
	if err != nil {
		h.logger.Error("payload 복호화 실패", err, nil)
		return originatorTransferDataErrorResp("UNKNOWN", fmt.Sprintf("decrypt error: %v", err), req.TransferId), nil
	}

	// 3. CodeRequest 파싱
	var codeRequest model.CodeRequest
	if err := json.Unmarshal(decodedPayload, &codeRequest); err != nil {
		return originatorTransferDataErrorResp("UNKNOWN", "payload JSON unmarshal error", req.TransferId), nil
	}

	ivms := &codeRequest.Ivms101

	// 4. _hint 패턴: Beneficiary 필수 데이터 체크
	if len(ivms.Beneficiary.BeneficiaryPersons) == 0 {
		return originatorTransferDataErrorResp("LACK_OF_INFORMATION", "No beneficiary information provided.", req.TransferId), nil
	}

	// 5. Beneficiary 이름 판별
	nameValue, _, isLegalPerson := extractBeneficiaryName(ivms.Beneficiary.BeneficiaryPersons)
	if nameValue == "" {
		return originatorTransferDataErrorResp("LACK_OF_INFORMATION", "Beneficiary name missing.", req.TransferId), nil
	}

	// 6. _hint 패턴: Beneficiary 검증 로직
	beneficiary := ivms.Beneficiary
	for _, beneficiaryPerson := range beneficiary.BeneficiaryPersons {
		var primaryName, secondaryName, primaryLocalName, secondaryLocalName string

		if beneficiaryPerson.NaturalPerson != nil {
			np := beneficiaryPerson.NaturalPerson
			if len(np.Name.NameIdentifier) > 0 {
				primaryName = np.Name.NameIdentifier[0].PrimaryIdentifier
				secondaryName = np.Name.NameIdentifier[0].SecondaryIdentifier
			}
			if len(np.Name.LocalNameIdentifier) > 0 {
				primaryLocalName = np.Name.LocalNameIdentifier[0].PrimaryIdentifier
				secondaryLocalName = np.Name.LocalNameIdentifier[0].SecondaryIdentifier
			}
		}

		if !isLegalPerson && primaryName == "" && secondaryName == "" && primaryLocalName == "" && secondaryLocalName == "" {
			return originatorTransferDataErrorResp("LACK_OF_INFORMATION", "", req.TransferId), nil
		}

	}

	// 7. _hint 패턴: Originator 생성 (Java API에서 사용자 정보 가져오기)
	userUUID, err := h.userWalletAddressRepo.GetUserUUIDByAddress(ctx, withdrawRecord.Currency, withdrawRecord.FromAddress)
	if err != nil {
		h.logger.Error("사용자 정보 조회 실패", err, map[string]interface{}{
			"from_address": withdrawRecord.FromAddress,
		})
		return originatorTransferDataErrorResp("UNKNOWN", fmt.Sprintf("GetUserUUIDByAddress error: %v", err), req.TransferId), nil
	}

	// Java Backend에서 사용자 이름 가져오기
	var koFirst, koSecond, enFirst, enSecond string
	if h.javaBackendClient != nil {
		userInfo, err := h.javaBackendClient.GetUserByUUID(ctx, userUUID)
		if err != nil {
			h.logger.Error("Java Backend 사용자 정보 조회 실패", err, map[string]interface{}{
				"user_uuid": userUUID,
			})
			return originatorTransferDataErrorResp("UNKNOWN", fmt.Sprintf("GetUserByUUID error: %v", err), req.TransferId), nil
		}

		// 한글 이름 파싱 (성, 이름)
		if userInfo.KoreanName != "" {
			// 한글 이름은 보통 2-3자 (성 1자, 이름 1-2자)
			koreanRunes := []rune(userInfo.KoreanName)
			if len(koreanRunes) >= 2 {
				koFirst = string(koreanRunes[0])
				koSecond = string(koreanRunes[1:])
			} else {
				koFirst = userInfo.KoreanName
				koSecond = ""
			}
		}

		// 영문 이름 파싱 (First, Last)
		if userInfo.EnglishName != "" {
			// 영문 이름은 "First Last" 형식 가정
			parts := strings.Fields(userInfo.EnglishName)
			if len(parts) >= 2 {
				enFirst = parts[0]
				enSecond = strings.Join(parts[1:], " ")
			} else {
				enFirst = userInfo.EnglishName
				enSecond = ""
			}
		}

		h.logger.Debug("Java Backend에서 사용자 정보 조회 성공", map[string]interface{}{
			"user_uuid":    userUUID,
			"korean_name":  userInfo.KoreanName,
			"english_name": userInfo.EnglishName,
		})
	} else {
		// Fallback: Java Backend가 없는 경우 더미 데이터 사용
		h.logger.Warn("Java Backend 클라이언트가 없어서 더미 데이터 사용", map[string]interface{}{
			"user_uuid": userUUID,
		})
		koFirst, koSecond, enFirst, enSecond = "홍", "길동", "Hong", "Gildong"
	}

	originators := createOriginator("filmountain", koFirst, koSecond, enFirst, enSecond, isLegalPerson)
	originatingVASP := createOriginatingVASP()

	// 8. _hint 패턴: payload 재생성
	ivms.Originator = model.OriginatorData{
		OriginatorPersons: originators,
		AccountNumber:     []string{withdrawRecord.FromAddress},
	}

	ivms.OriginatingVASP = model.OriginatingVASPHolder{
		OriginatingVASP: originatingVASP,
	}

	// 요청과 동일한 구조: {"ivms101": {...}}
	responsePayload := map[string]interface{}{
		"ivms101": ivms,
	}
	encryptedPayload, err := h.codeVaspClient.EncryptPayload(responsePayload, remotePublicKey)
	if err != nil {
		return originatorTransferDataErrorResp("UNKNOWN", "Failed to encrypt new payload", req.TransferId), nil
	}

	// 9. _hint 패턴: 임계값 판단
	isExceedingThreshold := "false"
	if withdrawRecord.TradePrice.Cmp(decimal.NewFromInt(10000)) == 1 {
		isExceedingThreshold = "true"
	}

	// 10. 응답 생성
	resp := &code_vasp.CodeGetOriginatorTransferDataResponse{
		Result:               "normal",
		TransferId:           req.TransferId,
		Currency:             wrapperspb.String(withdrawRecord.Currency),
		Amount:               wrapperspb.String(withdrawRecord.Amount.String()),
		HistoricalCost:       wrapperspb.String(withdrawRecord.TradePrice.String()),
		TradePrice:           wrapperspb.String(withdrawRecord.TradePrice.String()),
		TradeCurrency:        wrapperspb.String(withdrawRecord.TradeCurrency),
		IsExceedingThreshold: wrapperspb.String(isExceedingThreshold),
		Payload:              wrapperspb.String(encryptedPayload),
	}

	// Vout 변환 (string -> uint32)
	if vout, err := strconv.ParseUint(withdrawRecord.Vout, 10, 32); err == nil {
		resp.Vout = wrapperspb.UInt32(uint32(vout))
	}

	return resp, nil
}

// originatorTransferDataErrorResp는 error 응답을 생성합니다.
func originatorTransferDataErrorResp(reasonType, reasonMsg, transferId string) *code_vasp.CodeGetOriginatorTransferDataResponse {
	resp := &code_vasp.CodeGetOriginatorTransferDataResponse{
		Result:     "error",
		TransferId: transferId,
	}
	if reasonType != "" {
		resp.ReasonType = wrapperspb.String(reasonType)
	}
	if reasonMsg != "" {
		resp.ReasonMsg = wrapperspb.String(reasonMsg)
	}
	return resp
}
