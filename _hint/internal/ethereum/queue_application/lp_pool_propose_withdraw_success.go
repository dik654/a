package queue_application

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	"fm-go-rpc/pkg/jsonabi"
	"fm-go-rpc/types"
	"fmt"
	"math/big"
	"strings"
	"time"

	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

func LpProposeWithdrawSuccess(
	ctx context.Context,
	tx *sql.Tx,
	receipt *ethtypes.Receipt,
	task queue_models.SyncerTask,
) (string, error) {
	contractABI, parsingErr := abi.JSON(strings.NewReader(string(jsonabi.TokenMultisigABI)))
	if parsingErr != nil {
		err := queue_repository.InsertFailedTask(ctx, tx, task, parsingErr.Error())
		if err != nil {
			return "", err
		}
		err = queue_repository.DeleteTaskFromDB(ctx, tx, task.TxMessage.String)
		if err != nil {
			return "", err
		}
		return "", nil
	}

	var txIndex *big.Int
	for _, vLog := range receipt.Logs {
		if vLog.Address == common.HexToAddress(types.ETH_HOT_MSIG_ADDRESS) {
			event, err := contractABI.EventByID(vLog.Topics[0])
			if err != nil || event.Name != "SubmitTransaction" || len(vLog.Topics) < 3 {
				continue
			}
			txIndex = vLog.Topics[2].Big()
		}
	}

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

	gasFee := new(big.Int).Mul(big.NewInt(int64(receipt.GasUsed)), receipt.EffectiveGasPrice)

	// transaction update
	err := transaction_records_repository.UpdateTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, "propose_sucess", "")
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update transaction record by tx uuid: %v", err))
	}
	supportedAssetInfo, err := supported_asset_repository.GetSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
	}
	err = transaction_records_repository.UpdateProposeWithdrawTransactionRecordByTxUuid(ctx, tx, network, currency, txUuid, time.Now(), task.TxMessage.String, "", func() *decimal.Decimal {
		val := decimal.NewFromBigInt(gasFee, -supportedAssetInfo.Decimals)
		return &val
	}())
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update withdraw transaction by tx uuid: %v", err))
	}
	err = msig_transaction_queue_repository.UpdateMsigTransactionQueueByTxUuid(ctx, tx, txUuid, txIndex.String(), "propose_withdraw")
	if err != nil {
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to update msig transaction queue by tx uuid: %v", err))
	}
	return "", nil
}
