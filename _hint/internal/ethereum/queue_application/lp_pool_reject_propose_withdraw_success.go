package queue_application

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/internal/web_facade/models"
	company_fee_records_repository "fm-go-rpc/internal/web_facade/repository/company_fee_records"
	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	"fmt"
	"math/big"
	"time"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

func LpRejectWithdrawSuccess(
	ctx context.Context,
	tx *sql.Tx,
	receipt *ethtypes.Receipt,
	task queue_models.SyncerTask,
) (string, error) {
	txUuidValue, ok := task.TxVariables["txUuid"]
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to get tx uuid"))
	}
	txUuidStr, ok := txUuidValue.(string)
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to tx uuid to string"))
	}
	txUuid := string(txUuidStr)

	networkValue, ok := task.TxVariables["network"]
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to get network"))
	}
	networkStr, ok := networkValue.(string)
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to network to string"))
	}
	network := string(networkStr)

	currencyVal, ok := task.TxVariables["currency"]
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to get currency"))
	}
	currencyStr, ok := currencyVal.(string)
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to currency to string"))
	}
	currency := string(currencyStr)

	rejectReasonVal, ok := task.TxVariables["rejectReason"]
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to get currency"))
	}
	rejectReasonStr, ok := rejectReasonVal.(string)
	if !ok {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to currency to string"))
	}
	rejectReason := string(rejectReasonStr)

	gasFee := new(big.Int).Mul(big.NewInt(int64(receipt.GasUsed)), receipt.EffectiveGasPrice)

	// withdrawTransactionRecord, _, err := transaction_records_repository.GetWithdrawTransactionByTxUuid(network, currency, txUuid)
	// if err != nil {
	// 	return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get deposit transaction by tx uuid: %v", err))
	// }

	err := transaction_records_repository.UpdateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "reject_success", rejectReason)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}
	supportedAssetInfo, err := supported_asset_repository.GetSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
	}
	err = transaction_records_repository.UpdateApproveWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, rejectReason, func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	// msigTransactionQueue, err := msig_transaction_queue_repository.GetMsigTransactionQueueByTxUuid(tx, txUuid)
	// if err != nil {
	// 	return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get msig transaction queue by tx uuid: %v", err))
	// }
	err = msig_transaction_queue_repository.DeleteMsigTransactionQueueByTxUuid(ctx, tx, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	// company_fee_records
	err = company_fee_records_repository.InsertCompanyFeeRecord(ctx, tx, network, currency, &models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "withdraw_reject_success",
		CompanyFee: decimal.New(0, 0),
		TxFee:      decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals),
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	// NOTE: propagate VASP on-chain transfer results when integration is in place.

	return "", nil
}
