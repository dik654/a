package queue

import (
	"context"
	"fm-go-rpc/internal/chains/filecoin/view"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
	"time"
)

func ProcessTxWatcher(ctx context.Context, interval time.Duration, task queue_models.ExtendedSyncerTask) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		fmt.Println("filecoin tx watcher start")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := checkAndFinalizePendingTxs(); err != nil {
				return err
			}
		}
	}
}

func checkAndFinalizePendingTxs() error {
	headHeight, err := view.GetFilecoinHeadHeight()
	if err != nil {
		types.JsonLog.Errorf("fail to get head height: %v", err)
		return err
	}
	fmt.Println(headHeight)
	// 현재 헤드 이하 전부 트리거
	if errs := triggerBlockListeners("FIL", headHeight); len(errs) > 0 {
		for _, e := range errs {
			types.JsonLog.Errorf("FIL block listener error: %v", e)
		}
	}
	return nil
}
