package config

import (
	"time"
)

// Configuration는 애플리케이션의 모든 설정을 담는 구조체입니다.
type Configuration struct {
	// Database 설정
	Database DatabaseConfig `json:"database"`

	// Server 설정
	Server ServerConfig `json:"server"`

	// Queue 설정
	Queue QueueConfig `json:"queue"`

	// Blockchain 설정
	Blockchain BlockchainConfig `json:"blockchain"`

	// Logging 설정
	Logging LoggingConfig `json:"logging"`

	// Monitoring 설정
	Monitoring MonitoringConfig `json:"monitoring"`

	// AWS KMS 설정
	KMS KMSConfig `json:"kms"`

	// CodeVASP 설정
	CodeVASP CodeVASPConfig `json:"codevasp"`

	// AWS 설정
	AWS AWSConfig `json:"aws"`

	// Slack 설정
	Slack SlackConfig `json:"slack"`

	// Java Backend 설정
	JavaBackend JavaBackendConfig `json:"java_backend"`
}

// DatabaseConfig는 데이터베이스 연결 설정입니다.
type DatabaseConfig struct {
	Host            string `json:"host" env:"DB_HOST" envDefault:"localhost"`
	Port            int    `json:"port" env:"DB_PORT" envDefault:"3306"`
	Name            string `json:"name" env:"DB_NAME" envDefault:"fm_go_rpc"`
	User            string `json:"user" env:"DB_USER" envDefault:"root"`
	Password        string `json:"password" env:"DB_PASSWORD" envDefault:""`
	MaxConnections  int    `json:"max_connections" env:"DB_MAX_CONNECTIONS" envDefault:"100"`
	IdleConnections int    `json:"idle_connections" env:"DB_IDLE_CONNECTIONS" envDefault:"10"`
	MaxLifetime     string `json:"max_lifetime" env:"DB_MAX_LIFETIME" envDefault:"1h"`
}

// ServerConfig는 서버 포트 설정입니다.
type ServerConfig struct {
	GrpcPort         int `json:"grpc_port" env:"GRPC_PORT" envDefault:"6001"`
	HttpPort         int `json:"http_port" env:"HTTP_PORT" envDefault:"6000"`
	CodevaspHttpPort int `json:"codevasp_http_port" env:"CODEVASP_HTTP_PORT" envDefault:"7000"`
}

// QueueConfig는 큐 시스템 설정입니다.
type QueueConfig struct {
	WorkerCount        int           `json:"worker_count" env:"QUEUE_WORKER_COUNT" envDefault:"20"`
	FetchBatchSize     int           `json:"fetch_batch_size" env:"QUEUE_FETCH_BATCH_SIZE" envDefault:"50"`
	FetchInterval      time.Duration `json:"fetch_interval" env:"QUEUE_FETCH_INTERVAL" envDefault:"1s"`
	AddressGateTimeout time.Duration `json:"address_gate_timeout" env:"QUEUE_ADDRESS_GATE_TIMEOUT" envDefault:"30s"`
	MaxRetryCount      int           `json:"max_retry_count" env:"QUEUE_MAX_RETRY_COUNT" envDefault:"3"`
	RetryDelay         time.Duration `json:"retry_delay" env:"QUEUE_RETRY_DELAY" envDefault:"5s"`
}

// BlockchainConfig는 블록체인 설정입니다.
type BlockchainConfig struct {
	Filecoin FilecoinConfig `json:"filecoin"`
	Ethereum EthereumConfig `json:"ethereum"`
}

// FilecoinConfig는 Filecoin 블록체인 설정입니다.
type FilecoinConfig struct {
	RpcUrl          string `json:"rpc_url" env:"FILECOIN_RPC_URL" envDefault:"http://localhost:1234/rpc/v0"`
	ChainId         string `json:"chain_id" env:"FILECOIN_CHAIN_ID" envDefault:""`
	Network         string `json:"network" env:"FILECOIN_NETWORK" envDefault:"calibnet"` // mainnet 또는 calibnet
	ConfirmBlock    int    `json:"confirm_block" env:"FILECOIN_CONFIRM_BLOCK" envDefault:"5"`
	PollInterval    string `json:"poll_interval" env:"FILECOIN_POLL_INTERVAL" envDefault:"30s"`
	LotusApiToken   string `json:"lotus_api_token" env:"LOTUS_API_TOKEN" envDefault:""`
	HotMsigAddress  string `json:"hot_msig_address" env:"FIL_HOT_MSIG_ADDRESS" envDefault:""`
	ColdMsigAddress string `json:"cold_msig_address" env:"FIL_COLD_MSIG_ADDRESS" envDefault:""`
}

// EthereumConfig는 Ethereum 블록체인 설정입니다.
type EthereumConfig struct {
	RpcUrl          string `json:"rpc_url" env:"ETHEREUM_RPC_URL" envDefault:"http://localhost:8545"`
	WssUrl          string `json:"wss_url" env:"ETHEREUM_WSS_URL" envDefault:""`
	ChainId         int64  `json:"chain_id" env:"ETHEREUM_CHAIN_ID" envDefault:"11155111"` // Sepolia testnet
	ConfirmBlock    int    `json:"confirm_block" env:"ETHEREUM_CONFIRM_BLOCK" envDefault:"12"`
	PollInterval    string `json:"poll_interval" env:"ETHEREUM_POLL_INTERVAL" envDefault:"12s"`
	HotMsigAddress  string `json:"hot_msig_address" env:"ETH_HOT_MSIG_ADDRESS" envDefault:""`
	ColdMsigAddress string `json:"cold_msig_address" env:"ETH_COLD_MSIG_ADDRESS" envDefault:""`
}

// LoggingConfig는 로깅 설정입니다.
type LoggingConfig struct {
	Level      string `json:"level" env:"LOG_LEVEL" envDefault:"info"`
	Format     string `json:"format" env:"LOG_FORMAT" envDefault:"json"`
	Directory  string `json:"directory" env:"LOG_DIRECTORY" envDefault:"./logs"`
	MaxSize    int    `json:"max_size" env:"LOG_MAX_SIZE" envDefault:"100"`
	MaxAge     int    `json:"max_age" env:"LOG_MAX_AGE" envDefault:"30"`
	MaxBackups int    `json:"max_backups" env:"LOG_MAX_BACKUPS" envDefault:"10"`
	Compress   bool   `json:"compress" env:"LOG_COMPRESS" envDefault:"true"`
}

// MonitoringConfig는 모니터링 설정입니다.
type MonitoringConfig struct {
	PprofEnabled bool `json:"pprof_enabled" env:"PPROF_ENABLED" envDefault:"true"`
	PprofPort    int  `json:"pprof_port" env:"PPROF_PORT" envDefault:"6060"`
	MetricsPort  int  `json:"metrics_port" env:"METRICS_PORT" envDefault:"9090"`
}

// KMSConfig는 AWS KMS 설정입니다.
type KMSConfig struct {
	User  UserKMSConfig  `json:"user"`
	Admin AdminKMSConfig `json:"admin"`
}

// UserKMSConfig는 사용자용 KMS 설정입니다.
type UserKMSConfig struct {
	Region    string `json:"region" env:"AWS_KMS_USER_REGION" envDefault:"ap-northeast-2"`
	AccessKey string `json:"access_key" env:"USER_CONTROLLER_AWS_ACCESS_KEY" envDefault:""`
	SecretKey string `json:"secret_key" env:"USER_CONTROLLER_AWS_SECRET_ACCESS_KEY" envDefault:""`
	KeyId     string `json:"key_id" env:"SUB_AWS_KEY_ID" envDefault:""`
}

// AdminKMSConfig는 관리자용 KMS 설정입니다.
type AdminKMSConfig struct {
	Region    string `json:"region" env:"AWS_KMS_ADMIN_REGION" envDefault:"ap-northeast-2"`
	AccessKey string `json:"access_key" env:"MAIN_AWS_ACCESS_KEY" envDefault:""`
	SecretKey string `json:"secret_key" env:"MAIN_AWS_SECRET_ACCESS_KEY" envDefault:""`
	KeyId     string `json:"key_id" env:"MAIN_AWS_KEY_ID" envDefault:""`
}

// CodeVASPConfig는 CodeVASP 통신 설정입니다.
type CodeVASPConfig struct {
	BaseUrl    string `json:"base_url" env:"CODEVASP_BASE_URL" envDefault:"https://api.codevasp.com"`
	ApiKey     string `json:"api_key" env:"CODEVASP_API_KEY" envDefault:""`
	Timeout    string `json:"timeout" env:"CODEVASP_TIMEOUT" envDefault:"30s"`
	RetryCount int    `json:"retry_count" env:"CODEVASP_RETRY_COUNT" envDefault:"3"`
	// 암복호화 관련 설정
	PrivateKey   string `json:"private_key" env:"CODEVASP_PRIVATE_KEY" envDefault:""`   // Ed25519 개인키 (Base64)
	VaspEntityId string `json:"vasp_entity_id" env:"CODEVASP_ENTITY_ID" envDefault:""` // VASP Entity ID
}

// AWSConfig는 AWS 자격 증명 설정입니다.
type AWSConfig struct {
	EnvAccessKeyId     string `json:"env_access_key_id" env:"AWS_ENV_ACCESS_KEY_ID" envDefault:""`
	EnvSecretAccessKey string `json:"env_secret_access_key" env:"AWS_ENV_SECRET_ACCESS_KEY" envDefault:""`
	KmsAccessKeyId     string `json:"kms_access_key_id" env:"AWS_KMS_ACCESS_KEY_ID" envDefault:""`
	KmsSecretAccessKey string `json:"kms_secret_access_key" env:"AWS_KMS_SECRET_ACCESS_KEY" envDefault:""`
}

// SlackConfig는 Slack 알림 설정입니다.
type SlackConfig struct {
	Channel   string `json:"channel" env:"SLACK_CHANNEL" envDefault:""`
	TxChannel string `json:"tx_channel" env:"TX_SLACK_CHANNEL" envDefault:""`
}

// JavaBackendConfig는 Java 백엔드 API 연동 설정입니다.
type JavaBackendConfig struct {
	BaseUrl string `json:"base_url" env:"JAVA_BACKEND_BASE_URL" envDefault:"http://localhost:8080"`
	Timeout string `json:"timeout" env:"JAVA_BACKEND_TIMEOUT" envDefault:"30s"`
}
