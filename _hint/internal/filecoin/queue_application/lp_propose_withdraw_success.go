package queue_application

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/chains/filecoin/view"
	queue_models "fm-go-rpc/internal/queue/models"
	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
	"github.com/shopspring/decimal"
)

func LpProposeWithdrawSuccess(
	ctx context.Context,
	tx *sql.Tx,
	_ *lotustypes.MessageReceipt,
	proposeReturn *multisig.ProposeReturn,
	_ *multisig.ApproveReturn,
	_ []byte, task queue_models.SyncerTask,
) (string, error) {
	txUuidValue, ok := task.TxVariables["txUuid"]
	if !ok {
		return "", fmt.Errorf("fail to get tx uuid")
	}
	txUuidStr, ok := txUuidValue.(string)
	if !ok {
		return "", fmt.Errorf("tx uuid not a valid string")
	}
	txUuid := string(txUuidStr)

	networkValue, ok := task.TxVariables["network"]
	if !ok {
		return "", fmt.Errorf("fail to get network")
	}
	networkStr, ok := networkValue.(string)
	if !ok {
		return "", fmt.Errorf("network is not a valid string")
	}
	network := string(networkStr)

	currencyValue, ok := task.TxVariables["currency"]
	if !ok {
		return "", fmt.Errorf("fail to get currency")
	}
	currencyStr, ok := currencyValue.(string)
	if !ok {
		return "", fmt.Errorf("currency is not a valid string")
	}
	currency := string(currencyStr)

	replay, err := view.CheckStateReplay(ctx, task.TxMessage.String)
	if err != nil {
		return "", errs.Wrap(errs.ErrChainGasEstimate, fmt.Errorf("fail to check state replay"))
	}

	gasFee := new(big.Int)
	gasFee, ok = gasFee.SetString(replay.GasCost.TotalCost, 10)
	if !ok {
		return "", fmt.Errorf("fail to total cost to big int: %s", replay.GasCost.TotalCost)
	}

	// transaction update
	err = transaction_records_repository.UpdateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "success_propose", "")
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	err = transaction_records_repository.UpdateProposeWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, "", func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -18)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction by tx uuid: %v", err))
	}
	err = msig_transaction_queue_repository.UpdateMsigTransactionQueueByTxUuid(ctx, tx, txUuid, strconv.FormatUint(uint64(proposeReturn.TxnID), 10), "propose_withdraw")
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update msig transaction queue by tx uuid: %v", err))
	}
	return "", nil
}
