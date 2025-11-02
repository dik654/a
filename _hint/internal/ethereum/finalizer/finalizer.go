package finalizer

import (
	"context"
	"fmt"

	"fm-go-rpc/internal/chains/ethereum/domain"
	ethrpc "fm-go-rpc/internal/chains/ethereum/rpc"
	queue_models "fm-go-rpc/internal/queue/models"

	"github.com/ethereum/go-ethereum/common"
)

type Finalizer struct {
	rpc    ethrpc.Client
	domain *domain.Service
}

func New(domainSvc *domain.Service, rpcClient ethrpc.Client) *Finalizer {
	return &Finalizer{
		rpc:    rpcClient,
		domain: domainSvc,
	}
}

func (f *Finalizer) Run(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	if !task.TxMessage.Valid || task.TxMessage.String == "" {
		return fmt.Errorf("ethereum finalizer: missing tx hash for task uuid=%s", task.TxUuid)
	}

	receipt, err := f.rpc.GetReceipt(ctx, common.HexToHash(task.TxMessage.String))
	if err != nil {
		return f.domain.HandleReceiptLookupFailure(ctx, task.SyncerTask, fmt.Errorf("check ethereum message status failed: %w", err))
	}

	return f.domain.ProcessReceipt(ctx, task.SyncerTask, receipt)
}
