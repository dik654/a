package application

import (
	"context"

	chain_finalizer "fm-go-rpc/internal/queue/application/chain_finalizer"
	chain_inspector "fm-go-rpc/internal/queue/application/chain_inspector"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
)

func HydrateWaitConfirmListeners(ctx context.Context, inspRouter *chain_inspector.Router, finRouter *chain_finalizer.Router, batch int) error {
	tasks, err := fetchUnfinalizedForHydration(ctx, batch)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		return nil
	}

	if inspRouter == nil {
		inspRouter = chain_inspector.NewRouter()
	}
	if finRouter == nil {
		finRouter = chain_finalizer.NewRouter()
	}
	heads := make(map[string]uint64)

	getHead := func(net string) (uint64, error) {
		if h, ok := heads[net]; ok {
			return h, nil
		}
		h, err := inspRouter.GetHead(ctx, net)
		if err != nil {
			return 0, err
		}
		heads[net] = h
		return h, nil
	}

	var toMarkWatching []uint64

	for _, t := range tasks {
		if t.ConfirmationBlock == nil {
			continue
		}
		head, err := getHead(t.TxNetwork)
		if err != nil {
			types.JsonLog.Errorf("get head failed: %v", err)
			continue
		}

		confirmBlock := *t.ConfirmationBlock
		types.JsonLog.Infof("[HYDRATE] id=%d net=%s head=%d confirm=%d status=%d uuid=%s", t.Id, t.TxNetwork, head, confirmBlock, t.TaskStatus, t.TxUuid)

		if head >= confirmBlock {
			runImmediate(ctx, finRouter, t)
			if t.TaskStatus == queue_models.StatusWaitConfirm {
				toMarkWatching = append(toMarkWatching, t.Id)
			}
			continue
		}

		if EnsureRegisterOnce(t.TxNetwork, t.TxUuid, confirmBlock, func() error {
			return HandleConfirmFlow(ctx, finRouter, t)
		}) && t.TaskStatus == queue_models.StatusWaitConfirm {
			toMarkWatching = append(toMarkWatching, t.Id)
		}
	}

	if len(toMarkWatching) > 0 {
		_ = markTasksWatching(ctx, toMarkWatching)
	}
	return nil
}
