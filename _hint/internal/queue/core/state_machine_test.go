package core

import (
	"context"
	"database/sql"
	"testing"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
)

// MockDB provides a mock database for testing
type MockDB struct {
	tasks map[string]*queue_models.SyncerTask
	calls []string
}

func NewMockDB() *MockDB {
	return &MockDB{
		tasks: make(map[string]*queue_models.SyncerTask),
		calls: make([]string, 0),
	}
}

func (m *MockDB) addTask(uuid string, status int) {
	m.tasks[uuid] = &queue_models.SyncerTask{
		TxUuid:     uuid,
		TaskStatus: status,
		TxNetwork:  "ethereum",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

func (m *MockDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	m.calls = append(m.calls, "QueryRowContext")
	// This is a simplified mock - in real tests, you'd use a proper mock library
	return nil
}

func TestTaskStateMachineValidateTransition(t *testing.T) {
	sm := &TaskStateMachine{}

	tests := []struct {
		name    string
		from    TaskState
		to      TaskState
		wantErr bool
	}{
		{
			name:    "valid ready to pending",
			from:    StateReady,
			to:      StatePending,
			wantErr: false,
		},
		{
			name:    "valid pending to wait_confirm",
			from:    StatePending,
			to:      StateWaitConfirm,
			wantErr: false,
		},
		{
			name:    "valid wait_confirm to done",
			from:    StateWaitConfirm,
			to:      StateDone,
			wantErr: false,
		},
		{
			name:    "invalid ready to done",
			from:    StateReady,
			to:      StateDone,
			wantErr: true,
		},
		{
			name:    "invalid done to pending",
			from:    StateDone,
			to:      StatePending,
			wantErr: true,
		},
		{
			name:    "valid failed to ready (retry)",
			from:    StateFailed,
			to:      StateReady,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sm.ValidateTransition(tt.from, tt.to)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTransition() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTaskStateString(t *testing.T) {
	tests := []struct {
		state    TaskState
		expected string
	}{
		{StateReady, "READY"},
		{StatePending, "PENDING"},
		{StateWaitConfirm, "WAIT_CONFIRM"},
		{StateWatching, "WATCHING"},
		{StateDone, "DONE"},
		{StateFailed, "FAILED"},
		{TaskState(99), "UNKNOWN(99)"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.state.String(); got != tt.expected {
				t.Errorf("TaskState.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestTaskStateMachineIsTerminalState(t *testing.T) {
	sm := &TaskStateMachine{}

	tests := []struct {
		state    TaskState
		terminal bool
	}{
		{StateReady, false},
		{StatePending, false},
		{StateWaitConfirm, false},
		{StateWatching, false},
		{StateDone, true},
		{StateFailed, true},
	}

	for _, tt := range tests {
		t.Run(tt.state.String(), func(t *testing.T) {
			if got := sm.IsTerminalState(tt.state); got != tt.terminal {
				t.Errorf("IsTerminalState() = %v, want %v", got, tt.terminal)
			}
		})
	}
}

func TestTaskStateMachineGetValidNextStates(t *testing.T) {
	sm := &TaskStateMachine{}

	tests := []struct {
		state    TaskState
		expected []TaskState
	}{
		{StateReady, []TaskState{StatePending, StateFailed}},
		{StatePending, []TaskState{StateWaitConfirm, StateFailed}},
		{StateWaitConfirm, []TaskState{StateWatching, StateDone, StateFailed}},
		{StateWatching, []TaskState{StateDone, StateFailed}},
		{StateDone, []TaskState{}},
		{StateFailed, []TaskState{StateReady}},
	}

	for _, tt := range tests {
		t.Run(tt.state.String(), func(t *testing.T) {
			got := sm.GetValidNextStates(tt.state)
			if len(got) != len(tt.expected) {
				t.Errorf("GetValidNextStates() length = %v, want %v", len(got), len(tt.expected))
				return
			}

			for i, state := range got {
				if state != tt.expected[i] {
					t.Errorf("GetValidNextStates()[%d] = %v, want %v", i, state, tt.expected[i])
				}
			}
		})
	}
}
