package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/model"
	"new-fm-go-rpc/internal/app/repository/queue"
	"new-fm-go-rpc/internal/app/repository/transaction_records"
	"new-fm-go-rpc/proto/code_vasp"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// CodePostPreliminaryTransfer는 자산 이전 허가 요청을 처리합니다.
// POST /v1/beneficiary/transfer
func (h *CodeVaspHandler) CodePostPreliminaryTransfer(
	ctx context.Context,
	req *code_vasp.CodePostPreliminaryTransferRequest,
) (*code_vasp.CodePostPreliminaryTransferResponse, error) {
	h.logger.Info("CodeVASP 자산 이전 허가 요청", map[string]interface{}{
		"transfer_id": req.TransferId,
		"currency":    req.Currency,
		"amount":      req.Amount,
	})

	// 1. _hint 패턴: 페이로드 복호화
	// NOTE: PreliminaryTransfer도 payload를 먼저 복호화해야 주소를 알 수 있으므로,
	// Fallback 키를 사용합니다. 실제 운영에서는 VASP Entity ID 기반 조회가 필요할 수 있습니다.
	remotePublicKey := h.getRemoteVaspPublicKey(ctx, req.Currency, "", req.Network)
	decodedPayload, err := h.codeVaspClient.DecryptPayload(req.Payload, remotePublicKey)
	if err != nil {
		h.logger.Error("payload 복호화 실패", err, map[string]interface{}{
			"payload_length": len(req.Payload),
		})
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("code cipher decrypt error: %v", err), req.TransferId, ""), nil
	}

	h.logger.Info("복호화된 payload", map[string]interface{}{
		"payload": string(decodedPayload),
	})

	// 2. 에러 응답 체크
	var errResp model.ErrorResponse
	_ = json.Unmarshal(decodedPayload, &errResp)

	// 3. CodeRequest 파싱
	var codeRequest model.CodeRequest
	if err := json.Unmarshal(decodedPayload, &codeRequest); err != nil {
		h.logger.Error("CodeRequest 파싱 실패", err, map[string]interface{}{
			"payload": string(decodedPayload),
		})
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("JSON unmarshal error: %v", err), req.TransferId, ""), nil
	}

	ivms := &codeRequest.Ivms101
	h.logger.Info("파싱된 IVMS 데이터", map[string]interface{}{
		"originator_persons_count":  len(ivms.Originator.OriginatorPersons),
		"beneficiary_persons_count": len(ivms.Beneficiary.BeneficiaryPersons),
		"originator_account_count":  len(ivms.Originator.AccountNumber),
		"beneficiary_account_count": len(ivms.Beneficiary.AccountNumber),
	})

	// 4. _hint 패턴: BeneficiaryVASP 정보 추가
	ivms.BeneficiaryVASP = model.BeneficiaryVASPHolder{
		BeneficiaryVASP: model.LegalPersonHolder{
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
		},
	}

	// 5. 응답 페이로드 암호화
	// 요청과 동일한 구조: {"ivms101": {...}}
	responsePayload := map[string]interface{}{
		"ivms101": ivms,
	}
	encryptedPayload, err := h.codeVaspClient.EncryptPayload(responsePayload, remotePublicKey)
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("code cipher encrypt error: %v", err), req.TransferId, ""), nil
	}

	// 디버깅: 암호화된 payload를 다시 복호화해서 확인
	if testDecrypted, err := h.codeVaspClient.DecryptPayload(encryptedPayload, remotePublicKey); err == nil {
		h.logger.Info("암호화 테스트 - 복호화 성공", map[string]interface{}{
			"decrypted_payload": string(testDecrypted),
		})
	}

	h.logger.Info("암호화된 응답 페이로드", map[string]interface{}{
		"payload_length": len(encryptedPayload),
		"payload_sample": encryptedPayload[:min(100, len(encryptedPayload))],
	})

	// 6. _hint 패턴: amount와 tradePrice가 0인지 확인
	if req.Amount == "0" && req.TradePrice == "0" {
		return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
	}

	// 7. 심볼 확인
	currency := req.Currency
	isSupported, err := h.supportedAssetsRepo.CheckSupportedAsset(ctx, currency)
	if err != nil {
		h.logger.Error("CheckSupportedAsset 실패", err, map[string]interface{}{
			"currency": currency,
		})
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("CheckSupportedAsset error: %v", err), req.TransferId, encryptedPayload), nil
	}
	if !isSupported {
		h.logger.Warn("지원하지 않는 심볼", map[string]interface{}{
			"currency": currency,
		})
		return preliminaryTransferInvalidResp("NOT_SUPPORTED_SYMBOL", "", req.TransferId, encryptedPayload), nil
	}

	// 8. _hint 패턴: Originator 정보 검증
	originator := ivms.Originator
	if len(originator.OriginatorPersons) == 0 {
		h.logger.Warn("Originator persons 없음", nil)
		return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
	}
	for idx, originatorPerson := range originator.OriginatorPersons {
		if originatorPerson.NaturalPerson == nil {
			h.logger.Warn("Originator NaturalPerson nil", map[string]interface{}{
				"index": idx,
			})
			return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
		}
		if originatorPerson.NaturalPerson.Name == nil {
			h.logger.Warn("Originator Name nil", map[string]interface{}{
				"index": idx,
			})
			return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
		}
		var primaryName, secondaryName, primaryLocalName, secondaryLocalName string
		if len(originatorPerson.NaturalPerson.Name.NameIdentifier) > 0 {
			primaryName = originatorPerson.NaturalPerson.Name.NameIdentifier[0].PrimaryIdentifier
			secondaryName = originatorPerson.NaturalPerson.Name.NameIdentifier[0].SecondaryIdentifier
		}
		if len(originatorPerson.NaturalPerson.Name.LocalNameIdentifier) > 0 {
			primaryLocalName = originatorPerson.NaturalPerson.Name.LocalNameIdentifier[0].PrimaryIdentifier
			secondaryLocalName = originatorPerson.NaturalPerson.Name.LocalNameIdentifier[0].SecondaryIdentifier
		}
		h.logger.Debug("Originator 이름 정보", map[string]interface{}{
			"index":               idx,
			"primaryName":         primaryName,
			"secondaryName":       secondaryName,
			"primaryLocalName":    primaryLocalName,
			"secondaryLocalName":  secondaryLocalName,
		})
		if primaryName == "" && secondaryName == "" && primaryLocalName == "" && secondaryLocalName == "" {
			h.logger.Warn("Originator 이름 정보 모두 비어있음", map[string]interface{}{
				"index": idx,
			})
			return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
		}
	}

	// 9. _hint 패턴: Beneficiary 정보 검증
	beneficiary := ivms.Beneficiary
	if len(beneficiary.BeneficiaryPersons) == 0 {
		return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
	}
	for _, beneficiaryPerson := range beneficiary.BeneficiaryPersons {
		if beneficiaryPerson.NaturalPerson == nil {
			continue
		}
		var primaryName, secondaryName, primaryLocalName, secondaryLocalName string
		if len(beneficiaryPerson.NaturalPerson.Name.NameIdentifier) > 0 {
			primaryName = beneficiaryPerson.NaturalPerson.Name.NameIdentifier[0].PrimaryIdentifier
			secondaryName = beneficiaryPerson.NaturalPerson.Name.NameIdentifier[0].SecondaryIdentifier
		}
		if len(beneficiaryPerson.NaturalPerson.Name.LocalNameIdentifier) > 0 {
			primaryLocalName = beneficiaryPerson.NaturalPerson.Name.LocalNameIdentifier[0].PrimaryIdentifier
			secondaryLocalName = beneficiaryPerson.NaturalPerson.Name.LocalNameIdentifier[0].SecondaryIdentifier
		}
		if primaryName == "" && secondaryName == "" && primaryLocalName == "" && secondaryLocalName == "" {
			return preliminaryTransferInvalidResp("LACK_OF_INFORMATION", "", req.TransferId, encryptedPayload), nil
		}

		// Java 백엔드 API로 이름 검증
		if h.javaBackendClient != nil {
			// 한글 이름 조합 (성 + 이름)
			koreanName := primaryLocalName + secondaryLocalName
			// 영문 이름 조합 (이름 + 성)
			englishName := secondaryName + " " + primaryName

			checkResp, err := h.javaBackendClient.CheckUser(ctx, koreanName, englishName)
			if err != nil {
				h.logger.Error("Java Backend 이름 검증 실패 (Beneficiary)", err, map[string]interface{}{
					"transfer_id": req.TransferId,
				})
				// 이름 검증 실패는 경고만 하고 진행 (optional 검증)
				h.logger.Warn("이름 검증 실패, 계속 진행", map[string]interface{}{
					"error": err.Error(),
				})
			} else if !checkResp.Success {
				h.logger.Warn("이름 불일치 (Beneficiary)", map[string]interface{}{
					"transfer_id": req.TransferId,
					"message":     checkResp.Message,
				})
				return preliminaryTransferInvalidResp("NAME_MISMATCH", checkResp.Message, req.TransferId, encryptedPayload), nil
			} else {
				h.logger.Info("이름 검증 성공 (Beneficiary)", map[string]interface{}{
					"transfer_id": req.TransferId,
					"user_id":     checkResp.UserID,
				})
			}
		}
	}

	// 10. DB에 자산 이전 정보 저장
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}
	tradePrice, err := decimal.NewFromString(req.TradePrice)
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}

	// network 조회
	network, err := h.supportedAssetsRepo.GetNetworkByCurrency(ctx, req.Currency)
	if err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("GetNetworkByCurrency error: %v", err), req.TransferId, encryptedPayload), nil
	}
	// req.Network가 명시되어 있으면 우선 사용
	if req.Network != "" {
		network = req.Network
	}

	originatingVaspName := ""
	if len(ivms.OriginatingVASP.OriginatingVASP.LegalPerson.Name.NameIdentifier) > 0 {
		originatingVaspName = ivms.OriginatingVASP.OriginatingVASP.LegalPerson.Name.NameIdentifier[0].LegalPersonName
	}

	fromAddress := ""
	if len(ivms.Originator.AccountNumber) > 0 {
		fromAddress = ivms.Originator.AccountNumber[0]
	}

	toAddress := ""
	if len(ivms.Beneficiary.AccountNumber) > 0 {
		toAddress = ivms.Beneficiary.AccountNumber[0]
	}

	vaspDepositRecord := &model.VaspDepositRecord{
		TransferID:         req.TransferId,
		OriginatingVASP:    originatingVaspName,
		Network:            network,
		Currency:           req.Currency,
		FromAddress:        fromAddress,
		ToAddress:          toAddress,
		Amount:             amount,
		TradeCurrency:      req.TradeCurrency,
		TradePrice:         tradePrice,
		VerificationStatus: "verified",
		TransferStatus:     "verified",
	}

	if err := h.codeVaspRepo.UpsertVaspDepositRecord(ctx, vaspDepositRecord); err != nil {
		return preliminaryTransferInvalidResp("UNKNOWN", fmt.Sprintf("%v", err), req.TransferId, encryptedPayload), nil
	}

	resp := &code_vasp.CodePostPreliminaryTransferResponse{
		Result:     "verified",
		TransferId: req.TransferId,
		Payload:    encryptedPayload,
	}

	// 디버깅: 응답을 JSON으로 직렬화해서 로그에 출력
	if jsonBytes, err := json.Marshal(map[string]interface{}{
		"result":     resp.Result,
		"transferId": resp.TransferId,
		"payload":    resp.Payload,
	}); err == nil {
		h.logger.Info("JSON 직렬화된 응답", map[string]interface{}{
			"json": string(jsonBytes),
		})
	}

	h.logger.Info("최종 응답 생성", map[string]interface{}{
		"result":           "verified",
		"transfer_id":      req.TransferId,
		"payload_length":   len(encryptedPayload),
		"resp_payload_len": len(resp.Payload),
		"payload_first_50": encryptedPayload[:min(50, len(encryptedPayload))],
	})

	return resp, nil
}

// preliminaryTransferInvalidResp는 invalid 응답을 생성합니다.
func preliminaryTransferInvalidResp(reasonType, reasonMsg, transferId, payload string) *code_vasp.CodePostPreliminaryTransferResponse {
	resp := &code_vasp.CodePostPreliminaryTransferResponse{
		Result:     "invalid",
		TransferId: transferId,
		Payload:    payload,
	}
	if reasonType != "" {
		resp.ReasonType = wrapperspb.String(reasonType)
	}
	if reasonMsg != "" {
		resp.ReasonMsg = wrapperspb.String(reasonMsg)
	}
	return resp
}

// CodePostOnChainTransfer는 온체인 전송을 알립니다.
// POST /v1/beneficiary/transfer/txid
func (h *CodeVaspHandler) CodePostOnChainTransfer(
	ctx context.Context,
	req *code_vasp.CodePostOnChainTransferRequest,
) (*code_vasp.CodePostOnChainTransferResponse, error) {
	h.logger.Info("CodeVASP 온체인 전송 알림", map[string]interface{}{
		"transfer_id": req.TransferId,
		"txid":        req.Txid,
		"vout":        req.Vout,
	})

	// _hint 패턴: 트랜잭션 시작
	tx, err := h.db.Begin()
	if err != nil {
		h.logger.Error("트랜잭션 시작 실패", err, nil)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}
	defer tx.Rollback()

	// 1. _hint 패턴: transfer_id로 자산 이전 정보 찾기
	vaspDepositRecord, err := h.codeVaspRepo.GetVaspDepositRecordByTransferID(ctx, req.TransferId)
	if err != nil {
		h.logger.Error("입금 기록 조회 실패", err, map[string]interface{}{
			"transfer_id": req.TransferId,
		})
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}
	if vaspDepositRecord == nil {
		h.logger.Warn("입금 기록을 찾을 수 없음", map[string]interface{}{
			"transfer_id": req.TransferId,
		})
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN_TRANSFER_ID"), nil
	}

	// 2. _hint 패턴: txid 상태에 따라 처리
	switch vaspDepositRecord.TxID {
	case "":
		// 새로 추가하는 경우 - 온체인 검증 후 업데이트
		vaspDepositRecord.TransferStatus = "pending"
		vaspDepositRecord.TxID = req.Txid

		// 2-1. 온체인 트랜잭션 검증 (흐름도의 "이체 확인 검증" 단계)
		if err := h.verifyOnChainTransaction(
			ctx,
			vaspDepositRecord.Network,
			req.Txid,
			vaspDepositRecord.FromAddress,
			vaspDepositRecord.ToAddress,
			vaspDepositRecord.Amount,
		); err != nil {
			h.logger.Error("온체인 트랜잭션 검증 실패", err, map[string]interface{}{
				"transfer_id": req.TransferId,
				"txid":        req.Txid,
			})
			return onchainTransferInvalidResp(req.TransferId, "ONCHAIN_VERIFICATION_FAILED"), nil
		}

		// 2-2. 검증 통과 후 DB 업데이트
		if err := h.codeVaspRepo.UpsertVaspDepositRecordTx(ctx, tx, vaspDepositRecord); err != nil {
			h.logger.Error("입금 기록 업데이트 실패", err, map[string]interface{}{
				"transfer_id": req.TransferId,
			})
			return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
		}
	case req.Txid:
		// 중복 요청시 정상 종료
		return &code_vasp.CodePostOnChainTransferResponse{
			TransferId: req.TransferId,
			Result:     "normal",
		}, nil
	default:
		// txid 변경 요청시 에러 처리
		h.logger.Warn("txid가 이미 존재함", map[string]interface{}{
			"transfer_id":   req.TransferId,
			"existing_txid": vaspDepositRecord.TxID,
			"new_txid":      req.Txid,
		})
		return onchainTransferInvalidResp(req.TransferId, "TXID_ALREADY_EXISTS"), nil
	}

	// 3. _hint 패턴: company fee 조회
	companyFee, err := h.companyFeeRepo.GetByCurrency(ctx, vaspDepositRecord.Currency)
	if err != nil || companyFee == nil {
		h.logger.Error("회사 수수료 조회 실패", err, map[string]interface{}{
			"currency": vaspDepositRecord.Currency,
		})
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 4. _hint 패턴: 유저 주소 정보 조회
	userUUID, err := h.userWalletAddressRepo.GetUserUUIDByAddress(ctx, vaspDepositRecord.Currency, vaspDepositRecord.ToAddress)
	if err != nil {
		h.logger.Error("유저 지갑 주소 조회 실패", err, map[string]interface{}{
			"to_address": vaspDepositRecord.ToAddress,
		})
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 5. _hint 패턴: transaction record 저장
	txUUID := uuid.New().String()
	now := time.Now()

	transactionRecord := &model.TransactionRecord{
		TxUUID:    txUUID,
		UserUUID:  userUUID,
		CreatedAt: now,
		TxHash:    req.Txid,
		Type:      "deposit",
		Amount:    vaspDepositRecord.Amount,
		Status:    "pending",
	}

	if err := transaction_records.InsertTransactionRecord(ctx, tx, vaspDepositRecord.Network, vaspDepositRecord.Currency, transactionRecord); err != nil {
		h.logger.Error("transaction record 삽입 실패", err, nil)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 6. _hint 패턴: deposit transaction record 저장
	depositTransactionRecord := &model.DepositTransactionRecord{
		TxUUID:          txUUID,
		CreatedAt:       now,
		TransferID:      req.TransferId,
		FromAddress:     vaspDepositRecord.FromAddress,
		ToAddress:       vaspDepositRecord.ToAddress,
		RequestedAmount: vaspDepositRecord.Amount,
		ExecutedAmount:  vaspDepositRecord.Amount.Sub(companyFee.CurrentDepositFee),
		CompanyFee:      companyFee.CurrentDepositFee,
		TxFee:           decimal.NewFromInt(0),
		TradePrice:      vaspDepositRecord.TradePrice,
	}

	if err := transaction_records.InsertDepositTransactionRecord(ctx, tx, vaspDepositRecord.Network, vaspDepositRecord.Currency, depositTransactionRecord); err != nil {
		h.logger.Error("deposit transaction record 삽입 실패", err, nil)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 7. _hint 패턴: supported asset 조회
	supportedAsset, err := h.supportedAssetsRepo.GetSupportedAsset(ctx, vaspDepositRecord.Network, vaspDepositRecord.Currency)
	if err != nil {
		h.logger.Error("지원 자산 조회 실패", err, map[string]interface{}{
			"network":  vaspDepositRecord.Network,
			"currency": vaspDepositRecord.Currency,
		})
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 8. _hint 패턴: UserPoolDepositTransaction 메시지 생성
	txMessage, err := h.userPoolDeposit(ctx, userUUID, vaspDepositRecord.Network, vaspDepositRecord.Currency, vaspDepositRecord.Amount.Shift(int32(supportedAsset.Decimals)).String())
	if err != nil {
		h.logger.Error("입금 트랜잭션 메시지 생성 실패", err, nil)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 9. _hint 패턴: syncer task 생성
	txVariables := map[string]interface{}{
		"transferId": req.TransferId,
		"txUuid":     txUUID,
		"network":    vaspDepositRecord.Network,
		"currency":   vaspDepositRecord.Currency,
		"tradePrice": vaspDepositRecord.TradePrice,
	}
	txVariablesJSON, err := json.Marshal(txVariables)
	if err != nil {
		h.logger.Error("txVariables JSON 마샬링 실패", err, nil)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// LP Pool Deposit = 0 (from _hint queue_models: LpPoolDeposit TxType = iota)
	if err := queue.InsertSyncerTask(ctx, tx, 0, vaspDepositRecord.Network, vaspDepositRecord.Currency, txUUID, txMessage, string(txVariablesJSON)); err != nil {
		h.logger.Error("syncer task 삽입 실패", err, nil)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 10. _hint 패턴: 트랜잭션 커밋
	if err := tx.Commit(); err != nil {
		h.logger.Error("트랜잭션 커밋 실패", err, nil)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	h.logger.Info("온체인 전송 확인 완료", map[string]interface{}{
		"transfer_id": req.TransferId,
		"txid":        req.Txid,
		"tx_uuid":     txUUID,
	})

	resp := &code_vasp.CodePostOnChainTransferResponse{
		TransferId: req.TransferId,
		Result:     "normal",
	}

	h.logger.Info("온체인 전송 응답 반환", map[string]interface{}{
		"transfer_id": resp.TransferId,
		"result":      resp.Result,
		"reason_type": resp.ReasonType,
	})

	return resp, nil
}

// onchainTransferInvalidResp는 onchain transfer 에러 응답을 생성합니다.
func onchainTransferInvalidResp(transferId, reasonType string) *code_vasp.CodePostOnChainTransferResponse {
	return &code_vasp.CodePostOnChainTransferResponse{
		TransferId: transferId,
		Result:     "error",
		ReasonType: wrapperspb.String(reasonType),
	}
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Helper function for transaction management
func (h *CodeVaspHandler) beginTx() (*sql.Tx, error) {
	return h.db.Begin()
}
