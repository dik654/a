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

func GetUserPeriodicRecord(ctx context.Context, userUuid, network, currency string) (*models.UserPeriodicRecord, error) {
	tableName := repository.BuildTableName(network, currency, "user_periodic_records")

	query := fmt.Sprintf(`
		SELECT user_uuid, created_at, periodic_rewards
		FROM %s
		WHERE user_uuid = ?
		LIMIT 1;
	`, tableName)

	var info models.UserPeriodicRecord
	err := types.DB.QueryRowContext(ctx, query, userUuid).Scan(
		&info.UserUUID,
		&info.CreatedAt,
		&info.PeriodicRewards,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows // ← nil,nil 대신 ErrNoRows 반환을 권장
		}
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("GetUserPeriodicRecord failed: %v", err))
	}
	return &info, nil
}
