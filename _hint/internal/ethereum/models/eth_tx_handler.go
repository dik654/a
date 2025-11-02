package models

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/queue/models"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

type TxHandler func(
	ctx context.Context,
	tx *sql.Tx,
	Receipt *ethtypes.Receipt,
	Task models.SyncerTask,
) (string, error)
