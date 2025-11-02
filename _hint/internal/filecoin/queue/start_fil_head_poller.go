package queue

import (
	"context"
	"fmt"
	"time"

	filecoin_view "fm-go-rpc/internal/chains/filecoin/view"
	"fm-go-rpc/types"
)

// FIL: 주기적으로 헤드 조회 → 현재 헤드 이하(≤) 모두 트리거
func StartFilHeadPoller(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			head, err := filecoin_view.GetFilecoinHeadHeight()
			if err != nil {
				types.JsonLog.Errorf("fail to get FIL head: %v", err)
				continue
			}
			if errs := triggerBlockListeners("FIL", head); len(errs) > 0 {
				for _, e := range errs {
					types.JsonLog.Errorf("FIL listener error: %v", e)
				}
			}
		}
	}
}

// 공용 트리거: 현재 블록 번호(currentBlockNum) 이하의 모든 리스너 실행
// 현재 블록 번호(current) 이하(≤)의 모든 리스너 실행
func triggerBlockListeners(chain string, current uint64) []error {
	var (
		toTrigger []func() error
		blockKeys []uint64
	)

	types.BlockListenersMu.Lock()
	if listenersByBlock, ok := types.BlockListeners[chain]; ok {
		for b, cbs := range listenersByBlock {
			if b <= current {
				toTrigger = append(toTrigger, cbs...)
				blockKeys = append(blockKeys, b)
			}
		}
		for _, k := range blockKeys {
			delete(types.BlockListeners[chain], k)
		}
	}
	types.BlockListenersMu.Unlock()

	if len(blockKeys) > 0 {
		types.JsonLog.Infof("[BL:trigger] chain=%s current=%d blocks=%v callbacks=%d",
			chain, current, blockKeys, len(toTrigger))
	}

	if len(toTrigger) == 0 {
		return nil
	}

	errCh := make(chan error, len(toTrigger))
	for _, cb := range toTrigger {
		go func(cb func() error) {
			defer func() {
				if r := recover(); r != nil {
					errCh <- fmt.Errorf("panic in block listener: %v", r)
				}
			}()
			errCh <- cb()
		}(cb)
	}

	var errs []error
	for i := 0; i < len(toTrigger); i++ {
		if err := <-errCh; err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}
