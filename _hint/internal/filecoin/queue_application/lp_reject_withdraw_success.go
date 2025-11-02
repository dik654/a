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

func LpRejectWithdrawSuccess(
	ctx context.Context,
	tx *sql.Tx,
	_ *lotustypes.MessageReceipt,
	_ *multisig.ProposeReturn,
	_ *multisig.ApproveReturn,
	_ []byte,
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

	replay, err := checkStateReplay(ctx, task.TxMessage.String)
	if err != nil {
		return "", errs.Wrap(errs.ErrChainGasEstimate, fmt.Errorf("fail to check state replay"))
	}

	gasFee := new(big.Int)
	gasFee, ok = gasFee.SetString(replay.GasCost.TotalCost, 10)
	if !ok {
		return "", fmt.Errorf("fail to total cost to big int: %s", replay.GasCost.TotalCost)
	}

	// withdrawTransactionRecord, _, err := transaction_records_repository.GetWithdrawTransactionByTxUuid(network, currency, txUuid)
	// if err != nil {
	// 	return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get deposit transaction by tx uuid: %v", err))
	// }

	err = updateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "success_reject", rejectReason)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}
	err = updateApproveWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, rejectReason, func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -18)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	// msigTransactionQueue, err := msig_transaction_queue_repository.GetMsigTransactionQueueByTxUuid(tx, txUuid)
	// if err != nil {
	// 	return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get msig transaction queue by tx uuid: %v", err))
	// }
	err = deleteMsigTransactionQueueByTxUuid(ctx, tx, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	// company_fee_records
	txFee := decimal.NewFromBigInt(gasFee, -18)
	err = insertCompanyFeeRecord(ctx, tx, network, currency, &web_facade_models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "success_reject_withdraw",
		CompanyFee: decimal.New(0, 0),
		TxFee:      txFee,
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}
	if err := incrementTotalCompanyBalance(ctx, tx, network, currency, decimal.New(0, 0), txFee); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to increment total company balance: %v", err))
	}

	// TODO: persist VASP on-chain transfer result (txid) and finalize asset transfer lifecycle

	return "", nil
}
