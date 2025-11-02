package queue

import (
	"context"
	"fm-go-rpc/types"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

// ETH newHeads 수신 → 현재 헤드 이하(≤) 모두 트리거
func StartEthHeadWatcher(ctx context.Context, ethChan <-chan *ethtypes.Header) {
	defer func() {
		if r := recover(); r != nil {
			types.JsonLog.Errorf("panic in StartEthHeadWatcher: %v", r)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case hdr, ok := <-ethChan:
			if !ok {
				types.JsonLog.Warn("eth header channel closed")
				return
			}
			if errs := triggerBlockListeners("ETH", hdr.Number.Uint64()); len(errs) > 0 {
				for _, e := range errs {
					types.JsonLog.Errorf("ETH listener error: %v", e)
				}
			}
		}
	}
}
