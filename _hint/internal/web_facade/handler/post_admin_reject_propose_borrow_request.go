package handler

// import (
// 	"context"
// 	"fm-go-rpc/internal/errs"
// 	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
// 	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
// 	cvpb "fm-go-rpc/pkg/web_facade"
// 	"fm-go-rpc/types"
// 	"fmt"
// )

// func (s *WebFacadeServer) PostAdminRejectProposeBorrowRequest(ctx context.Context, req *cvpb.PostAdminRejectProposeBorrowRequestRequest) (*cvpb.PostAdminRejectProposeBorrowRequestResponse, error) {
// 	// 1차 거절
// 	tx, err := types.DB.Begin()
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
// 	}
// 	err = transaction_records_repository.UpdateTransactionRecordByTxUuid(tx, req.Network, req.Currency, req.TxUuid, "success_reject", req.RejectReason)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
// 	}

// 	err = msig_transaction_queue_repository.DeleteMsigTransactionQueueByTxUuid(tx, req.TxUuid)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
// 	}

// 	err = tx.Commit()
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to commit db transaction: %v", err)))
// 	}
// 	return &cvpb.PostAdminRejectProposeBorrowRequestResponse{}, nil
// }
