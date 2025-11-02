package queue

import (
	"context"
	"errors"
	"fm-go-rpc/types"
	"fmt"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

func ProcessTxWatcher(ctx context.Context, ethChan <-chan *ethtypes.Header) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case header, ok := <-ethChan:
			if !ok {
				// 구독 채널이 종료됨
				return errors.New("newHead channel closed")
			}
			fmt.Println(header.Number.Uint64())
			if errs := triggerBlockListeners("ETH", header.Number.Uint64()); len(errs) > 0 {
				for _, e := range errs {
					types.JsonLog.Errorf("block listener error: %v", e)
				}
			}
		}
	}
}

// 트리거: []error 반환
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
