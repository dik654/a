package rpc

import (
	"context"

	ethview "fm-go-rpc/internal/chains/ethereum/view"
	gethtypes "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

// Client abstracts Ethereum RPC lookups required by chain services.
type Client interface {
	GetReceipt(ctx context.Context, txHash common.Hash) (*ethtypes.Receipt, error)
	TransactionReceipt(ctx context.Context, txHash common.Hash) (*ethtypes.Receipt, error)
	LatestHead(ctx context.Context) (uint64, error)
}

type client struct{}

func NewClient() Client {
	return &client{}
}

func (c *client) GetReceipt(ctx context.Context, txHash common.Hash) (*ethtypes.Receipt, error) {
	return ethview.CheckMessageStatus(ctx, txHash)
}

func (c *client) TransactionReceipt(ctx context.Context, txHash common.Hash) (*ethtypes.Receipt, error) {
	return gethtypes.EthClient.TransactionReceipt(ctx, txHash)
}

func (c *client) LatestHead(ctx context.Context) (uint64, error) {
	return gethtypes.EthClient.BlockNumber(ctx)
}
