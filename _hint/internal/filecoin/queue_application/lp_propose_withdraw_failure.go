package queue_application

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/chains/filecoin/view"
	queue_models "fm-go-rpc/internal/queue/models"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
	"github.com/shopspring/decimal"
)

func LpProposeWithdrawFailure(
	ctx context.Context,
	tx *sql.Tx,
	receipt *lotustypes.MessageReceipt,
	_ *multisig.ProposeReturn,
	_ *multisig.ApproveReturn,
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

	replay, err := view.CheckStateReplay(ctx, task.TxMessage.String)
	if err != nil {
		return "", errs.Wrap(errs.ErrChainGasEstimate, fmt.Errorf("fail to check state replay"))
	}
	gasFee := new(big.Int)
	gasFee, ok = gasFee.SetString(replay.GasCost.TotalCost, 10)
	if !ok {
		return "", fmt.Errorf("fail to total cost to big int: %s", replay.GasCost.TotalCost)
	}

	revertReason := hex.EncodeToString(ethReturnBytes)

	// transaction
	err = transaction_records_repository.UpdateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "failed_propose", receipt.ExitCode.String()+":"+revertReason)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	err = transaction_records_repository.UpdateProposeWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, receipt.ExitCode.String()+":"+revertReason, func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -18)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction record by tx uuid: %v", err))
	}

	// company_fee_records는 approve, reject 단계에서 한꺼번에 처리
	return "", nil
}
