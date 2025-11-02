package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Loader는 환경변수에서 설정을 로드하는 구조체입니다.
type Loader struct{}

// NewLoader는 새로운 Loader를 생성합니다.
func NewLoader() *Loader {
	return &Loader{}
}

// Load는 환경변수에서 설정을 로드합니다.
func (l *Loader) Load() (*Configuration, error) {
	// 환경별 .env 파일 로드
	if err := l.loadEnvFile(); err != nil {
		return nil, fmt.Errorf("env 파일 로드 실패: %w", err)
	}

	config := &Configuration{}

	// Database 설정 로드
	if err := l.loadDatabaseConfig(&config.Database); err != nil {
		return nil, fmt.Errorf("database config 로드 실패: %w", err)
	}

	// Server 설정 로드
	if err := l.loadServerConfig(&config.Server); err != nil {
		return nil, fmt.Errorf("server config 로드 실패: %w", err)
	}

	// Queue 설정 로드
	if err := l.loadQueueConfig(&config.Queue); err != nil {
		return nil, fmt.Errorf("queue config 로드 실패: %w", err)
	}

	// Blockchain 설정 로드
	if err := l.loadBlockchainConfig(&config.Blockchain); err != nil {
		return nil, fmt.Errorf("blockchain config 로드 실패: %w", err)
	}

	// Logging 설정 로드
	if err := l.loadLoggingConfig(&config.Logging); err != nil {
		return nil, fmt.Errorf("logging config 로드 실패: %w", err)
	}

	// Monitoring 설정 로드
	if err := l.loadMonitoringConfig(&config.Monitoring); err != nil {
		return nil, fmt.Errorf("monitoring config 로드 실패: %w", err)
	}

	// KMS 설정 로드
	if err := l.loadKMSConfig(&config.KMS); err != nil {
		return nil, fmt.Errorf("kms config 로드 실패: %w", err)
	}

	// CodeVASP 설정 로드
	if err := l.loadCodeVASPConfig(&config.CodeVASP); err != nil {
		return nil, fmt.Errorf("codevasp config 로드 실패: %w", err)
	}

	// AWS 설정 로드
	if err := l.loadAWSConfig(&config.AWS); err != nil {
		return nil, fmt.Errorf("aws config 로드 실패: %w", err)
	}

	// Slack 설정 로드
	if err := l.loadSlackConfig(&config.Slack); err != nil {
		return nil, fmt.Errorf("slack config 로드 실패: %w", err)
	}

	return config, nil
}

// loadEnvFile은 환경에 따라 적절한 .env 파일을 로드합니다.
func (l *Loader) loadEnvFile() error {
	// DEV_MODE 환경변수 확인 (main.go에서 명령행 인수로 설정됨)
	devMode := os.Getenv("ENVIRONMENT")
	isDevMode := devMode == "test"

	var envFilePath string

	if isDevMode {
		// 개발 환경
		// envFilePath = "/data/.fm-go-rpc/.env/.development.env"
		envFilePath = "../../.env"
		fmt.Printf("개발 모드: %s 파일 로드 시도\n", envFilePath)
	} else {
		// 프로덕션 환경
		envFilePath = "/data/.fm-go-rpc/.env/.production.env"
		fmt.Printf("프로덕션 모드: %s 파일 로드 시도\n", envFilePath)
	}

	// .env 파일 로드 시도
	err := godotenv.Load(envFilePath)
	if err != nil {
		// 지정된 경로에서 로드 실패 시 현재 디렉토리의 .env 파일 시도
		fmt.Printf("지정된 경로에서 .env 파일 로드 실패: %v\n", err)
		fmt.Println("현재 디렉토리의 .env 파일 로드 시도...")

		err = godotenv.Load(".env")
		if err != nil {
			fmt.Printf("현재 디렉토리의 .env 파일 로드 실패: %v\n", err)
			return fmt.Errorf("env 파일 로드 실패: %w", err)
		}
		fmt.Println("현재 디렉토리의 .env 파일 로드 성공")
	} else {
		fmt.Printf("%s 파일 로드 성공\n", envFilePath)
	}

	return nil
}

// loadDatabaseConfig는 데이터베이스 설정을 로드합니다.
func (l *Loader) loadDatabaseConfig(config *DatabaseConfig) error {
	config.Host = l.getString("DB_HOST", "")
	config.Port = l.getInt("DB_PORT", 3306)
	config.Name = l.getString("DB_NAME", "fm_go_rpc")
	config.User = l.getString("DB_USER", "")
	config.Password = l.getString("DB_PASSWORD", "")
	config.MaxConnections = l.getInt("DB_MAX_CONNECTIONS", 100)
	config.IdleConnections = l.getInt("DB_IDLE_CONNECTIONS", 10)
	config.MaxLifetime = l.getString("DB_MAX_LIFETIME", "1h")

	return nil
}

// loadServerConfig는 서버 설정을 로드합니다.
func (l *Loader) loadServerConfig(config *ServerConfig) error {
	config.GrpcPort = l.getInt("GRPC_PORT", 6001)
	config.HttpPort = l.getInt("HTTP_PORT", 6000)
	config.CodevaspHttpPort = l.getInt("CODEVASP_HTTP_PORT", 7000)

	return nil
}

// loadQueueConfig는 큐 설정을 로드합니다.
func (l *Loader) loadQueueConfig(config *QueueConfig) error {
	config.WorkerCount = l.getInt("QUEUE_WORKER_COUNT", 20)
	config.FetchBatchSize = l.getInt("QUEUE_FETCH_BATCH_SIZE", 50)
	config.FetchInterval = l.getDuration("QUEUE_FETCH_INTERVAL", "1s")
	config.AddressGateTimeout = l.getDuration("QUEUE_ADDRESS_GATE_TIMEOUT", "30s")
	config.MaxRetryCount = l.getInt("QUEUE_MAX_RETRY_COUNT", 3)
	config.RetryDelay = l.getDuration("QUEUE_RETRY_DELAY", "5s")

	return nil
}

// loadBlockchainConfig는 블록체인 설정을 로드합니다.
func (l *Loader) loadBlockchainConfig(config *BlockchainConfig) error {
	// Filecoin 설정
	config.Filecoin.RpcUrl = l.getString("FILECOIN_RPC_URL", "http://localhost:1234/rpc/v0")
	config.Filecoin.ChainId = l.getString("FILECOIN_CHAIN_ID", "")
	config.Filecoin.ConfirmBlock = l.getInt("FILECOIN_CONFIRM_BLOCK", 5)
	config.Filecoin.PollInterval = l.getString("FILECOIN_POLL_INTERVAL", "10s")
	config.Filecoin.LotusApiToken = l.getString("LOTUS_API_TOKEN", "")
	config.Filecoin.HotMsigAddress = l.getString("FIL_HOT_MSIG_ADDRESS", "")
	config.Filecoin.ColdMsigAddress = l.getString("FIL_COLD_MSIG_ADDRESS", "")

	// Ethereum 설정
	config.Ethereum.RpcUrl = l.getString("ETHEREUM_RPC_URL", "http://localhost:8545")
	config.Ethereum.WssUrl = l.getString("ETHEREUM_WSS_URL", "")
	config.Ethereum.ChainId = int64(l.getInt("ETHEREUM_CHAIN_ID", 11155111)) // Sepolia testnet
	config.Ethereum.ConfirmBlock = l.getInt("ETHEREUM_CONFIRM_BLOCK", 12)
	config.Ethereum.PollInterval = l.getString("ETHEREUM_POLL_INTERVAL", "12s")
	config.Ethereum.HotMsigAddress = l.getString("ETH_HOT_MSIG_ADDRESS", "")
	config.Ethereum.ColdMsigAddress = l.getString("ETH_COLD_MSIG_ADDRESS", "")

	return nil
}

// loadLoggingConfig는 로깅 설정을 로드합니다.
func (l *Loader) loadLoggingConfig(config *LoggingConfig) error {
	config.Level = l.getString("LOG_LEVEL", "info")
	config.Format = l.getString("LOG_FORMAT", "json")
	config.Directory = l.getString("LOG_DIRECTORY", "./logs")
	config.MaxSize = l.getInt("LOG_MAX_SIZE", 100)
	config.MaxAge = l.getInt("LOG_MAX_AGE", 30)
	config.MaxBackups = l.getInt("LOG_MAX_BACKUPS", 10)
	config.Compress = l.getBool("LOG_COMPRESS", true)

	return nil
}

// loadMonitoringConfig는 모니터링 설정을 로드합니다.
func (l *Loader) loadMonitoringConfig(config *MonitoringConfig) error {
	config.PprofEnabled = l.getBool("PPROF_ENABLED", true)
	config.PprofPort = l.getInt("PPROF_PORT", 6060)
	config.MetricsPort = l.getInt("METRICS_PORT", 9090)

	return nil
}

// loadKMSConfig는 KMS 설정을 로드합니다.
func (l *Loader) loadKMSConfig(config *KMSConfig) error {
	// User KMS 설정
	config.User.Region = l.getString("AWS_KMS_USER_REGION", "ap-northeast-2")
	config.User.AccessKey = l.getString("USER_CONTROLLER_AWS_ACCESS_KEY", "")
	config.User.SecretKey = l.getString("USER_CONTROLLER_AWS_SECRET_ACCESS_KEY", "")
	config.User.KeyId = l.getString("SUB_AWS_KEY_ID", "")

	// Admin KMS 설정
	config.Admin.Region = l.getString("AWS_KMS_ADMIN_REGION", "ap-northeast-2")
	config.Admin.AccessKey = l.getString("MAIN_AWS_ACCESS_KEY", "")
	config.Admin.SecretKey = l.getString("MAIN_AWS_SECRET_ACCESS_KEY", "")
	config.Admin.KeyId = l.getString("MAIN_AWS_KEY_ID", "")

	return nil
}

// loadCodeVASPConfig는 CodeVASP 설정을 로드합니다.
func (l *Loader) loadCodeVASPConfig(config *CodeVASPConfig) error {
	config.BaseUrl = l.getString("CODEVASP_BASE_URL", "https://api.codevasp.com")
	config.ApiKey = l.getString("CODEVASP_API_KEY", "")
	config.Timeout = l.getString("CODEVASP_TIMEOUT", "30s")
	config.RetryCount = l.getInt("CODEVASP_RETRY_COUNT", 3)
	config.PrivateKey = l.getString("CODEVASP_PRIVATE_KEY", "")
	config.VaspEntityId = l.getString("CODEVASP_ENTITY_ID", "")

	return nil
}

// loadAWSConfig는 AWS 설정을 로드합니다.
func (l *Loader) loadAWSConfig(config *AWSConfig) error {
	config.EnvAccessKeyId = l.getString("AWS_ENV_ACCESS_KEY_ID", "")
	config.EnvSecretAccessKey = l.getString("AWS_ENV_SECRET_ACCESS_KEY", "")
	config.KmsAccessKeyId = l.getString("AWS_KMS_ACCESS_KEY_ID", "")
	config.KmsSecretAccessKey = l.getString("AWS_KMS_SECRET_ACCESS_KEY", "")

	return nil
}

// loadSlackConfig는 Slack 설정을 로드합니다.
func (l *Loader) loadSlackConfig(config *SlackConfig) error {
	config.Channel = l.getString("SLACK_CHANNEL", "")
	config.TxChannel = l.getString("TX_SLACK_CHANNEL", "")

	return nil
}

// getString은 환경변수에서 문자열 값을 가져옵니다.
func (l *Loader) getString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getInt는 환경변수에서 정수 값을 가져옵니다.
func (l *Loader) getInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getBool는 환경변수에서 불린 값을 가져옵니다.
func (l *Loader) getBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// getDuration은 환경변수에서 Duration 값을 가져옵니다.
func (l *Loader) getDuration(key, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	if duration, err := time.ParseDuration(defaultValue); err == nil {
		return duration
	}
	return time.Second
}
