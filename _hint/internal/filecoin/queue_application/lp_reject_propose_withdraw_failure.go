package queue_application

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/chains/filecoin/view"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/internal/web_facade/models"
	company_fee_records_repository "fm-go-rpc/internal/web_facade/repository/company_fee_records"
	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	lotustypes "fm-go-rpc/types/lotus"
	"fmt"
	"math/big"
	"time"

	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
	"github.com/shopspring/decimal"
)

func LpRejectWithdrawFailure(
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

	revertReason := hex.EncodeToString(ethReturnBytes)

	replay, err := view.CheckStateReplay(ctx, task.TxMessage.String)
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

	err = transaction_records_repository.UpdateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "failed_reject", receipt.ExitCode.String()+":"+revertReason)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	err = transaction_records_repository.UpdateApproveWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, receipt.ExitCode.String()+":"+revertReason, func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -18)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction record by tx uuid: %v", err))
	}
	err = msig_transaction_queue_repository.DeleteMsigTransactionQueueByTxUuid(ctx, tx, txUuid)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	// company_fee_records
	err = company_fee_records_repository.InsertCompanyFeeRecord(ctx, tx, network, currency, &models.CompanyFeeRecord{
		TxUUID:     txUuid,
		TxType:     "failed_reject_withdraw",
		CompanyFee: decimal.New(0, 0),
		TxFee:      decimal.NewFromBigInt(gasFee, -18),
	})
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to delete msig transaction queue by tx uuid: %v", err))
	}

	return "", nil
}
