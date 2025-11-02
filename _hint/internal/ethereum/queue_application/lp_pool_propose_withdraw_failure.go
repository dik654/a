package queue_application

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/chains/ethereum/blockchain"
	queue_models "fm-go-rpc/internal/queue/models"
	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	"fmt"
	"math/big"
	"time"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

func LpProposeWithdrawFailure(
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
	gasFee := new(big.Int).Mul(big.NewInt(int64(receipt.GasUsed)), receipt.EffectiveGasPrice)

	revertReason, err := blockchain.GetRevertReason(ctx, receipt.TxHash)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to get revert reason: %v", err))
	}

	// transaction
	err = transaction_records_repository.UpdateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "propose_failed", revertReason)
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	supportedAssetInfo, err := supported_asset_repository.GetSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
	}
	err = transaction_records_repository.UpdateProposeWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, revertReason, func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction record by tx uuid: %v", err))
	}

	// company_fee_records는 approve, reject 단계에서 한꺼번에 처리
	return "", nil
}
