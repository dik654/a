package chain_finalizer

import (
	"context"
	"fmt"

	plugin "fm-go-rpc/internal/chain/plugin"
	queue_models "fm-go-rpc/internal/queue/models"
)

type Router struct{}

func NewRouter() *Router { return &Router{} }

func (r *Router) getFinalizer(network string) (plugin.Finalizer, error) {
	m, ok := plugin.Get(network)
	if !ok {
		return nil, fmt.Errorf("no module for %s", network)
	}
	return m.Finalizer(), nil
}

func (r *Router) Run(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	finalizer, err := r.getFinalizer(task.TxNetwork)
	if err != nil {
		return err
	}
	return finalizer.Run(ctx, task)
}
