package queue_application

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"fm-go-rpc/internal/errs"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/internal/web_facade/models"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

func LpApproveWithdrawSuccess(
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

	// Blockchain receipts express gas values without decimals; convert later.
	gasFee := new(big.Int).Mul(big.NewInt(int64(receipt.GasUsed)), receipt.EffectiveGasPrice)

	withdrawTransactionRecord, userUuid, err := getWithdrawTransactionByTxUuid(ctx, network, currency, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get withdraw transaction by tx uuid: %v", err))
	}

	err = updateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "approve_success", "")
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}

	supportedAssetInfo, err := getSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
	}

	err = updateApproveWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, "", func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction record by tx uuid: %v", err))
	}

	msigTransactionQueue, err := getMsigTransactionQueueByTxUuid(ctx, tx, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get msig transaction queue by tx uuid: %v", err))
	}
	err = deleteMsigTransactionQueueByTxUuid(ctx, tx, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	// deposit_info update
	incrementUserDepositFields(ctx, tx, userUuid, network, currency, map[string]decimal.Decimal{
		"user_total_balance":        withdrawTransactionRecord.RequestedAmount.Neg(),
		"user_withdrawable_balance": withdrawTransactionRecord.RequestedAmount.Neg(),
	})
	incrementTotalDepositInfoFields(ctx, tx, network, currency, map[string]decimal.Decimal{
		"total_balance":        withdrawTransactionRecord.RequestedAmount.Neg(),
		"withdrawable_balance": withdrawTransactionRecord.RequestedAmount.Neg(),
	})

	// company_fee update
	// decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals) adjusts the decimal places.
	err = insertCompanyFeeRecord(ctx, tx, network, currency, &models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "withdraw_approve_success",
		CompanyFee: withdrawTransactionRecord.CompanyFee,
		TxFee:      decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals),
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert company fee record: %v", err))
	}

	err = incrementTotalCompanyBalance(ctx, tx, network, currency, withdrawTransactionRecord.CompanyFee, decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals))
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to increment total company balance: %v", err))
	}

	// TODO: persist VASP on-chain transfer result (txid) before final DB updates
	fmt.Println(msigTransactionQueue)

	return "", nil
}
