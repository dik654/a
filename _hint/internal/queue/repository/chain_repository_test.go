package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func setupChainRepo(t *testing.T) (ChainRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}

	repo := NewChainRepository(db, "test_db", NewNoOpTransactionMetrics())

	cleanup := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("sqlmock expectations: %v", err)
		}
		_ = db.Close()
	}

	return repo, mock, cleanup
}

func TestChainRepositoryGetChainConfig(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	expectedConfig := &ChainConfig{
		Network:         "ethereum",
		Enabled:         true,
		ConfirmBlocks:   12,
		RPCEndpoints:    []string{"https://eth.example.com", "https://eth2.example.com"},
		MaxRetries:      3,
		TimeoutDuration: 30 * time.Second,
		GasSettings: &GasConfig{
			DefaultGasLimit:    21000,
			GasPriceMultiplier: 1.2,
			MaxGasPrice:        100000000000,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	rpcEndpointsJSON, _ := json.Marshal(expectedConfig.RPCEndpoints)
	gasSettingsJSON, _ := json.Marshal(expectedConfig.GasSettings)

	row := sqlmock.NewRows([]string{
		"network", "enabled", "confirm_blocks", "rpc_endpoints", "max_retries",
		"timeout_duration", "gas_settings", "created_at", "updated_at",
	}).AddRow(
		expectedConfig.Network, expectedConfig.Enabled, expectedConfig.ConfirmBlocks,
		string(rpcEndpointsJSON), expectedConfig.MaxRetries, expectedConfig.TimeoutDuration,
		string(gasSettingsJSON), expectedConfig.CreatedAt, expectedConfig.UpdatedAt,
	)

	mock.ExpectQuery("SELECT .* FROM test_db.chain_config WHERE network = \\?").
		WithArgs("ethereum").
		WillReturnRows(row)

	config, err := repo.GetChainConfig(context.Background(), "ethereum")
	if err != nil {
		t.Fatalf("GetChainConfig failed: %v", err)
	}

	if config.Network != expectedConfig.Network {
		t.Errorf("Network = %v, want %v", config.Network, expectedConfig.Network)
	}
	if config.Enabled != expectedConfig.Enabled {
		t.Errorf("Enabled = %v, want %v", config.Enabled, expectedConfig.Enabled)
	}
	if config.ConfirmBlocks != expectedConfig.ConfirmBlocks {
		t.Errorf("ConfirmBlocks = %v, want %v", config.ConfirmBlocks, expectedConfig.ConfirmBlocks)
	}
	if len(config.RPCEndpoints) != len(expectedConfig.RPCEndpoints) {
		t.Errorf("RPCEndpoints length = %v, want %v", len(config.RPCEndpoints), len(expectedConfig.RPCEndpoints))
	}
	if config.GasSettings.DefaultGasLimit != expectedConfig.GasSettings.DefaultGasLimit {
		t.Errorf("DefaultGasLimit = %v, want %v", config.GasSettings.DefaultGasLimit, expectedConfig.GasSettings.DefaultGasLimit)
	}
}

func TestChainRepositoryGetChainConfigNotFound(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	mock.ExpectQuery("SELECT .* FROM test_db.chain_config WHERE network = \\?").
		WithArgs("nonexistent").
		WillReturnError(sql.ErrNoRows)

	config, err := repo.GetChainConfig(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("Expected GetChainConfig to fail for nonexistent network")
	}
	if config != nil {
		t.Error("Expected config to be nil for nonexistent network")
	}

	// Check that it's a validation error
	if repoErr, ok := err.(*RepositoryError); ok {
		if repoErr.Category != ErrorCategoryValidation {
			t.Errorf("Expected validation error, got %v", repoErr.Category)
		}
	} else {
		t.Error("Expected RepositoryError")
	}
}

func TestChainRepositoryUpdateChainConfig(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	config := &ChainConfig{
		Network:         "ethereum",
		Enabled:         true,
		ConfirmBlocks:   12,
		RPCEndpoints:    []string{"https://eth.example.com"},
		MaxRetries:      3,
		TimeoutDuration: 30 * time.Second,
		GasSettings: &GasConfig{
			DefaultGasLimit:    21000,
			GasPriceMultiplier: 1.2,
			MaxGasPrice:        100000000000,
		},
	}

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	rpcEndpointsJSON, _ := json.Marshal(config.RPCEndpoints)
	gasSettingsJSON, _ := json.Marshal(config.GasSettings)

	mock.ExpectExec("INSERT INTO test_db.chain_config").
		WithArgs(config.Network, config.Enabled, config.ConfirmBlocks,
			rpcEndpointsJSON, config.MaxRetries, config.TimeoutDuration, gasSettingsJSON).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.UpdateChainConfig(context.Background(), tx, config)
	if err != nil {
		t.Fatalf("UpdateChainConfig failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestChainRepositoryGetChainHead(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	expectedHeight := uint64(12345)

	row := sqlmock.NewRows([]string{"height"}).AddRow(expectedHeight)

	mock.ExpectQuery("SELECT height FROM test_db.chain_head WHERE network = \\?").
		WithArgs("ethereum").
		WillReturnRows(row)

	height, err := repo.GetChainHead(context.Background(), "ethereum")
	if err != nil {
		t.Fatalf("GetChainHead failed: %v", err)
	}

	if height != expectedHeight {
		t.Errorf("Height = %v, want %v", height, expectedHeight)
	}
}

func TestChainRepositoryGetChainHeadNotFound(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	mock.ExpectQuery("SELECT height FROM test_db.chain_head WHERE network = \\?").
		WithArgs("nonexistent").
		WillReturnError(sql.ErrNoRows)

	height, err := repo.GetChainHead(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("Expected GetChainHead to fail for nonexistent network")
	}
	if height != 0 {
		t.Error("Expected height to be 0 for nonexistent network")
	}

	// Check that it's a validation error
	if repoErr, ok := err.(*RepositoryError); ok {
		if repoErr.Category != ErrorCategoryValidation {
			t.Errorf("Expected validation error, got %v", repoErr.Category)
		}
	} else {
		t.Error("Expected RepositoryError")
	}
}

func TestChainRepositoryUpdateChainHead(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("INSERT INTO test_db.chain_head").
		WithArgs("ethereum", uint64(12345)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.UpdateChainHead(context.Background(), tx, "ethereum", 12345)
	if err != nil {
		t.Fatalf("UpdateChainHead failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestChainRepositoryGetTransactionHistory(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	expectedTxs := []Transaction{
		{
			ID:          1,
			Network:     "ethereum",
			TxHash:      "0xabc123",
			FromAddress: "0xfrom",
			ToAddress:   "0xto",
			Amount:      "1000000000000000000",
			Currency:    "ETH",
			BlockHeight: 12345,
			Status:      "confirmed",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          2,
			Network:     "ethereum",
			TxHash:      "0xdef456",
			FromAddress: "0xfrom2",
			ToAddress:   "0xto2",
			Amount:      "2000000000000000000",
			Currency:    "ETH",
			BlockHeight: 12346,
			Status:      "confirmed",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	rows := sqlmock.NewRows([]string{
		"id", "network", "tx_hash", "from_address", "to_address",
		"amount", "currency", "block_height", "status", "created_at", "updated_at",
	})

	for _, tx := range expectedTxs {
		rows.AddRow(
			tx.ID, tx.Network, tx.TxHash, tx.FromAddress, tx.ToAddress,
			tx.Amount, tx.Currency, tx.BlockHeight, tx.Status, tx.CreatedAt, tx.UpdatedAt,
		)
	}

	mock.ExpectQuery("SELECT .* FROM test_db.chain_transactions WHERE network = \\? AND \\(from_address = \\? OR to_address = \\?\\)").
		WithArgs("ethereum", "0xaddress", "0xaddress", 10).
		WillReturnRows(rows)

	txs, err := repo.GetTransactionHistory(context.Background(), "ethereum", "0xaddress", 10)
	if err != nil {
		t.Fatalf("GetTransactionHistory failed: %v", err)
	}

	if len(txs) != len(expectedTxs) {
		t.Errorf("Expected %d transactions, got %d", len(expectedTxs), len(txs))
	}

	for i, tx := range txs {
		expected := expectedTxs[i]
		if tx.ID != expected.ID {
			t.Errorf("Transaction %d: ID = %v, want %v", i, tx.ID, expected.ID)
		}
		if tx.TxHash != expected.TxHash {
			t.Errorf("Transaction %d: TxHash = %v, want %v", i, tx.TxHash, expected.TxHash)
		}
		if tx.Network != expected.Network {
			t.Errorf("Transaction %d: Network = %v, want %v", i, tx.Network, expected.Network)
		}
	}
}

func TestChainRepositoryGetTransactionByHash(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	expectedTx := Transaction{
		ID:          1,
		Network:     "ethereum",
		TxHash:      "0xabc123",
		FromAddress: "0xfrom",
		ToAddress:   "0xto",
		Amount:      "1000000000000000000",
		Currency:    "ETH",
		BlockHeight: 12345,
		Status:      "confirmed",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	row := sqlmock.NewRows([]string{
		"id", "network", "tx_hash", "from_address", "to_address",
		"amount", "currency", "block_height", "status", "created_at", "updated_at",
	}).AddRow(
		expectedTx.ID, expectedTx.Network, expectedTx.TxHash, expectedTx.FromAddress, expectedTx.ToAddress,
		expectedTx.Amount, expectedTx.Currency, expectedTx.BlockHeight, expectedTx.Status,
		expectedTx.CreatedAt, expectedTx.UpdatedAt,
	)

	mock.ExpectQuery("SELECT .* FROM test_db.chain_transactions WHERE network = \\? AND tx_hash = \\?").
		WithArgs("ethereum", "0xabc123").
		WillReturnRows(row)

	tx, err := repo.GetTransactionByHash(context.Background(), "ethereum", "0xabc123")
	if err != nil {
		t.Fatalf("GetTransactionByHash failed: %v", err)
	}

	if tx.ID != expectedTx.ID {
		t.Errorf("ID = %v, want %v", tx.ID, expectedTx.ID)
	}
	if tx.TxHash != expectedTx.TxHash {
		t.Errorf("TxHash = %v, want %v", tx.TxHash, expectedTx.TxHash)
	}
	if tx.Network != expectedTx.Network {
		t.Errorf("Network = %v, want %v", tx.Network, expectedTx.Network)
	}
}

func TestChainRepositoryGetTransactionByHash_NotFound(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	mock.ExpectQuery("SELECT .* FROM test_db.chain_transactions WHERE network = \\? AND tx_hash = \\?").
		WithArgs("ethereum", "0xnonexistent").
		WillReturnError(sql.ErrNoRows)

	tx, err := repo.GetTransactionByHash(context.Background(), "ethereum", "0xnonexistent")
	if err == nil {
		t.Fatal("Expected GetTransactionByHash to fail for nonexistent transaction")
	}
	if tx != nil {
		t.Error("Expected transaction to be nil for nonexistent hash")
	}

	// Check that it's a validation error
	if repoErr, ok := err.(*RepositoryError); ok {
		if repoErr.Category != ErrorCategoryValidation {
			t.Errorf("Expected validation error, got %v", repoErr.Category)
		}
	} else {
		t.Error("Expected RepositoryError")
	}
}

func TestChainRepositoryInsertTransaction(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	transaction := &Transaction{
		Network:     "ethereum",
		TxHash:      "0xabc123",
		FromAddress: "0xfrom",
		ToAddress:   "0xto",
		Amount:      "1000000000000000000",
		Currency:    "ETH",
		BlockHeight: 12345,
		Status:      "confirmed",
	}

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("INSERT INTO test_db.chain_transactions").
		WithArgs(transaction.Network, transaction.TxHash, transaction.FromAddress,
			transaction.ToAddress, transaction.Amount, transaction.Currency,
			transaction.BlockHeight, transaction.Status).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.InsertTransaction(context.Background(), tx, transaction)
	if err != nil {
		t.Fatalf("InsertTransaction failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestChainRepositoryGetNetworkStats(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	expectedStats := &NetworkStats{
		Network:             "ethereum",
		CurrentHeight:       12345,
		LastProcessedHeight: 12340,
		PendingTxCount:      5,
		FailedTxCount:       2,
		AvgConfirmTime:      30 * time.Second,
		LastUpdated:         time.Now(),
	}

	row := sqlmock.NewRows([]string{
		"network", "current_height", "last_processed_height", "pending_tx_count",
		"failed_tx_count", "avg_confirm_time", "last_updated",
	}).AddRow(
		expectedStats.Network, expectedStats.CurrentHeight, expectedStats.LastProcessedHeight,
		expectedStats.PendingTxCount, expectedStats.FailedTxCount, expectedStats.AvgConfirmTime,
		expectedStats.LastUpdated,
	)

	mock.ExpectQuery("SELECT .* FROM test_db.network_stats WHERE network = \\?").
		WithArgs("ethereum").
		WillReturnRows(row)

	stats, err := repo.GetNetworkStats(context.Background(), "ethereum")
	if err != nil {
		t.Fatalf("GetNetworkStats failed: %v", err)
	}

	if stats.Network != expectedStats.Network {
		t.Errorf("Network = %v, want %v", stats.Network, expectedStats.Network)
	}
	if stats.CurrentHeight != expectedStats.CurrentHeight {
		t.Errorf("CurrentHeight = %v, want %v", stats.CurrentHeight, expectedStats.CurrentHeight)
	}
	if stats.PendingTxCount != expectedStats.PendingTxCount {
		t.Errorf("PendingTxCount = %v, want %v", stats.PendingTxCount, expectedStats.PendingTxCount)
	}
}

func TestChainRepositoryUpdateNetworkStats(t *testing.T) {
	repo, mock, cleanup := setupChainRepo(t)
	defer cleanup()

	stats := &NetworkStats{
		Network:             "ethereum",
		CurrentHeight:       12345,
		LastProcessedHeight: 12340,
		PendingTxCount:      5,
		FailedTxCount:       2,
		AvgConfirmTime:      30 * time.Second,
	}

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("INSERT INTO test_db.network_stats").
		WithArgs("ethereum", stats.CurrentHeight, stats.LastProcessedHeight,
			stats.PendingTxCount, stats.FailedTxCount, stats.AvgConfirmTime).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.UpdateNetworkStats(context.Background(), tx, "ethereum", stats)
	if err != nil {
		t.Fatalf("UpdateNetworkStats failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}
