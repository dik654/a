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

func LpDepositSuccess(
	ctx context.Context,
	tx *sql.Tx,
	receipt *ethtypes.Receipt,
	task queue_models.SyncerTask,
) (string, error) {
	// transaction insert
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

	// blockchain receipts return integer values, so we adjust decimals manually
	gasFee := new(big.Int).Mul(big.NewInt(int64(receipt.GasUsed)), receipt.EffectiveGasPrice)

	err := updateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "success_deposit", "")
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	supportedAssetInfo, err := getSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
	}
	err = updateDepositTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, "", func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update deposit transaction record by tx uuid: %v", err))
	}
	depositTransactionRecord, userUuid, err := getDepositTransactionByTxUuid(context.TODO(), network, currency, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get deposit transaction by tx uuid: %v", err))
	}

	fmt.Println("媛쒖닔", depositTransactionRecord.ExecutedAmount.String())
	err = incrementUserDepositFields(ctx, tx, userUuid, network, currency, map[string]decimal.Decimal{
		"user_total_deposit":  depositTransactionRecord.ExecutedAmount,
		"user_locked_deposit": depositTransactionRecord.ExecutedAmount,
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to increment user deposit fields: %v", err))
	}

	err = incrementTotalDepositInfoFields(ctx, tx, network, currency, map[string]decimal.Decimal{
		"total_deposit":  depositTransactionRecord.ExecutedAmount,
		"locked_deposit": depositTransactionRecord.ExecutedAmount,
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to increment total deposit info fields: %v", err))
	}

	// enforce deposit lock-up period
	depositVestingQueueRecord := &web_facade_models.DepositVestingQueue{
		CreatedAt: time.Now(),
		TxUUID:    txUuid,
		UserUUID:  userUuid,
		Network:   network,
		Currency:  currency,
		Amount:    depositTransactionRecord.ExecutedAmount,
		// UnlockAt: time.Now().AddDate(0, 0, 90), // unlock after 90 days
		UnlockAt: time.Now().AddDate(0, 0, 1), // shortened for testing
		TxType:   "deposit",
	}
	err = insertDepositVestingQueue(ctx, tx, depositVestingQueueRecord)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert deposit vesting queue: %v", err))
	}

	// company_fee_records
	// adjust gas fee decimal places using supported asset decimals
	err = insertCompanyFeeRecord(ctx, tx, network, currency, &web_facade_models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "deposit_approve_success",
		CompanyFee: depositTransactionRecord.CompanyFee,
		TxFee:      decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals),
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert company fee record: %v", err))
	}

	// total_company_balance_info
	err = incrementTotalCompanyBalance(ctx, tx, network, currency, depositTransactionRecord.CompanyFee, decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals))
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to increment total company balance: %v", err))
	}

	return "", nil
}
