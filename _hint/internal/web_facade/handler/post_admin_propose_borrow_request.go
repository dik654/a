package handler

// import (
// 	"context"
// 	"encoding/json"
// 	"fm-go-rpc/internal/errs"
// 	queue_models "fm-go-rpc/internal/queue/models"
// 	queue_repository "fm-go-rpc/internal/queue/repository"
// 	web_facade_application "fm-go-rpc/internal/web_facade/application"
// 	company_fee_info_repository "fm-go-rpc/internal/web_facade/repository/company_fee_info"
// 	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
// 	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
// 	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
// 	cvpb "fm-go-rpc/pkg/web_facade"
// 	"fm-go-rpc/types"
// 	"fmt"

// 	"github.com/shopspring/decimal"
// )

// func (s *WebFacadeServer) PostAdminProposeBorrowRequest(ctx context.Context, req *cvpb.PostAdminProposeBorrowRequestRequest) (*cvpb.PostAdminProposeBorrowRequestResponse, error) {
// 	// TODO: verified 상태에서 실행시킨게 아니면 revert

// 	// 1차 승인
// 	tx, err := types.DB.Begin()
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
// 	}
// 	err = transaction_records_repository.UpdateTransactionRecordByTxUuid(tx, req.Network, req.Currency, req.TxUuid, "pending_propose_borrow", "")
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
// 	}

// 	// 실제 트랜잭션 실행
// 	msigTransactionQueue, err := msig_transaction_queue_repository.GetMsigTransactionQueueByTxUuid(tx, req.TxUuid)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get msig transaction queue by tx uuid: %v", err)))
// 	}
// 	companyFeeInfo, err := company_fee_info_repository.GetCompanyFeeByCurrency(msigTransactionQueue.Currency)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get company fee info by currency: %v", err)))
// 	}
// 	reserveAmount := msigTransactionQueue.RequestedAmount.Mul(decimal.NewFromFloat(0.1))

// 	supportedAssetInfo, err := supported_asset_repository.GetSupportedAsset(msigTransactionQueue.Network, msigTransactionQueue.Currency)
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
// 	}
// 	txMessage, err := web_facade_application.UserPoolProposeTransaction(
// 		msigTransactionQueue.UserUUID,
// 		msigTransactionQueue.Network,
// 		msigTransactionQueue.Currency,
// 		msigTransactionQueue.ToAddress,
// 		msigTransactionQueue.RequestedAmount.Sub(reserveAmount).Sub(companyFeeInfo.CurrentBorrowFee.Shift(-supportedAssetInfo.Decimals)).Shift(supportedAssetInfo.Decimals).String(),
// 	)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to execute propose transaction: %v", err)))
// 	}
// 	err = msig_transaction_queue_repository.UpdateMsigTransactionQueueByTxUuid(tx, req.TxUuid, "", "pending_propose")
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, err))
// 	}

// 	// 큐에 넣기
// 	txVariables := map[string]interface{}{
// 		"txUuid":     req.TxUuid,
// 		"network":    msigTransactionQueue.Network,
// 		"currency":   msigTransactionQueue.Currency,
// 		"tradePrice": msigTransactionQueue.TradePrice,
// 	}
// 	txVariablesJSON, err := json.Marshal(txVariables)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to marshal tx variables: %v", err)))
// 	}

// 	err = queue_repository.InsertSyncerTask(tx, uint8(queue_models.BpPoolProposeBorrow), msigTransactionQueue.Network, msigTransactionQueue.Currency, req.TxUuid, txMessage, string(txVariablesJSON))
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert syncer task: %v", err)))
// 	}

// 	err = tx.Commit()
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to commit db transaction: %v", err)))
// 	}
// 	return &cvpb.PostAdminProposeBorrowRequestResponse{}, nil
// }
