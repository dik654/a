package blockchain

import (
	"context"

	gethtypes "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum/core/types"
)

func SendTx(ctx context.Context, signedTx *types.Transaction) (*types.Transaction, error) {
	err := gethtypes.EthClient.SendTransaction(ctx, signedTx)
	if err != nil {
		return &types.Transaction{}, err
	}
	return signedTx, nil
}
