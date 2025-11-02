package service

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	plugin "fm-go-rpc/internal/chain/plugin"
	chain_finalizer "fm-go-rpc/internal/queue/application/chain_finalizer"
	queue_models "fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/sirupsen/logrus"
)

type stubExecutor struct {
	preflightResult string
	preflightErr    error

	executeHash string
	executeRaw  *string
	executeFrom string
	executeErr  error

	confirmBlocks uint64
	confirmErr    error
}

func (s *stubExecutor) Preflight(ctx context.Context, task queue_models.SyncerTask) (string, error) {
	return s.preflightResult, s.preflightErr
}

func (s *stubExecutor) Execute(ctx context.Context, task queue_models.SyncerTask) (string, *string, string, error) {
	return s.executeHash, s.executeRaw, s.executeFrom, s.executeErr
}

func (s *stubExecutor) ConfirmBlocks(_ string) (uint64, error) {
	if s.confirmErr != nil {
		return 0, s.confirmErr
	}
	return s.confirmBlocks, nil
}

type stubInspector struct {
	includedHeight uint64
	includedOK     bool
	includedErr    error

	head    uint64
	headErr error
}

func (s *stubInspector) GetIncludedHeight(ctx context.Context, network, txHash string) (uint64, bool, error) {
	return s.includedHeight, s.includedOK, s.includedErr
}

func (s *stubInspector) GetHead(ctx context.Context, network string) (uint64, error) {
	return s.head, s.headErr
}

type stubPluginExecutor struct{}

func (stubPluginExecutor) Preflight(ctx context.Context, task queue_models.SyncerTask) (string, error) {
	return "", errors.New("not implemented")
}

func (stubPluginExecutor) Execute(ctx context.Context, task queue_models.SyncerTask) (string, *string, string, error) {
	return "", nil, "", errors.New("not implemented")
}

func (stubPluginExecutor) EstimateGas(ctx context.Context, task queue_models.SyncerTask) (plugin.GasEstimate, error) {
	return plugin.GasEstimate{}, errors.New("not implemented")
}

func (stubPluginExecutor) ValidateTask(ctx context.Context, task queue_models.SyncerTask) error {
	return errors.New("not implemented")
}

type stubPluginInspector struct{}

func (stubPluginInspector) GetIncludedHeight(ctx context.Context, network, txHash string) (uint64, bool, error) {
	return 0, false, errors.New("not implemented")
}

func (stubPluginInspector) GetHead(ctx context.Context, network string) (uint64, error) {
	return 0, errors.New("not implemented")
}

func (stubPluginInspector) GetTransactionReceipt(ctx context.Context, network, txHash string) (plugin.TransactionReceipt, error) {
	return plugin.TransactionReceipt{}, errors.New("not implemented")
}

func (stubPluginInspector) HealthCheck(ctx context.Context, network string) error {
	return errors.New("not implemented")
}

func (stubPluginInspector) GetBlockTime(ctx context.Context, network string, height uint64) (time.Time, error) {
	return time.Time{}, errors.New("not implemented")
}

type stubPluginFinalizer struct{}

func (stubPluginFinalizer) Run(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	return nil
}

func (stubPluginFinalizer) Validate(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	return nil
}

func (stubPluginFinalizer) IsIdempotent(ctx context.Context, task queue_models.ExtendedSyncerTask) (bool, error) {
	return false, nil
}

func (stubPluginFinalizer) Rollback(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	return nil
}

type stubModule struct {
	name          string
	confirmBlocks uint64
	finalizer     plugin.Finalizer
}

func (m *stubModule) Name() string                { return m.name }
func (m *stubModule) Network() string             { return m.name }
func (m *stubModule) Executor() plugin.TxExecutor { return stubPluginExecutor{} }
func (m *stubModule) Inspector() plugin.ChainInspector {
	return stubPluginInspector{}
}
func (m *stubModule) Finalizer() plugin.Finalizer {
	if m.finalizer != nil {
		return m.finalizer
	}
	return stubPluginFinalizer{}
}
func (m *stubModule) ConfirmBlocks() uint64                 { return m.confirmBlocks }
func (m *stubModule) HealthCheck(ctx context.Context) error { return nil }

type stubGate struct{}

func (stubGate) Acquire(ctx context.Context, network, from string) (func(), error) {
	return func() {}, nil
}

func registerModule(t *testing.T, name string, confirm uint64, finalizer plugin.Finalizer) {
	t.Helper()
	plugin.Register(&stubModule{name: name, confirmBlocks: confirm, finalizer: finalizer})
}

func withMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	return db, mock
}

func TestTaskService_HandleTask_PreflightError(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	executor := &stubExecutor{
		preflightErr:  errors.New("preflight failed"),
		confirmBlocks: 12,
	}
	inspector := &stubInspector{}
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-PREFLIGHT"
	registerModule(t, network, 12, nil)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-1",
		TxNetwork: network,
		TxType:    0,
	}

	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(
			queue_models.StatusReady,
			sqlmock.AnyArg(),
			task.TxUuid,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	service.HandleTask(context.Background(), task, 1, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestTaskService_HandleTask_SuccessWaitConfirm(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	txHash := "0xabc"
	executor := &stubExecutor{
		preflightResult: "0xfrom",
		executeHash:     txHash,
		executeErr:      nil,
		confirmBlocks:   12,
	}
	inspector := &stubInspector{
		includedHeight: 100,
		includedOK:     true,
		head:           90,
	}
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-SUCCESS"
	registerModule(t, network, 12, nil)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-success",
		TxNetwork: network,
		TxType:    0,
	}

	// First transaction: SetTxSent + UpdateTaskStatus (pending)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(txHash, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusPending, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// Second transaction: UpdateTaskBlocks + UpdateTaskStatus(wait confirm)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(uint64(100), uint64(112), task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusWaitConfirm, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// MarkTasksWatching
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusWatching, task.Id).
		WillReturnResult(sqlmock.NewResult(1, 1))

	service.HandleTask(context.Background(), task, 2, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

type recordingFinalizer struct {
	tasks []queue_models.ExtendedSyncerTask
	mu    sync.Mutex
	ch    chan queue_models.ExtendedSyncerTask
}

func newRecordingFinalizer() *recordingFinalizer {
	return &recordingFinalizer{ch: make(chan queue_models.ExtendedSyncerTask, 1)}
}

func (r *recordingFinalizer) Run(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	r.mu.Lock()
	r.tasks = append(r.tasks, task)
	r.mu.Unlock()
	if r.ch != nil {
		r.ch <- task
	}
	return nil
}

func (r *recordingFinalizer) Validate(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	return nil
}

func (r *recordingFinalizer) IsIdempotent(ctx context.Context, task queue_models.ExtendedSyncerTask) (bool, error) {
	return false, nil
}

func (r *recordingFinalizer) Rollback(ctx context.Context, task queue_models.ExtendedSyncerTask) error {
	return nil
}

func (r *recordingFinalizer) waitForCall(t *testing.T) queue_models.ExtendedSyncerTask {
	t.Helper()
	select {
	case task := <-r.ch:
		return task
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for finalizer run")
	}
	return queue_models.ExtendedSyncerTask{}
}

func TestTaskService_HandleTask_ImmediateFinalizer(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	txHash := "0ximmediate"
	executor := &stubExecutor{
		preflightResult: "0xfrom",
		executeHash:     txHash,
		executeErr:      nil,
		confirmBlocks:   6,
	}
	inspector := &stubInspector{
		includedHeight: 50,
		includedOK:     true,
		head:           60,
	}
	finalizer := newRecordingFinalizer()
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-IMMEDIATE"
	registerModule(t, network, 6, finalizer)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-immediate",
		TxNetwork: network,
		TxType:    1,
	}

	// Broadcast transaction
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(txHash, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusPending, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// Inclusion update
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(uint64(50), uint64(56), task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusWaitConfirm, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	service.HandleTask(context.Background(), task, 3, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}

	finalizedTask := finalizer.waitForCall(t)
	if finalizedTask.TxUuid != task.TxUuid {
		t.Fatalf("finalized task uuid mismatch: got %s want %s", finalizedTask.TxUuid, task.TxUuid)
	}
	if finalizedTask.ConfirmationBlock == nil || *finalizedTask.ConfirmationBlock != 56 {
		t.Fatalf("expected confirmation block 56, got %+v", finalizedTask.ConfirmationBlock)
	}
	if finalizedTask.ReceiptBlock == nil || *finalizedTask.ReceiptBlock != 50 {
		t.Fatalf("expected receipt block 50, got %+v", finalizedTask.ReceiptBlock)
	}
}

func TestTaskService_HandleTask_ExecuteError(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	executor := &stubExecutor{
		preflightResult: "0xfrom",
		executeErr:      errors.New("execute failed"),
		confirmBlocks:   12,
	}
	inspector := &stubInspector{}
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-EXECUTE-ERROR"
	registerModule(t, network, 12, nil)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-execute-error",
		TxNetwork: network,
		TxType:    0,
	}

	// Expect requeue with backoff
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusReady, sqlmock.AnyArg(), task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	service.HandleTask(context.Background(), task, 1, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestTaskService_HandleTask_InclusionNotFound(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	txHash := "0xnotfound"
	executor := &stubExecutor{
		preflightResult: "0xfrom",
		executeHash:     txHash,
		executeErr:      nil,
		confirmBlocks:   12,
	}
	inspector := &stubInspector{
		includedOK: false, // Transaction not found
	}
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-NOT-FOUND"
	registerModule(t, network, 12, nil)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-not-found",
		TxNetwork: network,
		TxType:    0,
	}

	// Broadcast transaction
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(txHash, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusPending, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// Requeue with backoff when not found
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusReady, sqlmock.AnyArg(), task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	service.HandleTask(context.Background(), task, 1, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestTaskService_HandleTask_InspectorError(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	txHash := "0xinspectorerror"
	executor := &stubExecutor{
		preflightResult: "0xfrom",
		executeHash:     txHash,
		executeErr:      nil,
		confirmBlocks:   12,
	}
	inspector := &stubInspector{
		includedErr: errors.New("inspector RPC error"),
	}
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-INSPECTOR-ERROR"
	registerModule(t, network, 12, nil)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-inspector-error",
		TxNetwork: network,
		TxType:    0,
	}

	// Broadcast transaction
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(txHash, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusPending, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// Requeue with backoff on inspector error
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusReady, sqlmock.AnyArg(), task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	service.HandleTask(context.Background(), task, 1, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestTaskService_HandleTask_AlreadyBroadcast(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	txHash := "0xalreadybroadcast"
	executor := &stubExecutor{
		confirmBlocks: 12,
	}
	inspector := &stubInspector{
		includedHeight: 100,
		includedOK:     true,
		head:           90, // Not yet confirmed
	}
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-ALREADY-BROADCAST"
	registerModule(t, network, 12, nil)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-already-broadcast",
		TxNetwork: network,
		TxType:    0,
		TxMessage: sql.NullString{String: txHash, Valid: true}, // Already has tx hash
	}

	// Should skip broadcast and go directly to inclusion check
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(uint64(100), uint64(112), task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusWaitConfirm, task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// MarkTasksWatching
	mock.ExpectExec("UPDATE .*syncer_task").
		WithArgs(queue_models.StatusWatching, task.Id).
		WillReturnResult(sqlmock.NewResult(1, 1))

	service.HandleTask(context.Background(), task, 1, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestTaskService_HandleTask_ConfirmBlocksError(t *testing.T) {
	db, mock := withMockDB(t)
	defer db.Close()

	origLogger := types.JsonLog
	types.JsonLog = logrus.New()
	defer func() { types.JsonLog = origLogger }()

	origDB := types.DB
	types.DB = db
	defer func() { types.DB = origDB }()

	executor := &stubExecutor{
		confirmErr: errors.New("confirm blocks error"),
	}
	inspector := &stubInspector{}
	service := NewTaskService(db, executor, inspector, chain_finalizer.NewRouter())

	network := "TEST-CONFIRM-ERROR"
	registerModule(t, network, 12, nil)

	task := queue_models.SyncerTask{
		TxUuid:    "uuid-confirm-error",
		TxNetwork: network,
		TxType:    0,
	}

	// Should insert failed task and delete original
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .*syncer_failed_task").
		WithArgs(task.TxUuid, task.TxNetwork, task.TxCurrency, task.TxType, task.TxMessage, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("DELETE FROM .*syncer_task").
		WithArgs(task.TxUuid).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	service.HandleTask(context.Background(), task, 1, stubGate{})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}
