package repository

import (
	"context"
	"fmt"
	"strings"

	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
)

// 상태를 3(리스너 등록됨)으로 올리는 함수
func MarkTasksWatching(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}
	ph := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args[i] = id
	}

	q := fmt.Sprintf(`
        UPDATE %s.syncer_task
        SET task_status = ?
        WHERE syncer_task_id IN (%s)
    `, types.DB_NAME, strings.Join(ph, ","))

	argsWithStatus := append([]any{models.StatusWatching}, args...)
	_, err := types.DB.ExecContext(ctx, q, argsWithStatus...)
	return err
}
