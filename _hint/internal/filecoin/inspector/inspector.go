package inspector

import (
	"context"

	"fm-go-rpc/internal/chains/filecoin/rpc"
)

type Inspector struct {
	rpc rpc.Client
}

func New(rpcClient rpc.Client) *Inspector {
	return &Inspector{rpc: rpcClient}
}

func (i *Inspector) GetIncludedHeight(ctx context.Context, _ string, txHash string) (uint64, bool, error) {
	result, err := i.rpc.SearchMessage(ctx, txHash)
	if err != nil {
		return 0, false, err
	}
	if result == nil || (result.Height <= 0 && len(result.TipSet) == 0) {
		return 0, false, nil
	}
	return uint64(result.Height), true, nil
}

func (i *Inspector) GetHead(ctx context.Context, _ string) (uint64, error) {
	return i.rpc.HeadHeight(ctx)
}
