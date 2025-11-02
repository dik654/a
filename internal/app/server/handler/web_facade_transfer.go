package handler

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/proto/web_facade"
)

// CodePostOnChainTransfer는 온체인 전송을 처리합니다.
func (h *WebFacadeHandler) CodePostOnChainTransfer(
	ctx context.Context,
	req *web_facade.CodePostOnChainTransferRequest,
) (*web_facade.CodePostOnChainTransferResponse, error) {
	h.logger.Info("온체인 전송 요청 처리", map[string]interface{}{
		"user_uuid":      req.UserUuid,
		"from_address":   req.FromAddress,
		"to_address":     req.ToAddress,
		"amount":         req.Amount,
		"network":        req.Network,
		"transaction_id": req.TransactionId,
		"tx_hash":        req.TxHash,
		"block_number":   req.BlockNumber,
		"status":         req.Status,
	})

	// 트랜잭션 ID 검증
	if req.TransactionId == "" {
		return &web_facade.CodePostOnChainTransferResponse{
			Success:       false,
			Message:       "transaction_id는 필수입니다",
			TransactionId: "",
			Status:        "",
		}, fmt.Errorf("transaction_id 필드가 누락되었습니다")
	}

	// currency는 network와 동일하게 사용 (예: FIL_FIL, ETH_ETH)
	currency := req.Network

	// 트랜잭션 기록 조회
	record, err := h.transactionRepository.GetByTxUUID(ctx, req.Network, currency, req.TransactionId)
	if err != nil {
		h.logger.Error("트랜잭션 기록 조회 실패", err, map[string]interface{}{
			"transaction_id": req.TransactionId,
		})
		return &web_facade.CodePostOnChainTransferResponse{
			Success:       false,
			Message:       "트랜잭션 기록 조회 실패",
			TransactionId: req.TransactionId,
			Status:        "",
		}, fmt.Errorf("트랜잭션 기록 조회 실패: %w", err)
	}

	if record == nil {
		return &web_facade.CodePostOnChainTransferResponse{
			Success:       false,
			Message:       "트랜잭션 기록을 찾을 수 없습니다",
			TransactionId: req.TransactionId,
			Status:        "",
		}, fmt.Errorf("트랜잭션 기록을 찾을 수 없습니다: transaction_id=%s", req.TransactionId)
	}

	// 트랜잭션 기록 업데이트
	record.TxHash = req.TxHash
	if req.Status != "" {
		record.Status = req.Status
	}
	reason := fmt.Sprintf("tx_hash: %s, block_number: %d", req.TxHash, req.BlockNumber)
	record.Reason = &reason

	err = h.transactionRepository.Update(ctx, req.Network, currency, record)
	if err != nil {
		h.logger.Error("트랜잭션 기록 업데이트 실패", err, map[string]interface{}{
			"transaction_id": req.TransactionId,
		})
		return &web_facade.CodePostOnChainTransferResponse{
			Success:       false,
			Message:       "트랜잭션 기록 업데이트 실패",
			TransactionId: req.TransactionId,
			Status:        "",
		}, fmt.Errorf("트랜잭션 기록 업데이트 실패: %w", err)
	}

	// 출금 트랜잭션 기록도 업데이트 (출금 타입인 경우)
	// Note: record.Type는 현재 테이블 구조에 있지만, withdrawRecord는 다른 테이블에 저장됨
	if record.Type == "withdraw" {
		withdrawRecord, err := h.withdrawRepository.GetByTxUUID(ctx, req.Network, currency, req.TransactionId)
		if err == nil && withdrawRecord != nil {
			// confirmed 상태로 업데이트
			now := time.Now()
			withdrawRecord.ConfirmedAt = &now
			withdrawRecord.ConfirmedTxHash = &req.TxHash
			reason := fmt.Sprintf("tx_hash: %s, block_number: %d", req.TxHash, req.BlockNumber)
			withdrawRecord.ConfirmedTxReason = &reason
			err = h.withdrawRepository.Update(ctx, req.Network, currency, withdrawRecord)
			if err != nil {
				h.logger.Error("출금 트랜잭션 기록 업데이트 실패", err, map[string]interface{}{
					"transaction_id": req.TransactionId,
				})
			}
		}
	}

	h.logger.Info("온체인 전송 처리 완료", map[string]interface{}{
		"transaction_id": req.TransactionId,
		"tx_hash":        req.TxHash,
		"status":         req.Status,
	})

	return &web_facade.CodePostOnChainTransferResponse{
		Success:       true,
		Message:       "온체인 전송이 성공적으로 처리되었습니다",
		TransactionId: req.TransactionId,
		Status:        record.Status,
	}, nil
}

// PostUserWithdrawRequest는 사용자 출금 요청을 처리합니다.
func (h *WebFacadeHandler) PostUserWithdrawRequest(
	ctx context.Context,
	req *web_facade.PostUserWithdrawRequestRequest,
) (*web_facade.PostUserWithdrawRequestResponse, error) {
	h.logger.Info("사용자 출금 요청 처리", map[string]interface{}{
		"user_uuid":           req.UserUuid,
		"from_address":        req.FromAddress,
		"to_address":          req.ToAddress,
		"withdraw_address":    req.WithdrawAddress,
		"amount":              req.Amount,
		"network":             req.Network,
		"currency":            req.Currency,
		"token_price_at_time": req.TokenPriceAtTime,
	})

	// 필수 필드 검증
	if req.Currency == "" {
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "currency는 필수입니다",
			Result:     "invalid",
			ReasonType: "MISSING_FIELD",
			ReasonMsg:  "currency 필드가 누락되었습니다",
		}, fmt.Errorf("currency 필드가 누락되었습니다")
	}

	if req.WithdrawAddress == "" {
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "withdraw_address는 필수입니다",
			Result:     "invalid",
			ReasonType: "MISSING_FIELD",
			ReasonMsg:  "withdraw_address 필드가 누락되었습니다",
		}, fmt.Errorf("withdraw_address 필드가 누락되었습니다")
	}

	if req.TokenPriceAtTime == "" {
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "token_price_at_time은 필수입니다",
			Result:     "invalid",
			ReasonType: "MISSING_FIELD",
			ReasonMsg:  "token_price_at_time 필드가 누락되었습니다",
		}, fmt.Errorf("token_price_at_time 필드가 누락되었습니다")
	}

	now := time.Now()
	txUUID := uuid.New().String()
	transferID := uuid.New().String()

	// Amount를 decimal로 변환
	requestedAmount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		h.logger.Error("amount 파싱 실패", err, map[string]interface{}{
			"amount": req.Amount,
		})
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "amount 파싱 실패",
			Result:     "invalid",
			ReasonType: "INVALID_FIELD",
			ReasonMsg:  "amount 필드 형식이 올바르지 않습니다",
		}, fmt.Errorf("amount 파싱 실패: %w", err)
	}

	// TokenPriceAtTime을 decimal로 변환하여 검증
	_, err = decimal.NewFromString(req.TokenPriceAtTime)
	if err != nil {
		h.logger.Error("token_price_at_time 파싱 실패", err, map[string]interface{}{
			"token_price_at_time": req.TokenPriceAtTime,
		})
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "token_price_at_time 파싱 실패",
			Result:     "invalid",
			ReasonType: "INVALID_FIELD",
			ReasonMsg:  "token_price_at_time 필드 형식이 올바르지 않습니다",
		}, fmt.Errorf("token_price_at_time 파싱 실패: %w", err)
	}

	// CompanyMsigInfo 조회
	companyMsigInfo, err := h.companyMsigRepository.GetByNetwork(ctx, req.Network)
	if err != nil {
		h.logger.Error("회사 멀티시그 정보 조회 실패", err, map[string]interface{}{
			"network": req.Network,
		})
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "회사 멀티시그 정보 조회 실패",
			Result:     "invalid",
			ReasonType: "DB_ERROR",
			ReasonMsg:  "회사 멀티시그 정보 조회 중 오류가 발생했습니다",
		}, fmt.Errorf("회사 멀티시그 정보 조회 실패: %w", err)
	}

	if companyMsigInfo == nil {
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "회사 멀티시그 정보를 찾을 수 없습니다",
			Result:     "invalid",
			ReasonType: "NOT_FOUND",
			ReasonMsg:  "해당 네트워크의 회사 멀티시그 정보가 없습니다",
		}, fmt.Errorf("회사 멀티시그 정보를 찾을 수 없습니다: network=%s", req.Network)
	}

	// CodeVASP 주소 검증 및 자산 이전 허가 요청
	var remotePublicKey string
	var beneficiaryVaspEntityId string

	if h.codeVaspService != nil {
		// 1. LookupVasp: 상대방 VASP 정보 조회 (공개키 획득)
		lookupResp, err := h.codeVaspService.LookupVasp(ctx, req.Currency, req.WithdrawAddress, req.Network)
		if err != nil {
			h.logger.Warn("VASP 조회 실패 (계속 진행)", map[string]interface{}{
				"currency": req.Currency,
				"address":  req.WithdrawAddress,
				"error":    err.Error(),
			})
			// VASP 조회 실패 시에도 계속 진행 (remotePublicKey 없이 진행)
			remotePublicKey = ""
		} else {
			if lookupResp.Result == "valid" {
				remotePublicKey = lookupResp.BeneficiaryVaspPubKey
				beneficiaryVaspEntityId = lookupResp.BeneficiaryVaspEntityId
				h.logger.Info("VASP 조회 성공", map[string]interface{}{
					"beneficiary_vasp_entity_id": beneficiaryVaspEntityId,
					"has_public_key":             remotePublicKey != "",
				})
			} else {
				h.logger.Warn("VASP 조회 결과 invalid (계속 진행)", map[string]interface{}{
					"result":      lookupResp.Result,
					"reason_type": lookupResp.ReasonType,
					"reason_msg":  lookupResp.ReasonMsg,
				})
			}
		}

		// 2. 주소 검증
		verifyAddressResp, err := h.codeVaspService.RequestVerifyAddress(ctx, req.Currency, req.WithdrawAddress, remotePublicKey)
		if err != nil {
			h.logger.Error("주소 검증 요청 실패", err, map[string]interface{}{
				"currency": req.Currency,
				"address":  req.WithdrawAddress,
			})
			return &web_facade.PostUserWithdrawRequestResponse{
				Success:    false,
				Message:    "주소 검증 요청 실패",
				Result:     "invalid",
				ReasonType: "VERIFY_ERROR",
				ReasonMsg:  "주소 검증 중 오류가 발생했습니다",
			}, fmt.Errorf("주소 검증 요청 실패: %w", err)
		}

		if verifyAddressResp.Result == "invalid" {
			return &web_facade.PostUserWithdrawRequestResponse{
				Success:    false,
				Message:    "주소 검증 실패",
				Result:     "invalid",
				ReasonType: verifyAddressResp.ReasonType,
				ReasonMsg:  verifyAddressResp.ReasonMsg,
			}, nil
		}

		// 3. IVMS101 페이로드 생성
		ivmsPayload := h.buildIVMS101Payload(req.UserUuid, companyMsigInfo.ColdMsigAddress, req.WithdrawAddress)

		// 4. CodeVASP 자산 이전 허가 요청
		preliminaryTransferResp, err := h.codeVaspService.RequestPreliminaryTransfer(
			ctx, transferID, req.Network, req.Currency, req.WithdrawAddress, req.Amount, req.TokenPriceAtTime,
			remotePublicKey, // VASP 조회로 획득한 공개키
			ivmsPayload,     // 생성된 IVMS101 페이로드
		)
		if err != nil {
			h.logger.Error("자산 이전 허가 요청 실패", err, map[string]interface{}{
				"transfer_id": transferID,
				"network":     req.Network,
				"currency":    req.Currency,
			})
			return &web_facade.PostUserWithdrawRequestResponse{
				Success:    false,
				Message:    "자산 이전 허가 요청 실패",
				Result:     "invalid",
				ReasonType: "TRANSFER_ERROR",
				ReasonMsg:  "자산 이전 허가 요청 중 오류가 발생했습니다",
			}, fmt.Errorf("자산 이전 허가 요청 실패: %w", err)
		}

		if preliminaryTransferResp.Result == "invalid" {
			return &web_facade.PostUserWithdrawRequestResponse{
				Success:    false,
				Message:    "자산 이전 허가 실패",
				Result:     "invalid",
				ReasonType: preliminaryTransferResp.ReasonType,
				ReasonMsg:  preliminaryTransferResp.ReasonMsg,
			}, nil
		}
	}

	// DB 트랜잭션 시작
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		h.logger.Error("트랜잭션 시작 실패", err, nil)
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "트랜잭션 시작 실패",
			Result:     "invalid",
			ReasonType: "DB_ERROR",
			ReasonMsg:  "트랜잭션 시작 중 오류가 발생했습니다",
		}, fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}

	// 트랜잭션 롤백을 위한 defer
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				h.logger.Error("트랜잭션 롤백 실패", rollbackErr, nil)
			}
		}
	}()

	// currency는 network와 동일하게 사용 (예: FIL_FIL, ETH_ETH)
	currency := req.Network

	// TransactionRecord 삽입
	transactionRecord := &repository.TransactionRecord{
		TxUUID:    txUUID,
		UserUUID:  req.UserUuid,
		Type:      "withdraw",
		Status:    "verified",
		TxHash:    "", // 나중에 업데이트됨
		Amount:    req.Amount,
		CreatedAt: now,
	}
	reason := fmt.Sprintf("withdraw from %s to %s", companyMsigInfo.HotMsigAddress, req.WithdrawAddress)
	transactionRecord.Reason = &reason

	// Repository를 사용하되 트랜잭션 내에서 실행되도록 해야 함
	// 하지만 Repository는 단일 DB 연결을 사용하므로, 여기서는 직접 SQL 실행
	tableName := repository.BuildTableName(req.Network, currency, "transaction_records")
	query := fmt.Sprintf(`
		INSERT INTO %s
		(tx_uuid, user_uuid, type, status, reason, tx_hash, amount, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)
	_, err = tx.ExecContext(ctx, query,
		transactionRecord.TxUUID,
		transactionRecord.UserUUID,
		transactionRecord.Type,
		transactionRecord.Status,
		transactionRecord.Reason,
		transactionRecord.TxHash,
		transactionRecord.Amount,
		transactionRecord.CreatedAt,
	)
	if err != nil {
		h.logger.Error("트랜잭션 기록 삽입 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "트랜잭션 기록 삽입 실패",
			Result:     "invalid",
			ReasonType: "DB_ERROR",
			ReasonMsg:  "트랜잭션 기록 삽입 중 오류가 발생했습니다",
		}, fmt.Errorf("트랜잭션 기록 삽입 실패: %w", err)
	}

	// CompanyFeeInfo 조회
	companyFeeInfo, err := h.companyFeeRepository.GetByCurrency(ctx, req.Currency)
	if err != nil {
		h.logger.Error("회사 수수료 정보 조회 실패", err, map[string]interface{}{
			"currency": req.Currency,
		})
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "회사 수수료 정보 조회 실패",
			Result:     "invalid",
			ReasonType: "DB_ERROR",
			ReasonMsg:  "회사 수수료 정보 조회 중 오류가 발생했습니다",
		}, fmt.Errorf("회사 수수료 정보 조회 실패: %w", err)
	}

	if companyFeeInfo == nil {
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "회사 수수료 정보를 찾을 수 없습니다",
			Result:     "invalid",
			ReasonType: "NOT_FOUND",
			ReasonMsg:  "해당 통화의 회사 수수료 정보가 없습니다",
		}, fmt.Errorf("회사 수수료 정보를 찾을 수 없습니다: currency=%s", req.Currency)
	}

	// WithdrawTransactionRecord 삽입
	executedAmount := requestedAmount.Sub(companyFeeInfo.CurrentWithdrawFee)
	withdrawRecord := &repository.WithdrawTransactionRecord{
		TxUUID:          txUUID,
		CreatedAt:       now,
		TransferID:      txUUID, // tx_uuid를 transfer_id로 사용
		FromAddress:     companyMsigInfo.HotMsigAddress,
		ToAddress:       req.WithdrawAddress,
		RequestedAmount: requestedAmount.String(),
		ExecutedAmount:  executedAmount.String(),
		CompanyFee:      companyFeeInfo.CurrentWithdrawFee.String(),
		TxFee:           "0", // 초기값, 나중에 업데이트
	}

	// Repository를 사용하되 트랜잭션 내에서 실행되도록 해야 함
	// 하지만 Repository는 단일 DB 연결을 사용하므로, 여기서는 직접 SQL 실행
	tableName = repository.BuildTableName(req.Network, currency, "withdraw_transaction_records")
	query = fmt.Sprintf(`
		INSERT INTO %s
		(tx_uuid, created_at, transfer_id, from_address, to_address,
		 requested_amount, executed_amount, company_fee, tx_fee)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)
	_, err = tx.ExecContext(ctx, query,
		withdrawRecord.TxUUID,
		withdrawRecord.CreatedAt,
		withdrawRecord.TransferID,
		withdrawRecord.FromAddress,
		withdrawRecord.ToAddress,
		withdrawRecord.RequestedAmount,
		withdrawRecord.ExecutedAmount,
		withdrawRecord.CompanyFee,
		withdrawRecord.TxFee,
	)
	if err != nil {
		h.logger.Error("출금 트랜잭션 기록 삽입 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "출금 트랜잭션 기록 삽입 실패",
			Result:     "invalid",
			ReasonType: "DB_ERROR",
			ReasonMsg:  "출금 트랜잭션 기록 삽입 중 오류가 발생했습니다",
		}, fmt.Errorf("출금 트랜잭션 기록 삽입 실패: %w", err)
	}

	// MsigTransactionQueue 삽입
	msigQueue := &repository.MsigTransactionQueue{
		TxUUID:                    txUUID,
		UserUUID:                  req.UserUuid,
		TransferID:                txUUID, // tx_uuid를 transfer_id로 사용
		CreatedAt:                 now,
		Network:                   req.Network,
		Currency:                  currency,
		TxType:                    "withdraw",
		OppositeVasp:              "", // CodeVASP에서 받아와야 할 수도 있음
		TxID:                      txUUID,
		FromAddress:               companyMsigInfo.HotMsigAddress,
		ToAddress:                 req.WithdrawAddress,
		RequestedAmount:           req.Amount,
		TradePrice:                req.TokenPriceAtTime,
		ApprovalStatus:            "pending", // 초기 상태
		HighValueWithdrawalReason: "",
	}

	// Repository를 사용하되 트랜잭션 내에서 실행되도록 해야 함
	// 하지만 Repository는 단일 DB 연결을 사용하므로, 여기서는 직접 SQL 실행
	// msig_transaction_queue는 단일 테이블 (네트워크/통화별 분리 없음)
	query = `
		INSERT INTO msig_transaction_queue
		(tx_uuid, user_uuid, transfer_id, created_at, network, currency,
		 tx_type, opposite_vasp, tx_id, from_address, to_address,
		 requested_amount, trade_price, approval_status, high_value_withdrawal_reason)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err = tx.ExecContext(ctx, query,
		msigQueue.TxUUID,
		msigQueue.UserUUID,
		msigQueue.TransferID,
		msigQueue.CreatedAt,
		msigQueue.Network,
		msigQueue.Currency,
		msigQueue.TxType,
		msigQueue.OppositeVasp,
		msigQueue.TxID,
		msigQueue.FromAddress,
		msigQueue.ToAddress,
		msigQueue.RequestedAmount,
		msigQueue.TradePrice,
		msigQueue.ApprovalStatus,
		msigQueue.HighValueWithdrawalReason,
	)
	if err != nil {
		h.logger.Error("멀티시그 트랜잭션 큐 삽입 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "멀티시그 트랜잭션 큐 삽입 실패",
			Result:     "invalid",
			ReasonType: "DB_ERROR",
			ReasonMsg:  "멀티시그 트랜잭션 큐 삽입 중 오류가 발생했습니다",
		}, fmt.Errorf("멀티시그 트랜잭션 큐 삽입 실패: %w", err)
	}

	// 트랜잭션 커밋
	if err = tx.Commit(); err != nil {
		h.logger.Error("트랜잭션 커밋 실패", err, nil)
		return &web_facade.PostUserWithdrawRequestResponse{
			Success:    false,
			Message:    "트랜잭션 커밋 실패",
			Result:     "invalid",
			ReasonType: "DB_ERROR",
			ReasonMsg:  "트랜잭션 커밋 중 오류가 발생했습니다",
		}, fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}

	h.logger.Info("사용자 출금 요청 처리 완료", map[string]interface{}{
		"user_uuid":   req.UserUuid,
		"tx_uuid":     txUUID,
		"transfer_id": transferID,
		"network":     req.Network,
		"currency":    req.Currency,
		"amount":      req.Amount,
	})

	return &web_facade.PostUserWithdrawRequestResponse{
		Success:    true,
		Message:    "출금 요청이 성공적으로 처리되었습니다",
		WithdrawId: txUUID,
		Status:     "verified",
		Result:     "valid",
		ReasonType: "",
		ReasonMsg:  "",
	}, nil
}

// buildIVMS101Payload는 IVMS101 페이로드를 생성합니다.
// 이 메서드는 CodeVASP Travel Rule 준수를 위해 송신자와 수신자 정보를 구성합니다.
func (h *WebFacadeHandler) buildIVMS101Payload(userUUID, fromAddress, toAddress string) map[string]interface{} {
	// IVMS101 표준에 따른 페이로드 구성
	// 참고: https://www.intervasp.org/

	payload := map[string]interface{}{
		"ivms101": map[string]interface{}{
			// Originator (송신자) 정보
			"Originator": map[string]interface{}{
				"originatorPersons": []map[string]interface{}{
					{
						"naturalPerson": map[string]interface{}{
							"name": map[string]interface{}{
								"nameIdentifier": []map[string]interface{}{
									{
										"primaryIdentifier":   userUUID, // 사용자 UUID를 식별자로 사용
										"secondaryIdentifier": "",
										"nameIdentifierType":  "LEGL", // Legal name
									},
								},
							},
						},
					},
				},
				"accountNumber": []string{fromAddress}, // 송신 주소
			},
			// Beneficiary (수신자) 정보
			"Beneficiary": map[string]interface{}{
				"beneficiaryPersons": []map[string]interface{}{
					{
						"naturalPerson": map[string]interface{}{
							"name": map[string]interface{}{
								"nameIdentifier": []map[string]interface{}{
									{
										"primaryIdentifier":   "Unknown", // 수신자 정보 불명
										"secondaryIdentifier": "",
										"nameIdentifierType":  "LEGL",
									},
								},
							},
						},
					},
				},
				"accountNumber": []string{toAddress}, // 수신 주소
			},
		},
	}

	h.logger.Debug("IVMS101 페이로드 생성 완료", map[string]interface{}{
		"user_uuid":    userUUID,
		"from_address": fromAddress,
		"to_address":   toAddress,
	})

	return payload
}
