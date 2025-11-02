// internal/queue/application/confirm.go
package application

import (
	"context"
	"fmt"

	chain_finalizer "fm-go-rpc/internal/queue/application/chain_finalizer"
	queue_models "fm-go-rpc/internal/queue/models"
)

func HandleConfirmFlow(ctx context.Context, router *chain_finalizer.Router, t queue_models.ExtendedSyncerTask) error {
	if router == nil {
		return fmt.Errorf("finalizer router is nil")
	}
	return router.Run(ctx, t)
}
