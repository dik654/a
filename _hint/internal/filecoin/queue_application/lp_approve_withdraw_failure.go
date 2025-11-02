package queue_application

import (
	"context"
	"database/sql"
	"encoding/hex"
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

func LpApproveWithdrawFailure(
	ctx context.Context,
	tx *sql.Tx,
	_ *lotustypes.MessageReceipt,
	_ *multisig.ProposeReturn,
	approveReturn *multisig.ApproveReturn,
	ethReturnBytes []byte,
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

	revertReason := hex.EncodeToString(ethReturnBytes)

	replay, err := checkStateReplay(ctx, task.TxMessage.String)
	if err != nil {
		return "", errs.Wrap(errs.ErrChainGasEstimate, fmt.Errorf("fail to check state replay"))
	}

	gasFee := new(big.Int)
	gasFee, ok = gasFee.SetString(replay.GasCost.TotalCost, 10)
	if !ok {
		return "", fmt.Errorf("fail to total cost to big int: %s", replay.GasCost.TotalCost)
	}

	reason := approveReturn.Code.String() + ":" + revertReason
	if err := updateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "failed_approve_withdraw", reason); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	if err := updateApproveWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, reason, func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -18)
		return &val
	}()); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction record by tx uuid: %v", err))
	}
	if err := deleteMsigTransactionQueueByTxUuid(ctx, tx, txUuid); err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	txFee := decimal.NewFromBigInt(gasFee, -18)
	if err := insertCompanyFeeRecord(ctx, tx, network, currency, &web_facade_models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "failed_approve_withdraw",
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
