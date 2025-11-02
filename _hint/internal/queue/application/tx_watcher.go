package application

// import (
// 	"context"
// 	ethereum_queue "fm-go-rpc/internal/ethereum/queue"
// 	filecoin_queue "fm-go-rpc/internal/filecoin/queue"
// 	queue_models "fm-go-rpc/internal/queue/models"
// 	"fm-go-rpc/types"
// 	"time"

// 	ethtypes "github.com/ethereum/go-ethereum/core/types"
// )

// func TxWatcher(confirmChan <-chan queue_models.ExtendedSyncerTask, ethChan <-chan *ethtypes.Header) {
// 	defer func() {
// 		if r := recover(); r != nil {
// 			types.JsonLog.Errorf("panic in TxWatcher: %v", r)
// 		}
// 	}()
// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()

// 	for task := range confirmChan {
// 		network := task.TxNetwork

// 		var err error
// 		switch network {
// 		case "ETH":
// 			err = ethereum_queue.ProcessTxWatcher(ctx, ethChan)
// 		case "FIL":
// 			err = filecoin_queue.ProcessTxWatcher(ctx, 20*time.Second, task)
// 		}
// 		if err != nil {
// 			types.JsonLog.Errorf("fail to process %s tx watcher tx: %v", network, err)
// 		}
// 	}
// }
