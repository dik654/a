package chain_inspector

import (
	"context"
	"fmt"

	plugin "fm-go-rpc/internal/chain/plugin"
)

type ChainInspector = plugin.ChainInspector

type Router struct{}

func NewRouter() *Router { return &Router{} }

func (r *Router) getInspector(network string) (plugin.ChainInspector, error) {
	m, ok := plugin.Get(network)
	if !ok {
		return nil, fmt.Errorf("no inspector for network %s", network)
	}
	return m.Inspector(), nil
}

func (r *Router) GetIncludedHeight(ctx context.Context, network, txHash string) (uint64, bool, error) {
	insp, err := r.getInspector(network)
	if err != nil {
		return 0, false, err
	}
	return insp.GetIncludedHeight(ctx, network, txHash)
}

func (r *Router) GetHead(ctx context.Context, network string) (uint64, error) {
	insp, err := r.getInspector(network)
	if err != nil {
		return 0, err
	}
	return insp.GetHead(ctx, network)
}
