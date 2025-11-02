package application

import (
	"context"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
)

// senderOut   : status=0 신규 작업(온체인 발사 단계) 전달
// pendingOut  : status=1 포함 여부 확인 단계 전달
// confirmOut  : status=2 컨펌 대기/리스너 등록 단계 전달
func TaskFetcher(
	ctx context.Context,
	senderOut chan queue_models.SyncerTask,
	pendingOut chan queue_models.SyncerTask,
	confirmOut chan queue_models.ExtendedSyncerTask,
) {
	// 재시작 복구: pending/confirm 먼저 퍼올리고(즉시 송출), 그다음 ready 루프
	go queue_repository.FetchPendingTasks(ctx, pendingOut)     // status=1
	go queue_repository.FetchWaitConfirmTasks(ctx, confirmOut) // status=2

	// status=0 → status=1로 올리면서 senderOut으로 송출(기존 FetchReadyTasks 내부에서 FOR UPDATE)
	queue_repository.FetchReadyTasks(ctx, senderOut)

	// (안전장치) 혹시 Fetch* 루프가 예외로 빠져 종료되면 다시 기동
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			go queue_repository.FetchPendingTasks(ctx, pendingOut)
			go queue_repository.FetchWaitConfirmTasks(ctx, confirmOut)
			go queue_repository.FetchReadyTasks(ctx, senderOut)
		}
	}
}
