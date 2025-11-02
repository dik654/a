package handler

import (
	"context"
	"database/sql"
	"errors"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	transaction_records "fm-go-rpc/internal/web_facade/repository/transaction_records"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) GetUserDetailTransaction(
	ctx context.Context,
	req *cvpb.GetUserDetailTransactionRequest,
) (*cvpb.GetUserDetailTransactionResponse, error) {
	// 최소 입력 검증
	if req.Type == "" || req.Network == "" || req.Currency == "" || req.TxUuid == "" {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("required fields missing")))
	}

	switch req.Type {
	case "deposit":
		var record *models.DepositTransactionRecord
		var err error

		record, _, err = transaction_records.GetDepositTransactionByTxUuid(
			ctx,
			req.Network,
			req.Currency,
			req.TxUuid,
		)
		if err != nil {
			// Not Found를 구분해서 반환
			if errors.Is(err, sql.ErrNoRows) {
				return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("deposit transaction not found")))
			}
			return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("query deposit transaction: %v", err)))
		}
		// 혹시나 모를 nil 방어
		if record == nil {
			return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("deposit transaction not found")))
		}

		return &cvpb.GetUserDetailTransactionResponse{
			TxUuid:            record.TxUUID,
			CreatedAt:         timeToStr(record.CreatedAt),
			TransferId:        record.TransferID,
			From:              record.FromAddress,
			To:                record.ToAddress,
			RequestedAmount:   decimalToStr(record.RequestedAmount),
			ExecutedAmount:    decimalToStr(record.ExecutedAmount),
			CompanyFee:        decimalToStr(record.CompanyFee),
			TxFee:             decimalToStr(record.TxFee),
			ProposedAt:        "",
			ProposedTxHash:    "",
			ProposeTxReason:   "",
			ConfirmedAt:       timeToStr(record.ConfirmedAt),
			ConfirmedTxHash:   record.ConfirmedTxHash,
			ConfirmedTxReason: record.ConfirmedTxReason,
			TradePrice:        decimalToStr(record.TradePrice),
			HighValueReason:   "",
		}, nil

	default:
		return nil, errs.MapToGRPCError(errs.ErrInvalidInput)
	}
}
