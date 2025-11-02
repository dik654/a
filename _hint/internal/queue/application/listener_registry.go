package application

import (
	"context"
	"fmt"
	"sync"

	chain_finalizer "fm-go-rpc/internal/queue/application/chain_finalizer"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
)

var (
	regMu  sync.Mutex
	regSet = map[string]struct{}{}
)

// EnsureRegisterOnce registers a block listener callback exactly once per
// (network, txUUID, confirmBlock) key. Later calls with the same identity are ignored.
func EnsureRegisterOnce(chain, txUUID string, confirmBlock uint64, cb func() error) bool {
	key := fmt.Sprintf("%s:%s:%d", chain, txUUID, confirmBlock)
	regMu.Lock()
	if _, ok := regSet[key]; ok {
		regMu.Unlock()
		return false
	}
	regSet[key] = struct{}{}
	regMu.Unlock()

	RegisterBlockListener(chain, confirmBlock, cb)
	types.JsonLog.Infof("[BL:register] chain=%s block=%d uuid=%s", chain, confirmBlock, txUUID)
	return true
}

// runImmediate triggers the confirm flow asynchronously. Used when the current
// head already passed the confirmation block and we can finalise immediately.
func runImmediate(ctx context.Context, router *chain_finalizer.Router, t queue_models.ExtendedSyncerTask) {
	go func(tt queue_models.ExtendedSyncerTask) {
		if err := HandleConfirmFlow(ctx, router, tt); err != nil {
			types.JsonLog.Errorf("immediate process failed: %v", err)
		}
	}(t)
}
