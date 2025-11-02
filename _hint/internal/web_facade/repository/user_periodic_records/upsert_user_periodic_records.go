package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"
)

func UpsertUserPeriodicRecord(ctx context.Context, tx *sql.Tx, network, currency string, info *models.UserPeriodicRecord) error {
	tableName := repository.BuildTableName(network, currency, "user_periodic_records")
	query := fmt.Sprintf(`
		INSERT INTO %s (
			user_uuid, created_at,
			periodic_rewards, 
		) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE
			periodic_rewards = VALUES(periodic_rewards),
	`, tableName)
	_, err := types.DB.ExecContext(ctx, query,
		info.UserUUID,
		info.CreatedAt,
		info.PeriodicRewards,
	)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("UpsertUserPeriodicRecord failed: %v", err))
	}
	return nil
}
