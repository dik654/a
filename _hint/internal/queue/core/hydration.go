package core

import (
	"context"
	"time"

	"fm-go-rpc/internal/logger"
	queue_application "fm-go-rpc/internal/queue/application"
	chain_finalizer "fm-go-rpc/internal/queue/application/chain_finalizer"
	chain_inspector "fm-go-rpc/internal/queue/application/chain_inspector"
)

// StartHydrationLoop periodically triggers hydration for wait-confirm listeners.
func StartHydrationLoop(ctx context.Context, inspRouter *chain_inspector.Router, finRouter *chain_finalizer.Router, interval time.Duration, batch int, loggerSvc logger.LoggerService) {
	if inspRouter == nil {
		inspRouter = chain_inspector.NewRouter()
	}
	if finRouter == nil {
		finRouter = chain_finalizer.NewRouter()
	}

	if err := queue_application.HydrateWaitConfirmListeners(ctx, inspRouter, finRouter, batch); err != nil {
		loggerSvc.Error("Hydration initial failed", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := queue_application.HydrateWaitConfirmListeners(ctx, inspRouter, finRouter, batch); err != nil {
				loggerSvc.Error("Hydration loop failed", err)
			}
		}
	}
}
