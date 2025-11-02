package repository

import (
	"context"

	"fm-go-rpc/internal/queue/models"
)

// Deprecated: Use QueueRepository.FetchPendingTasks instead
func FetchPendingTasks(ctx context.Context, taskChan chan models.SyncerTask) {
	// This function is deprecated and should be replaced with QueueRepository usage
	// For now, we'll just close the channel to avoid blocking
	close(taskChan)
	return
}
