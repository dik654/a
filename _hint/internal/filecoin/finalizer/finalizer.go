package finalizer

import (
	"context"
	"fmt"

	"fm-go-rpc/internal/chains/filecoin/domain"
	filecoinrpc "fm-go-rpc/internal/chains/filecoin/rpc"
	queue_models "fm-go-rpc/internal/queue/models"
)

type Finalizer struct {
	domain *domain.Service
	rpc    filecoinrpc.Client
}

func New(domainSvc *domain.Service, rpcClient filecoinrpc.Client) *Finalizer {
	return &Finalizer{
		domain: domainSvc,
		rpc:    rpcClient,
	}
}

func (f *Finalizer) Run(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	if !task.TxMessage.Valid || task.TxMessage.String == "" {
		return fmt.Errorf("filecoin finalizer: missing tx hash for task uuid=%s", task.TxUuid)
	}

	receipt, err := f.rpc.WaitMessage(ctx, task.TxMessage.String)
	if err != nil {
		return f.domain.HandleReceiptLookupFailure(ctx, task.SyncerTask, err)
	}

	return f.domain.ProcessReceipt(ctx, task.SyncerTask, receipt)
}
