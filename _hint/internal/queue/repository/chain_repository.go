package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// chainRepository implements the ChainRepository interface with standardized error handling
type chainRepository struct {
	db             *sql.DB
	transactionMgr *TransactionManager
	stmtCache      *PreparedStatementCache
	dbName         string
}

// NewChainRepository creates a new chain repository instance
func NewChainRepository(db *sql.DB, dbName string, metrics TransactionMetrics) ChainRepository {
	if metrics == nil {
		metrics = NewNoOpTransactionMetrics()
	}

	return &chainRepository{
		db:             db,
		transactionMgr: NewTransactionManager(db, metrics),
		stmtCache:      NewPreparedStatementCache(db),
		dbName:         dbName,
	}
}

// BeginTx starts a new database transaction
func (r *chainRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, WrapDatabaseError("begin_transaction", "chain_config", err)
	}
	return tx, nil
}

// GetChainConfig retrieves chain configuration by network
func (r *chainRepository) GetChainConfig(ctx context.Context, network string) (*ChainConfig, error) {
	query := fmt.Sprintf(`
		SELECT network, enabled, confirm_blocks, rpc_endpoints, max_retries, 
		       timeout_duration, gas_settings, created_at, updated_at
		FROM %s.chain_config
		WHERE network = ?
	`, r.dbName)

	var config ChainConfig
	var rpcEndpointsJSON, gasSettingsJSON sql.NullString

	err := r.db.QueryRowContext(ctx, query, network).Scan(
		&config.Network, &config.Enabled, &config.ConfirmBlocks,
		&rpcEndpointsJSON, &config.MaxRetries, &config.TimeoutDuration,
		&gasSettingsJSON, &config.CreatedAt, &config.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, NewValidationError("get_chain_config", "chain_config",
				fmt.Sprintf("chain config not found for network: %s", network), err)
		}
		return nil, WrapDatabaseError("get_chain_config", "chain_config", err)
	}

	// Parse RPC endpoints
	if rpcEndpointsJSON.Valid {
		if err := json.Unmarshal([]byte(rpcEndpointsJSON.String), &config.RPCEndpoints); err != nil {
			return nil, NewValidationError("parse_rpc_endpoints", "chain_config",
				fmt.Sprintf("failed to parse RPC endpoints for network %s", network), err)
		}
	}

	// Parse gas settings
	if gasSettingsJSON.Valid {
		var gasSettings GasConfig
		if err := json.Unmarshal([]byte(gasSettingsJSON.String), &gasSettings); err != nil {
			return nil, NewValidationError("parse_gas_settings", "chain_config",
				fmt.Sprintf("failed to parse gas settings for network %s", network), err)
		}
		config.GasSettings = &gasSettings
	}

	return &config, nil
}

// UpdateChainConfig updates or inserts chain configuration
func (r *chainRepository) UpdateChainConfig(ctx context.Context, tx *sql.Tx, config *ChainConfig) error {
	// Marshal JSON fields
	rpcEndpointsJSON, err := json.Marshal(config.RPCEndpoints)
	if err != nil {
		return NewValidationError("marshal_rpc_endpoints", "chain_config",
			"failed to marshal RPC endpoints", err)
	}

	var gasSettingsJSON []byte
	if config.GasSettings != nil {
		gasSettingsJSON, err = json.Marshal(config.GasSettings)
		if err != nil {
			return NewValidationError("marshal_gas_settings", "chain_config",
				"failed to marshal gas settings", err)
		}
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.chain_config 
		(network, enabled, confirm_blocks, rpc_endpoints, max_retries, timeout_duration, gas_settings, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
		enabled = VALUES(enabled),
		confirm_blocks = VALUES(confirm_blocks),
		rpc_endpoints = VALUES(rpc_endpoints),
		max_retries = VALUES(max_retries),
		timeout_duration = VALUES(timeout_duration),
		gas_settings = VALUES(gas_settings),
		updated_at = NOW()
	`, r.dbName)

	_, err = tx.ExecContext(ctx, query,
		config.Network, config.Enabled, config.ConfirmBlocks,
		rpcEndpointsJSON, config.MaxRetries, config.TimeoutDuration,
		gasSettingsJSON,
	)

	if err != nil {
		return WrapDatabaseError("update_chain_config", "chain_config", err)
	}

	return nil
}

// UpdateChainHead updates the current head height for a network
func (r *chainRepository) UpdateChainHead(ctx context.Context, tx *sql.Tx, network string, height uint64) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.chain_head (network, height, updated_at)
		VALUES (?, ?, NOW())
		ON DUPLICATE KEY UPDATE
		height = VALUES(height),
		updated_at = NOW()
	`, r.dbName)

	_, err := tx.ExecContext(ctx, query, network, height)
	if err != nil {
		return WrapDatabaseError("update_chain_head", "chain_head", err)
	}

	return nil
}

// GetChainHead retrieves the current head height for a network
func (r *chainRepository) GetChainHead(ctx context.Context, network string) (uint64, error) {
	query := fmt.Sprintf(`
		SELECT height
		FROM %s.chain_head
		WHERE network = ?
	`, r.dbName)

	var height uint64
	err := r.db.QueryRowContext(ctx, query, network).Scan(&height)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, NewValidationError("get_chain_head", "chain_head",
				fmt.Sprintf("chain head not found for network: %s", network), err)
		}
		return 0, WrapDatabaseError("get_chain_head", "chain_head", err)
	}

	return height, nil
}

// GetTransactionHistory retrieves transaction history for an address
func (r *chainRepository) GetTransactionHistory(ctx context.Context, network, address string, limit int) ([]Transaction, error) {
	query := fmt.Sprintf(`
		SELECT id, network, tx_hash, from_address, to_address, amount, currency, 
		       block_height, status, created_at, updated_at
		FROM %s.chain_transactions
		WHERE network = ? AND (from_address = ? OR to_address = ?)
		ORDER BY block_height DESC, created_at DESC
		LIMIT ?
	`, r.dbName)

	rows, err := r.db.QueryContext(ctx, query, network, address, address, limit)
	if err != nil {
		return nil, WrapDatabaseError("get_transaction_history", "chain_transactions", err)
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var tx Transaction
		err := rows.Scan(
			&tx.ID, &tx.Network, &tx.TxHash, &tx.FromAddress, &tx.ToAddress,
			&tx.Amount, &tx.Currency, &tx.BlockHeight, &tx.Status,
			&tx.CreatedAt, &tx.UpdatedAt,
		)
		if err != nil {
			return nil, WrapDatabaseError("scan_transaction_history", "chain_transactions", err)
		}
		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, WrapDatabaseError("iterate_transaction_history", "chain_transactions", err)
	}

	return transactions, nil
}

// GetTransactionByHash retrieves a specific transaction by hash
func (r *chainRepository) GetTransactionByHash(ctx context.Context, network, txHash string) (*Transaction, error) {
	query := fmt.Sprintf(`
		SELECT id, network, tx_hash, from_address, to_address, amount, currency, 
		       block_height, status, created_at, updated_at
		FROM %s.chain_transactions
		WHERE network = ? AND tx_hash = ?
	`, r.dbName)

	var tx Transaction
	err := r.db.QueryRowContext(ctx, query, network, txHash).Scan(
		&tx.ID, &tx.Network, &tx.TxHash, &tx.FromAddress, &tx.ToAddress,
		&tx.Amount, &tx.Currency, &tx.BlockHeight, &tx.Status,
		&tx.CreatedAt, &tx.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, NewValidationError("get_transaction_by_hash", "chain_transactions",
				fmt.Sprintf("transaction not found: %s on %s", txHash, network), err)
		}
		return nil, WrapDatabaseError("get_transaction_by_hash", "chain_transactions", err)
	}

	return &tx, nil
}

// InsertTransaction inserts a new transaction record
func (r *chainRepository) InsertTransaction(ctx context.Context, tx *sql.Tx, transaction *Transaction) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.chain_transactions 
		(network, tx_hash, from_address, to_address, amount, currency, block_height, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
		from_address = VALUES(from_address),
		to_address = VALUES(to_address),
		amount = VALUES(amount),
		currency = VALUES(currency),
		block_height = VALUES(block_height),
		status = VALUES(status),
		updated_at = NOW()
	`, r.dbName)

	_, err := tx.ExecContext(ctx, query,
		transaction.Network, transaction.TxHash, transaction.FromAddress,
		transaction.ToAddress, transaction.Amount, transaction.Currency,
		transaction.BlockHeight, transaction.Status,
	)

	if err != nil {
		return WrapDatabaseError("insert_transaction", "chain_transactions", err)
	}

	return nil
}

// GetNetworkStats retrieves network statistics
func (r *chainRepository) GetNetworkStats(ctx context.Context, network string) (*NetworkStats, error) {
	query := fmt.Sprintf(`
		SELECT network, current_height, last_processed_height, pending_tx_count, 
		       failed_tx_count, avg_confirm_time, last_updated
		FROM %s.network_stats
		WHERE network = ?
	`, r.dbName)

	var stats NetworkStats
	err := r.db.QueryRowContext(ctx, query, network).Scan(
		&stats.Network, &stats.CurrentHeight, &stats.LastProcessedHeight,
		&stats.PendingTxCount, &stats.FailedTxCount, &stats.AvgConfirmTime,
		&stats.LastUpdated,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, NewValidationError("get_network_stats", "network_stats",
				fmt.Sprintf("network stats not found for: %s", network), err)
		}
		return nil, WrapDatabaseError("get_network_stats", "network_stats", err)
	}

	return &stats, nil
}

// UpdateNetworkStats updates network statistics
func (r *chainRepository) UpdateNetworkStats(ctx context.Context, tx *sql.Tx, network string, stats *NetworkStats) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.network_stats 
		(network, current_height, last_processed_height, pending_tx_count, failed_tx_count, avg_confirm_time, last_updated)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE
		current_height = VALUES(current_height),
		last_processed_height = VALUES(last_processed_height),
		pending_tx_count = VALUES(pending_tx_count),
		failed_tx_count = VALUES(failed_tx_count),
		avg_confirm_time = VALUES(avg_confirm_time),
		last_updated = NOW()
	`, r.dbName)

	_, err := tx.ExecContext(ctx, query,
		network, stats.CurrentHeight, stats.LastProcessedHeight,
		stats.PendingTxCount, stats.FailedTxCount, stats.AvgConfirmTime,
	)

	if err != nil {
		return WrapDatabaseError("update_network_stats", "network_stats", err)
	}

	return nil
}
