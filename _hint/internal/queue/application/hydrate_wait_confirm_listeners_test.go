package application

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	plugin "fm-go-rpc/internal/chain/plugin"
	chain_finalizer "fm-go-rpc/internal/queue/application/chain_finalizer"
	chain_inspector "fm-go-rpc/internal/queue/application/chain_inspector"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"

	"github.com/sirupsen/logrus"
)

type recordingHydrationFinalizer struct {
	mu    sync.Mutex
	tasks []queue_models.ExtendedSyncerTask
	ch    chan queue_models.ExtendedSyncerTask
}

func newRecordingHydrationFinalizer() *recordingHydrationFinalizer {
	return &recordingHydrationFinalizer{
		ch: make(chan queue_models.ExtendedSyncerTask, 1),
	}
}

func (r *recordingHydrationFinalizer) Run(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	r.mu.Lock()
	r.tasks = append(r.tasks, task)
	r.mu.Unlock()
	r.ch <- task
	return nil
}

func (r *recordingHydrationFinalizer) wait(t *testing.T) queue_models.ExtendedSyncerTask {
	t.Helper()
	select {
	case task := <-r.ch:
		return task
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for finalizer run")
	}
	return queue_models.ExtendedSyncerTask{}
}

type stubHydrationInspector struct {
	head uint64
	err  error
}

func (s stubHydrationInspector) GetIncludedHeight(ctx context.Context, network, txHash string) (uint64, bool, error) {
	return 0, false, nil
}

func (s stubHydrationInspector) GetHead(ctx context.Context, network string) (uint64, error) {
	if s.err != nil {
		return 0, s.err
	}
	return s.head, nil
}

type hydrateModule struct {
	name          string
	confirmBlocks uint64
	inspector     plugin.ChainInspector
	finalizer     plugin.Finalizer
}

func (m *hydrateModule) Name() string                     { return m.name }
func (m *hydrateModule) Executor() plugin.TxExecutor      { return nil }
func (m *hydrateModule) Inspector() plugin.ChainInspector { return m.inspector }
func (m *hydrateModule) Finalizer() plugin.Finalizer      { return m.finalizer }
func (m *hydrateModule) ConfirmBlocks() uint64            { return m.confirmBlocks }

func resetHydrationGlobals() {
	regMu.Lock()
	regSet = map[string]struct{}{}
	regMu.Unlock()

	types.BlockListenersMu.Lock()
	types.BlockListeners = make(map[string]map[uint64][]func() error)
	types.BlockListenersMu.Unlock()
}

func TestHydrateWaitConfirmListeners_ImmediateFinalization(t *testing.T) {
	resetHydrationGlobals()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	finalizer := newRecordingHydrationFinalizer()
	moduleName := "ETH-HYDRATE"

	plugin.Register(&hydrateModule{
		name:          moduleName,
		confirmBlocks: 6,
		inspector:     stubHydrationInspector{head: 150},
		finalizer:     finalizer,
	})

	origFetch := fetchUnfinalizedForHydration
	origMark := markTasksWatching
	defer func() {
		fetchUnfinalizedForHydration = origFetch
		markTasksWatching = origMark
	}()

	receiptBlock := uint64(120)
	confirmBlock := uint64(130)

	fetchUnfinalizedForHydration = func(ctx context.Context, limit int) ([]queue_models.ExtendedSyncerTask, error) {
		return []queue_models.ExtendedSyncerTask{
			{
				SyncerTask: queue_models.SyncerTask{
					Id:         42,
					TxUuid:     "uuid-hydrate",
					TxNetwork:  moduleName,
					TaskStatus: queue_models.StatusWaitConfirm,
					TxMessage:  sql.NullString{String: "0xhydrate", Valid: true},
				},
				ReceiptBlock:      &receiptBlock,
				ConfirmationBlock: &confirmBlock,
			},
		}, nil
	}

	var marked []uint64
	markTasksWatching = func(ctx context.Context, ids []uint64) error {
		marked = append(marked, ids...)
		return nil
	}

	ctx := context.Background()
	err := HydrateWaitConfirmListeners(ctx, chain_inspector.NewRouter(), chain_finalizer.NewRouter(), 10)
	if err != nil {
		t.Fatalf("HydrateWaitConfirmListeners returned error: %v", err)
	}

	finalized := finalizer.wait(t)
	if finalized.TxUuid != "uuid-hydrate" {
		t.Fatalf("unexpected finalized task uuid: %s", finalized.TxUuid)
	}
	if finalized.ConfirmationBlock == nil || *finalized.ConfirmationBlock != confirmBlock {
		t.Fatalf("confirmation block mismatch: %+v", finalized.ConfirmationBlock)
	}

	if len(marked) != 1 || marked[0] != 42 {
		t.Fatalf("expected task 42 to be marked watching, got %v", marked)
	}
}

func TestHydrateWaitConfirmListeners_RegistersListenerAndFinalizesOnBlock(t *testing.T) {
	resetHydrationGlobals()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	finalizer := newRecordingHydrationFinalizer()
	moduleName := "ETH-HYDRATE-LISTENER"

	plugin.Register(&hydrateModule{
		name:          moduleName,
		confirmBlocks: 6,
		inspector:     stubHydrationInspector{head: 90},
		finalizer:     finalizer,
	})

	origFetch := fetchUnfinalizedForHydration
	origMark := markTasksWatching
	defer func() {
		fetchUnfinalizedForHydration = origFetch
		markTasksWatching = origMark
	}()

	receiptBlock := uint64(100)
	confirmBlock := uint64(120)

	task := queue_models.ExtendedSyncerTask{
		SyncerTask: queue_models.SyncerTask{
			Id:         77,
			TxUuid:     "uuid-listener",
			TxNetwork:  moduleName,
			TaskStatus: queue_models.StatusWaitConfirm,
			TxMessage:  sql.NullString{String: "0xhydrate-listener", Valid: true},
		},
		ReceiptBlock:      &receiptBlock,
		ConfirmationBlock: &confirmBlock,
	}

	fetchUnfinalizedForHydration = func(ctx context.Context, limit int) ([]queue_models.ExtendedSyncerTask, error) {
		return []queue_models.ExtendedSyncerTask{task}, nil
	}

	var marked []uint64
	markTasksWatching = func(ctx context.Context, ids []uint64) error {
		marked = append(marked, ids...)
		return nil
	}

	ctx := context.Background()
	err := HydrateWaitConfirmListeners(ctx, chain_inspector.NewRouter(), chain_finalizer.NewRouter(), 5)
	if err != nil {
		t.Fatalf("HydrateWaitConfirmListeners returned error: %v", err)
	}

	if len(marked) != 1 || marked[0] != task.Id {
		t.Fatalf("expected id %d to be marked watching, got %v", task.Id, marked)
	}

	types.BlockListenersMu.Lock()
	listenersByBlock := types.BlockListeners[moduleName]
	var callbacks []func() error
	if listenersByBlock != nil {
		callbacks = append(callbacks, listenersByBlock[confirmBlock]...)
	}
	types.BlockListenersMu.Unlock()

	if len(callbacks) != 1 {
		t.Fatalf("expected a single listener to be registered, got %d", len(callbacks))
	}

	if err := callbacks[0](); err != nil {
		t.Fatalf("listener callback returned error: %v", err)
	}

	finalized := finalizer.wait(t)
	if finalized.TxUuid != task.TxUuid {
		t.Fatalf("unexpected finalized task uuid: got %s want %s", finalized.TxUuid, task.TxUuid)
	}
	if finalized.ConfirmationBlock == nil || *finalized.ConfirmationBlock != confirmBlock {
		t.Fatalf("confirmation block mismatch: %+v", finalized.ConfirmationBlock)
	}
}

func TestHydrateWaitConfirmListeners_InspectorHeadError(t *testing.T) {
	resetHydrationGlobals()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	finalizer := newRecordingHydrationFinalizer()
	moduleName := "ETH-HYDRATE-HEAD-ERR"

	plugin.Register(&hydrateModule{
		name:          moduleName,
		confirmBlocks: 6,
		inspector:     stubHydrationInspector{err: fmt.Errorf("boom")},
		finalizer:     finalizer,
	})

	origFetch := fetchUnfinalizedForHydration
	origMark := markTasksWatching
	defer func() {
		fetchUnfinalizedForHydration = origFetch
		markTasksWatching = origMark
	}()

	confirmBlock := uint64(140)

	fetchUnfinalizedForHydration = func(ctx context.Context, limit int) ([]queue_models.ExtendedSyncerTask, error) {
		return []queue_models.ExtendedSyncerTask{
			{
				SyncerTask: queue_models.SyncerTask{
					Id:         88,
					TxUuid:     "uuid-head-err",
					TxNetwork:  moduleName,
					TaskStatus: queue_models.StatusWaitConfirm,
				},
				ConfirmationBlock: &confirmBlock,
			},
		}, nil
	}

	var marked []uint64
	markTasksWatching = func(ctx context.Context, ids []uint64) error {
		marked = append(marked, ids...)
		return nil
	}

	if err := HydrateWaitConfirmListeners(context.Background(), chain_inspector.NewRouter(), chain_finalizer.NewRouter(), 3); err != nil {
		t.Fatalf("HydrateWaitConfirmListeners returned error: %v", err)
	}

	if len(marked) != 0 {
		t.Fatalf("expected no tasks marked watching, got %v", marked)
	}
	if len(finalizer.tasks) != 0 {
		t.Fatalf("expected finalizer not to run, ran %d times", len(finalizer.tasks))
	}

	types.BlockListenersMu.Lock()
	defer types.BlockListenersMu.Unlock()
	if listeners := types.BlockListeners[moduleName][confirmBlock]; len(listeners) != 0 {
		t.Fatalf("expected no listeners registered, got %d", len(listeners))
	}
}

func TestEnsureRegisterOnce_DedupesRegistrations(t *testing.T) {
	resetHydrationGlobals()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	chain := "CHAIN-REG"
	txUUID := "uuid-dedupe"
	blockNum := uint64(77)

	invocations := 0
	cb := func() error {
		invocations++
		return nil
	}

	if ok := EnsureRegisterOnce(chain, txUUID, blockNum, cb); !ok {
		t.Fatal("first registration should return true")
	}

	types.BlockListenersMu.Lock()
	listeners := types.BlockListeners[chain][blockNum]
	types.BlockListenersMu.Unlock()
	if len(listeners) != 1 {
		t.Fatalf("expected exactly one listener, got %d", len(listeners))
	}

	if ok := EnsureRegisterOnce(chain, txUUID, blockNum, cb); ok {
		t.Fatal("duplicate registration should return false")
	}

	types.BlockListenersMu.Lock()
	listeners = types.BlockListeners[chain][blockNum]
	types.BlockListenersMu.Unlock()
	if len(listeners) != 1 {
		t.Fatalf("expected listener count to remain 1, got %d", len(listeners))
	}

	// Execute registered callback to ensure it still functions.
	if err := listeners[0](); err != nil {
		t.Fatalf("listener callback returned error: %v", err)
	}
	if invocations != 1 {
		t.Fatalf("expected callback to run once, ran %d times", invocations)
	}
}
