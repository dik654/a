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
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
	"github.com/shopspring/decimal"
)

func LpDepositSuccess(
	ctx context.Context,
	tx *sql.Tx,
	receipt *lotustypes.MessageReceipt,
	_ *multisig.ProposeReturn,
	_ *multisig.ApproveReturn,
	ethReturnBytes []byte,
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

	replay, err := checkStateReplay(ctx, task.TxMessage.String)
	if err != nil {
		return "", errs.Wrap(errs.ErrChainGasEstimate, fmt.Errorf("fail to check state replay"))
	}

	gasFee := new(big.Int)
	gasFee, ok = gasFee.SetString(replay.GasCost.TotalCost, 10)
	if !ok {
		return "", fmt.Errorf("fail to total cost to big int: %s", replay.GasCost.TotalCost)
	}

	err = updateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "success_deposit", "")
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	err = updateDepositTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, "", func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -18)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update deposit transaction record by tx uuid: %v", err))
	}
	depositTransactionRecord, userUuid, err := getDepositTransactionByTxUuid(context.TODO(), network, currency, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get deposit transaction by tx uuid: %v", err))
	}
	fmt.Println("개수", depositTransactionRecord.ExecutedAmount.String())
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

	depositVestingQueueRecord := &web_facade_models.DepositVestingQueue{
		CreatedAt: time.Now(),
		TxUUID:    txUuid,
		UserUUID:  userUuid,
		Network:   network,
		Currency:  currency,
		Amount:    depositTransactionRecord.ExecutedAmount,
		// UnlockAt: time.Now().AddDate(0, 0, 90), // 90일 후에 언락
		UnlockAt: time.Now().AddDate(0, 0, 1), // 테스트용
		TxType:   "deposit",
	}
	err = insertDepositVestingQueue(ctx, tx, depositVestingQueueRecord)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert deposit vesting queue: %v", err))
	}

	// company_fee_records
	err = insertCompanyFeeRecord(ctx, tx, network, currency, &web_facade_models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "success_deposit",
		CompanyFee: depositTransactionRecord.CompanyFee,
		TxFee:      decimal.NewFromBigInt(gasFee, 18),
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert company fee record: %v", err))
	}
	err = incrementTotalCompanyBalance(ctx, tx, network, currency, depositTransactionRecord.CompanyFee, decimal.NewFromBigInt(gasFee, -18))
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to increment total company balance: %v", err))
	}

	return "", nil
}
