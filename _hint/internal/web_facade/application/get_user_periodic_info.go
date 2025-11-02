package application

import (
	"context"
	"fm-go-rpc/internal/web_facade/models"
	repository "fm-go-rpc/internal/web_facade/repository/user_periodic_records"
)

func GetUserPeriodicRecord(ctx context.Context, userUuid, network, currency string) (*models.UserPeriodicRecord, error) {
	info, err := repository.GetUserPeriodicRecord(ctx, userUuid, network, currency)
	if err != nil {
		return nil, err
	}

	return info, nil
}
