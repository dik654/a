package repository

import (
	"context"
	"database/sql"
	"time"

	"fm-go-rpc/internal/queue/models"
)

// TaskRepository defines the standardized interface for task-related database operations
type TaskRepository interface {
	// Read operations
	FetchReadyTasks(ctx context.Context, limit int) ([]models.SyncerTask, error)
	FetchPendingTasks(ctx context.Context, limit int) ([]models.SyncerTask, error)
	FetchWaitConfirmTasks(ctx context.Context, limit int) ([]models.ExtendedSyncerTask, error)
	FetchSendableTasks(ctx context.Context, limit int) ([]models.SyncerTask, error)
	FetchUnfinalizedForHydration(ctx context.Context, limit int) ([]models.ExtendedSyncerTask, error)
	GetTaskByUUID(ctx context.Context, uuid string) (*models.SyncerTask, error)
	GetFailedTasks(ctx context.Context, limit, offset int) ([]models.SyncerFailedTask, error)

	// Write operations
	InsertTask(ctx context.Context, tx *sql.Tx, txType uint8, network, currency, txUuid, txMessage, txVariables string) error
	UpdateTaskStatus(ctx context.Context, tx *sql.Tx, uuid string, status int) error
	UpdateTaskBlocks(ctx context.Context, tx *sql.Tx, uuid string, included, confirm uint64) error
	SetTxSent(ctx context.Context, tx *sql.Tx, txUUID, txHash string, rawHex *string) error
	DeleteTask(ctx context.Context, tx *sql.Tx, uuid string) error
	DeleteTaskByMessage(ctx context.Context, tx *sql.Tx, txHash string) error

	// Batch operations
	RequeueFailedTasks(ctx context.Context, taskIDs []uint64) error
	RequeueAllFailedTasks(ctx context.Context) error
	RequeueTaskWithDelay(ctx context.Context, tx *sql.Tx, txUUID string, delaySec int) error
	MarkTasksWatching(ctx context.Context, taskIDs []uint64) error
	ResetStalledTasks(ctx context.Context, maxAgeSec int) error

	// Failed task operations
	InsertFailedTask(ctx context.Context, tx *sql.Tx, task models.SyncerTask, reason string) error

	// Transaction management
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// ChainRepository defines the standardized interface for chain-specific database operations
type ChainRepository interface {
	// Chain configuration
	GetChainConfig(ctx context.Context, network string) (*ChainConfig, error)
	UpdateChainConfig(ctx context.Context, tx *sql.Tx, config *ChainConfig) error

	// Chain state tracking
	UpdateChainHead(ctx context.Context, tx *sql.Tx, network string, height uint64) error
	GetChainHead(ctx context.Context, network string) (uint64, error)

	// Transaction history and monitoring
	GetTransactionHistory(ctx context.Context, network, address string, limit int) ([]Transaction, error)
	GetTransactionByHash(ctx context.Context, network, txHash string) (*Transaction, error)
	InsertTransaction(ctx context.Context, tx *sql.Tx, transaction *Transaction) error

	// Network-specific operations
	GetNetworkStats(ctx context.Context, network string) (*NetworkStats, error)
	UpdateNetworkStats(ctx context.Context, tx *sql.Tx, network string, stats *NetworkStats) error

	// Transaction management
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// ChainConfig represents chain-specific configuration
type ChainConfig struct {
	Network         string        `json:"network"`
	Enabled         bool          `json:"enabled"`
	ConfirmBlocks   uint64        `json:"confirm_blocks"`
	RPCEndpoints    []string      `json:"rpc_endpoints"`
	MaxRetries      int           `json:"max_retries"`
	TimeoutDuration time.Duration `json:"timeout_duration"`
	GasSettings     *GasConfig    `json:"gas_settings,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// GasConfig represents gas-related configuration for chains that support it
type GasConfig struct {
	DefaultGasLimit    uint64  `json:"default_gas_limit"`
	GasPriceMultiplier float64 `json:"gas_price_multiplier"`
	MaxGasPrice        uint64  `json:"max_gas_price"`
}

// Transaction represents a blockchain transaction record
type Transaction struct {
	ID          uint64    `json:"id" db:"id"`
	Network     string    `json:"network" db:"network"`
	TxHash      string    `json:"tx_hash" db:"tx_hash"`
	FromAddress string    `json:"from_address" db:"from_address"`
	ToAddress   string    `json:"to_address" db:"to_address"`
	Amount      string    `json:"amount" db:"amount"`
	Currency    string    `json:"currency" db:"currency"`
	BlockHeight uint64    `json:"block_height" db:"block_height"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// NetworkStats represents network-specific statistics
type NetworkStats struct {
	Network             string        `json:"network"`
	CurrentHeight       uint64        `json:"current_height"`
	LastProcessedHeight uint64        `json:"last_processed_height"`
	PendingTxCount      int           `json:"pending_tx_count"`
	FailedTxCount       int           `json:"failed_tx_count"`
	AvgConfirmTime      time.Duration `json:"avg_confirm_time"`
	LastUpdated         time.Time     `json:"last_updated"`
}
