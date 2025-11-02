package core

import (
	"context"
	"sync"

	queue_models "fm-go-rpc/internal/queue/models"
	queue_service "fm-go-rpc/internal/queue/service"
	"fm-go-rpc/types"
)

// AddressGate serialises transactions per (network, fromAddress).
type AddressGate interface {
	Acquire(ctx context.Context, network, from string) (release func(), err error)
}

// TaskWorker consumes tasks from the pending channel and delegates the
// processing to the queue service.
func TaskWorker(
	parentContext context.Context,
	taskChannel <-chan queue_models.SyncerTask,
	waitGroup *sync.WaitGroup,
	workerID int,
	addressGate AddressGate,
	taskService *queue_service.TaskService,
) {
	defer waitGroup.Done()
	defer func() {
		if recovered := recover(); recovered != nil {
			types.JsonLog.Errorf("[worker %d] panic: %v", workerID, recovered)
		}
	}()

	for {
		select {
		case <-parentContext.Done():
			return
		case task, channelOpen := <-taskChannel:
			if !channelOpen {
				return
			}
			taskService.HandleTask(parentContext, task, workerID, addressGate)
		}
	}
}
