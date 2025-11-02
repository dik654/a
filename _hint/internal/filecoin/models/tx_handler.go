package models

import (
	"context"
	"database/sql"
	queue_models "fm-go-rpc/internal/queue/models"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
)

type TxHandler func(
	ctx context.Context,
	tx *sql.Tx,
	receipt *lotustypes.MessageReceipt,
	proposeReturn *multisig.ProposeReturn,
	approveReturn *multisig.ApproveReturn,
	ethReturnBytes []byte,
	task queue_models.SyncerTask,
) (string, error)
