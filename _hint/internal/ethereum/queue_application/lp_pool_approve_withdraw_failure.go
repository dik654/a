package queue_application

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"fm-go-rpc/internal/errs"
	queue_models "fm-go-rpc/internal/queue/models"
	web_facade_models "fm-go-rpc/internal/web_facade/models"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

func LpApproveWithdrawFailure(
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

	revertReason, err := getRevertReason(ctx, receipt.TxHash)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to get revert reason: %v", err))
	}

	gasFee := new(big.Int).Mul(big.NewInt(int64(receipt.GasUsed)), receipt.EffectiveGasPrice)

	if err := updateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "approve_failed", revertReason); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}

	supportedAssetInfo, err := getSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
	}

	if err := updateApproveWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, revertReason, func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals)
		return &val
	}()); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction record by tx uuid: %v", err))
	}

	if err := deleteMsigTransactionQueueByTxUuid(ctx, tx, txUuid); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	txFee := decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals)
	if err := insertCompanyFeeRecord(ctx, tx, network, currency, &web_facade_models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "withdraw_approve_failed",
		CompanyFee: decimal.New(0, 0),
		TxFee:      txFee,
	}); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert company fee record: %v", err))
	}

	if err := incrementTotalCompanyBalance(ctx, tx, network, currency, decimal.New(0, 0), txFee); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to increment total company balance: %v", err))
	}

	return "", nil
}
