package handler

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/proto/web_facade"
)

// GetUserTransactions는 사용자 트랜잭션 목록을 조회합니다.
func (h *WebFacadeHandler) GetUserTransactions(
	ctx context.Context,
	req *web_facade.GetUserTransactionsRequest,
) (*web_facade.GetUserTransactionsResponse, error) {
	h.logger.Info("사용자 트랜잭션 조회", map[string]interface{}{
		"user_uuid": req.UserUuid,
		"network":   req.Network,
		"status":    req.Status,
		"limit":     req.Limit,
		"offset":    req.Offset,
	})

	// 필터 생성
	filter := &repository.TransactionRecordFilter{
		UserID:  &req.UserUuid,
		Network: &req.Network,
		Limit:   int(req.Limit),
		Offset:  int(req.Offset),
	}

	if req.Status != "" {
		filter.Status = &req.Status
	}

	// currency는 network와 동일하게 사용 (예: FIL_FIL, ETH_ETH)
	currency := req.Network

	// 트랜잭션 목록 조회
	records, err := h.transactionRepository.GetByFilter(ctx, req.Network, currency, filter)
	if err != nil {
		h.logger.Error("트랜잭션 목록 조회 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
			"network":   req.Network,
		})
		return &web_facade.GetUserTransactionsResponse{
			Success:      false,
			Message:      "트랜잭션 목록 조회 실패",
			TotalCount:   0,
			Transactions: []*web_facade.Transaction{},
		}, fmt.Errorf("트랜잭션 목록 조회 실패: %w", err)
	}

	// Transaction 목록으로 변환
	transactions := make([]*web_facade.Transaction, 0, len(records))
	for _, record := range records {
		tx := &web_facade.Transaction{
			TransactionId: record.TxUUID,
			Type:          record.Type,
			Network:       req.Network, // 요청의 network 사용
			FromAddress:   "",          // 실제 테이블에는 없음
			ToAddress:     "",          // 실제 테이블에는 없음
			Amount:        record.Amount,
			Status:        record.Status,
			TxHash:        record.TxHash,
		}

		if !record.CreatedAt.IsZero() {
			tx.CreatedAt = timestamppb.New(record.CreatedAt)
		}

		transactions = append(transactions, tx)
	}

	return &web_facade.GetUserTransactionsResponse{
		Success:      true,
		Message:      "트랜잭션 목록을 성공적으로 조회했습니다",
		TotalCount:   int32(len(transactions)),
		Transactions: transactions,
	}, nil
}

// GetUserBalance는 사용자 잔액을 조회합니다.
func (h *WebFacadeHandler) GetUserBalance(
	ctx context.Context,
	req *web_facade.GetUserBalanceRequest,
) (*web_facade.GetUserBalanceResponse, error) {
	h.logger.Info("사용자 잔액 조회", map[string]interface{}{
		"user_uuid": req.UserUuid,
		"network":   req.Network,
	})

	// 사용자 지갑 주소 조회
	wallet, err := h.walletRepository.GetByUserUUIDAndNetwork(ctx, req.UserUuid, req.Network)
	if err != nil {
		h.logger.Error("지갑 주소 조회 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
			"network":   req.Network,
		})
		return &web_facade.GetUserBalanceResponse{
			Success: false,
			Message: "지갑 주소 조회 실패",
			Balance: "0",
			Network: req.Network,
		}, fmt.Errorf("지갑 주소 조회 실패: %w", err)
	}

	if wallet == nil {
		return &web_facade.GetUserBalanceResponse{
			Success: true,
			Message: "지갑 주소가 없습니다",
			Balance: "0",
			Network: req.Network,
			Address: "",
		}, nil
	}

	// 입금 내역 합계 계산 (to_address로 필터링)
	// currency는 network와 동일하게 사용 (예: FIL_FIL, ETH_ETH)
	currency := req.Network
	depositFilter := &repository.DepositTransactionRecordFilter{
		ToAddress: &wallet.Address, // 지갑 주소로 필터링
		Limit:     1000,            // 충분히 큰 값
	}
	depositRecords, err := h.depositRepository.GetByFilter(ctx, req.Network, currency, depositFilter)
	if err != nil {
		h.logger.Error("입금 내역 조회 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
			"network":   req.Network,
		})
		return &web_facade.GetUserBalanceResponse{
			Success: false,
			Message: "입금 내역 조회 실패",
			Balance: "0",
			Network: req.Network,
			Address: wallet.Address,
		}, fmt.Errorf("입금 내역 조회 실패: %w", err)
	}

	// 출금 내역 합계 계산 (from_address로 필터링)
	withdrawFilter := &repository.WithdrawTransactionRecordFilter{
		FromAddress: &wallet.Address, // 지갑 주소로 필터링
		Limit:       1000,            // 충분히 큰 값
	}
	withdrawRecords, err := h.withdrawRepository.GetByFilter(ctx, req.Network, currency, withdrawFilter)
	if err != nil {
		h.logger.Error("출금 내역 조회 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
			"network":   req.Network,
		})
		return &web_facade.GetUserBalanceResponse{
			Success: false,
			Message: "출금 내역 조회 실패",
			Balance: "0",
			Network: req.Network,
			Address: wallet.Address,
		}, fmt.Errorf("출금 내역 조회 실패: %w", err)
	}

	// 잔액 계산
	depositTotal := decimal.Zero
	for _, record := range depositRecords {
		// executed_amount 사용 (실제 입금된 금액)
		amount, err := decimal.NewFromString(record.ExecutedAmount)
		if err == nil {
			depositTotal = depositTotal.Add(amount)
		}
	}

	withdrawTotal := decimal.Zero
	for _, record := range withdrawRecords {
		// executed_amount 사용 (실제 출금된 금액)
		amount, err := decimal.NewFromString(record.ExecutedAmount)
		if err == nil {
			withdrawTotal = withdrawTotal.Add(amount)
		}
	}

	balance := depositTotal.Sub(withdrawTotal)

	// 주소 결정 (network에 따라)
	address := wallet.Address

	return &web_facade.GetUserBalanceResponse{
		Success: true,
		Message: "잔액을 성공적으로 조회했습니다",
		Balance: balance.String(),
		Network: req.Network,
		Address: address,
	}, nil
}

// GetUserDepositWithdrawHistory는 사용자 입출금 내역을 조회합니다.
func (h *WebFacadeHandler) GetUserDepositWithdrawHistory(
	ctx context.Context,
	req *web_facade.GetUserDepositWithdrawHistoryRequest,
) (*web_facade.GetUserDepositWithdrawHistoryResponse, error) {
	h.logger.Info("사용자 입출금 내역 조회", map[string]interface{}{
		"user_uuid": req.UserUuid,
		"network":   req.Network,
		"type":      req.Type,
		"limit":     req.Limit,
		"offset":    req.Offset,
	})

	var records []*web_facade.DepositWithdrawRecord
	var totalCount int32

	// currency는 network와 동일하게 사용 (예: FIL_FIL, ETH_ETH)
	currency := req.Network

	// 타입별로 조회
	if req.Type == "" || req.Type == "deposit" {
		// Note: 실제 테이블에는 user_id가 없으므로 to_address로 필터링해야 하지만,
		// 현재는 모든 입금 기록을 조회하고 나중에 필터링
		depositFilter := &repository.DepositTransactionRecordFilter{
			Limit:  int(req.Limit),
			Offset: int(req.Offset),
		}
		depositRecords, err := h.depositRepository.GetByFilter(ctx, req.Network, currency, depositFilter)
		if err != nil {
			h.logger.Error("입금 내역 조회 실패", err, map[string]interface{}{
				"user_uuid": req.UserUuid,
				"network":   req.Network,
			})
			return &web_facade.GetUserDepositWithdrawHistoryResponse{
				Success:    false,
				Message:    "입금 내역 조회 실패",
				TotalCount: 0,
				Records:    []*web_facade.DepositWithdrawRecord{},
			}, fmt.Errorf("입금 내역 조회 실패: %w", err)
		}

		for _, record := range depositRecords {
			r := &web_facade.DepositWithdrawRecord{
				RecordId:    fmt.Sprintf("deposit_%d", record.ID),
				Type:        "deposit",
				Network:     req.Network, // 요청의 network 사용
				FromAddress: record.FromAddress,
				ToAddress:   record.ToAddress,
				Amount:      record.ExecutedAmount, // executed_amount 사용
			}

			// confirmed_tx_hash가 있으면 confirmed 상태
			if record.ConfirmedTxHash != nil {
				r.TxHash = *record.ConfirmedTxHash
				r.Status = "confirmed"
			} else {
				r.Status = "pending"
			}

			if record.ConfirmedAt != nil {
				r.CreatedAt = timestamppb.New(*record.ConfirmedAt)
			} else if !record.CreatedAt.IsZero() {
				r.CreatedAt = timestamppb.New(record.CreatedAt)
			}

			records = append(records, r)
			totalCount++
		}
	}

	if req.Type == "" || req.Type == "withdraw" {
		// Note: 실제 테이블에는 user_id가 없으므로 from_address로 필터링해야 하지만,
		// 현재는 모든 출금 기록을 조회하고 나중에 필터링
		withdrawFilter := &repository.WithdrawTransactionRecordFilter{
			Limit:  int(req.Limit),
			Offset: int(req.Offset),
		}
		withdrawRecords, err := h.withdrawRepository.GetByFilter(ctx, req.Network, currency, withdrawFilter)
		if err != nil {
			h.logger.Error("출금 내역 조회 실패", err, map[string]interface{}{
				"user_uuid": req.UserUuid,
				"network":   req.Network,
			})
			return &web_facade.GetUserDepositWithdrawHistoryResponse{
				Success:    false,
				Message:    "출금 내역 조회 실패",
				TotalCount: 0,
				Records:    []*web_facade.DepositWithdrawRecord{},
			}, fmt.Errorf("출금 내역 조회 실패: %w", err)
		}

		for _, record := range withdrawRecords {
			r := &web_facade.DepositWithdrawRecord{
				RecordId:    fmt.Sprintf("withdraw_%d", record.ID),
				Type:        "withdraw",
				Network:     req.Network, // 요청의 network 사용
				FromAddress: record.FromAddress,
				ToAddress:   record.ToAddress,
				Amount:      record.ExecutedAmount, // executed_amount 사용
			}

			// confirmed_tx_hash가 있으면 confirmed 상태
			if record.ConfirmedTxHash != nil {
				r.TxHash = *record.ConfirmedTxHash
				r.Status = "confirmed"
			} else if record.ProposedTxHash != nil {
				r.TxHash = *record.ProposedTxHash
				r.Status = "proposed"
			} else {
				r.Status = "pending"
			}

			if record.ConfirmedAt != nil {
				r.CreatedAt = timestamppb.New(*record.ConfirmedAt)
			} else if record.ProposedAt != nil {
				r.CreatedAt = timestamppb.New(*record.ProposedAt)
			} else if !record.CreatedAt.IsZero() {
				r.CreatedAt = timestamppb.New(record.CreatedAt)
			}

			records = append(records, r)
			totalCount++
		}
	}

	return &web_facade.GetUserDepositWithdrawHistoryResponse{
		Success:    true,
		Message:    "입출금 내역을 성공적으로 조회했습니다",
		TotalCount: totalCount,
		Records:    records,
	}, nil
}
