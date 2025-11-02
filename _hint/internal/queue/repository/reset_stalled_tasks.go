package repository

import (
	"context"
	"fmt"

	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
)

func ResetStalledTasks(ctx context.Context, maxAgeSec int) error {
	q := fmt.Sprintf(`
        UPDATE %s.syncer_task
        SET task_status = ?
        WHERE task_status = ?
          AND updated_at < NOW() - INTERVAL ? SECOND`,
		types.DB_NAME)
	_, err := types.DB.ExecContext(ctx, q, models.StatusReady, models.StatusPending, maxAgeSec)
	return err
}
