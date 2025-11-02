package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) GetAdminFullTransactions(
	ctx context.Context,
	req *cvpb.GetAdminFullTransactionsRequest,
) (*cvpb.GetAdminFullTransactionsResponse, error) {
	fmt.Printf("%+v\n", req)

	fmt.Println(req.UserUuid == "")

	// Repository 호출
	page, err := repository.GetFullTransactionsByTypes(
		ctx,
		req.Network,
		req.Currency,
		req.UserUuid,
		req.TxTypes,
		req.Limit,
		req.Offset,
	)
	if err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("failed to get full transactions: %v", err))
	}

	var result []*cvpb.FullTransaction
	for _, tx := range page {
		result = append(result, &cvpb.FullTransaction{
			TxUuid:            tx.TxUUID,
			UserUuid:          tx.UserUUID,
			CreatedAt:         timeToStr(tx.CreatedAt),
			TransferId:        tx.TransferID,
			TxType:            tx.TxType,
			Status:            tx.Status,
			From:              tx.FromAddress,
			To:                tx.ToAddress,
			RequestedAmount:   decimalToStr(tx.RequestedAmount),
			ExecutedAmount:    decimalToStr(tx.ExecutedAmount),
			BorrowBuffer:      nullFloatToStr(tx.BorrowBuffer),
			CompanyFee:        nullFloatToStr(tx.CompanyFee),
			TxFee:             nullFloatToStr(tx.TxFee),
			ProposedAt:        nullTimeToStr(tx.ProposedAt),
			ProposedTxHash:    nullStringToStr(tx.ProposedTxHash),
			ProposedTxReason:  nullStringToStr(tx.ProposedTxReason),
			ConfirmedAt:       timeToStr(tx.ConfirmedAt),
			ConfirmedTxHash:   tx.ConfirmedTxHash,
			ConfirmedTxReason: tx.ConfirmedTxReason,
			HighValueReason:   nullStringToStr(tx.HighValueReason),
			Reason:            nullStringToStr(tx.Reason),
			TradePrice:        nullFloatToStr(tx.TradePrice),
		})
	}

	return &cvpb.GetAdminFullTransactionsResponse{
		Transactions: result,
	}, nil
}
