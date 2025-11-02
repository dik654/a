package handler

import (
	"context"
	repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	cvpb "fm-go-rpc/pkg/web_facade"
)

func (s *WebFacadeServer) GetUserUserTransactions(
	ctx context.Context,
	req *cvpb.GetUserUserTransactionsRequest,
) (*cvpb.GetUserUserTransactionsResponse, error) {
	records, err := repository.GetTransactionRecordsByUserUuid(
		ctx,
		req.Network,
		req.Currency,
		req.UserUuid,
		req.Limit,
		req.Offset,
	)
	if err != nil {
		return nil, err
	}

	var result []*cvpb.TransactionRecord
	for _, r := range records {
		result = append(result, &cvpb.TransactionRecord{
			TxUuid:    r.TxUUID,
			CreatedAt: timeToStr(r.CreatedAt),
			Type:      r.Type,
			Status:    r.Status,
			TxHash:    r.TxHash,
			Amount:    decimalToStr(r.Amount),
			Reason:    nullStringToStr(r.Reason),
		})
	}

	return &cvpb.GetUserUserTransactionsResponse{
		Records: result,
	}, nil
}
