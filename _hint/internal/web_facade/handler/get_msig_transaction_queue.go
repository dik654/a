package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) GetMSigTransactionQueue(
	ctx context.Context,
	req *cvpb.GetMSigTransactionQueueRequest,
) (*cvpb.GetMSigTransactionQueueResponse, error) {
	fmt.Printf("%+v\n", req)
	// DB에서 멀티시그 트랜잭션 큐 가져오기
	msigTransactionQueueList, err := msig_transaction_queue_repository.GetMsigTransactionQueuePage(ctx, req.Network, req.Currency, req.TxType, req.Limit, req.Offset)
	if err != nil {
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("failed to get msig transaction queue: %v", err))
	}

	var result []*cvpb.MSigTransactionQueue
	for _, m := range msigTransactionQueueList {
		result = append(result, &cvpb.MSigTransactionQueue{
			UserUuid:                  m.UserUUID,
			TxUuid:                    m.TxUUID,
			TransferId:                m.TransferId,
			CreatedAt:                 m.CreatedAt.Unix(),
			Network:                   m.Network,
			Currency:                  m.Currency,
			TxType:                    m.TxType,
			OppositeVasp:              m.OppositeVasp,
			TxId:                      m.TxID,
			FromAddress:               m.FromAddress,
			ToAddress:                 m.ToAddress,
			RequestedAmount:           m.RequestedAmount.String(),
			TradePrice:                m.TradePrice.String(),
			ApprovalStatus:            m.ApprovalStatus,
			HighValueWithdrawalReason: m.HighValueWithdrawalReason,
		})
	}

	return &cvpb.GetMSigTransactionQueueResponse{
		Queue: result,
	}, nil
}
