package handler

import (
	"context"
	"encoding/json"
	"fm-go-rpc/internal/errs"
	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
	web_facade_application "fm-go-rpc/internal/web_facade/application"
	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) PostAdminRejectApproveWithdrawRequest(ctx context.Context, req *cvpb.PostAdminRejectApproveWithdrawRequestRequest) (*cvpb.PostAdminRejectApproveWithdrawRequestResponse, error) {
	// 2차 승인
	tx, err := s.repository.GetDB().Begin()
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
	}
	err = transaction_records_repository.UpdateTransactionRecordByTxUuid(ctx, tx, req.Network, req.Currency, req.TxUuid, "pending_reject_withdraw", "")
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
	}

	// 실제 트랜잭션 실행
	msigTransactionQueue, err := msig_transaction_queue_repository.GetMsigTransactionQueueByTxUuid(ctx, tx, req.TxUuid)
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get msig transaction queue by tx uuid: %v", err)))
	}
	txMessage, err := web_facade_application.UserPoolRejectTransaction(
		ctx,
		msigTransactionQueue.Network,
		msigTransactionQueue.Currency,
		msigTransactionQueue.TxID,
	)
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to execute reject transaction: %v", err)))
	}
	err = msig_transaction_queue_repository.UpdateMsigTransactionQueueByTxUuid(ctx, tx, req.TxUuid, "", "pending_reject")
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
	}

	// 큐에 넣기
	txVariables := map[string]interface{}{
		"txUuid":       req.TxUuid,
		"network":      msigTransactionQueue.Network,
		"currency":     msigTransactionQueue.Currency,
		"tradePrice":   msigTransactionQueue.TradePrice,
		"rejectReason": req.RejectReason,
	}
	txVariablesJSON, err := json.Marshal(txVariables)
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to marshal tx variables: %v", err)))
	}

	err = queue_repository.InsertSyncerTask(ctx, tx, uint8(queue_models.LpPoolRejectWithdraw), msigTransactionQueue.Network, msigTransactionQueue.Currency, req.TxUuid, txMessage, string(txVariablesJSON))
	if err != nil {
		tx.Rollback()
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert syncer task: %v", err)))
	}

	err = tx.Commit()
	if err != nil {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to commit db transaction: %v", err)))
	}
	return &cvpb.PostAdminRejectApproveWithdrawRequestResponse{}, nil
}
