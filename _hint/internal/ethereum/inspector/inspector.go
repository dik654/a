package inspector

import (
	"context"
	"errors"

	"fm-go-rpc/internal/chains/ethereum/rpc"

	gether "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

type Inspector struct {
	rpc rpc.Client
}

func New(rpcClient rpc.Client) *Inspector {
	return &Inspector{
		rpc: rpcClient,
	}
}

func (i *Inspector) GetIncludedHeight(ctx context.Context, _ string, txHash string) (uint64, bool, error) {
	receipt, err := i.rpc.TransactionReceipt(ctx, common.HexToHash(txHash))
	if err != nil {
		if errors.Is(err, gether.NotFound) {
			return 0, false, nil
		}
		return 0, false, err
	}
	if receipt == nil || receipt.BlockNumber == nil {
		return 0, false, nil
	}
	return receipt.BlockNumber.Uint64(), true, nil
}

func (i *Inspector) GetHead(ctx context.Context, _ string) (uint64, error) {
	return i.rpc.LatestHead(ctx)
}
