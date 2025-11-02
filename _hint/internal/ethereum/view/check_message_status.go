package view

import (
	"context"
	"fm-go-rpc/types"
	"fmt"

	geth_types "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

func CheckMessageStatus(ctx context.Context, txHash common.Hash) (*ethtypes.Receipt, error) {
	tx, isPending, err := geth_types.EthClient.TransactionByHash(ctx, txHash)
	if err != nil {
		// fallback: Receipt 로만 체크
		receipt, err := geth_types.EthClient.TransactionReceipt(ctx, txHash)
		if err == nil {
			return receipt, nil // 혹은 적절한 wrapping
		}
		// 최종 fallback 실패
		return nil, fmt.Errorf("transaction not found in mempool or chain")
	}
	if isPending {
		types.JsonLog.Warnf("Transaction %s is still pending. Waiting for mining...", txHash.Hex())
	}

	receipt, err := bind.WaitMined(ctx, geth_types.EthClient, tx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for transaction %s to be mined: %v", txHash.Hex(), err)
	}
	return receipt, nil
}
