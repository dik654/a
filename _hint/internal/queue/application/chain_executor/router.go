package chain_executor

import (
	"context"
	"fmt"

	plugin "fm-go-rpc/internal/chain/plugin"
	queue "fm-go-rpc/internal/queue/models"
)

type TxExecutor = plugin.TxExecutor

type Router struct{}

func NewRouter() *Router { return &Router{} }

func (r *Router) getModule(net string) (plugin.Module, error) {
	m, ok := plugin.Get(net)
	if !ok {
		return nil, fmt.Errorf("no module for %s", net)
	}
	return m, nil
}

func (r *Router) getExec(net string) (plugin.TxExecutor, error) {
	m, err := r.getModule(net)
	if err != nil {
		return nil, err
	}
	return m.Executor(), nil
}

func (r *Router) Preflight(ctx context.Context, task queue.SyncerTask) (string, error) {
	ex, err := r.getExec(task.TxNetwork)
	if err != nil {
		return "", err
	}
	return ex.Preflight(ctx, task)
}

func (r *Router) Execute(ctx context.Context, task queue.SyncerTask) (string, *string, string, error) {
	ex, err := r.getExec(task.TxNetwork)
	if err != nil {
		return "", nil, "", err
	}
	return ex.Execute(ctx, task)
}

func (r *Router) ConfirmBlocks(network string) (uint64, error) {
	m, err := r.getModule(network)
	if err != nil {
		return 0, err
	}
	return m.ConfirmBlocks(), nil
}
