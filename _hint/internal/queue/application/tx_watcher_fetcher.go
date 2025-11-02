package application

// import (
// 	"context"
// 	"fm-go-rpc/internal/queue/models"
// 	"fm-go-rpc/internal/queue/repository"
// 	"fm-go-rpc/types"
// )

// // 모든 체인의 pending tx watcher를 실행
// func TxWatcherFetcher(confirmChan chan models.ExtendedSyncerTask) {
// 	if err := HydrateWaitConfirmListeners(context.Background(), confirmChan, 10_000); err != nil {
// 		types.JsonLog.Errorf("hydrate wait-confirm failed: %v", err)
// 	}
// 	repository.FetchConfirmedTasks(confirmChan)
// 	repository.FetchWaitConfirmTasks(confirmChan)
// }
