# 서버 전체 리팩토링 가이드 (전역변수 제거)

## 목표

현재 코드의 문제점:
- `types.DB`, `types.Cron`, `types.Log` 같은 전역변수 사용
- 테스트하기 어려운 구조
- 의존성이 명확하지 않음

새로운 구조:
- 모든 의존성을 명시적으로 주입
- 테스트 가능한 구조
- 직관적이고 읽기 쉬운 코드

---

## 백그라운드 큐 시스템 전체 프로세스

### 목표: DB 정합성을 위한 온체인/오프체인 분리

온체인 작업과 DB 작업을 분리하여 원자성을 보장하고, 블록체인 트랜잭션의 생명주기를 단계별로 관리합니다.

### 전체 흐름도

```
1. gRPC 요청 수신 (Handler)
   └─> UserPoolDeposit(network, amount, ...)
       │
       ├─ fromAddress, keyId 조회 (DB)
       ├─ 트랜잭션 파라미터 준비
       └─ syncer_task 테이블에 INSERT (Status: Ready = 0)
           ├─ tx_uuid: 고유 ID
           ├─ tx_type: "user_pool_deposit"
           ├─ tx_network: "FIL" or "ETH"
           ├─ tx_variables: JSON {fromAddress, toAddress, amount, keyId, ...}
           └─ task_status: 0 (Ready)
           
           [DB Transaction 완료 - 원자성 보장]

2. TaskFetcher (백그라운드)
   └─> 100ms마다 DB 스캔
       └─> SELECT * FROM syncer_task 
           WHERE task_status = 0 AND next_run_at <= NOW()
           └─> Task를 taskChannel로 전송

3. Worker (20개 고루틴)
   └─> taskChannel에서 Task 수신
       │
       ├─ Step 1: Preflight (검증)
       │   └─> Executor.Preflight(task)
       │       ├─ TxVariables 검증
       │       ├─ fromAddress 추출
       │       └─> 반환: fromAddress
       │
       ├─ Step 2: AddressGate (주소별 직렬화)
       │   └─> addressGate.Acquire(network, fromAddress)
       │       └─> 같은 주소는 하나씩만 처리 (nonce 충돌 방지)
       │       └─> 이전 트랜잭션 완료될 때까지 대기
       │
       ├─ Step 3: Execute (온체인 전송)
       │   └─> Executor.Execute(task)
       │       ├─ Message 생성 (JustSendMessage)
       │       ├─ KMS 서명 (SignMessageFilecoin)
       │       ├─ 브로드캐스트 (MpoolPush)
       │       └─> 반환: transactionHash
       │
       ├─ Step 4: 상태 업데이트
       │   └─> UPDATE syncer_task 
       │       SET task_status = 2 (WaitConfirm)
       │           tx_message = transactionHash
       │       WHERE id = task.ID
       │
       └─ Step 5: AddressGate 해제
           └─> addressGate.Release(network, fromAddress)
           
           [다음 주소의 트랜잭션 처리 가능]

4. BlockListener (백그라운드)
   └─> 블록체인 최신 높이 모니터링
       │
       ├─ Filecoin: Polling 방식
       │   └─> 1초마다 ChainHead 조회
       │
       └─ Ethereum: WebSocket 구독
           └─> newHeads 이벤트 수신
           
       └─> 현재 블록 높이 >= 확정 블록?
           └─> WatcherCallback 실행
               └─> Finalizer.Run(task)

5. Finalizer (트랜잭션 확정)
   └─> 온체인에서 Receipt 조회
       │
       ├─ Receipt 존재?
       │   ├─ Success: 
       │   │   └─> [DB Transaction 시작]
       │   │       ├─ deposit_info 업데이트
       │   │       ├─ total_deposit_info 업데이트
       │   │       ├─ transaction_history INSERT
       │   │       ├─ syncer_task 상태 = 4 (Done)
       │   │       └─> [COMMIT - 원자성 보장]
       │   │
       │   └─ Failed:
       │       └─> syncer_task 상태 = -1 (Failed)
       │
       └─ Receipt 없음?
           └─> 재시도 or 실패 처리

6. 최종 결과
   └─> syncer_task.task_status = 4 (Done)
       └─> 모든 DB 업데이트 완료
```

### Task 상태 전이 (State Machine)

```
0 (Ready)       : Task 생성됨, 실행 대기 중
    ↓
1 (Pending)     : Worker가 처리 중 (Preflight + Execute)
    ↓
2 (WaitConfirm) : 온체인 전송 완료, 블록 확정 대기
    ↓
3 (Watching)    : 블록 확정, Receipt 조회 중
    ↓
4 (Done)        : 모든 처리 완료
    
-1 (Failed)     : 실패 (어느 단계에서든 발생 가능)
```

### 핵심 포인트

1. **원자성 보장 (Atomicity)**
   - Task 생성: DB Transaction 내에서 INSERT
   - Task 완료: DB Transaction 내에서 모든 업데이트

2. **주소별 직렬화 (Serialization per Address)**
   - AddressGate로 같은 주소의 트랜잭션은 순차 처리
   - nonce 충돌 방지

3. **단계별 처리 (State Machine)**
   - 각 단계는 명확한 상태로 표현
   - 실패 시 어느 단계에서 실패했는지 추적 가능

4. **분리된 책임 (Separation of Concerns)**
   - Handler: Task 생성만 담당
   - Worker: 온체인 실행만 담당
   - Finalizer: DB 최종 업데이트만 담당

---

## 전체 구조 (간단하게)

```
cmd/server_v2/main.go           # 여기서 시작
    ↓
internal/app/bootstrap/app.go   # 애플리케이션 초기화
    ↓
1. Config 로드               (환경변수 읽기)
2. Database 연결             (MySQL)
3. Logger 초기화             (로그 출력)
4. Repository 생성           (DB 쿼리)
5. Service 생성              (비즈니스 로직)
6. Handler 생성              (gRPC 요청 처리)
7. Server 시작               (gRPC 서버)
8. Queue 시작                (백그라운드 Task 처리)
9. BlockListener 시작        (블록 모니터링)
```

---

## Step 1: 디렉토리 생성

```bash
cd /home/dylan/copy-fm-go-rpc

# 새로운 구조 생성
mkdir -p internal/app/config
mkdir -p internal/app/infrastructure/database
mkdir -p internal/app/infrastructure/logger
mkdir -p internal/app/repository
mkdir -p internal/app/service/queue
mkdir -p internal/app/service/blockchain/filecoin
mkdir -p internal/app/service/blockchain/ethereum
mkdir -p internal/app/handler
mkdir -p internal/app/server
mkdir -p internal/app/bootstrap
mkdir -p cmd/server_v2
```

---

## Step 2: Config (설정 관리)

### 파일 1: Config 구조체

**파일:** `internal/app/config/config.go`

```go
package config

import "time"

// Config는 전체 애플리케이션 설정을 담는 구조체입니다.
type Config struct {
	// 데이터베이스 설정
	DatabaseHost            string
	DatabasePort            string
	DatabaseName            string
	DatabaseUser            string
	DatabasePassword        string
	DatabaseMaxConnections  int
	DatabaseIdleConnections int
	
	// gRPC 및 HTTP 서버 설정
	GrpcPort          string  // 6001: gRPC 서버 (실제 비즈니스 로직)
	HttpPort          string  // 6000: HTTP REST Proxy (WebFacadeService, AdminService)
	CodeVaspHttpPort  string  // 7000: HTTP REST Proxy (CodeVaspService - CodeVASP 통신 전용)
	
	// 큐 시스템 설정
	QueueWorkerCount         int
	QueueFetchBatchSize      int
	QueueFetchInterval       time.Duration
	QueueMaxRetryCount       int
	QueueRetryDelay          time.Duration
	QueueAddressGateTimeout  time.Duration
	
	// 블록체인 RPC 설정
	FilecoinRpcUrl       string
	FilecoinConfirmBlock uint64
	EthereumRpcUrl       string
	EthereumConfirmBlock uint64
	
	// 로그 설정
	LogLevel  string // debug, info, warn, error
	LogFormat string // json, text
}
```

### 파일 2: Config 로더 (환경변수에서 읽기)

**중요:** Go module은 `new-fm-go-rpc`로 초기화됩니다.
```bash
cd /home/dylan/new-fm-go-rpc
go mod init new-fm-go-rpc
```

**파일:** `internal/app/config/loader.go`

```go
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// LoadFromEnvironment는 환경변수에서 설정을 읽어옵니다.
func LoadFromEnvironment() (*Config, error) {
	configuration := &Config{
		// 데이터베이스
		DatabaseHost:            getEnvironmentVariable("DB_HOST", "localhost"),
		DatabasePort:            getEnvironmentVariable("DB_PORT", "3306"),
		DatabaseName:            getEnvironmentVariable("DB_NAME", "fm_go_rpc"),
		DatabaseUser:            getEnvironmentVariable("DB_USER", "root"),
		DatabasePassword:        getEnvironmentVariable("DB_PASSWORD", ""),
		DatabaseMaxConnections:  getEnvironmentInt("DB_MAX_CONNECTIONS", 100),
		DatabaseIdleConnections: getEnvironmentInt("DB_IDLE_CONNECTIONS", 10),
		
		// gRPC 및 HTTP 서버
		GrpcPort:         getEnvironmentVariable("GRPC_PORT", "6001"),
		HttpPort:         getEnvironmentVariable("HTTP_PORT", "6000"),
		CodeVaspHttpPort: getEnvironmentVariable("CODEVASP_HTTP_PORT", "7000"),
		
		// 큐 시스템
		QueueWorkerCount:        getEnvironmentInt("QUEUE_WORKER_COUNT", 20),
		QueueFetchBatchSize:     getEnvironmentInt("QUEUE_FETCH_BATCH_SIZE", 50),
		QueueFetchInterval:      getEnvironmentDuration("QUEUE_FETCH_INTERVAL", 100*time.Millisecond),
		QueueMaxRetryCount:      getEnvironmentInt("QUEUE_MAX_RETRY", 5),
		QueueRetryDelay:         getEnvironmentDuration("QUEUE_RETRY_DELAY", 5*time.Second),
		QueueAddressGateTimeout: getEnvironmentDuration("QUEUE_ADDRESS_GATE_TIMEOUT", 30*time.Second),
		
		// 블록체인
		FilecoinRpcUrl:       getEnvironmentVariable("FILECOIN_RPC_URL", "http://localhost:1234/rpc/v0"),
		FilecoinConfirmBlock: uint64(getEnvironmentInt("FILECOIN_CONFIRM_BLOCK", 5)),
		EthereumRpcUrl:       getEnvironmentVariable("ETHEREUM_RPC_URL", "http://localhost:8545"),
		EthereumConfirmBlock: uint64(getEnvironmentInt("ETHEREUM_CONFIRM_BLOCK", 12)),
		
		// 로그
		LogLevel:     getEnvironmentVariable("LOG_LEVEL", "info"),
		LogFormat:    getEnvironmentVariable("LOG_FORMAT", "json"),
		LogDirectory: getEnvironmentVariable("LOG_DIRECTORY", "./logs"),
		
		// 모니터링
		PprofEnabled:      getEnvironmentBool("PPROF_ENABLED", true),
		PprofPort:         getEnvironmentVariable("PPROF_PORT", "6060"),
		PrometheusEnabled: getEnvironmentBool("PROMETHEUS_ENABLED", true),
		PrometheusPort:    getEnvironmentVariable("PROMETHEUS_PORT", "9090"),
	}
	
	// 필수 값 검증
	if configuration.DatabaseHost == "" {
		return nil, fmt.Errorf("DB_HOST는 필수입니다")
	}
	if configuration.DatabaseName == "" {
		return nil, fmt.Errorf("DB_NAME은 필수입니다")
	}
	
	return configuration, nil
}

// getEnvironmentVariable는 환경변수를 읽고, 없으면 기본값을 반환합니다.
func getEnvironmentVariable(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvironmentInt는 환경변수를 정수로 읽고, 없으면 기본값을 반환합니다.
func getEnvironmentInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	
	return intValue
}

// getEnvironmentDuration는 환경변수를 duration으로 읽고, 없으면 기본값을 반환합니다.
func getEnvironmentDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	
	duration, err := time.ParseDuration(value)
	if err != nil {
		return defaultValue
	}
	
	return duration
}

// getEnvironmentBool은 환경변수에서 bool 값을 가져옵니다.
func getEnvironmentBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	
	// "true", "1", "yes" -> true
	// "false", "0", "no" -> false
	switch strings.ToLower(value) {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return defaultValue
	}
}
```

---

## Step 3: Infrastructure (기반 시설)

### 파일 3: Database 연결

**파일:** `internal/app/infrastructure/database/connection.go`

```go
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
	
	_ "github.com/go-sql-driver/mysql"
)

// Connection은 데이터베이스 연결을 관리합니다.
type Connection struct {
	sqlDatabase *sql.DB
}

// NewConnection은 새로운 데이터베이스 연결을 생성합니다.
func NewConnection(host, port, databaseName, user, password string, maxConnections, idleConnections int) (*Connection, error) {
	// MySQL DSN 생성
	dataSourceName := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local",
		user,
		password,
		host,
		port,
		databaseName,
	)
	
	// 데이터베이스 연결
	sqlDatabase, err := sql.Open("mysql", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("데이터베이스 연결 실패: %w", err)
	}
	
	// 커넥션 풀 설정
	sqlDatabase.SetMaxOpenConns(maxConnections)
	sqlDatabase.SetMaxIdleConns(idleConnections)
	sqlDatabase.SetConnMaxLifetime(1 * time.Hour)
	
	// 연결 테스트
	if err := sqlDatabase.Ping(); err != nil {
		return nil, fmt.Errorf("데이터베이스 Ping 실패: %w", err)
	}
	
	return &Connection{
		sqlDatabase: sqlDatabase,
	}, nil
}

// GetDB는 sql.DB 객체를 반환합니다.
func (connection *Connection) GetDB() *sql.DB {
	return connection.sqlDatabase
}

// Close는 데이터베이스 연결을 닫습니다.
func (connection *Connection) Close() error {
	return connection.sqlDatabase.Close()
}

// CheckHealth는 데이터베이스 연결 상태를 확인합니다.
func (connection *Connection) CheckHealth() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	return connection.sqlDatabase.PingContext(ctx)
}

// BeginTransaction은 새로운 트랜잭션을 시작합니다.
func (connection *Connection) BeginTransaction(ctx context.Context) (*sql.Tx, error) {
	return connection.sqlDatabase.BeginTx(ctx, nil)
}
```

### 파일 4: Logger 인터페이스

**파일:** `internal/app/infrastructure/logger/logger.go`

```go
package logger

// Logger는 로그를 기록하는 인터페이스입니다.
type Logger interface {
	// Debug는 디버그 레벨 로그를 기록합니다.
	Debug(message string, fields map[string]interface{})
	
	// Info는 정보 레벨 로그를 기록합니다.
	Info(message string, fields map[string]interface{})
	
	// Warn은 경고 레벨 로그를 기록합니다.
	Warn(message string, fields map[string]interface{})
	
	// Error는 에러 레벨 로그를 기록합니다.
	Error(message string, error error, fields map[string]interface{})
	
	// WithPrefix는 prefix가 추가된 새로운 Logger를 반환합니다.
	WithPrefix(prefix string) Logger
}
```

### 파일 5: Logger 구현 (Logrus + Lumberjack - 로그 Rotation)

**중요:** 
- **시스템 로그**와 **트랜잭션 로그**를 분리
- **날짜별 로그 파일** rotation
- **하루마다 자동으로 파일명 변경** (예: app-2025-10-27.log)

**필요한 의존성:**
```bash
go get github.com/sirupsen/logrus
go get gopkg.in/natefinch/lumberjack.v2
```

**파일:** `internal/app/infrastructure/logger/logrus_logger.go`

```go
package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
	
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

// LoggerType은 로그 타입을 정의합니다.
type LoggerType string

const (
	SystemLoggerType      LoggerType = "system"      // 시스템 로그
	TransactionLoggerType LoggerType = "transaction" // 트랜잭션 로그
)

// LogrusLogger는 logrus를 사용한 Logger 구현입니다.
type LogrusLogger struct {
	logrusInstance *logrus.Logger
	prefix         string
	loggerType     LoggerType
}

// NewLogrusLogger는 새로운 LogrusLogger를 생성합니다 (시스템 로그용).
func NewLogrusLogger(level string, format string, logDirectory string) (*LogrusLogger, error) {
	return newLogrusLoggerWithType(level, format, logDirectory, SystemLoggerType)
}

// NewTransactionLogger는 트랜잭션 전용 Logger를 생성합니다.
func NewTransactionLogger(level string, format string, logDirectory string) (*LogrusLogger, error) {
	return newLogrusLoggerWithType(level, format, logDirectory, TransactionLoggerType)
}

// newLogrusLoggerWithType은 타입별 Logger를 생성합니다.
func newLogrusLoggerWithType(level string, format string, logDirectory string, loggerType LoggerType) (*LogrusLogger, error) {
	logrusInstance := logrus.New()
	
	// 로그 레벨 설정
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	logrusInstance.SetLevel(logLevel)
	
	// 로그 포맷 설정
	if format == "json" {
		logrusInstance.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
			},
		})
	} else {
		logrusInstance.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}
	
	// 로그 디렉토리 생성
	if err := os.MkdirAll(logDirectory, 0755); err != nil {
		return nil, fmt.Errorf("로그 디렉토리 생성 실패: %w", err)
	}
	
	// 로그 파일명 설정 (타입별 분리)
	var logFileName string
	switch loggerType {
	case TransactionLoggerType:
		logFileName = filepath.Join(logDirectory, "transaction.log")
	default:
		logFileName = filepath.Join(logDirectory, "system.log")
	}
	
	// Lumberjack을 사용한 로그 rotation 설정
	logRotator := &lumberjack.Logger{
		Filename:   logFileName,
		MaxSize:    100,  // 메가바이트 단위 (100MB)
		MaxBackups: 30,   // 최대 보관 파일 개수
		MaxAge:     30,   // 최대 보관 일수
		Compress:   true, // 압축 여부
		LocalTime:  true, // 로컬 시간 사용
	}
	
	// 출력 설정: 콘솔 + 파일
	multiWriter := io.MultiWriter(os.Stdout, logRotator)
	logrusInstance.SetOutput(multiWriter)
	
	return &LogrusLogger{
		logrusInstance: logrusInstance,
		prefix:         "",
		loggerType:     loggerType,
	}, nil
}

// GetCurrentLogFileName은 현재 날짜 기반 로그 파일명을 반환합니다.
// 예: system-2025-10-27.log, transaction-2025-10-27.log
func (logger *LogrusLogger) GetCurrentLogFileName(logDirectory string) string {
	today := time.Now().Format("2006-01-02")
	
	switch logger.loggerType {
	case TransactionLoggerType:
		return filepath.Join(logDirectory, fmt.Sprintf("transaction-%s.log", today))
	default:
		return filepath.Join(logDirectory, fmt.Sprintf("system-%s.log", today))
	}
}

func (logger *LogrusLogger) Debug(message string, fields map[string]interface{}) {
	entry := logger.logrusInstance.WithFields(logrus.Fields(fields))
	if logger.prefix != "" {
		entry = entry.WithField("prefix", logger.prefix)
	}
	entry.Debug(message)
}

func (logger *LogrusLogger) Info(message string, fields map[string]interface{}) {
	entry := logger.logrusInstance.WithFields(logrus.Fields(fields))
	if logger.prefix != "" {
		entry = entry.WithField("prefix", logger.prefix)
	}
	entry.Info(message)
}

func (logger *LogrusLogger) Warn(message string, fields map[string]interface{}) {
	entry := logger.logrusInstance.WithFields(logrus.Fields(fields))
	if logger.prefix != "" {
		entry = entry.WithField("prefix", logger.prefix)
	}
	entry.Warn(message)
}

func (logger *LogrusLogger) Error(message string, error error, fields map[string]interface{}) {
	entry := logger.logrusInstance.WithFields(logrus.Fields(fields))
	if logger.prefix != "" {
		entry = entry.WithField("prefix", logger.prefix)
	}
	if error != nil {
		entry = entry.WithError(error)
	}
	entry.Error(message)
}

func (logger *LogrusLogger) WithPrefix(prefix string) Logger {
	return &LogrusLogger{
		logrusInstance: logger.logrusInstance,
		prefix:         prefix,
	}
}
```

---

## Step 4: Repository (데이터베이스 쿼리)

### 파일 6: Task Repository

**파일:** `internal/app/repository/task_repository.go`

```go
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
	
	"github.com/shopspring/decimal"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// Task는 syncer_task 테이블의 레코드를 나타냅니다.
// 온체인 트랜잭션의 생명주기를 관리합니다.
type Task struct {
	ID              int64
	UUID            string
	TxType          string
	TaskStatus      int
	TxNetwork       string
	TxCurrency      string
	TxMessage       sql.NullString
	TxVariables     map[string]interface{}
	NextRunAt       time.Time
	LeaseExpiresAt  sql.NullTime
	RetryCount      int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TransactionRecord는 transaction_records 테이블의 레코드를 나타냅니다.
// 사용자의 모든 트랜잭션을 기록합니다.
type TransactionRecord struct {
	UserUUID  string
	TxUUID    string
	CreatedAt time.Time
	TxHash    string
	Type      string          // "deposit", "withdraw"
	Amount    decimal.Decimal
	Status    string          // "pending", "verified", "completed", "failed"
}

// DepositTransactionRecord는 deposit_transaction_record 테이블의 레코드를 나타냅니다.
// 입금 트랜잭션의 상세 정보를 저장합니다.
type DepositTransactionRecord struct {
	TxUUID          string
	CreatedAt       time.Time
	TransferID      string          // VASP TransferID
	FromAddress     string
	ToAddress       string
	RequestedAmount decimal.Decimal // 요청한 금액
	ExecutedAmount  decimal.Decimal // 실제 입금된 금액 (수수료 제외)
	CompanyFee      decimal.Decimal // 회사 고정 수수료
	TxFee           decimal.Decimal // 실제 온체인 수수료
	TradePrice      decimal.Decimal // 거래 당시 가격
}

// WithdrawTransactionRecord는 withdraw_transaction_record 테이블의 레코드를 나타냅니다.
// 출금 트랜잭션의 상세 정보를 저장합니다.
type WithdrawTransactionRecord struct {
	TxUUID          string
	CreatedAt       time.Time
	TransferID      string
	FromAddress     string
	ToAddress       string
	RequestedAmount decimal.Decimal
	ExecutedAmount  decimal.Decimal
	CompanyFee      decimal.Decimal
	TxFee           decimal.Decimal
	TradePrice      decimal.Decimal
	HighValueReason string
}

// MsigTransactionQueue는 msig_transaction_queue 테이블의 레코드를 나타냅니다.
// Multisig Admin 주소들의 1차, 2차 승인 과정을 기록하여
// 승인 대기 중인 트랜잭션을 빠르게 조회할 수 있도록 합니다.
type MsigTransactionQueue struct {
	UserUUID                  string
	TxUUID                    string
	TransferId                string
	CreatedAt                 time.Time
	Network                   string
	Currency                  string
	TxID                      string
	TxType                    string // "withdraw", "lp_approve", etc.
	OppositeVasp              string
	FromAddress               string
	ToAddress                 string
	RequestedAmount           decimal.Decimal
	TradePrice                decimal.Decimal
	ApprovalStatus            string // "verified", "approved_first", "approved_second", "rejected"
	FirstApproverAddress      string // 1차 승인자 주소
	SecondApproverAddress     string // 2차 승인자 주소
	FirstApprovedAt           sql.NullTime
	SecondApprovedAt          sql.NullTime
	HighValueWithdrawalReason string
}

// TaskRepository는 syncer_task 테이블에 대한 쿼리를 담당합니다.
type TaskRepository struct {
	database       *sql.DB
	databaseName   string
	logger         logger.Logger
}

// NewTaskRepository는 새로운 TaskRepository를 생성합니다.
func NewTaskRepository(database *sql.DB, databaseName string, logger logger.Logger) *TaskRepository {
	return &TaskRepository{
		database:     database,
		databaseName: databaseName,
		logger:       logger.WithPrefix("TaskRepository"),
	}
}

// InsertTask는 새로운 Task를 데이터베이스에 삽입합니다.
func (repository *TaskRepository) InsertTask(ctx context.Context, task *Task) error {
	// TxVariables를 JSON으로 변환
	txVariablesJson, err := json.Marshal(task.TxVariables)
	if err != nil {
		return fmt.Errorf("TxVariables JSON 변환 실패: %w", err)
	}
	
	query := fmt.Sprintf(`
		INSERT INTO %s.syncer_task (
			tx_uuid,
			tx_type,
			task_status,
			tx_network,
			tx_currency,
			tx_variables,
			next_run_at,
			retry_count,
			created_at,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`, repository.databaseName)
	
	result, err := repository.database.ExecContext(
		ctx,
		query,
		task.UUID,
		task.TxType,
		task.TaskStatus,
		task.TxNetwork,
		task.TxCurrency,
		string(txVariablesJson),
		task.NextRunAt,
		task.RetryCount,
	)
	
	if err != nil {
		return fmt.Errorf("Task 삽입 실패: %w", err)
	}
	
	taskID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("LastInsertId 조회 실패: %w", err)
	}
	
	task.ID = taskID
	
	repository.logger.Info("Task 삽입 완료", map[string]interface{}{
		"task_id":   taskID,
		"task_uuid": task.UUID,
		"network":   task.TxNetwork,
	})
	
	return nil
}

// FetchReadyTasks는 실행 준비가 된 Task들을 조회합니다.
func (repository *TaskRepository) FetchReadyTasks(ctx context.Context, limit int) ([]*Task, error) {
	query := fmt.Sprintf(`
		SELECT 
			id, tx_uuid, tx_type, task_status, tx_network, tx_currency,
			tx_message, tx_variables, next_run_at, lease_expires_at,
			retry_count, created_at, updated_at
		FROM %s.syncer_task
		WHERE task_status = 0
		  AND next_run_at <= NOW()
		ORDER BY next_run_at ASC
		LIMIT ?
	`, repository.databaseName)
	
	rows, err := repository.database.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("ReadyTasks 조회 실패: %w", err)
	}
	defer rows.Close()
	
	var tasks []*Task
	for rows.Next() {
		task, err := repository.scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	
	return tasks, nil
}

// UpdateTaskStatus는 Task의 상태를 업데이트합니다.
func (repository *TaskRepository) UpdateTaskStatus(ctx context.Context, taskID int64, newStatus int, txMessage *string) error {
	query := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?,
		    tx_message = ?,
		    updated_at = NOW()
		WHERE id = ?
	`, repository.databaseName)
	
	var txMessageValue interface{}
	if txMessage != nil {
		txMessageValue = *txMessage
	} else {
		txMessageValue = sql.NullString{Valid: false}
	}
	
	_, err := repository.database.ExecContext(ctx, query, newStatus, txMessageValue, taskID)
	if err != nil {
		return fmt.Errorf("TaskStatus 업데이트 실패: %w", err)
	}
	
	repository.logger.Info("TaskStatus 업데이트 완료", map[string]interface{}{
		"task_id":    taskID,
		"new_status": newStatus,
	})
	
	return nil
}

// scanTask는 sql.Rows에서 Task를 스캔합니다.
func (repository *TaskRepository) scanTask(rows *sql.Rows) (*Task, error) {
	var task Task
	var txVariablesJson string
	
	err := rows.Scan(
		&task.ID,
		&task.UUID,
		&task.TxType,
		&task.TaskStatus,
		&task.TxNetwork,
		&task.TxCurrency,
		&task.TxMessage,
		&txVariablesJson,
		&task.NextRunAt,
		&task.LeaseExpiresAt,
		&task.RetryCount,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("Task 스캔 실패: %w", err)
	}
	
	// JSON 파싱
	if err := json.Unmarshal([]byte(txVariablesJson), &task.TxVariables); err != nil {
		return nil, fmt.Errorf("TxVariables JSON 파싱 실패: %w", err)
	}
	
	return &task, nil
}

// InsertTransactionRecord는 TransactionRecord를 삽입합니다.
func (repository *TaskRepository) InsertTransactionRecord(ctx context.Context, tx *sql.Tx, network, currency string, record *TransactionRecord) error {
	tableName := fmt.Sprintf("transaction_records_%s_%s", network, currency)
	
	query := fmt.Sprintf(`
		INSERT INTO %s.%s (
			user_uuid, tx_uuid, created_at, tx_hash, type, amount, status
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, repository.databaseName, tableName)
	
	_, err := tx.ExecContext(
		ctx,
		query,
		record.UserUUID,
		record.TxUUID,
		record.CreatedAt,
		record.TxHash,
		record.Type,
		record.Amount,
		record.Status,
	)
	
	if err != nil {
		return fmt.Errorf("TransactionRecord 삽입 실패: %w", err)
	}
	
	repository.logger.Info("TransactionRecord 삽입 완료", map[string]interface{}{
		"tx_uuid": record.TxUUID,
		"type":    record.Type,
	})
	
	return nil
}

// InsertDepositTransactionRecord는 DepositTransactionRecord를 삽입합니다.
func (repository *TaskRepository) InsertDepositTransactionRecord(ctx context.Context, tx *sql.Tx, network, currency string, record *DepositTransactionRecord) error {
	tableName := fmt.Sprintf("deposit_transaction_record_%s_%s", network, currency)
	
	query := fmt.Sprintf(`
		INSERT INTO %s.%s (
			tx_uuid, created_at, transfer_id, from_address, to_address,
			requested_amount, executed_amount, company_fee, tx_fee, trade_price
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, repository.databaseName, tableName)
	
	_, err := tx.ExecContext(
		ctx,
		query,
		record.TxUUID,
		record.CreatedAt,
		record.TransferID,
		record.FromAddress,
		record.ToAddress,
		record.RequestedAmount,
		record.ExecutedAmount,
		record.CompanyFee,
		record.TxFee,
		record.TradePrice,
	)
	
	if err != nil {
		return fmt.Errorf("DepositTransactionRecord 삽입 실패: %w", err)
	}
	
	return nil
}

// UpdateTransactionRecordStatus는 TransactionRecord의 상태를 업데이트합니다.
func (repository *TaskRepository) UpdateTransactionRecordStatus(ctx context.Context, tx *sql.Tx, network, currency, txUuid, status string) error {
	tableName := fmt.Sprintf("transaction_records_%s_%s", network, currency)
	
	query := fmt.Sprintf(`
		UPDATE %s.%s
		SET status = ?,
		    updated_at = NOW()
		WHERE tx_uuid = ?
	`, repository.databaseName, tableName)
	
	_, err := tx.ExecContext(ctx, query, status, txUuid)
	if err != nil {
		return fmt.Errorf("TransactionRecord 상태 업데이트 실패: %w", err)
	}
	
	return nil
}
```

---

## Step 5: External Services (외부 서비스 연동)

### 파일 7: KMS Client (트랜잭션 서명)

**중요:** KMS Client는 **유저용**과 **어드민용**으로 분리되어야 합니다.
- **유저용 KMS**: 사용자 입출금 트랜잭션 서명 (user wallet)
- **어드민용 KMS**: Multisig 트랜잭션 서명 (admin wallet)
- 각각 다른 AWS ACCESS_KEY와 SECRET_KEY를 사용

**파일:** `internal/app/infrastructure/kms/kms_client.go`

```go
package kms

import (
	"context"
	"fmt"
	
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// KmsClient는 AWS KMS를 사용하여 트랜잭션에 서명합니다.
type KmsClient struct {
	kmsService *kms.KMS
	clientType string // "user" or "admin"
	logger     logger.Logger
}

// NewUserKmsClient는 유저용 KMS 클라이언트를 생성합니다.
// 사용자의 입출금 트랜잭션 서명에 사용됩니다.
func NewUserKmsClient(region, accessKey, secretKey string, logger logger.Logger) (*KmsClient, error) {
	awsSession, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			accessKey,
			secretKey,
			"", // token
		),
	})
	if err != nil {
		return nil, fmt.Errorf("유저 KMS Session 생성 실패: %w", err)
	}
	
	kmsService := kms.New(awsSession)
	
	return &KmsClient{
		kmsService: kmsService,
		clientType: "user",
		logger:     logger.WithPrefix("UserKmsClient"),
	}, nil
}

// NewAdminKmsClient는 어드민용 KMS 클라이언트를 생성합니다.
// Multisig 트랜잭션 서명에 사용됩니다.
func NewAdminKmsClient(region, accessKey, secretKey string, logger logger.Logger) (*KmsClient, error) {
	awsSession, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			accessKey,
			secretKey,
			"",
		),
	})
	if err != nil {
		return nil, fmt.Errorf("어드민 KMS Session 생성 실패: %w", err)
	}
	
	kmsService := kms.New(awsSession)
	
	return &KmsClient{
		kmsService: kmsService,
		clientType: "admin",
		logger:     logger.WithPrefix("AdminKmsClient"),
	}, nil
}

// SignFilecoinMessage는 Filecoin 메시지를 KMS로 서명합니다.
func (client *KmsClient) SignFilecoinMessage(ctx context.Context, keyId string, messageBytes []byte) ([]byte, error) {
	client.logger.Debug("Filecoin 메시지 서명 시작", map[string]interface{}{
		"key_id":       keyId,
		"client_type":  client.clientType,
		"message_size": len(messageBytes),
	})
	
	signInput := &kms.SignInput{
		KeyId:            aws.String(keyId),
		Message:          messageBytes,
		MessageType:      aws.String("RAW"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}
	
	signOutput, err := client.kmsService.SignWithContext(ctx, signInput)
	if err != nil {
		client.logger.Error("KMS 서명 실패", err, map[string]interface{}{
			"key_id":      keyId,
			"client_type": client.clientType,
		})
		return nil, fmt.Errorf("KMS 서명 실패: %w", err)
	}
	
	client.logger.Info("Filecoin 메시지 서명 완료", map[string]interface{}{
		"key_id":         keyId,
		"client_type":    client.clientType,
		"signature_size": len(signOutput.Signature),
	})
	
	return signOutput.Signature, nil
}

// SignEthereumTransaction는 Ethereum 트랜잭션을 KMS로 서명합니다.
func (client *KmsClient) SignEthereumTransaction(ctx context.Context, keyId string, transactionHash []byte) ([]byte, error) {
	client.logger.Debug("Ethereum 트랜잭션 서명 시작", map[string]interface{}{
		"key_id":      keyId,
		"client_type": client.clientType,
	})
	
	signInput := &kms.SignInput{
		KeyId:            aws.String(keyId),
		Message:          transactionHash,
		MessageType:      aws.String("DIGEST"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}
	
	signOutput, err := client.kmsService.SignWithContext(ctx, signInput)
	if err != nil {
		client.logger.Error("KMS 서명 실패", err, map[string]interface{}{
			"key_id":      keyId,
			"client_type": client.clientType,
		})
		return nil, fmt.Errorf("KMS 서명 실패: %w", err)
	}
	
	client.logger.Info("Ethereum 트랜잭션 서명 완료", map[string]interface{}{
		"key_id":      keyId,
		"client_type": client.clientType,
	})
	
	return signOutput.Signature, nil
}

// GetPublicKey는 KMS에서 공개 키를 가져옵니다.
func (client *KmsClient) GetPublicKey(ctx context.Context, keyId string) ([]byte, error) {
	input := &kms.GetPublicKeyInput{
		KeyId: aws.String(keyId),
	}
	
	output, err := client.kmsService.GetPublicKeyWithContext(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("공개 키 조회 실패: %w", err)
	}
	
	return output.PublicKey, nil
}

// GetClientType은 클라이언트 타입을 반환합니다.
func (client *KmsClient) GetClientType() string {
	return client.clientType
}
```

**환경변수 설정 예시:**

```bash
# 유저 KMS (사용자 입출금용)
AWS_KMS_USER_REGION=ap-northeast-2
AWS_KMS_USER_ACCESS_KEY=AKIA...USER
AWS_KMS_USER_SECRET_KEY=...user_secret...

# 어드민 KMS (Multisig 승인용)
AWS_KMS_ADMIN_REGION=ap-northeast-2
AWS_KMS_ADMIN_ACCESS_KEY=AKIA...ADMIN
AWS_KMS_ADMIN_SECRET_KEY=...admin_secret...
```

### 파일 8: CodeVASP Client (VASP 간 통신)

**파일:** `internal/app/infrastructure/codevasp/client.go`

```go
package codevasp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// Client는 CODE VASP API와 통신합니다.
type Client struct {
	baseUrl    string
	httpClient *http.Client
	logger     logger.Logger
}

// NewClient는 새로운 CodeVASP 클라이언트를 생성합니다.
func NewClient(baseUrl string, logger logger.Logger) *Client {
	return &Client{
		baseUrl: baseUrl,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger.WithPrefix("CodeVaspClient"),
	}
}

// VerifyAddressRequest는 주소 검증 요청입니다.
type VerifyAddressRequest struct {
	BeneficiaryEntityId string `json:"beneficiary_entity_id"`
	RemotePublicKey     string `json:"remote_public_key"`
	Network             string `json:"network"`
	Currency            string `json:"currency"`
	WalletAddress       string `json:"wallet_address"`
}

// VerifyAddressResponse는 주소 검증 응답입니다.
type VerifyAddressResponse struct {
	Result     string `json:"result"`      // "valid", "invalid"
	ReasonType string `json:"reason_type"` // 실패 시 이유
	ReasonMsg  string `json:"reason_msg"`
}

// VerifyAddress는 VASP의 지갑 주소를 검증합니다.
func (client *Client) VerifyAddress(ctx context.Context, request *VerifyAddressRequest) (*VerifyAddressResponse, error) {
	client.logger.Info("주소 검증 요청", map[string]interface{}{
		"wallet_address": request.WalletAddress,
		"network":        request.Network,
	})
	
	// JSON 직렬화
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("요청 직렬화 실패: %w", err)
	}
	
	// HTTP POST 요청
	url := fmt.Sprintf("%s/api/v1/verify-address", client.baseUrl)
	httpRequest, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpRequest.Header.Set("Content-Type", "application/json")
	
	// 요청 실행
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		client.logger.Error("HTTP 요청 실패", err, map[string]interface{}{
			"url": url,
		})
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	// 응답 읽기
	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}
	
	// JSON 역직렬화
	var response VerifyAddressResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("응답 역직렬화 실패: %w", err)
	}
	
	client.logger.Info("주소 검증 완료", map[string]interface{}{
		"result": response.Result,
	})
	
	return &response, nil
}

// PreliminaryTransferRequest는 사전 이전 요청입니다.
type PreliminaryTransferRequest struct {
	BeneficiaryEntityId string `json:"beneficiary_entity_id"`
	RemotePublicKey     string `json:"remote_public_key"`
	TransferId          string `json:"transfer_id"`
	Currency            string `json:"currency"`
	Amount              string `json:"amount"`
	TokenPriceAtTime    string `json:"token_price_at_time"`
	// ... 추가 필드들
}

// PreliminaryTransferResponse는 사전 이전 응답입니다.
type PreliminaryTransferResponse struct {
	Result     string `json:"result"`
	ReasonType string `json:"reason_type"`
	ReasonMsg  string `json:"reason_msg"`
}

// RequestPreliminaryTransfer는 VASP에 사전 이전을 요청합니다.
func (client *Client) RequestPreliminaryTransfer(ctx context.Context, request *PreliminaryTransferRequest) (*PreliminaryTransferResponse, error) {
	client.logger.Info("사전 이전 요청", map[string]interface{}{
		"transfer_id": request.TransferId,
		"amount":      request.Amount,
	})
	
	// TODO: 실제 구현
	// HTTP POST to /api/v1/preliminary-transfer
	
	return &PreliminaryTransferResponse{
		Result: "valid",
	}, nil
}

// OnChainTransferRequest는 온체인 이전 알림 요청입니다.
type OnChainTransferRequest struct {
	TransferId string `json:"transfer_id"`
	TxHash     string `json:"txid"`
}

// NotifyOnChainTransfer는 VASP에 온체인 이전을 알립니다.
func (client *Client) NotifyOnChainTransfer(ctx context.Context, transferId, txHash string) error {
	client.logger.Info("온체인 이전 알림", map[string]interface{}{
		"transfer_id": transferId,
		"tx_hash":     txHash,
	})
	
	request := &OnChainTransferRequest{
		TransferId: transferId,
		TxHash:     txHash,
	}
	
	requestBody, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("요청 직렬화 실패: %w", err)
	}
	
	url := fmt.Sprintf("%s/api/v1/on-chain-transfer", client.baseUrl)
	httpRequest, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpRequest.Header.Set("Content-Type", "application/json")
	
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	if httpResponse.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP 응답 오류: %d", httpResponse.StatusCode)
	}
	
	client.logger.Info("온체인 이전 알림 완료", map[string]interface{}{
		"transfer_id": transferId,
	})
	
	return nil
}

// ConfirmTransferRequest는 이전 확인 요청입니다.
type ConfirmTransferRequest struct {
	BeneficiaryEntityId string `json:"beneficiary_entity_id"`
	RemotePublicKey     string `json:"remote_public_key"`
	TransferId          string `json:"transfer_id"`
}

// ConfirmTransferResponse는 이전 확인 응답입니다.
type ConfirmTransferResponse struct {
	Result     string `json:"result"`
	ReasonType string `json:"reason_type"`
	ReasonMsg  string `json:"reason_msg"`
}

// RequestConfirmTransfer는 VASP에 이전 확인을 요청합니다.
func (client *Client) RequestConfirmTransfer(ctx context.Context, request *ConfirmTransferRequest) (*ConfirmTransferResponse, error) {
	client.logger.Info("이전 확인 요청", map[string]interface{}{
		"transfer_id": request.TransferId,
	})
	
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("요청 직렬화 실패: %w", err)
	}
	
	url := fmt.Sprintf("%s/api/v1/confirm-transfer", client.baseUrl)
	httpRequest, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpRequest.Header.Set("Content-Type", "application/json")
	
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}
	
	var response ConfirmTransferResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("응답 역직렬화 실패: %w", err)
	}
	
	client.logger.Info("이전 확인 완료", map[string]interface{}{
		"transfer_id": request.TransferId,
		"result":      response.Result,
	})
	
	return &response, nil
}

// GetVaspListRequest는 VASP 목록 조회 요청입니다.
type GetVaspListRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

// VaspInfo는 VASP 정보입니다.
type VaspInfo struct {
	VaspName     string `json:"vasp_name"`
	EntityId     string `json:"entity_id"`
	PublicKey    string `json:"public_key"`
	Country      string `json:"country"`
	IsActive     bool   `json:"is_active"`
}

// GetVaspListResponse는 VASP 목록 조회 응답입니다.
type GetVaspListResponse struct {
	VaspList   []VaspInfo `json:"vasp_list"`
	TotalCount int        `json:"total_count"`
}

// GetVaspList는 등록된 VASP 목록을 조회합니다.
func (client *Client) GetVaspList(ctx context.Context, page, pageSize int) (*GetVaspListResponse, error) {
	client.logger.Info("VASP 목록 조회", map[string]interface{}{
		"page":      page,
		"page_size": pageSize,
	})
	
	url := fmt.Sprintf("%s/api/v1/vasp/list?page=%d&page_size=%d", client.baseUrl, page, pageSize)
	httpRequest, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}
	
	var response GetVaspListResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("응답 역직렬화 실패: %w", err)
	}
	
	client.logger.Info("VASP 목록 조회 완료", map[string]interface{}{
		"count": len(response.VaspList),
	})
	
	return &response, nil
}

// GetVaspByName는 이름으로 VASP 정보를 조회합니다.
func (client *Client) GetVaspByName(ctx context.Context, vaspName string) (*VaspInfo, error) {
	client.logger.Info("VASP 정보 조회", map[string]interface{}{
		"vasp_name": vaspName,
	})
	
	url := fmt.Sprintf("%s/api/v1/vasp/%s", client.baseUrl, vaspName)
	httpRequest, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}
	
	var vaspInfo VaspInfo
	if err := json.Unmarshal(responseBody, &vaspInfo); err != nil {
		return nil, fmt.Errorf("응답 역직렬화 실패: %w", err)
	}
	
	client.logger.Info("VASP 정보 조회 완료", map[string]interface{}{
		"vasp_name": vaspName,
		"entity_id": vaspInfo.EntityId,
	})
	
	return &vaspInfo, nil
}

// CancelTransferRequest는 이전 취소 요청입니다.
type CancelTransferRequest struct {
	BeneficiaryEntityId string `json:"beneficiary_entity_id"`
	RemotePublicKey     string `json:"remote_public_key"`
	TransferId          string `json:"transfer_id"`
	Reason              string `json:"reason"`
}

// CancelTransferResponse는 이전 취소 응답입니다.
type CancelTransferResponse struct {
	Result     string `json:"result"`
	ReasonType string `json:"reason_type"`
	ReasonMsg  string `json:"reason_msg"`
}

// RequestCancelTransfer는 VASP에 이전 취소를 요청합니다.
func (client *Client) RequestCancelTransfer(ctx context.Context, request *CancelTransferRequest) (*CancelTransferResponse, error) {
	client.logger.Info("이전 취소 요청", map[string]interface{}{
		"transfer_id": request.TransferId,
		"reason":      request.Reason,
	})
	
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("요청 직렬화 실패: %w", err)
	}
	
	url := fmt.Sprintf("%s/api/v1/cancel-transfer", client.baseUrl)
	httpRequest, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpRequest.Header.Set("Content-Type", "application/json")
	
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}
	
	var response CancelTransferResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("응답 역직렬화 실패: %w", err)
	}
	
	client.logger.Info("이전 취소 완료", map[string]interface{}{
		"transfer_id": request.TransferId,
		"result":      response.Result,
	})
	
	return &response, nil
}

// GetTransferStatusRequest는 이전 상태 조회 요청입니다.
type GetTransferStatusRequest struct {
	TransferId string `json:"transfer_id"`
}

// TransferStatus는 이전 상태입니다.
type TransferStatus struct {
	TransferId string `json:"transfer_id"`
	Status     string `json:"status"` // "pending", "approved", "rejected", "completed", "cancelled"
	UpdatedAt  string `json:"updated_at"`
}

// GetTransferStatus는 이전 상태를 조회합니다.
func (client *Client) GetTransferStatus(ctx context.Context, transferId string) (*TransferStatus, error) {
	client.logger.Info("이전 상태 조회", map[string]interface{}{
		"transfer_id": transferId,
	})
	
	url := fmt.Sprintf("%s/api/v1/transfer/%s/status", client.baseUrl, transferId)
	httpRequest, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}
	
	var status TransferStatus
	if err := json.Unmarshal(responseBody, &status); err != nil {
		return nil, fmt.Errorf("응답 역직렬화 실패: %w", err)
	}
	
	client.logger.Info("이전 상태 조회 완료", map[string]interface{}{
		"transfer_id": transferId,
		"status":      status.Status,
	})
	
	return &status, nil
}
```

### 파일 9: Blockchain RPC Client (Filecoin)

**파일:** `internal/app/infrastructure/blockchain/filecoin_rpc_client.go`

```go
package blockchain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// FilecoinRpcClient는 Filecoin RPC와 통신합니다.
type FilecoinRpcClient struct {
	rpcUrl     string
	httpClient *http.Client
	logger     logger.Logger
}

// NewFilecoinRpcClient는 새로운 Filecoin RPC 클라이언트를 생성합니다.
func NewFilecoinRpcClient(rpcUrl string, timeout time.Duration, logger logger.Logger) *FilecoinRpcClient {
	return &FilecoinRpcClient{
		rpcUrl: rpcUrl,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		logger: logger.WithPrefix("FilecoinRpcClient"),
	}
}

// RpcRequest는 JSON-RPC 요청입니다.
type RpcRequest struct {
	JsonRpc string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	Id      int           `json:"id"`
}

// RpcResponse는 JSON-RPC 응답입니다.
type RpcResponse struct {
	JsonRpc string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result"`
	Error   *RpcError       `json:"error"`
	Id      int             `json:"id"`
}

// RpcError는 JSON-RPC 오류입니다.
type RpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Call은 JSON-RPC 메서드를 호출합니다.
func (client *FilecoinRpcClient) Call(ctx context.Context, method string, params []interface{}) (json.RawMessage, error) {
	// RPC 요청 생성
	rpcRequest := &RpcRequest{
		JsonRpc: "2.0",
		Method:  method,
		Params:  params,
		Id:      1,
	}
	
	requestBody, err := json.Marshal(rpcRequest)
	if err != nil {
		return nil, fmt.Errorf("요청 직렬화 실패: %w", err)
	}
	
	client.logger.Debug("RPC 호출", map[string]interface{}{
		"method": method,
	})
	
	// HTTP POST 요청
	httpRequest, err := http.NewRequestWithContext(ctx, "POST", client.rpcUrl, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 생성 실패: %w", err)
	}
	
	httpRequest.Header.Set("Content-Type", "application/json")
	
	// 요청 실행
	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		client.logger.Error("HTTP 요청 실패", err, map[string]interface{}{
			"method": method,
		})
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer httpResponse.Body.Close()
	
	// 응답 읽기
	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}
	
	// JSON 역직렬화
	var rpcResponse RpcResponse
	if err := json.Unmarshal(responseBody, &rpcResponse); err != nil {
		return nil, fmt.Errorf("응답 역직렬화 실패: %w", err)
	}
	
	// 오류 확인
	if rpcResponse.Error != nil {
		return nil, fmt.Errorf("RPC 오류: %s (code: %d)", rpcResponse.Error.Message, rpcResponse.Error.Code)
	}
	
	return rpcResponse.Result, nil
}

// MpoolPush는 서명된 메시지를 Mempool에 푸시합니다.
func (client *FilecoinRpcClient) MpoolPush(ctx context.Context, signedMessage interface{}) (string, error) {
	result, err := client.Call(ctx, "Filecoin.MpoolPush", []interface{}{signedMessage})
	if err != nil {
		return "", err
	}
	
	var cid map[string]interface{}
	if err := json.Unmarshal(result, &cid); err != nil {
		return "", fmt.Errorf("CID 파싱 실패: %w", err)
	}
	
	cidString, ok := cid["/"].(string)
	if !ok {
		return "", fmt.Errorf("CID 형식 오류")
	}
	
	return cidString, nil
}

// ChainHead는 현재 체인 헤드를 조회합니다.
func (client *FilecoinRpcClient) ChainHead(ctx context.Context) (uint64, error) {
	result, err := client.Call(ctx, "Filecoin.ChainHead", []interface{}{})
	if err != nil {
		return 0, err
	}
	
	var head map[string]interface{}
	if err := json.Unmarshal(result, &head); err != nil {
		return 0, fmt.Errorf("ChainHead 파싱 실패: %w", err)
	}
	
	height, ok := head["Height"].(float64)
	if !ok {
		return 0, fmt.Errorf("Height 형식 오류")
	}
	
	return uint64(height), nil
}

// StateSearchMsg는 메시지 Receipt를 조회합니다.
func (client *FilecoinRpcClient) StateSearchMsg(ctx context.Context, cid string) (interface{}, error) {
	result, err := client.Call(ctx, "Filecoin.StateSearchMsg", []interface{}{map[string]string{"/": cid}})
	if err != nil {
		return nil, err
	}
	
	var receipt interface{}
	if err := json.Unmarshal(result, &receipt); err != nil {
		return nil, fmt.Errorf("Receipt 파싱 실패: %w", err)
	}
	
	return receipt, nil
}
```

### 파일 10: Proto/gRPC 정의

#### 10-1. WebFacadeService (사용자 API)

**파일:** `proto/web_facade.proto`

```protobuf
syntax = "proto3";

package web_facade;

option go_package = "new-fm-go-rpc/pkg/web_facade";

// WebFacadeService는 사용자 대면 API를 제공합니다.
service WebFacadeService {
  // 입금 (VASP에서 전송 완료 알림)
  rpc CodePostOnChainTransfer(CodePostOnChainTransferRequest) returns (CodePostOnChainTransferResponse);
  
  // 출금 요청
  rpc PostUserWithdrawRequest(PostUserWithdrawRequestRequest) returns (PostUserWithdrawRequestResponse);
  
  // 트랜잭션 내역 조회
  rpc GetUserTransactions(GetUserTransactionsRequest) returns (GetUserTransactionsResponse);
  
  // 사용자 잔액 조회
  rpc GetUserBalance(GetUserBalanceRequest) returns (GetUserBalanceResponse);
  
  // 입출금 내역 조회
  rpc GetUserDepositWithdrawHistory(GetUserDepositWithdrawHistoryRequest) returns (GetUserDepositWithdrawHistoryResponse);
}

// 입금 알림 요청
message CodePostOnChainTransferRequest {
  string transfer_id = 1;  // VASP Transfer ID
  string txid = 2;         // 트랜잭션 해시
  string amount = 3;       // 금액
}

// 입금 알림 응답
message CodePostOnChainTransferResponse {
  string transfer_id = 1;
  string result = 2;       // "normal", "error"
  optional string reason_type = 3;
}

// 출금 요청
message PostUserWithdrawRequestRequest {
  string user_uuid = 1;
  string network = 2;
  string currency = 3;
  string amount = 4;
  string to_wallet_address = 5;
  string vasp_name = 6;
  string eng_last_name = 7;
  string eng_first_name = 8;
  string kor_last_name = 9;
  string kor_first_name = 10;
  string from_wallet_address = 11;
  string token_price_at_time = 12;
  optional string high_value_reason = 13;
  optional string dob = 14;
}

// 출금 요청 응답
message PostUserWithdrawRequestResponse {
  string result = 1;       // "valid", "invalid"
  string reason_type = 2;
  string reason_msg = 3;
}

// 트랜잭션 내역 조회 요청
message GetUserTransactionsRequest {
  string user_uuid = 1;
  string network = 2;
  string currency = 3;
  int32 page = 4;
  int32 page_size = 5;
}

// 트랜잭션 내역 조회 응답
message GetUserTransactionsResponse {
  repeated Transaction transactions = 1;
  int32 total_count = 2;
}

message Transaction {
  string tx_uuid = 1;
  string tx_hash = 2;
  string type = 3;         // "deposit", "withdraw"
  string amount = 4;
  string status = 5;       // "pending", "completed", "failed"
  string created_at = 6;
}

// 사용자 잔액 조회 요청
message GetUserBalanceRequest {
  string user_uuid = 1;
  string network = 2;
  string currency = 3;
}

// 사용자 잔액 조회 응답
message GetUserBalanceResponse {
  string total_deposit = 1;
  string total_withdraw = 2;
  string available_balance = 3;
  string locked_balance = 4;
}

// 입출금 내역 조회 요청
message GetUserDepositWithdrawHistoryRequest {
  string user_uuid = 1;
  string network = 2;
  string currency = 3;
  string type = 4;  // "deposit", "withdraw", "all"
  int32 page = 5;
  int32 page_size = 6;
}

// 입출금 내역 조회 응답
message GetUserDepositWithdrawHistoryResponse {
  repeated DepositWithdrawRecord records = 1;
  int32 total_count = 2;
}

message DepositWithdrawRecord {
  string tx_uuid = 1;
  string type = 2;
  string amount = 3;
  string status = 4;
  string created_at = 5;
  optional string tx_hash = 6;
}
```

#### 10-2. CodeVaspService (VASP 통신 API)

**파일:** `proto/code_vasp.proto`

```protobuf
syntax = "proto3";

package code_vasp;

option go_package = "new-fm-go-rpc/pkg/code_vasp";

// CodeVaspService는 CODE VASP와의 통신을 담당합니다.
service CodeVaspService {
  // 주소 검증
  rpc VerifyAddress(VerifyAddressRequest) returns (VerifyAddressResponse);
  
  // 사전 이전 요청
  rpc RequestPreliminaryTransfer(PreliminaryTransferRequest) returns (PreliminaryTransferResponse);
  
  // 온체인 이전 알림
  rpc NotifyOnChainTransfer(OnChainTransferRequest) returns (OnChainTransferResponse);
  
  // 이전 확인
  rpc ConfirmTransfer(ConfirmTransferRequest) returns (ConfirmTransferResponse);
  
  // VASP 목록 조회
  rpc GetVaspList(GetVaspListRequest) returns (GetVaspListResponse);
  
  // VASP 정보 조회
  rpc GetVaspByName(GetVaspByNameRequest) returns (VaspInfo);
}

message VerifyAddressRequest {
  string beneficiary_entity_id = 1;
  string remote_public_key = 2;
  string network = 3;
  string currency = 4;
  string wallet_address = 5;
}

message VerifyAddressResponse {
  string result = 1;
  optional string reason_type = 2;
  optional string reason_msg = 3;
}

message PreliminaryTransferRequest {
  string beneficiary_entity_id = 1;
  string remote_public_key = 2;
  string transfer_id = 3;
  string currency = 4;
  string amount = 5;
  string token_price_at_time = 6;
  string trade_price = 7;
  bool is_exceeding_threshold = 8;
  
  // Originator (송금인)
  string originator_last_name = 9;
  string originator_first_name = 10;
  optional string originator_local_last_name = 11;
  optional string originator_local_first_name = 12;
  optional string originator_dob = 13;
  optional string originator_pob = 14;
  string originator_wallet_address = 15;
  
  // Beneficiary (수취인)
  string beneficiary_wallet_address = 16;
  string beneficiary_name_identifier_type = 17;
  string beneficiary_last_name = 18;
  string beneficiary_first_name = 19;
  optional string beneficiary_local_last_name = 20;
  optional string beneficiary_local_first_name = 21;
  optional string beneficiary_dob = 22;
  optional string beneficiary_pob = 23;
}

message PreliminaryTransferResponse {
  string result = 1;
  optional string reason_type = 2;
  optional string reason_msg = 3;
}

message OnChainTransferRequest {
  string transfer_id = 1;
  string txid = 2;
}

message OnChainTransferResponse {
  string result = 1;
  optional string reason_type = 2;
}

message ConfirmTransferRequest {
  string beneficiary_entity_id = 1;
  string remote_public_key = 2;
  string transfer_id = 3;
}

message ConfirmTransferResponse {
  string result = 1;
  optional string reason_type = 2;
  optional string reason_msg = 3;
}

message GetVaspListRequest {
  int32 page = 1;
  int32 page_size = 2;
}

message GetVaspListResponse {
  repeated VaspInfo vasp_list = 1;
  int32 total_count = 2;
}

message GetVaspByNameRequest {
  string vasp_name = 1;
}

message VaspInfo {
  string vasp_name = 1;
  string entity_id = 2;
  string public_key = 3;
  string country = 4;
  bool is_active = 5;
}
```

#### 10-3. AdminService (관리자 승인 API)

**파일:** `proto/admin.proto`

```protobuf
syntax = "proto3";

package admin;

option go_package = "new-fm-go-rpc/pkg/admin";

// AdminService는 관리자 승인 관련 API를 제공합니다.
service AdminService {
  // 승인 대기 목록 조회
  rpc GetPendingApprovals(GetPendingApprovalsRequest) returns (GetPendingApprovalsResponse);
  
  // 1차 승인
  rpc FirstApproval(FirstApprovalRequest) returns (FirstApprovalResponse);
  
  // 2차 승인
  rpc SecondApproval(SecondApprovalRequest) returns (SecondApprovalResponse);
  
  // 승인 거부
  rpc RejectApproval(RejectApprovalRequest) returns (RejectApprovalResponse);
  
  // 승인 내역 조회
  rpc GetApprovalHistory(GetApprovalHistoryRequest) returns (GetApprovalHistoryResponse);
}

message GetPendingApprovalsRequest {
  string approval_status = 1;  // "verified", "approved_first"
  int32 page = 2;
  int32 page_size = 3;
}

message GetPendingApprovalsResponse {
  repeated MsigTransaction transactions = 1;
  int32 total_count = 2;
}

message MsigTransaction {
  string user_uuid = 1;
  string tx_uuid = 2;
  string transfer_id = 3;
  string network = 4;
  string currency = 5;
  string tx_type = 6;
  string opposite_vasp = 7;
  string from_address = 8;
  string to_address = 9;
  string requested_amount = 10;
  string trade_price = 11;
  string approval_status = 12;
  optional string first_approver_address = 13;
  optional string second_approver_address = 14;
  optional string first_approved_at = 15;
  optional string second_approved_at = 16;
  string created_at = 17;
}

message FirstApprovalRequest {
  string tx_uuid = 1;
  string approver_address = 2;
  optional string comment = 3;
}

message FirstApprovalResponse {
  string result = 1;  // "success", "error"
  optional string message = 2;
}

message SecondApprovalRequest {
  string tx_uuid = 1;
  string approver_address = 2;
  optional string comment = 3;
}

message SecondApprovalResponse {
  string result = 1;
  optional string message = 2;
}

message RejectApprovalRequest {
  string tx_uuid = 1;
  string approver_address = 2;
  string reason = 3;
}

message RejectApprovalResponse {
  string result = 1;
  optional string message = 2;
}

message GetApprovalHistoryRequest {
  optional string tx_uuid = 1;
  optional string approver_address = 2;
  optional string approval_status = 3;
  int32 page = 4;
  int32 page_size = 5;
}

message GetApprovalHistoryResponse {
  repeated MsigTransaction transactions = 1;
  int32 total_count = 2;
}
```

#### 10-4. FilecoinService (Filecoin 블록체인 API)

**파일:** `proto/filecoin.proto`

```protobuf
syntax = "proto3";

package filecoin;

option go_package = "new-fm-go-rpc/pkg/filecoin";

// FilecoinService는 Filecoin 블록체인 관련 API를 제공합니다.
service FilecoinService {
  // 메시지 전송
  rpc SendMessage(SendMessageRequest) returns (SendMessageResponse);
  
  // 메시지 상태 조회
  rpc GetMessageStatus(GetMessageStatusRequest) returns (GetMessageStatusResponse);
  
  // 체인 헤드 높이 조회
  rpc GetChainHeadHeight(GetChainHeadHeightRequest) returns (GetChainHeadHeightResponse);
  
  // 주소 잔액 조회
  rpc GetAddressBalance(GetAddressBalanceRequest) returns (GetAddressBalanceResponse);
  
  // Multisig Propose
  rpc MsigPropose(MsigProposeRequest) returns (MsigProposeResponse);
  
  // Multisig Approve
  rpc MsigApprove(MsigApproveRequest) returns (MsigApproveResponse);
}

message SendMessageRequest {
  string from = 1;
  string to = 2;
  string value = 3;
  optional string method = 4;
  optional string params = 5;
}

message SendMessageResponse {
  string cid = 1;
  string message = 2;
}

message GetMessageStatusRequest {
  string cid = 1;
}

message GetMessageStatusResponse {
  string status = 1;  // "pending", "confirmed", "failed"
  optional int64 height = 2;
  optional int32 exit_code = 3;
}

message GetChainHeadHeightRequest {}

message GetChainHeadHeightResponse {
  uint64 height = 1;
}

message GetAddressBalanceRequest {
  string address = 1;
}

message GetAddressBalanceResponse {
  string balance = 1;
}

message MsigProposeRequest {
  string msig_address = 1;
  string to = 2;
  string value = 3;
  string proposer_key_id = 4;
}

message MsigProposeResponse {
  string cid = 1;
  int64 tx_id = 2;
}

message MsigApproveRequest {
  string msig_address = 1;
  int64 tx_id = 2;
  string proposer_address = 3;
  string to = 4;
  string value = 5;
  string approver_key_id = 6;
}

message MsigApproveResponse {
  string cid = 1;
}
```

#### 10-5. EthereumService (Ethereum 블록체인 API)

**파일:** `proto/ethereum.proto`

```protobuf
syntax = "proto3";

package ethereum;

option go_package = "new-fm-go-rpc/pkg/ethereum";

// EthereumService는 Ethereum 블록체인 관련 API를 제공합니다.
service EthereumService {
  // 트랜잭션 전송
  rpc SendTransaction(SendTransactionRequest) returns (SendTransactionResponse);
  
  // 트랜잭션 상태 조회
  rpc GetTransactionStatus(GetTransactionStatusRequest) returns (GetTransactionStatusResponse);
  
  // 블록 높이 조회
  rpc GetBlockNumber(GetBlockNumberRequest) returns (GetBlockNumberResponse);
  
  // 주소 잔액 조회
  rpc GetBalance(GetBalanceRequest) returns (GetBalanceResponse);
  
  // ERC20 토큰 잔액 조회
  rpc GetERC20Balance(GetERC20BalanceRequest) returns (GetERC20BalanceResponse);
  
  // ERC20 토큰 전송
  rpc SendERC20Token(SendERC20TokenRequest) returns (SendERC20TokenResponse);
}

message SendTransactionRequest {
  string from = 1;
  string to = 2;
  string value = 3;
  optional string data = 4;
  optional uint64 gas_limit = 5;
  optional string gas_price = 6;
}

message SendTransactionResponse {
  string tx_hash = 1;
}

message GetTransactionStatusRequest {
  string tx_hash = 1;
}

message GetTransactionStatusResponse {
  string status = 1;  // "pending", "success", "failed"
  optional uint64 block_number = 2;
  optional string gas_used = 3;
}

message GetBlockNumberRequest {}

message GetBlockNumberResponse {
  uint64 block_number = 1;
}

message GetBalanceRequest {
  string address = 1;
}

message GetBalanceResponse {
  string balance = 1;
}

message GetERC20BalanceRequest {
  string token_address = 1;
  string owner_address = 2;
}

message GetERC20BalanceResponse {
  string balance = 1;
}

message SendERC20TokenRequest {
  string token_address = 1;
  string from = 2;
  string to = 3;
  string amount = 4;
}

message SendERC20TokenResponse {
  string tx_hash = 1;
}
```

#### 10-6. gRPC-Gateway 설정 (HTTP REST Proxy)

**중요:** HTTP 서버는 gRPC의 REST Proxy로 동작합니다.
- gRPC-Gateway를 사용하여 gRPC 서비스를 HTTP/REST API로 제공
- 클라이언트는 HTTP/JSON으로 요청하면 내부적으로 gRPC로 변환
- 하나의 서비스 구현으로 gRPC와 REST를 모두 제공

**필요한 Proto 파일 추가:**

**파일:** `proto/google/api/annotations.proto` (외부 의존성)
**파일:** `proto/google/api/http.proto` (외부 의존성)

```bash
# Google API Proto 파일 다운로드
mkdir -p proto/google/api
curl -o proto/google/api/annotations.proto \
  https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto
curl -o proto/google/api/http.proto \
  https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto
```

**Proto 파일에 HTTP Annotation 추가 예시:**

**파일:** `proto/web_facade.proto` (수정)

```protobuf
syntax = "proto3";

package web_facade;

import "google/api/annotations.proto";

option go_package = "new-fm-go-rpc/pkg/web_facade";

service WebFacadeService {
  // 입금 (VASP에서 전송 완료 알림)
  rpc CodePostOnChainTransfer(CodePostOnChainTransferRequest) returns (CodePostOnChainTransferResponse) {
    option (google.api.http) = {
      post: "/api/v1/code/on-chain-transfer"
      body: "*"
    };
  }
  
  // 출금 요청
  rpc PostUserWithdrawRequest(PostUserWithdrawRequestRequest) returns (PostUserWithdrawRequestResponse) {
    option (google.api.http) = {
      post: "/api/v1/user/withdraw"
      body: "*"
    };
  }
  
  // 트랜잭션 내역 조회
  rpc GetUserTransactions(GetUserTransactionsRequest) returns (GetUserTransactionsResponse) {
    option (google.api.http) = {
      get: "/api/v1/user/{user_uuid}/transactions"
    };
  }
  
  // 사용자 잔액 조회
  rpc GetUserBalance(GetUserBalanceRequest) returns (GetUserBalanceResponse) {
    option (google.api.http) = {
      get: "/api/v1/user/{user_uuid}/balance"
    };
  }
  
  // 입출금 내역 조회
  rpc GetUserDepositWithdrawHistory(GetUserDepositWithdrawHistoryRequest) returns (GetUserDepositWithdrawHistoryResponse) {
    option (google.api.http) = {
      get: "/api/v1/user/{user_uuid}/history"
    };
  }
}

// ... 나머지 메시지 정의는 동일
```

**Proto 파일 컴파일 (gRPC-Gateway 포함):**

```bash
# protoc 설치 (필요한 경우)
# brew install protobuf  # macOS
# apt-get install protobuf-compiler  # Ubuntu

# Go 플러그인 설치
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# 의존성 추가
go get github.com/grpc-ecosystem/grpc-gateway/v2/runtime
go get google.golang.org/grpc
go get google.golang.org/genproto/googleapis/api/annotations

# 모든 Proto 파일 컴파일 (gRPC + Gateway)
protoc -I . -I proto \
  --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
  proto/*.proto

# 개별 컴파일 예시 (WebFacadeService)
protoc -I . -I proto \
  --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
  proto/web_facade.proto

# 생성된 파일:
# - pkg/web_facade/web_facade.pb.go              (메시지 정의)
# - pkg/web_facade/web_facade_grpc.pb.go         (gRPC 서비스)
# - pkg/web_facade/web_facade.pb.gw.go           (Gateway - REST Proxy) ⭐ 추가
# - pkg/code_vasp/code_vasp.pb.gw.go             (Gateway - REST Proxy) ⭐ 추가
# - pkg/admin/admin.pb.gw.go                     (Gateway - REST Proxy) ⭐ 추가
# - 등등...
```

**HTTP 서버 구현 (gRPC Proxy):**

**파일:** `internal/app/server/http_server.go`

```go
package server

import (
	"context"
	"fmt"
	"net/http"
	
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	web_facade_pb "fm-go-rpc/pkg/web_facade"
	code_vasp_pb "fm-go-rpc/pkg/code_vasp"
	admin_pb "fm-go-rpc/pkg/admin"
)

// HttpServer는 HTTP REST API 서버입니다.
// gRPC-Gateway를 사용하여 gRPC 서비스를 REST API로 제공합니다.
type HttpServer struct {
	grpcServerAddress string // gRPC 서버 주소 (예: "localhost:6001")
	httpPort          string // HTTP 포트 (예: "6000")
	logger            logger.Logger
	
	httpServer *http.Server
}

// NewHttpServer는 새로운 HTTP 서버를 생성합니다.
func NewHttpServer(grpcServerAddress, httpPort string, logger logger.Logger) *HttpServer {
	return &HttpServer{
		grpcServerAddress: grpcServerAddress,
		httpPort:          httpPort,
		logger:            logger.WithPrefix("HttpServer"),
	}
}

// Start는 HTTP 서버를 시작합니다.
func (server *HttpServer) Start(ctx context.Context) error {
	server.logger.Info("HTTP 서버 시작", map[string]interface{}{
		"http_port":           server.httpPort,
		"grpc_server_address": server.grpcServerAddress,
	})
	
	// gRPC-Gateway Mux 생성
	gatewayMux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			// JSON 옵션 설정
			EmitUnpopulated: true,  // 빈 필드도 출력
			UseProtoNames:   true,  // Proto 필드명 사용
		}),
	)
	
	// gRPC 서버에 연결할 옵션
	grpcDialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	
	// WebFacadeService Gateway 등록
	err := web_facade_pb.RegisterWebFacadeServiceHandlerFromEndpoint(
		ctx,
		gatewayMux,
		server.grpcServerAddress,
		grpcDialOptions,
	)
	if err != nil {
		return fmt.Errorf("WebFacadeService Gateway 등록 실패: %w", err)
	}
	
	// CodeVaspService Gateway 등록
	err = code_vasp_pb.RegisterCodeVaspServiceHandlerFromEndpoint(
		ctx,
		gatewayMux,
		server.grpcServerAddress,
		grpcDialOptions,
	)
	if err != nil {
		return fmt.Errorf("CodeVaspService Gateway 등록 실패: %w", err)
	}
	
	// AdminService Gateway 등록
	err = admin_pb.RegisterAdminServiceHandlerFromEndpoint(
		ctx,
		gatewayMux,
		server.grpcServerAddress,
		grpcDialOptions,
	)
	if err != nil {
		return fmt.Errorf("AdminService Gateway 등록 실패: %w", err)
	}
	
	// CORS 및 로깅 미들웨어 추가
	httpHandler := corsMiddleware(loggingMiddleware(gatewayMux, server.logger))
	
	// HTTP 서버 생성
	server.httpServer = &http.Server{
		Addr:    ":" + server.httpPort,
		Handler: httpHandler,
	}
	
	// HTTP 서버 시작 (고루틴)
	go func() {
		server.logger.Info("HTTP 서버 리스닝 시작", map[string]interface{}{
			"port": server.httpPort,
		})
		
		if err := server.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			server.logger.Error("HTTP 서버 오류", err, nil)
		}
	}()
	
	server.logger.Info("HTTP 서버 시작 완료", map[string]interface{}{
		"http_endpoint": fmt.Sprintf("http://localhost:%s", server.httpPort),
		"grpc_proxy_to": server.grpcServerAddress,
	})
	
	return nil
}

// Stop은 HTTP 서버를 중지합니다.
func (server *HttpServer) Stop(ctx context.Context) error {
	server.logger.Info("HTTP 서버 중지 시작", nil)
	
	if server.httpServer != nil {
		if err := server.httpServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("HTTP 서버 종료 실패: %w", err)
		}
	}
	
	server.logger.Info("HTTP 서버 중지 완료", nil)
	return nil
}

// loggingMiddleware는 HTTP 요청을 로깅합니다.
func loggingMiddleware(next http.Handler, logger logger.Logger) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		logger.Debug("HTTP 요청", map[string]interface{}{
			"method": request.Method,
			"path":   request.URL.Path,
			"remote": request.RemoteAddr,
		})
		
		next.ServeHTTP(writer, request)
	})
}

// corsMiddleware는 CORS 헤더를 추가합니다.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		// Preflight 요청 처리
		if request.Method == "OPTIONS" {
			writer.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(writer, request)
	})
}
```

**서버 동작 방식:**

```
[클라이언트]
    │
    ├─ HTTP/REST 요청 (port 6000)
    │   POST /api/v1/code/on-chain-transfer
    │   Content-Type: application/json
    │   { "transfer_id": "...", "txid": "..." }
    │
    ↓
[HTTP Server - gRPC Gateway]
    │
    ├─ JSON → Protobuf 변환
    ├─ HTTP → gRPC 변환
    │
    ↓
[gRPC 서버] (port 6001)
    │
    ├─ CodePostOnChainTransfer(request) 실행
    │
    ↓
[Handler]
    │
    ├─ 비즈니스 로직 실행
    ├─ DB 트랜잭션 처리
    │
    ↓
[Response]
    │
    ├─ Protobuf → JSON 변환
    │
    ↓
[클라이언트]
    HTTP/JSON 응답
    { "transfer_id": "...", "result": "normal" }
```

**중요: 포트 구분**

실제로는 **3개의 서버**가 동작합니다:
1. **gRPC 서버** (port 6001): 실제 비즈니스 로직 구현
2. **HTTP 서버 (사용자 API)** (port 6000): WebFacadeService, AdminService 등의 REST Proxy
3. **HTTP 서버 (CodeVASP 통신)** (port 7000): CodeVaspService의 REST Proxy

**파일:** `internal/app/server/codevasp_http_server.go`

```go
package server

import (
	"context"
	"fmt"
	"net/http"
	
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	code_vasp_pb "fm-go-rpc/pkg/code_vasp"
)

// CodeVaspHttpServer는 CodeVASP 통신 전용 HTTP REST API 서버입니다.
// port 7000에서 CodeVaspService의 gRPC REST Proxy로 동작합니다.
type CodeVaspHttpServer struct {
	grpcServerAddress string // gRPC 서버 주소 (예: "localhost:6001")
	httpPort          string // HTTP 포트 (예: "7000")
	logger            logger.Logger
	
	httpServer *http.Server
}

// NewCodeVaspHttpServer는 새로운 CodeVASP HTTP 서버를 생성합니다.
func NewCodeVaspHttpServer(grpcServerAddress, httpPort string, logger logger.Logger) *CodeVaspHttpServer {
	return &CodeVaspHttpServer{
		grpcServerAddress: grpcServerAddress,
		httpPort:          httpPort,
		logger:            logger.WithPrefix("CodeVaspHttpServer"),
	}
}

// Start는 CodeVASP HTTP 서버를 시작합니다.
func (server *CodeVaspHttpServer) Start(ctx context.Context) error {
	server.logger.Info("CodeVASP HTTP 서버 시작", map[string]interface{}{
		"http_port":           server.httpPort,
		"grpc_server_address": server.grpcServerAddress,
	})
	
	// gRPC-Gateway Mux 생성
	gatewayMux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			EmitUnpopulated: true,
			UseProtoNames:   true,
		}),
	)
	
	// gRPC 서버에 연결할 옵션
	grpcDialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	
	// CodeVaspService Gateway 등록 (이것만!)
	err := code_vasp_pb.RegisterCodeVaspServiceHandlerFromEndpoint(
		ctx,
		gatewayMux,
		server.grpcServerAddress,
		grpcDialOptions,
	)
	if err != nil {
		return fmt.Errorf("CodeVaspService Gateway 등록 실패: %w", err)
	}
	
	// CORS 및 로깅 미들웨어 추가
	httpHandler := corsMiddleware(loggingMiddleware(gatewayMux, server.logger))
	
	// HTTP 서버 생성
	server.httpServer = &http.Server{
		Addr:    ":" + server.httpPort,
		Handler: httpHandler,
	}
	
	// HTTP 서버 시작 (고루틴)
	go func() {
		server.logger.Info("CodeVASP HTTP 서버 리스닝 시작", map[string]interface{}{
			"port": server.httpPort,
		})
		
		if err := server.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			server.logger.Error("CodeVASP HTTP 서버 오류", err, nil)
		}
	}()
	
	server.logger.Info("CodeVASP HTTP 서버 시작 완료", map[string]interface{}{
		"http_endpoint": fmt.Sprintf("http://localhost:%s", server.httpPort),
		"grpc_proxy_to": server.grpcServerAddress,
		"purpose":       "CodeVASP 통신 전용",
	})
	
	return nil
}

// Stop은 CodeVASP HTTP 서버를 중지합니다.
func (server *CodeVaspHttpServer) Stop(ctx context.Context) error {
	server.logger.Info("CodeVASP HTTP 서버 중지 시작", nil)
	
	if server.httpServer != nil {
		if err := server.httpServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("CodeVASP HTTP 서버 종료 실패: %w", err)
		}
	}
	
	server.logger.Info("CodeVASP HTTP 서버 중지 완료", nil)
	return nil
}
```

**HttpServer 수정 (CodeVaspService 제거):**

**파일:** `internal/app/server/http_server.go` (수정)

```go
// Start는 HTTP 서버를 시작합니다.
func (server *HttpServer) Start(ctx context.Context) error {
	server.logger.Info("HTTP 서버 시작 (사용자 API)", map[string]interface{}{
		"http_port":           server.httpPort,
		"grpc_server_address": server.grpcServerAddress,
	})
	
	// gRPC-Gateway Mux 생성
	gatewayMux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			EmitUnpopulated: true,
			UseProtoNames:   true,
		}),
	)
	
	grpcDialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	
	// WebFacadeService Gateway 등록
	err := web_facade_pb.RegisterWebFacadeServiceHandlerFromEndpoint(
		ctx,
		gatewayMux,
		server.grpcServerAddress,
		grpcDialOptions,
	)
	if err != nil {
		return fmt.Errorf("WebFacadeService Gateway 등록 실패: %w", err)
	}
	
	// AdminService Gateway 등록
	err = admin_pb.RegisterAdminServiceHandlerFromEndpoint(
		ctx,
		gatewayMux,
		server.grpcServerAddress,
		grpcDialOptions,
	)
	if err != nil {
		return fmt.Errorf("AdminService Gateway 등록 실패: %w", err)
	}
	
	// CodeVaspService는 별도 서버(port 7000)에서 처리!
	
	// CORS 및 로깅 미들웨어 추가
	httpHandler := corsMiddleware(loggingMiddleware(gatewayMux, server.logger))
	
	// HTTP 서버 생성
	server.httpServer = &http.Server{
		Addr:    ":" + server.httpPort,
		Handler: httpHandler,
	}
	
	// HTTP 서버 시작 (고루틴)
	go func() {
		server.logger.Info("HTTP 서버 리스닝 시작", map[string]interface{}{
			"port":    server.httpPort,
			"purpose": "사용자 API (WebFacade, Admin)",
		})
		
		if err := server.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			server.logger.Error("HTTP 서버 오류", err, nil)
		}
	}()
	
	server.logger.Info("HTTP 서버 시작 완료", nil)
	return nil
}
```

**환경변수 설정:**

```bash
# gRPC 서버
GRPC_PORT=6001

# HTTP 서버 1 - 사용자 API (WebFacadeService, AdminService)
HTTP_PORT=6000
GRPC_SERVER_ADDRESS=localhost:6001

# HTTP 서버 2 - CodeVASP 통신 (CodeVaspService)
CODEVASP_HTTP_PORT=7000
```

**사용 예시:**

```bash
# ============================================
# 1. 사용자 API (port 6000)
# ============================================

# gRPC 호출
grpcurl -d '{"user_uuid":"user-123","network":"filecoin"}' \
  localhost:6001 web_facade.WebFacadeService/GetUserBalance

# HTTP REST 호출 (port 6000)
curl http://localhost:6000/api/v1/user/user-123/balance

# ============================================
# 2. CodeVASP 통신 API (port 7000)
# ============================================

# gRPC 호출
grpcurl -d '{"transfer_id":"tr-123","txid":"bafy..."}' \
  localhost:6001 code_vasp.CodeVaspService/PostOnChainTransfer

# HTTP REST 호출 (port 7000) ⭐ 별도 포트!
curl -X POST http://localhost:7000/api/v1/codevasp/on-chain-transfer \
  -H "Content-Type: application/json" \
  -d '{"transfer_id":"tr-123","txid":"bafy..."}'

# ============================================
# 3. Admin API (port 6000)
# ============================================

# gRPC 호출
grpcurl -d '{"msig_uuid":"msig-123"}' \
  localhost:6001 admin.AdminService/GetPendingMultisigTransactions

# HTTP REST 호출 (port 6000)
curl http://localhost:6000/api/v1/admin/msig-123/pending-transactions

# ============================================
# 포트 정리:
# - 6001: gRPC 서버 (모든 서비스)
# - 6000: HTTP REST Proxy (WebFacadeService, AdminService)
# - 7000: HTTP REST Proxy (CodeVaspService - CodeVASP 통신 전용)
# ============================================
```

---

## Step 6: Service (비즈니스 로직)

### 파일 11: Blockchain Executor 인터페이스

**파일:** `internal/app/service/blockchain/executor.go`

```go
package blockchain

import (
	"context"
	
	"fm-go-rpc/internal/app/repository"
)

// Executor는 블록체인 트랜잭션을 실행하는 인터페이스입니다.
type Executor interface {
	// Preflight는 트랜잭션 실행 전 검증을 수행합니다.
	// 반환값: fromAddress (보내는 주소)
	Preflight(ctx context.Context, task *repository.Task) (fromAddress string, err error)
	
	// Execute는 실제 트랜잭션을 블록체인에 전송합니다.
	// 반환값: transactionHash (트랜잭션 해시)
	Execute(ctx context.Context, task *repository.Task) (transactionHash string, err error)
}
```

### 파일 8: Filecoin Service

**파일:** `internal/app/service/blockchain/filecoin/service.go`

```go
package filecoin

import (
	"context"
	"fmt"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/repository"
)

// Service는 Filecoin 블록체인 작업을 처리합니다.
type Service struct {
	rpcUrl       string
	confirmBlock uint64
	logger       logger.Logger
}

// NewService는 새로운 Filecoin Service를 생성합니다.
func NewService(rpcUrl string, confirmBlock uint64, logger logger.Logger) *Service {
	return &Service{
		rpcUrl:       rpcUrl,
		confirmBlock: confirmBlock,
		logger:       logger.WithPrefix("FilecoinService"),
	}
}

// Preflight는 Filecoin 트랜잭션 실행 전 검증을 수행합니다.
func (service *Service) Preflight(ctx context.Context, task *repository.Task) (string, error) {
	service.logger.Debug("Filecoin Preflight 시작", map[string]interface{}{
		"task_uuid": task.UUID,
		"tx_type":   task.TxType,
	})
	
	// TxVariables에서 fromAddress 추출
	fromAddress, ok := task.TxVariables["fromAddress"].(string)
	if !ok || fromAddress == "" {
		return "", fmt.Errorf("fromAddress가 TxVariables에 없습니다")
	}
	
	// 추가 검증 로직
	toAddress, ok := task.TxVariables["toAddress"].(string)
	if !ok || toAddress == "" {
		return "", fmt.Errorf("toAddress가 TxVariables에 없습니다")
	}
	
	amount, ok := task.TxVariables["amount"].(string)
	if !ok || amount == "" {
		return "", fmt.Errorf("amount가 TxVariables에 없습니다")
	}
	
	service.logger.Info("Filecoin Preflight 완료", map[string]interface{}{
		"task_uuid":    task.UUID,
		"from_address": fromAddress,
		"to_address":   toAddress,
		"amount":       amount,
	})
	
	return fromAddress, nil
}

// Execute는 실제 Filecoin 트랜잭션을 전송합니다.
func (service *Service) Execute(ctx context.Context, task *repository.Task) (string, error) {
	service.logger.Debug("Filecoin Execute 시작", map[string]interface{}{
		"task_uuid": task.UUID,
	})
	
	// TODO: 실제 구현
	// 1. TxVariables에서 파라미터 추출
	// 2. Filecoin Message 생성
	// 3. KMS로 서명
	// 4. MpoolPush로 브로드캐스트
	
	// 임시 구현
	transactionHash := fmt.Sprintf("bafy_%s", task.UUID)
	
	service.logger.Info("Filecoin Execute 완료", map[string]interface{}{
		"task_uuid":        task.UUID,
		"transaction_hash": transactionHash,
	})
	
	return transactionHash, nil
}
```

### 파일 9: Ethereum Service

**파일:** `internal/app/service/blockchain/ethereum/service.go`

```go
package ethereum

import (
	"context"
	"fmt"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/repository"
)

// Service는 Ethereum 블록체인 작업을 처리합니다.
type Service struct {
	rpcUrl       string
	confirmBlock uint64
	logger       logger.Logger
}

// NewService는 새로운 Ethereum Service를 생성합니다.
func NewService(rpcUrl string, confirmBlock uint64, logger logger.Logger) *Service {
	return &Service{
		rpcUrl:       rpcUrl,
		confirmBlock: confirmBlock,
		logger:       logger.WithPrefix("EthereumService"),
	}
}

// Preflight는 Ethereum 트랜잭션 실행 전 검증을 수행합니다.
func (service *Service) Preflight(ctx context.Context, task *repository.Task) (string, error) {
	service.logger.Debug("Ethereum Preflight 시작", map[string]interface{}{
		"task_uuid": task.UUID,
	})
	
	// TxVariables에서 fromAddress 추출
	fromAddress, ok := task.TxVariables["fromAddress"].(string)
	if !ok || fromAddress == "" {
		return "", fmt.Errorf("fromAddress가 TxVariables에 없습니다")
	}
	
	service.logger.Info("Ethereum Preflight 완료", map[string]interface{}{
		"task_uuid":    task.UUID,
		"from_address": fromAddress,
	})
	
	return fromAddress, nil
}

// Execute는 실제 Ethereum 트랜잭션을 전송합니다.
func (service *Service) Execute(ctx context.Context, task *repository.Task) (string, error) {
	service.logger.Debug("Ethereum Execute 시작", map[string]interface{}{
		"task_uuid": task.UUID,
	})
	
	// TODO: 실제 구현
	
	transactionHash := fmt.Sprintf("0x%s", task.UUID)
	
	service.logger.Info("Ethereum Execute 완료", map[string]interface{}{
		"task_uuid":        task.UUID,
		"transaction_hash": transactionHash,
	})
	
	return transactionHash, nil
}
```

---

## Step 6: Queue Service (큐 시스템)

### 파일 10: Address Gate (주소별 직렬화)

**파일:** `internal/app/service/queue/address_gate.go`

```go
package queue

import (
	"context"
	"fmt"
	"sync"
	"time"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// AddressGate는 같은 주소의 트랜잭션이 동시에 실행되지 않도록 합니다.
// (nonce 충돌 방지)
type AddressGate struct {
	locks   map[string]*sync.Mutex
	mapLock sync.RWMutex
	timeout time.Duration
	logger  logger.Logger
}

// NewAddressGate는 새로운 AddressGate를 생성합니다.
func NewAddressGate(timeout time.Duration, logger logger.Logger) *AddressGate {
	return &AddressGate{
		locks:   make(map[string]*sync.Mutex),
		timeout: timeout,
		logger:  logger.WithPrefix("AddressGate"),
	}
}

// Acquire는 특정 (network, address) 조합에 대한 락을 획득합니다.
func (gate *AddressGate) Acquire(ctx context.Context, network string, address string) error {
	key := fmt.Sprintf("%s:%s", network, address)
	
	gate.logger.Debug("AddressGate 락 획득 시도", map[string]interface{}{
		"network": network,
		"address": address,
	})
	
	// 해당 주소에 대한 뮤텍스 가져오기 (없으면 생성)
	gate.mapLock.Lock()
	addressLock, exists := gate.locks[key]
	if !exists {
		addressLock = &sync.Mutex{}
		gate.locks[key] = addressLock
	}
	gate.mapLock.Unlock()
	
	// 타임아웃과 함께 락 획득 시도
	lockAcquired := make(chan struct{})
	go func() {
		addressLock.Lock()
		close(lockAcquired)
	}()
	
	select {
	case <-lockAcquired:
		gate.logger.Debug("AddressGate 락 획득 성공", map[string]interface{}{
			"network": network,
			"address": address,
		})
		return nil
		
	case <-time.After(gate.timeout):
		return fmt.Errorf("AddressGate 락 획득 타임아웃: %s", key)
		
	case <-ctx.Done():
		return fmt.Errorf("AddressGate 락 획득 취소: %w", ctx.Err())
	}
}

// Release는 특정 (network, address) 조합에 대한 락을 해제합니다.
func (gate *AddressGate) Release(network string, address string) {
	key := fmt.Sprintf("%s:%s", network, address)
	
	gate.mapLock.RLock()
	addressLock, exists := gate.locks[key]
	gate.mapLock.RUnlock()
	
	if exists {
		addressLock.Unlock()
		
		gate.logger.Debug("AddressGate 락 해제", map[string]interface{}{
			"network": network,
			"address": address,
		})
	}
}
```

### 파일 11: Task Worker (작업 처리)

**파일:** `internal/app/service/queue/worker.go`

```go
package queue

import (
	"context"
	"fmt"
	"time"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/repository"
	"fm-go-rpc/internal/app/service/blockchain"
)

// Worker는 큐에서 Task를 받아서 처리합니다.
type Worker struct {
	workerID       int
	taskRepository *repository.TaskRepository
	addressGate    *AddressGate
	maxRetryCount  int
	retryDelay     time.Duration
	logger         logger.Logger
}

// NewWorker는 새로운 Worker를 생성합니다.
func NewWorker(
	workerID int,
	taskRepository *repository.TaskRepository,
	addressGate *AddressGate,
	maxRetryCount int,
	retryDelay time.Duration,
	logger logger.Logger,
) *Worker {
	return &Worker{
		workerID:       workerID,
		taskRepository: taskRepository,
		addressGate:    addressGate,
		maxRetryCount:  maxRetryCount,
		retryDelay:     retryDelay,
		logger:         logger.WithPrefix(fmt.Sprintf("Worker-%d", workerID)),
	}
}

// Start는 Worker를 시작합니다.
func (worker *Worker) Start(
	ctx context.Context,
	taskChannel <-chan *repository.Task,
	getExecutor func(network string) (blockchain.Executor, error),
) {
	worker.logger.Info("Worker 시작", nil)
	
	for {
		select {
		case <-ctx.Done():
			worker.logger.Info("Worker 종료", nil)
			return
			
		case task, ok := <-taskChannel:
			if !ok {
				worker.logger.Info("Task 채널 닫힘", nil)
				return
			}
			
			worker.processTask(ctx, task, getExecutor)
		}
	}
}

// processTask는 하나의 Task를 처리합니다.
func (worker *Worker) processTask(
	ctx context.Context,
	task *repository.Task,
	getExecutor func(network string) (blockchain.Executor, error),
) {
	worker.logger.Info("Task 처리 시작", map[string]interface{}{
		"task_id":   task.ID,
		"task_uuid": task.UUID,
		"network":   task.TxNetwork,
		"tx_type":   task.TxType,
	})
	
	// 1. Executor 가져오기
	executor, err := getExecutor(task.TxNetwork)
	if err != nil {
		worker.logger.Error("Executor 가져오기 실패", err, map[string]interface{}{
			"task_id": task.ID,
			"network": task.TxNetwork,
		})
		worker.failTask(ctx, task, err)
		return
	}
	
	// 2. Preflight 실행 (fromAddress 가져오기)
	fromAddress, err := executor.Preflight(ctx, task)
	if err != nil {
		worker.logger.Error("Preflight 실패", err, map[string]interface{}{
			"task_id": task.ID,
		})
		worker.failTask(ctx, task, err)
		return
	}
	
	// 3. AddressGate 락 획득
	if err := worker.addressGate.Acquire(ctx, task.TxNetwork, fromAddress); err != nil {
		worker.logger.Error("AddressGate 락 획득 실패", err, map[string]interface{}{
			"task_id": task.ID,
			"address": fromAddress,
		})
		worker.failTask(ctx, task, err)
		return
	}
	defer worker.addressGate.Release(task.TxNetwork, fromAddress)
	
	// 4. Execute 실행 (실제 트랜잭션 전송)
	transactionHash, err := executor.Execute(ctx, task)
	if err != nil {
		worker.logger.Error("Execute 실패", err, map[string]interface{}{
			"task_id": task.ID,
		})
		worker.failTask(ctx, task, err)
		return
	}
	
	// 5. Task 상태 업데이트 (Ready -> WaitConfirm, tx_message에 해시 기록)
	if err := worker.taskRepository.UpdateTaskStatus(ctx, task.ID, 2, &transactionHash); err != nil {
		worker.logger.Error("TaskStatus 업데이트 실패", err, map[string]interface{}{
			"task_id": task.ID,
		})
		return
	}
	
	// 6. BlockListener에 Watcher 등록
	// 트랜잭션이 확정될 블록 높이 계산
	// TODO: 현재 블록 높이를 가져와서 confirmBlock을 더함
	// targetBlockHeight := currentBlockHeight + confirmBlock
	// blockListener.RegisterWatcher(targetBlockHeight, func(blockHeight uint64) error {
	//     return finalizer.Run(ctx, task)
	// })
	
	worker.logger.Info("Task 처리 완료 (블록 확정 대기)", map[string]interface{}{
		"task_id":          task.ID,
		"transaction_hash": transactionHash,
	})
}

// failTask는 Task를 실패 처리합니다.
func (worker *Worker) failTask(ctx context.Context, task *repository.Task, err error) {
	// 재시도 횟수 확인
	if task.RetryCount < worker.maxRetryCount {
		// 재시도
		worker.logger.Warn("Task 재시도 예약", map[string]interface{}{
			"task_id":     task.ID,
			"retry_count": task.RetryCount + 1,
		})
		// TODO: 재시도 로직 구현
	} else {
		// 실패 처리
		worker.logger.Error("Task 실패 처리", err, map[string]interface{}{
			"task_id": task.ID,
		})
		worker.taskRepository.UpdateTaskStatus(ctx, task.ID, -1, nil)
	}
}
```

### 파일 12: Task Fetcher (DB에서 Task 가져오기)

**파일:** `internal/app/service/queue/fetcher.go`

```go
package queue

import (
	"context"
	"time"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/repository"
)

// Fetcher는 데이터베이스에서 실행할 Task를 가져옵니다.
type Fetcher struct {
	taskRepository *repository.TaskRepository
	fetchInterval  time.Duration
	batchSize      int
	taskChannel    chan<- *repository.Task
	logger         logger.Logger
}

// NewFetcher는 새로운 Fetcher를 생성합니다.
func NewFetcher(
	taskRepository *repository.TaskRepository,
	fetchInterval time.Duration,
	batchSize int,
	taskChannel chan<- *repository.Task,
	logger logger.Logger,
) *Fetcher {
	return &Fetcher{
		taskRepository: taskRepository,
		fetchInterval:  fetchInterval,
		batchSize:      batchSize,
		taskChannel:    taskChannel,
		logger:         logger.WithPrefix("Fetcher"),
	}
}

// Start는 Fetcher를 시작합니다.
func (fetcher *Fetcher) Start(ctx context.Context) {
	fetcher.logger.Info("Fetcher 시작", map[string]interface{}{
		"fetch_interval": fetcher.fetchInterval,
		"batch_size":     fetcher.batchSize,
	})
	
	ticker := time.NewTicker(fetcher.fetchInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			fetcher.logger.Info("Fetcher 종료", nil)
			return
			
		case <-ticker.C:
			fetcher.fetchAndDispatchTasks(ctx)
		}
	}
}

// fetchAndDispatchTasks는 Task를 가져와서 채널로 전송합니다.
func (fetcher *Fetcher) fetchAndDispatchTasks(ctx context.Context) {
	// 실행 준비된 Task 조회
	tasks, err := fetcher.taskRepository.FetchReadyTasks(ctx, fetcher.batchSize)
	if err != nil {
		fetcher.logger.Error("Task 조회 실패", err, nil)
		return
	}
	
	if len(tasks) == 0 {
		return
	}
	
	fetcher.logger.Debug("Task 조회 완료", map[string]interface{}{
		"task_count": len(tasks),
	})
	
	// 각 Task를 채널로 전송
	for _, task := range tasks {
		select {
		case <-ctx.Done():
			return
		case fetcher.taskChannel <- task:
			fetcher.logger.Debug("Task 전송", map[string]interface{}{
				"task_id":   task.ID,
				"task_uuid": task.UUID,
			})
		}
	}
}
```

### 파일 13: Queue Service

**파일:** `internal/app/service/queue/service.go`

```go
package queue

import (
	"context"
	"fmt"
	"sync"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/repository"
	"fm-go-rpc/internal/app/service/blockchain"
)

// Service는 큐 시스템 전체를 관리합니다.
type Service struct {
	// Config
	workerCount    int
	fetchBatchSize int
	
	// Dependencies
	taskRepository   *repository.TaskRepository
	filecoinExecutor blockchain.Executor
	ethereumExecutor blockchain.Executor
	logger           logger.Logger
	
	// Components
	fetcher     *Fetcher
	addressGate *AddressGate
	workers     []*Worker
	
	// Channels
	taskChannel chan *repository.Task
	
	// Lifecycle
	cancelFunc context.CancelFunc
	waitGroup  sync.WaitGroup
}

// NewService는 새로운 Queue Service를 생성합니다.
func NewService(
	workerCount int,
	fetchBatchSize int,
	taskRepository *repository.TaskRepository,
	filecoinExecutor blockchain.Executor,
	ethereumExecutor blockchain.Executor,
	logger logger.Logger,
) *Service {
	return &Service{
		workerCount:      workerCount,
		fetchBatchSize:   fetchBatchSize,
		taskRepository:   taskRepository,
		filecoinExecutor: filecoinExecutor,
		ethereumExecutor: ethereumExecutor,
		logger:           logger.WithPrefix("QueueService"),
	}
}

// Start는 Queue Service를 시작합니다.
func (service *Service) Start(ctx context.Context) error {
	service.logger.Info("Queue Service 시작", map[string]interface{}{
		"worker_count": service.workerCount,
		"batch_size":   service.fetchBatchSize,
	})
	
	// Context 생성
	contextWithCancel, cancelFunc := context.WithCancel(ctx)
	service.cancelFunc = cancelFunc
	
	// Task 채널 생성
	service.taskChannel = make(chan *repository.Task, service.fetchBatchSize*2)
	
	// AddressGate 생성
	service.addressGate = NewAddressGate(30*time.Second, service.logger)
	
	// Fetcher 생성 및 시작
	service.fetcher = NewFetcher(
		service.taskRepository,
		100*time.Millisecond,
		service.fetchBatchSize,
		service.taskChannel,
		service.logger,
	)
	
	service.waitGroup.Add(1)
	go func() {
		defer service.waitGroup.Done()
		service.fetcher.Start(contextWithCancel)
	}()
	
	// Workers 생성 및 시작
	service.workers = make([]*Worker, service.workerCount)
	for i := 0; i < service.workerCount; i++ {
		worker := NewWorker(
			i,
			service.taskRepository,
			service.addressGate,
			5,                // maxRetryCount
			5*time.Second,    // retryDelay
			service.logger,
		)
		service.workers[i] = worker
		
		service.waitGroup.Add(1)
		go func(w *Worker) {
			defer service.waitGroup.Done()
			w.Start(contextWithCancel, service.taskChannel, service.getExecutor)
		}(worker)
	}
	
	service.logger.Info("Queue Service 시작 완료", nil)
	return nil
}

// Stop은 Queue Service를 중지합니다.
func (service *Service) Stop() error {
	service.logger.Info("Queue Service 중지 시작", nil)
	
	// Context 취소
	if service.cancelFunc != nil {
		service.cancelFunc()
	}
	
	// 모든 고루틴 대기
	service.waitGroup.Wait()
	
	// 채널 닫기
	close(service.taskChannel)
	
	service.logger.Info("Queue Service 중지 완료", nil)
	return nil
}

// getExecutor는 네트워크에 맞는 Executor를 반환합니다.
func (service *Service) getExecutor(network string) (blockchain.Executor, error) {
	switch network {
	case "FIL":
		return service.filecoinExecutor, nil
	case "ETH":
		return service.ethereumExecutor, nil
	default:
		return nil, fmt.Errorf("지원하지 않는 네트워크: %s", network)
	}
}

// SubmitTask는 새로운 Task를 큐에 추가합니다.
func (service *Service) SubmitTask(ctx context.Context, task *repository.Task) error {
	return service.taskRepository.InsertTask(ctx, task)
}
```

---

## Step 7: Block Listener (블록 모니터링)

### 파일 14: Block Listener Interface

**파일:** `internal/app/service/blockchain/block_listener.go`

```go
package blockchain

import (
	"context"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// BlockListener는 블록체인의 새로운 블록을 모니터링합니다.
type BlockListener interface {
	// Start는 블록 리스너를 시작합니다.
	Start(ctx context.Context) error
	
	// Stop은 블록 리스너를 중지합니다.
	Stop() error
	
	// RegisterWatcher는 특정 블록 높이에 도달했을 때 실행할 콜백을 등록합니다.
	RegisterWatcher(targetBlockHeight uint64, callback WatcherCallback)
}

// WatcherCallback은 블록이 확정되었을 때 실행되는 콜백 함수입니다.
type WatcherCallback func(currentBlockHeight uint64) error
```

### 파일 15: Filecoin Block Listener (Polling 방식)

**파일:** `internal/app/service/blockchain/filecoin/block_listener.go`

```go
package filecoin

import (
	"context"
	"fmt"
	"sync"
	"time"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/service/blockchain"
)

// BlockListener는 Filecoin 블록체인을 모니터링합니다.
type BlockListener struct {
	service  *Service
	logger   logger.Logger
	
	// Watchers
	watchers      map[uint64][]blockchain.WatcherCallback
	watchersMutex sync.RWMutex
	
	// Lifecycle
	cancelFunc context.CancelFunc
	waitGroup  sync.WaitGroup
}

// NewBlockListener는 새로운 Filecoin BlockListener를 생성합니다.
func NewBlockListener(service *Service, logger logger.Logger) *BlockListener {
	return &BlockListener{
		service:  service,
		logger:   logger.WithPrefix("FilecoinBlockListener"),
		watchers: make(map[uint64][]blockchain.WatcherCallback),
	}
}

// Start는 블록 리스너를 시작합니다.
func (listener *BlockListener) Start(ctx context.Context) error {
	listener.logger.Info("Filecoin BlockListener 시작", nil)
	
	contextWithCancel, cancelFunc := context.WithCancel(ctx)
	listener.cancelFunc = cancelFunc
	
	listener.waitGroup.Add(1)
	go func() {
		defer listener.waitGroup.Done()
		listener.pollBlocks(contextWithCancel)
	}()
	
	return nil
}

// Stop은 블록 리스너를 중지합니다.
func (listener *BlockListener) Stop() error {
	listener.logger.Info("Filecoin BlockListener 중지", nil)
	
	if listener.cancelFunc != nil {
		listener.cancelFunc()
	}
	
	listener.waitGroup.Wait()
	
	return nil
}

// RegisterWatcher는 특정 블록에 대한 Watcher를 등록합니다.
func (listener *BlockListener) RegisterWatcher(targetBlockHeight uint64, callback blockchain.WatcherCallback) {
	listener.watchersMutex.Lock()
	defer listener.watchersMutex.Unlock()
	
	listener.watchers[targetBlockHeight] = append(listener.watchers[targetBlockHeight], callback)
	
	listener.logger.Debug("Watcher 등록", map[string]interface{}{
		"target_block": targetBlockHeight,
	})
}

// pollBlocks는 주기적으로 블록 높이를 확인합니다.
func (listener *BlockListener) pollBlocks(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return
			
		case <-ticker.C:
			listener.checkAndTriggerWatchers(ctx)
		}
	}
}

// checkAndTriggerWatchers는 현재 블록 높이를 확인하고 Watcher를 실행합니다.
func (listener *BlockListener) checkAndTriggerWatchers(ctx context.Context) {
	// TODO: 실제 구현
	// currentBlockHeight := listener.service.GetChainHeadHeight()
	
	// 임시 구현
	currentBlockHeight := uint64(1000)
	
	listener.watchersMutex.Lock()
	defer listener.watchersMutex.Unlock()
	
	// 현재 블록보다 낮거나 같은 모든 Watcher 실행
	for targetBlock, callbacks := range listener.watchers {
		if currentBlockHeight >= targetBlock {
			listener.logger.Info("Watcher 트리거", map[string]interface{}{
				"target_block":  targetBlock,
				"current_block": currentBlockHeight,
				"callback_count": len(callbacks),
			})
			
			for _, callback := range callbacks {
				if err := callback(currentBlockHeight); err != nil {
					listener.logger.Error("Watcher 실행 실패", err, map[string]interface{}{
						"target_block": targetBlock,
					})
				}
			}
			
			// 실행 완료된 Watcher 제거
			delete(listener.watchers, targetBlock)
		}
	}
}
```

### 파일 16: Ethereum Block Listener (WebSocket 구독)

**파일:** `internal/app/service/blockchain/ethereum/block_listener.go`

```go
package ethereum

import (
	"context"
	"sync"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/service/blockchain"
)

// BlockListener는 Ethereum 블록체인을 모니터링합니다.
type BlockListener struct {
	service  *Service
	logger   logger.Logger
	
	// Watchers
	watchers      map[uint64][]blockchain.WatcherCallback
	watchersMutex sync.RWMutex
	
	// Lifecycle
	cancelFunc context.CancelFunc
	waitGroup  sync.WaitGroup
}

// NewBlockListener는 새로운 Ethereum BlockListener를 생성합니다.
func NewBlockListener(service *Service, logger logger.Logger) *BlockListener {
	return &BlockListener{
		service:  service,
		logger:   logger.WithPrefix("EthereumBlockListener"),
		watchers: make(map[uint64][]blockchain.WatcherCallback),
	}
}

// Start는 블록 리스너를 시작합니다.
func (listener *BlockListener) Start(ctx context.Context) error {
	listener.logger.Info("Ethereum BlockListener 시작", nil)
	
	contextWithCancel, cancelFunc := context.WithCancel(ctx)
	listener.cancelFunc = cancelFunc
	
	listener.waitGroup.Add(1)
	go func() {
		defer listener.waitGroup.Done()
		listener.subscribeToNewHeads(contextWithCancel)
	}()
	
	return nil
}

// Stop은 블록 리스너를 중지합니다.
func (listener *BlockListener) Stop() error {
	listener.logger.Info("Ethereum BlockListener 중지", nil)
	
	if listener.cancelFunc != nil {
		listener.cancelFunc()
	}
	
	listener.waitGroup.Wait()
	
	return nil
}

// RegisterWatcher는 특정 블록에 대한 Watcher를 등록합니다.
func (listener *BlockListener) RegisterWatcher(targetBlockHeight uint64, callback blockchain.WatcherCallback) {
	listener.watchersMutex.Lock()
	defer listener.watchersMutex.Unlock()
	
	listener.watchers[targetBlockHeight] = append(listener.watchers[targetBlockHeight], callback)
	
	listener.logger.Debug("Watcher 등록", map[string]interface{}{
		"target_block": targetBlockHeight,
	})
}

// subscribeToNewHeads는 WebSocket으로 새로운 블록을 구독합니다.
func (listener *BlockListener) subscribeToNewHeads(ctx context.Context) {
	listener.logger.Info("Ethereum newHeads 구독 시작", nil)
	
	// TODO: 실제 WebSocket 구독 구현
	// eth_subscribe("newHeads")
	
	// 임시 구현: 새로운 블록이 올 때마다 처리
	for {
		select {
		case <-ctx.Done():
			return
			
		// TODO: case newBlock := <-blockChannel:
		//       listener.onNewBlock(newBlock)
		}
	}
}

// onNewBlock은 새로운 블록이 도착했을 때 처리합니다.
func (listener *BlockListener) onNewBlock(blockHeight uint64) {
	listener.logger.Debug("새로운 블록 수신", map[string]interface{}{
		"block_height": blockHeight,
	})
	
	listener.watchersMutex.Lock()
	defer listener.watchersMutex.Unlock()
	
	// 현재 블록보다 낮거나 같은 모든 Watcher 실행
	for targetBlock, callbacks := range listener.watchers {
		if blockHeight >= targetBlock {
			listener.logger.Info("Watcher 트리거", map[string]interface{}{
				"target_block":  targetBlock,
				"current_block": blockHeight,
			})
			
			for _, callback := range callbacks {
				if err := callback(blockHeight); err != nil {
					listener.logger.Error("Watcher 실행 실패", err, map[string]interface{}{
						"target_block": targetBlock,
					})
				}
			}
			
			// 실행 완료된 Watcher 제거
			delete(listener.watchers, targetBlock)
		}
	}
}
```

---

## Step 8: Finalizer (트랜잭션 확정)

### 파일 17: Finalizer Interface

**파일:** `internal/app/service/blockchain/finalizer.go`

```go
package blockchain

import (
	"context"
	
	"fm-go-rpc/internal/app/repository"
)

// Finalizer는 트랜잭션 확정 후 최종 처리를 담당합니다.
type Finalizer interface {
	// Run은 트랜잭션을 최종 확정하고 DB를 업데이트합니다.
	Run(ctx context.Context, task *repository.Task) error
}
```

### 파일 18: Filecoin Finalizer

**파일:** `internal/app/service/blockchain/filecoin/finalizer.go`

```go
package filecoin

import (
	"context"
	"database/sql"
	"fmt"
	
	"fm-go-rpc/internal/app/infrastructure/database"
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/repository"
)

// Finalizer는 Filecoin 트랜잭션을 최종 확정합니다.
type Finalizer struct {
	service            *Service
	databaseConnection *database.Connection
	taskRepository     *repository.TaskRepository
	logger             logger.Logger
}

// NewFinalizer는 새로운 Filecoin Finalizer를 생성합니다.
func NewFinalizer(
	service *Service,
	databaseConnection *database.Connection,
	taskRepository *repository.TaskRepository,
	logger logger.Logger,
) *Finalizer {
	return &Finalizer{
		service:            service,
		databaseConnection: databaseConnection,
		taskRepository:     taskRepository,
		logger:             logger.WithPrefix("FilecoinFinalizer"),
	}
}

// Run은 트랜잭션을 최종 확정하고 DB를 업데이트합니다.
func (finalizer *Finalizer) Run(ctx context.Context, task *repository.Task) error {
	finalizer.logger.Info("Finalizer 실행 시작", map[string]interface{}{
		"task_id":   task.ID,
		"task_uuid": task.UUID,
		"tx_hash":   task.TxMessage.String,
	})
	
	// 1. 온체인에서 Receipt 조회
	receipt, err := finalizer.getTransactionReceipt(ctx, task.TxMessage.String)
	if err != nil {
		finalizer.logger.Error("Receipt 조회 실패", err, map[string]interface{}{
			"task_id": task.ID,
			"tx_hash": task.TxMessage.String,
		})
		return fmt.Errorf("Receipt 조회 실패: %w", err)
	}
	
	// 2. Receipt 없음 (아직 확정 안됨)
	if receipt == nil {
		finalizer.logger.Warn("Receipt가 아직 없음", map[string]interface{}{
			"task_id": task.ID,
		})
		return fmt.Errorf("Receipt가 아직 없음")
	}
	
	// 3. Transaction 시작
	transaction, err := finalizer.databaseConnection.BeginTransaction(ctx)
	if err != nil {
		return fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}
	defer transaction.Rollback() // 실패 시 롤백
	
	// 4. Receipt에 따라 처리
	if receipt.ExitCode == 0 {
		// 성공
		if err := finalizer.handleSuccess(ctx, transaction, task, receipt); err != nil {
			return fmt.Errorf("성공 처리 실패: %w", err)
		}
	} else {
		// 실패
		if err := finalizer.handleFailure(ctx, transaction, task, receipt); err != nil {
			return fmt.Errorf("실패 처리 실패: %w", err)
		}
	}
	
	// 5. Commit
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}
	
	finalizer.logger.Info("Finalizer 실행 완료", map[string]interface{}{
		"task_id":   task.ID,
		"exit_code": receipt.ExitCode,
	})
	
	return nil
}

// TransactionReceipt는 트랜잭션 Receipt 정보입니다.
type TransactionReceipt struct {
	ExitCode int
	// 추가 필드...
}

// getTransactionReceipt는 온체인에서 Receipt를 조회합니다.
func (finalizer *Finalizer) getTransactionReceipt(ctx context.Context, txHash string) (*TransactionReceipt, error) {
	// TODO: 실제 구현
	// StateSearchMsg 또는 StateGetReceipt 호출
	
	// 임시 구현
	return &TransactionReceipt{
		ExitCode: 0,
	}, nil
}

// handleSuccess는 트랜잭션 성공 시 처리합니다.
func (finalizer *Finalizer) handleSuccess(ctx context.Context, transaction *sql.Tx, task *repository.Task, receipt *TransactionReceipt) error {
	finalizer.logger.Info("트랜잭션 성공 처리", map[string]interface{}{
		"task_id": task.ID,
		"tx_type": task.TxType,
	})
	
	// TxType에 따라 다른 처리
	switch task.TxType {
	case "user_pool_deposit":
		return finalizer.handleUserPoolDepositSuccess(ctx, transaction, task)
		
	case "lp_approve":
		return finalizer.handleLpApproveSuccess(ctx, transaction, task)
		
	default:
		return finalizer.handleGeneralSuccess(ctx, transaction, task)
	}
}

// handleUserPoolDepositSuccess는 user_pool_deposit 성공 처리입니다.
func (finalizer *Finalizer) handleUserPoolDepositSuccess(ctx context.Context, transaction *sql.Tx, task *repository.Task) error {
	// 1. deposit_info 업데이트
	// TODO: UPDATE deposit_info SET status = 'completed' WHERE ...
	
	// 2. total_deposit_info 업데이트
	// TODO: UPDATE total_deposit_info SET total_amount = total_amount + ? WHERE ...
	
	// 3. transaction_history 추가
	// TODO: INSERT INTO transaction_history ...
	
	// 4. syncer_task 상태 업데이트
	_, err := transaction.ExecContext(ctx, `
		UPDATE syncer_task 
		SET task_status = 4,
		    updated_at = NOW()
		WHERE id = ?
	`, task.ID)
	
	return err
}

// handleLpApproveSuccess는 lp_approve 성공 처리입니다.
func (finalizer *Finalizer) handleLpApproveSuccess(ctx context.Context, transaction *sql.Tx, task *repository.Task) error {
	// TODO: 실제 구현
	return nil
}

// handleGeneralSuccess는 일반적인 성공 처리입니다.
func (finalizer *Finalizer) handleGeneralSuccess(ctx context.Context, transaction *sql.Tx, task *repository.Task) error {
	// syncer_task 상태만 업데이트
	_, err := transaction.ExecContext(ctx, `
		UPDATE syncer_task 
		SET task_status = 4,
		    updated_at = NOW()
		WHERE id = ?
	`, task.ID)
	
	return err
}

// handleFailure는 트랜잭션 실패 시 처리합니다.
func (finalizer *Finalizer) handleFailure(ctx context.Context, transaction *sql.Tx, task *repository.Task, receipt *TransactionReceipt) error {
	finalizer.logger.Error("트랜잭션 실패 처리", nil, map[string]interface{}{
		"task_id":   task.ID,
		"exit_code": receipt.ExitCode,
	})
	
	// syncer_task 상태를 Failed로 업데이트
	_, err := transaction.ExecContext(ctx, `
		UPDATE syncer_task 
		SET task_status = -1,
		    updated_at = NOW()
		WHERE id = ?
	`, task.ID)
	
	return err
}
```

---

## Step 9: Application Bootstrap

### 파일 14: Main Application

**파일:** `internal/app/bootstrap/app.go`

```go
package bootstrap

import (
	"context"
	"fmt"
	"sync"
	
	"fm-go-rpc/internal/app/config"
	"fm-go-rpc/internal/app/infrastructure/database"
	"fm-go-rpc/internal/app/infrastructure/logger"
	"fm-go-rpc/internal/app/repository"
	"fm-go-rpc/internal/app/service/blockchain/filecoin"
	"fm-go-rpc/internal/app/service/blockchain/ethereum"
	"fm-go-rpc/internal/app/service/queue"
)

// Application은 전체 애플리케이션을 나타냅니다.
type Application struct {
	// Config
	configuration *config.Config
	
	// Infrastructure
	databaseConnection *database.Connection
	logger             logger.Logger
	
	// Repository
	taskRepository *repository.TaskRepository
	
	// Services
	filecoinService *filecoin.Service
	ethereumService *ethereum.Service
	queueService    *queue.Service
	
	// Lifecycle
	cancelFunc context.CancelFunc
	waitGroup  sync.WaitGroup
}

// NewApplication은 새로운 Application을 생성하고 초기화합니다.
func NewApplication() (*Application, error) {
	// 1. Config 로드
	configuration, err := config.LoadFromEnvironment()
	if err != nil {
		return nil, fmt.Errorf("Config 로드 실패: %w", err)
	}
	
	// 2. Logger 초기화
	applicationLogger, err := logger.NewLogrusLogger(configuration.LogLevel, configuration.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("Logger 초기화 실패: %w", err)
	}
	
	applicationLogger.Info("애플리케이션 시작", map[string]interface{}{
		"environment": "development",
	})
	
	// 3. Database 연결
	databaseConnection, err := database.NewConnection(
		configuration.DatabaseHost,
		configuration.DatabasePort,
		configuration.DatabaseName,
		configuration.DatabaseUser,
		configuration.DatabasePassword,
		configuration.DatabaseMaxConnections,
		configuration.DatabaseIdleConnections,
	)
	if err != nil {
		return nil, fmt.Errorf("Database 연결 실패: %w", err)
	}
	
	applicationLogger.Info("Database 연결 완료", map[string]interface{}{
		"host":     configuration.DatabaseHost,
		"database": configuration.DatabaseName,
	})
	
	// 4. Repository 생성
	taskRepository := repository.NewTaskRepository(
		databaseConnection.GetDB(),
		configuration.DatabaseName,
		applicationLogger,
	)
	
	// 5. Blockchain Services 생성
	filecoinService := filecoin.NewService(
		configuration.FilecoinRpcUrl,
		configuration.FilecoinConfirmBlock,
		applicationLogger,
	)
	
	ethereumService := ethereum.NewService(
		configuration.EthereumRpcUrl,
		configuration.EthereumConfirmBlock,
		applicationLogger,
	)
	
	// 6. Queue Service 생성
	queueService := queue.NewService(
		configuration.QueueWorkerCount,
		configuration.QueueFetchBatchSize,
		taskRepository,
		filecoinService,
		ethereumService,
		applicationLogger,
	)
	
	applicationLogger.Info("애플리케이션 초기화 완료", nil)
	
	return &Application{
		configuration:      configuration,
		databaseConnection: databaseConnection,
		logger:             applicationLogger,
		taskRepository:     taskRepository,
		filecoinService:    filecoinService,
		ethereumService:    ethereumService,
		queueService:       queueService,
	}, nil
}

// Start는 애플리케이션을 시작합니다.
func (app *Application) Start() error {
	app.logger.Info("애플리케이션 시작", nil)
	
	// Context 생성
	ctx, cancel := context.WithCancel(context.Background())
	app.cancelFunc = cancel
	
	// 1. gRPC Server 시작 (port 6001)
	grpcServer := server.NewGrpcServer(
		app.configuration.GrpcPort,
		app.logger,
		// TODO: Handler들 주입
	)
	if err := grpcServer.Start(); err != nil {
		return fmt.Errorf("gRPC Server 시작 실패: %w", err)
	}
	app.logger.Info("gRPC 서버 시작 완료", map[string]interface{}{
		"port": app.configuration.GrpcPort,
	})
	
	// 2. HTTP Server 시작 - 사용자 API (port 6000)
	httpServer := server.NewHttpServer(
		fmt.Sprintf("localhost:%s", app.configuration.GrpcPort),
		app.configuration.HttpPort,
		app.logger,
	)
	if err := httpServer.Start(ctx); err != nil {
		return fmt.Errorf("HTTP Server (사용자 API) 시작 실패: %w", err)
	}
	app.logger.Info("HTTP 서버 (사용자 API) 시작 완료", map[string]interface{}{
		"port":    app.configuration.HttpPort,
		"purpose": "WebFacadeService, AdminService",
	})
	
	// 3. CodeVASP HTTP Server 시작 (port 7000)
	codeVaspHttpServer := server.NewCodeVaspHttpServer(
		fmt.Sprintf("localhost:%s", app.configuration.GrpcPort),
		app.configuration.CodeVaspHttpPort,
		app.logger,
	)
	if err := codeVaspHttpServer.Start(ctx); err != nil {
		return fmt.Errorf("CodeVASP HTTP Server 시작 실패: %w", err)
	}
	app.logger.Info("CodeVASP HTTP 서버 시작 완료", map[string]interface{}{
		"port":    app.configuration.CodeVaspHttpPort,
		"purpose": "CodeVaspService 통신 전용",
	})
	
	// 4. Queue Service 시작
	if err := app.queueService.Start(ctx); err != nil {
		return fmt.Errorf("Queue Service 시작 실패: %w", err)
	}
	app.logger.Info("Queue Service 시작 완료", nil)
	
	// 5. BlockListener 시작 (Filecoin Polling, Ethereum WebSocket)
	// TODO: BlockListener 구현 및 시작
	
	app.logger.Info("애플리케이션 시작 완료", map[string]interface{}{
		"grpc_port":         app.configuration.GrpcPort,
		"http_port":         app.configuration.HttpPort,
		"codevasp_http_port": app.configuration.CodeVaspHttpPort,
	})
	return nil
}

// Stop은 애플리케이션을 중지합니다.
func (app *Application) Stop() error {
	app.logger.Info("애플리케이션 중지 시작", nil)
	
	// Queue Service 중지
	if err := app.queueService.Stop(); err != nil {
		app.logger.Error("Queue Service 중지 실패", err, nil)
	}
	
	// Context 취소
	if app.cancelFunc != nil {
		app.cancelFunc()
	}
	
	// 모든 고루틴 대기
	app.waitGroup.Wait()
	
	// Database 연결 닫기
	if err := app.databaseConnection.Close(); err != nil {
		app.logger.Error("Database 연결 닫기 실패", err, nil)
	}
	
	app.logger.Info("애플리케이션 중지 완료", nil)
	return nil
}

// GetQueueService는 Queue Service를 반환합니다.
func (app *Application) GetQueueService() *queue.Service {
	return app.queueService
}
```

---

## Step 8: Main Entry Point

### 파일 15: Main

**파일:** `cmd/server_v2/main.go`

```go
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	
	"fm-go-rpc/internal/app/bootstrap"
)

func main() {
	// 애플리케이션 생성
	application, err := bootstrap.NewApplication()
	if err != nil {
		log.Fatalf("애플리케이션 생성 실패: %v", err)
	}
	
	// 애플리케이션 시작
	if err := application.Start(); err != nil {
		log.Fatalf("애플리케이션 시작 실패: %v", err)
	}
	
	log.Println("서버가 시작되었습니다. 종료하려면 Ctrl+C를 누르세요.")
	
	// 종료 시그널 대기
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	
	<-signalChannel
	log.Println("종료 시그널을 받았습니다. 서버를 종료합니다...")
	
	// 애플리케이션 중지
	if err := application.Stop(); err != nil {
		log.Printf("애플리케이션 중지 중 오류 발생: %v", err)
		os.Exit(1)
	}
	
	log.Println("서버가 정상적으로 종료되었습니다.")
}
```

---

## Step 9: 환경변수 파일

### 파일 16: .env.example

**파일:** `.env.example`

```bash
# 데이터베이스
DB_HOST=localhost
DB_PORT=3306
DB_NAME=fm_go_rpc
DB_USER=root
DB_PASSWORD=your_password
DB_MAX_CONNECTIONS=100
DB_IDLE_CONNECTIONS=10

# gRPC 및 HTTP 서버
GRPC_PORT=6001
HTTP_PORT=6000                    # WebFacadeService, AdminService
CODEVASP_HTTP_PORT=7000           # CodeVaspService (CodeVASP 통신 전용)

# 큐 시스템
QUEUE_WORKER_COUNT=20
QUEUE_FETCH_BATCH_SIZE=50
QUEUE_FETCH_INTERVAL=100ms
QUEUE_MAX_RETRY=5
QUEUE_RETRY_DELAY=5s
QUEUE_ADDRESS_GATE_TIMEOUT=30s

# Filecoin
FILECOIN_RPC_URL=http://localhost:1234/rpc/v0
FILECOIN_CONFIRM_BLOCK=5

# Ethereum
ETHEREUM_RPC_URL=http://localhost:8545
ETHEREUM_CONFIRM_BLOCK=12

# 로그
LOG_LEVEL=info
LOG_FORMAT=json
LOG_DIRECTORY=./logs

# 모니터링
PPROF_ENABLED=true
PPROF_PORT=6060
PROMETHEUS_ENABLED=true
PROMETHEUS_PORT=9090
```

---

## Step 10: 모니터링 시스템 (pprof, Prometheus)

### 파일 17: Metrics (Prometheus 메트릭 수집)

**필요한 의존성:**
```bash
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promauto
go get github.com/prometheus/client_golang/prometheus/promhttp
```

**파일:** `internal/app/infrastructure/monitoring/metrics.go`

```go
package monitoring

import (
	"database/sql"
	"time"
	
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics는 Prometheus 메트릭을 관리합니다.
type Metrics struct {
	// HTTP 요청 관련
	HttpRequestsTotal    *prometheus.CounterVec
	HttpRequestDuration  *prometheus.HistogramVec
	HttpRequestsInFlight prometheus.Gauge
	
	// gRPC 요청 관련
	GrpcRequestsTotal    *prometheus.CounterVec
	GrpcRequestDuration  *prometheus.HistogramVec
	GrpcRequestsInFlight prometheus.Gauge
	
	// 트랜잭션 관련
	TransactionTotal       *prometheus.CounterVec
	TransactionDuration    *prometheus.HistogramVec
	TransactionStatusTotal *prometheus.CounterVec
	
	// 큐 관련
	QueueTasksTotal        *prometheus.CounterVec
	QueueTasksInFlight     prometheus.Gauge
	QueueTaskDuration      *prometheus.HistogramVec
	QueueAddressGateWaits  *prometheus.CounterVec
	QueueRetryTotal        *prometheus.CounterVec
	
	// 블록체인 관련
	BlockchainRpcCallTotal    *prometheus.CounterVec
	BlockchainRpcCallDuration *prometheus.HistogramVec
	BlockchainBlockHeight     *prometheus.GaugeVec
	
	// DB 커넥션 관련
	DbConnectionsOpen     prometheus.Gauge
	DbConnectionsIdle     prometheus.Gauge
	DbConnectionsInUse    prometheus.Gauge
	DbConnectionWaitCount prometheus.Counter
	DbConnectionWaitDuration prometheus.Histogram
	
	// KMS 관련
	KmsSignTotal    *prometheus.CounterVec
	KmsSignDuration *prometheus.HistogramVec
	
	// CodeVASP 관련
	CodeVaspCallTotal    *prometheus.CounterVec
	CodeVaspCallDuration *prometheus.HistogramVec
	
	// 입출금 통계 (시간별 집계용)
	DepositRequestsTotal    *prometheus.CounterVec // network, status별 입금 요청 수
	WithdrawRequestsTotal   *prometheus.CounterVec // network, status별 출금 요청 수
	DepositAmountTotal      *prometheus.CounterVec // network별 입금 총액
	WithdrawAmountTotal     *prometheus.CounterVec // network별 출금 총액
	
	// Worker Pool 상태
	WorkerPoolSize          prometheus.Gauge       // 전체 Worker 수
	WorkerPoolActiveWorkers prometheus.Gauge       // 현재 작업 중인 Worker 수
	WorkerPoolIdleWorkers   prometheus.Gauge       // 유휴 Worker 수
	
	// 함수별 실행 시간 (레이어별)
	RepositoryOperationDuration *prometheus.HistogramVec // layer, operation
	ServiceOperationDuration    *prometheus.HistogramVec // layer, operation
	HandlerOperationDuration    *prometheus.HistogramVec // handler, operation
	
	// 성공/실패율 추적
	OperationSuccessTotal *prometheus.CounterVec // operation, result (success/failure)
	OperationFailureRate  *prometheus.GaugeVec   // operation별 실패율 (0.0 ~ 1.0)
}

// NewMetrics는 새로운 Metrics를 생성하고 Prometheus에 등록합니다.
func NewMetrics() *Metrics {
	return &Metrics{
		// HTTP 요청 메트릭
		HttpRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "HTTP 요청 총 개수",
			},
			[]string{"method", "endpoint", "status"},
		),
		HttpRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP 요청 처리 시간 (초)",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint"},
		),
		HttpRequestsInFlight: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "http_requests_in_flight",
				Help: "현재 처리 중인 HTTP 요청 수",
			},
		),
		
		// gRPC 요청 메트릭
		GrpcRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "grpc_requests_total",
				Help: "gRPC 요청 총 개수",
			},
			[]string{"service", "method", "status"},
		),
		GrpcRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "grpc_request_duration_seconds",
				Help:    "gRPC 요청 처리 시간 (초)",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"service", "method"},
		),
		GrpcRequestsInFlight: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "grpc_requests_in_flight",
				Help: "현재 처리 중인 gRPC 요청 수",
			},
		),
		
		// 트랜잭션 메트릭
		TransactionTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "transaction_total",
				Help: "트랜잭션 총 개수",
			},
			[]string{"network", "type"},
		),
		TransactionDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "transaction_duration_seconds",
				Help:    "트랜잭션 처리 시간 (초)",
				Buckets: []float64{0.1, 0.5, 1, 5, 10, 30, 60, 300},
			},
			[]string{"network", "type"},
		),
		TransactionStatusTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "transaction_status_total",
				Help: "트랜잭션 상태별 개수",
			},
			[]string{"network", "status"},
		),
		
		// 큐 메트릭
		QueueTasksTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_tasks_total",
				Help: "큐 작업 총 개수",
			},
			[]string{"network", "command"},
		),
		QueueTasksInFlight: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "queue_tasks_in_flight",
				Help: "현재 처리 중인 큐 작업 수",
			},
		),
		QueueTaskDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "queue_task_duration_seconds",
				Help:    "큐 작업 처리 시간 (초)",
				Buckets: []float64{0.1, 0.5, 1, 5, 10, 30, 60},
			},
			[]string{"network", "command"},
		),
		QueueAddressGateWaits: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_address_gate_waits_total",
				Help: "AddressGate 대기 횟수",
			},
			[]string{"network", "address"},
		),
		QueueRetryTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_retry_total",
				Help: "큐 작업 재시도 횟수",
			},
			[]string{"network", "command"},
		),
		
		// 블록체인 메트릭
		BlockchainRpcCallTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "blockchain_rpc_call_total",
				Help: "블록체인 RPC 호출 총 개수",
			},
			[]string{"network", "method", "status"},
		),
		BlockchainRpcCallDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "blockchain_rpc_call_duration_seconds",
				Help:    "블록체인 RPC 호출 시간 (초)",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"network", "method"},
		),
		BlockchainBlockHeight: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "blockchain_block_height",
				Help: "현재 블록 높이",
			},
			[]string{"network"},
		),
		
		// DB 커넥션 메트릭
		DbConnectionsOpen: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_open",
				Help: "열린 DB 커넥션 수",
			},
		),
		DbConnectionsIdle: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_idle",
				Help: "유휴 DB 커넥션 수",
			},
		),
		DbConnectionsInUse: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_in_use",
				Help: "사용 중인 DB 커넥션 수",
			},
		),
		DbConnectionWaitCount: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "db_connection_wait_count_total",
				Help: "DB 커넥션 대기 횟수",
			},
		),
		DbConnectionWaitDuration: promauto.NewHistogram(
			prometheus.HistogramOpts{
				Name:    "db_connection_wait_duration_seconds",
				Help:    "DB 커넥션 대기 시간 (초)",
				Buckets: prometheus.DefBuckets,
			},
		),
		
		// KMS 메트릭
		KmsSignTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "kms_sign_total",
				Help: "KMS 서명 총 개수",
			},
			[]string{"client_type", "status"},
		),
		KmsSignDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "kms_sign_duration_seconds",
				Help:    "KMS 서명 시간 (초)",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"client_type"},
		),
		
		// CodeVASP 메트릭
		CodeVaspCallTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "codevasp_call_total",
				Help: "CodeVASP API 호출 총 개수",
			},
			[]string{"method", "status"},
		),
		CodeVaspCallDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "codevasp_call_duration_seconds",
				Help:    "CodeVASP API 호출 시간 (초)",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method"},
		),
		
		// 입출금 통계 메트릭
		DepositRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "deposit_requests_total",
				Help: "입금 요청 총 개수 (시간별 집계 가능)",
			},
			[]string{"network", "status"}, // status: success, failed, pending
		),
		WithdrawRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "withdraw_requests_total",
				Help: "출금 요청 총 개수 (시간별 집계 가능)",
			},
			[]string{"network", "status"},
		),
		DepositAmountTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "deposit_amount_total",
				Help: "입금 총액 (단위: 최소 단위)",
			},
			[]string{"network", "currency"},
		),
		WithdrawAmountTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "withdraw_amount_total",
				Help: "출금 총액 (단위: 최소 단위)",
			},
			[]string{"network", "currency"},
		),
		
		// Worker Pool 메트릭
		WorkerPoolSize: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "worker_pool_size",
				Help: "전체 Worker 수",
			},
		),
		WorkerPoolActiveWorkers: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "worker_pool_active_workers",
				Help: "현재 작업 중인 Worker 수",
			},
		),
		WorkerPoolIdleWorkers: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "worker_pool_idle_workers",
				Help: "유휴 상태 Worker 수",
			},
		),
		
		// 함수별 실행 시간 메트릭 (레이어별)
		RepositoryOperationDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "repository_operation_duration_seconds",
				Help:    "Repository 레이어 함수 실행 시간 (초)",
				Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0},
			},
			[]string{"repository", "operation"}, // repository: TaskRepository, operation: InsertTask
		),
		ServiceOperationDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "service_operation_duration_seconds",
				Help:    "Service 레이어 함수 실행 시간 (초)",
				Buckets: []float64{0.01, 0.05, 0.1, 0.5, 1.0, 5.0, 10.0},
			},
			[]string{"service", "operation"}, // service: QueueService, operation: ProcessTask
		),
		HandlerOperationDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "handler_operation_duration_seconds",
				Help:    "Handler 레이어 함수 실행 시간 (초)",
				Buckets: []float64{0.05, 0.1, 0.5, 1.0, 5.0, 10.0, 30.0},
			},
			[]string{"handler", "operation"},
		),
		
		// 성공/실패율 추적 메트릭
		OperationSuccessTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "operation_success_total",
				Help: "작업 성공 횟수 (실패율 계산용)",
			},
			[]string{"operation", "result"}, // result: success, failure
		),
		OperationFailureRate: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "operation_failure_rate",
				Help: "작업 실패율 (0.0 ~ 1.0)",
			},
			[]string{"operation"},
		),
	}
}

// UpdateDbStats는 DB 커넥션 통계를 업데이트합니다.
func (metrics *Metrics) UpdateDbStats(db *sql.DB) {
	stats := db.Stats()
	
	metrics.DbConnectionsOpen.Set(float64(stats.OpenConnections))
	metrics.DbConnectionsIdle.Set(float64(stats.Idle))
	metrics.DbConnectionsInUse.Set(float64(stats.InUse))
	metrics.DbConnectionWaitCount.Add(float64(stats.WaitCount))
	metrics.DbConnectionWaitDuration.Observe(stats.WaitDuration.Seconds())
}

// RecordHttpRequest는 HTTP 요청 메트릭을 기록합니다.
func (metrics *Metrics) RecordHttpRequest(method, endpoint string, statusCode int, duration time.Duration) {
	metrics.HttpRequestsTotal.WithLabelValues(method, endpoint, string(rune(statusCode))).Inc()
	metrics.HttpRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
}

// RecordGrpcRequest는 gRPC 요청 메트릭을 기록합니다.
func (metrics *Metrics) RecordGrpcRequest(service, method, status string, duration time.Duration) {
	metrics.GrpcRequestsTotal.WithLabelValues(service, method, status).Inc()
	metrics.GrpcRequestDuration.WithLabelValues(service, method).Observe(duration.Seconds())
}

// RecordTransaction은 트랜잭션 메트릭을 기록합니다.
func (metrics *Metrics) RecordTransaction(network, txType, status string, duration time.Duration) {
	metrics.TransactionTotal.WithLabelValues(network, txType).Inc()
	metrics.TransactionDuration.WithLabelValues(network, txType).Observe(duration.Seconds())
	metrics.TransactionStatusTotal.WithLabelValues(network, status).Inc()
}

// RecordQueueTask는 큐 작업 메트릭을 기록합니다.
func (metrics *Metrics) RecordQueueTask(network, command string, duration time.Duration) {
	metrics.QueueTasksTotal.WithLabelValues(network, command).Inc()
	metrics.QueueTaskDuration.WithLabelValues(network, command).Observe(duration.Seconds())
}

// RecordDeposit은 입금 메트릭을 기록합니다.
func (metrics *Metrics) RecordDeposit(network, status string, amount float64, currency string) {
	metrics.DepositRequestsTotal.WithLabelValues(network, status).Inc()
	metrics.DepositAmountTotal.WithLabelValues(network, currency).Add(amount)
}

// RecordWithdraw는 출금 메트릭을 기록합니다.
func (metrics *Metrics) RecordWithdraw(network, status string, amount float64, currency string) {
	metrics.WithdrawRequestsTotal.WithLabelValues(network, status).Inc()
	metrics.WithdrawAmountTotal.WithLabelValues(network, currency).Add(amount)
}

// UpdateWorkerPoolStats는 Worker Pool 상태를 업데이트합니다.
func (metrics *Metrics) UpdateWorkerPoolStats(totalWorkers, activeWorkers, idleWorkers int) {
	metrics.WorkerPoolSize.Set(float64(totalWorkers))
	metrics.WorkerPoolActiveWorkers.Set(float64(activeWorkers))
	metrics.WorkerPoolIdleWorkers.Set(float64(idleWorkers))
}

// RecordRepositoryOperation은 Repository 레이어 함수 실행 시간을 기록합니다.
func (metrics *Metrics) RecordRepositoryOperation(repository, operation string, duration time.Duration) {
	metrics.RepositoryOperationDuration.WithLabelValues(repository, operation).Observe(duration.Seconds())
}

// RecordServiceOperation은 Service 레이어 함수 실행 시간을 기록합니다.
func (metrics *Metrics) RecordServiceOperation(service, operation string, duration time.Duration) {
	metrics.ServiceOperationDuration.WithLabelValues(service, operation).Observe(duration.Seconds())
}

// RecordHandlerOperation은 Handler 레이어 함수 실행 시간을 기록합니다.
func (metrics *Metrics) RecordHandlerOperation(handler, operation string, duration time.Duration) {
	metrics.HandlerOperationDuration.WithLabelValues(handler, operation).Observe(duration.Seconds())
}

// RecordOperationResult는 작업 성공/실패를 기록하고 실패율을 업데이트합니다.
func (metrics *Metrics) RecordOperationResult(operation string, success bool) {
	result := "success"
	if !success {
		result = "failure"
	}
	metrics.OperationSuccessTotal.WithLabelValues(operation, result).Inc()
	
	// 실패율 계산 (별도 고루틴에서 주기적으로 업데이트하는 것을 권장)
	// 여기서는 즉시 계산하지 않고, 별도 함수에서 처리
}

// CalculateFailureRates는 모든 operation의 실패율을 계산하여 업데이트합니다.
// 주기적으로 (예: 1분마다) 호출되어야 합니다.
func (metrics *Metrics) CalculateFailureRates(operations []string) {
	// 이 메서드는 별도의 고루틴에서 주기적으로 실행되어야 합니다.
	// 예: go metrics.CalculateFailureRatesLoop(ctx, operations, 1*time.Minute)
}
```

### 파일 18: Monitoring Server (pprof + Prometheus)

**파일:** `internal/app/infrastructure/monitoring/server.go`

```go
package monitoring

import (
	"context"
	"fmt"
	"net/http"
	"net/http/pprof"
	
	"github.com/prometheus/client_golang/prometheus/promhttp"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// Server는 모니터링 서버입니다.
// pprof와 Prometheus 메트릭을 제공합니다.
type Server struct {
	pprofPort      string
	prometheusPort string
	logger         logger.Logger
	
	pprofServer      *http.Server
	prometheusServer *http.Server
}

// NewServer는 새로운 모니터링 서버를 생성합니다.
func NewServer(pprofPort, prometheusPort string, logger logger.Logger) *Server {
	return &Server{
		pprofPort:      pprofPort,
		prometheusPort: prometheusPort,
		logger:         logger.WithPrefix("MonitoringServer"),
	}
}

// Start는 모니터링 서버를 시작합니다.
func (server *Server) Start(ctx context.Context) error {
	// 1. pprof 서버 시작 (port 6060)
	pprofMux := http.NewServeMux()
	pprofMux.HandleFunc("/debug/pprof/", pprof.Index)
	pprofMux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	pprofMux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	pprofMux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	pprofMux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	pprofMux.Handle("/debug/pprof/heap", pprof.Handler("heap"))
	pprofMux.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine"))
	pprofMux.Handle("/debug/pprof/threadcreate", pprof.Handler("threadcreate"))
	pprofMux.Handle("/debug/pprof/block", pprof.Handler("block"))
	pprofMux.Handle("/debug/pprof/mutex", pprof.Handler("mutex"))
	pprofMux.Handle("/debug/pprof/allocs", pprof.Handler("allocs"))
	
	server.pprofServer = &http.Server{
		Addr:    ":" + server.pprofPort,
		Handler: pprofMux,
	}
	
	go func() {
		server.logger.Info("pprof 서버 시작", map[string]interface{}{
			"port": server.pprofPort,
			"endpoints": []string{
				"/debug/pprof/",
				"/debug/pprof/heap",
				"/debug/pprof/goroutine",
				"/debug/pprof/profile",
			},
		})
		
		if err := server.pprofServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			server.logger.Error("pprof 서버 오류", err, nil)
		}
	}()
	
	// 2. Prometheus 서버 시작 (port 9090)
	prometheusMux := http.NewServeMux()
	prometheusMux.Handle("/metrics", promhttp.Handler())
	
	server.prometheusServer = &http.Server{
		Addr:    ":" + server.prometheusPort,
		Handler: prometheusMux,
	}
	
	go func() {
		server.logger.Info("Prometheus 서버 시작", map[string]interface{}{
			"port":     server.prometheusPort,
			"endpoint": "/metrics",
		})
		
		if err := server.prometheusServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			server.logger.Error("Prometheus 서버 오류", err, nil)
		}
	}()
	
	server.logger.Info("모니터링 서버 시작 완료", map[string]interface{}{
		"pprof_url":      fmt.Sprintf("http://localhost:%s/debug/pprof/", server.pprofPort),
		"prometheus_url": fmt.Sprintf("http://localhost:%s/metrics", server.prometheusPort),
	})
	
	return nil
}

// Stop은 모니터링 서버를 중지합니다.
func (server *Server) Stop(ctx context.Context) error {
	server.logger.Info("모니터링 서버 중지 시작", nil)
	
	if server.pprofServer != nil {
		if err := server.pprofServer.Shutdown(ctx); err != nil {
			server.logger.Error("pprof 서버 종료 실패", err, nil)
		}
	}
	
	if server.prometheusServer != nil {
		if err := server.prometheusServer.Shutdown(ctx); err != nil {
			server.logger.Error("Prometheus 서버 종료 실패", err, nil)
		}
	}
	
	server.logger.Info("모니터링 서버 중지 완료", nil)
	return nil
}
```

### 파일 19: HTTP Middleware (메트릭 수집)

**파일:** `internal/app/infrastructure/monitoring/middleware.go`

```go
package monitoring

import (
	"net/http"
	"strconv"
	"time"
	
	"fm-go-rpc/internal/app/infrastructure/logger"
)

// responseWriter는 응답 상태 코드를 기록하는 ResponseWriter입니다.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (writer *responseWriter) WriteHeader(statusCode int) {
	writer.statusCode = statusCode
	writer.ResponseWriter.WriteHeader(statusCode)
}

// MetricsMiddleware는 HTTP 요청 메트릭을 수집하는 미들웨어입니다.
func MetricsMiddleware(metrics *Metrics, transactionLogger logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			startTime := time.Now()
			
			// In-flight 증가
			metrics.HttpRequestsInFlight.Inc()
			defer metrics.HttpRequestsInFlight.Dec()
			
			// ResponseWriter 래핑
			wrappedWriter := &responseWriter{
				ResponseWriter: writer,
				statusCode:     http.StatusOK,
			}
			
			// 다음 핸들러 실행
			next.ServeHTTP(wrappedWriter, request)
			
			// 메트릭 기록
			duration := time.Since(startTime)
			metrics.RecordHttpRequest(
				request.Method,
				request.URL.Path,
				wrappedWriter.statusCode,
				duration,
			)
			
			// 트랜잭션 로그 기록
			transactionLogger.Info("HTTP 요청 처리 완료", map[string]interface{}{
				"method":      request.Method,
				"path":        request.URL.Path,
				"status_code": wrappedWriter.statusCode,
				"duration_ms": duration.Milliseconds(),
				"remote_addr": request.RemoteAddr,
				"user_agent":  request.UserAgent(),
			})
		})
	}
}
```

### Bootstrap에 모니터링 추가

**파일:** `internal/app/bootstrap/application.go` (일부 수정)

```go
// Application 구조체에 추가
type Application struct {
	// ... 기존 필드들
	
	// 모니터링
	metrics          *monitoring.Metrics
	monitoringServer *monitoring.Server
	transactionLogger logger.Logger
}

// NewApplication에 추가
func NewApplication() (*Application, error) {
	// ... 기존 코드 ...
	
	// Logger 초기화
	applicationLogger, err := logger.NewLogrusLogger(
		configuration.LogLevel,
		configuration.LogFormat,
		configuration.LogDirectory,
	)
	if err != nil {
		return nil, fmt.Errorf("시스템 Logger 초기화 실패: %w", err)
	}
	
	// 트랜잭션 Logger 초기화 (별도 파일)
	transactionLogger, err := logger.NewTransactionLogger(
		configuration.LogLevel,
		configuration.LogFormat,
		configuration.LogDirectory,
	)
	if err != nil {
		return nil, fmt.Errorf("트랜잭션 Logger 초기화 실패: %w", err)
	}
	
	// 모니터링 초기화
	metrics := monitoring.NewMetrics()
	monitoringServer := monitoring.NewServer(
		configuration.PprofPort,
		configuration.PrometheusPort,
		applicationLogger,
	)
	
	// ... 나머지 초기화 ...
	
	return &Application{
		// ... 기존 필드들
		metrics:           metrics,
		monitoringServer:  monitoringServer,
		transactionLogger: transactionLogger,
	}, nil
}

// Start에 추가
func (app *Application) Start() error {
	// ... 기존 코드 ...
	
	// 모니터링 서버 시작
	if err := app.monitoringServer.Start(ctx); err != nil {
		return fmt.Errorf("모니터링 서버 시작 실패: %w", err)
	}
	
	// ... 나머지 시작 로직 ...
}
```

### Config에 모니터링 설정 추가

**파일:** `internal/app/config/config.go` (일부 수정)

```go
type Config struct {
	// ... 기존 필드들
	
	// 로그 설정
	LogLevel     string
	LogFormat    string
	LogDirectory string  // 추가
	
	// 모니터링 설정
	PprofEnabled      bool
	PprofPort         string
	PrometheusEnabled bool
	PrometheusPort    string
}
```

### 사용 예시

#### 1. pprof 사용 (성능 프로파일링)

```bash
# CPU 프로파일링 (30초)
curl http://localhost:6060/debug/pprof/profile?seconds=30 -o cpu.prof
go tool pprof cpu.prof

# 메모리 프로파일링
curl http://localhost:6060/debug/pprof/heap -o heap.prof
go tool pprof heap.prof

# 고루틴 확인
curl http://localhost:6060/debug/pprof/goroutine

# 웹 UI로 확인
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile

# 함수별 실행 시간 분석
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile?seconds=30
# 웹 UI에서 Graph, Flame Graph, Top 등 확인
```

#### 2. Prometheus 메트릭 확인

```bash
# 전체 메트릭 확인
curl http://localhost:9090/metrics

# 특정 메트릭만 조회
curl http://localhost:9090/metrics | grep deposit_requests_total
curl http://localhost:9090/metrics | grep db_connections
curl http://localhost:9090/metrics | grep worker_pool
```

#### 3. Prometheus 쿼리 예시 (시간별 집계 & 분석)

**시간당 입금/출금 개수:**
```promql
# 최근 1시간 입금 개수 (성공만)
rate(deposit_requests_total{status="success"}[1h]) * 3600

# 최근 1시간 출금 개수 (성공만)
rate(withdraw_requests_total{status="success"}[1h]) * 3600

# 네트워크별 입금 개수 (최근 24시간)
sum by (network) (increase(deposit_requests_total{status="success"}[24h]))

# 네트워크별 출금 개수 (최근 24시간)
sum by (network) (increase(withdraw_requests_total{status="success"}[24h]))
```

**DB 커넥션 모니터링:**
```promql
# 현재 DB 커넥션 개수
db_connections_open

# 현재 Idle 커넥션 개수
db_connections_idle

# 현재 사용 중인 커넥션 개수
db_connections_in_use

# 시간별 커넥션 사용량 변화
rate(db_connections_in_use[5m])

# DB 커넥션 대기 시간 평균
rate(db_connection_wait_duration_seconds_sum[5m]) / rate(db_connection_wait_duration_seconds_count[5m])
```

**Worker Pool 상태 모니터링:**
```promql
# 현재 전체 Worker 수
worker_pool_size

# 현재 작업 중인 Worker 수
worker_pool_active_workers

# 현재 유휴 Worker 수
worker_pool_idle_workers

# Worker 사용률 (%)
(worker_pool_active_workers / worker_pool_size) * 100
```

**실패율 계산:**
```promql
# 입금 실패율 (최근 1시간)
sum(rate(deposit_requests_total{status="failed"}[1h])) / 
sum(rate(deposit_requests_total[1h])) * 100

# 출금 실패율 (최근 1시간)
sum(rate(withdraw_requests_total{status="failed"}[1h])) / 
sum(rate(withdraw_requests_total[1h])) * 100

# 큐 작업 실패율 (재시도 비율)
sum(rate(queue_retry_total[5m])) / 
sum(rate(queue_tasks_total[5m])) * 100

# 전체 작업 실패율
sum(rate(operation_success_total{result="failure"}[1h])) / 
sum(rate(operation_success_total[1h])) * 100
```

**함수별 실행 시간 분석:**
```promql
# Repository 레이어 평균 실행 시간 (operation별)
rate(repository_operation_duration_seconds_sum[5m]) / 
rate(repository_operation_duration_seconds_count[5m])

# Service 레이어 평균 실행 시간
rate(service_operation_duration_seconds_sum[5m]) / 
rate(service_operation_duration_seconds_count[5m])

# Handler 레이어 P95 응답 시간
histogram_quantile(0.95, 
  rate(handler_operation_duration_seconds_bucket[5m])
)

# 가장 느린 Repository 함수 Top 5
topk(5, 
  rate(repository_operation_duration_seconds_sum[5m]) / 
  rate(repository_operation_duration_seconds_count[5m])
)
```

**트랜잭션 처리 시간 분석:**
```promql
# 평균 트랜잭션 처리 시간
rate(transaction_duration_seconds_sum[5m]) / 
rate(transaction_duration_seconds_count[5m])

# P95 트랜잭션 처리 시간
histogram_quantile(0.95, 
  rate(transaction_duration_seconds_bucket[5m])
)

# 네트워크별 트랜잭션 처리 시간 비교
sum by (network) (
  rate(transaction_duration_seconds_sum[5m]) / 
  rate(transaction_duration_seconds_count[5m])
)
```

#### 4. Grafana 대시보드 예시 패널

**Panel 1: 시간당 입출금 현황**
- Query 1: `rate(deposit_requests_total{status="success"}[1h]) * 3600`
- Query 2: `rate(withdraw_requests_total{status="success"}[1h]) * 3600`
- Visualization: Time series
- Legend: {{network}} - Deposit / Withdraw

**Panel 2: DB 커넥션 상태**
- Query 1: `db_connections_open` (Total)
- Query 2: `db_connections_idle` (Idle)
- Query 3: `db_connections_in_use` (In Use)
- Visualization: Time series
- Alert: `db_connections_open > 90` (90% 사용 시 알림)

**Panel 3: Worker Pool 사용률**
- Query: `(worker_pool_active_workers / worker_pool_size) * 100`
- Visualization: Gauge
- Thresholds: <50% Green, 50-80% Yellow, >80% Red

**Panel 4: 실패율 트렌드**
- Query 1: 입금 실패율
- Query 2: 출금 실패율
- Query 3: 큐 작업 실패율
- Visualization: Time series
- Alert: `> 5%` (5% 초과 시 알림)

**Panel 5: 함수 실행 시간 히트맵**
- Query: `histogram_quantile(0.95, rate(repository_operation_duration_seconds_bucket[5m]))`
- Visualization: Heatmap
- Group by: operation

**Panel 6: 시간대별 입출금 금액**
- Query 1: `increase(deposit_amount_total[1h])`
- Query 2: `increase(withdraw_amount_total[1h])`
- Visualization: Bar chart (hourly)
```

#### 5. 코드에서 메트릭 기록하는 방법

**Repository 레이어에서 메트릭 기록:**
```go
func (repo *TaskRepository) InsertTask(ctx context.Context, task *SyncerTask) error {
	startTime := time.Now()
	defer func() {
		duration := time.Since(startTime)
		// Repository 함수 실행 시간 기록
		repo.metrics.RecordRepositoryOperation("TaskRepository", "InsertTask", duration)
	}()
	
	// 실제 DB 작업
	err := repo.db.Exec(...)
	
	// 성공/실패 기록
	repo.metrics.RecordOperationResult("TaskRepository.InsertTask", err == nil)
	
	return err
}
```

**Handler에서 입금 메트릭 기록:**
```go
func (h *WebFacadeHandler) CodePostOnChainTransfer(ctx context.Context, req *pb.CodePostOnChainTransferRequest) (*pb.CodePostOnChainTransferResponse, error) {
	startTime := time.Now()
	defer func() {
		duration := time.Since(startTime)
		h.metrics.RecordHandlerOperation("WebFacade", "CodePostOnChainTransfer", duration)
	}()
	
	// 비즈니스 로직 처리
	err := h.service.ProcessDeposit(ctx, req)
	
	// 입금 메트릭 기록
	if err == nil {
		h.metrics.RecordDeposit(
			req.Network,        // "filecoin" or "ethereum"
			"success",          // status
			parseAmount(req.Amount), // amount (float64)
			req.Currency,       // "FIL" or "ETH"
		)
	} else {
		h.metrics.RecordDeposit(req.Network, "failed", 0, req.Currency)
	}
	
	return response, err
}
```

**Worker Pool에서 상태 업데이트:**
```go
func (service *QueueService) updateWorkerPoolMetrics() {
	// 주기적으로 (예: 10초마다) 실행
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			totalWorkers := len(service.workers)
			activeWorkers := service.countActiveWorkers()
			idleWorkers := totalWorkers - activeWorkers
			
			service.metrics.UpdateWorkerPoolStats(
				totalWorkers,
				activeWorkers,
				idleWorkers,
			)
		case <-service.ctx.Done():
			return
		}
	}
}
```

**DB 커넥션 상태 주기적 업데이트:**
```go
func (app *Application) startDbMetricsCollector(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// DB 커넥션 통계 업데이트
			app.metrics.UpdateDbStats(app.databaseConnection.GetDB())
		case <-ctx.Done():
			return
		}
	}
}
```

#### 6. 알림 설정 (Prometheus Alertmanager)

**알림 규칙 예시 (alerts.yml):**
```yaml
groups:
  - name: fm-go-rpc-alerts
    interval: 30s
    rules:
      # DB 커넥션 부족 알림
      - alert: HighDbConnectionUsage
        expr: (db_connections_in_use / db_connections_open) > 0.9
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "DB 커넥션 사용률이 90% 초과"
          description: "현재 DB 커넥션 사용률: {{ $value }}%"
      
      # 입금 실패율 높음
      - alert: HighDepositFailureRate
        expr: |
          sum(rate(deposit_requests_total{status="failed"}[1h])) / 
          sum(rate(deposit_requests_total[1h])) * 100 > 5
        for: 10m
        labels:
          severity: critical
        annotations:
          summary: "입금 실패율이 5% 초과"
          description: "현재 입금 실패율: {{ $value }}%"
      
      # Worker Pool 과부하
      - alert: WorkerPoolOverload
        expr: (worker_pool_active_workers / worker_pool_size) > 0.9
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Worker Pool 사용률이 90% 초과"
          description: "활성 Worker: {{ $value }}"
      
      # 응답 시간 느림
      - alert: SlowHandlerResponse
        expr: |
          histogram_quantile(0.95, 
            rate(handler_operation_duration_seconds_bucket[5m])
          ) > 5
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Handler P95 응답 시간이 5초 초과"
          description: "현재 P95 응답 시간: {{ $value }}초"
```

### 로그 파일 구조

```
logs/
├── system.log                    # 현재 시스템 로그
├── system-2025-10-27.log        # 날짜별 시스템 로그 (자동 rotation)
├── system-2025-10-26.log.gz     # 압축된 과거 로그
├── transaction.log               # 현재 트랜잭션 로그
├── transaction-2025-10-27.log   # 날짜별 트랜잭션 로그
└── transaction-2025-10-26.log.gz # 압축된 과거 로그
```

---

## 실행 방법

### 1. 디렉토리 생성

```bash
cd /home/dylan/copy-fm-go-rpc

mkdir -p internal/app/config
mkdir -p internal/app/infrastructure/database
mkdir -p internal/app/infrastructure/logger
mkdir -p internal/app/repository
mkdir -p internal/app/service/queue
mkdir -p internal/app/service/blockchain/filecoin
mkdir -p internal/app/service/blockchain/ethereum
mkdir -p internal/app/bootstrap
mkdir -p cmd/server_v2
```

### 2. 파일 작성

위의 파일들을 순서대로 작성합니다.

### 3. 환경변수 설정

```bash
cp .env.example .env
vim .env  # 실제 값으로 수정
```

### 4. 실행

```bash
go run cmd/server_v2/main.go
```

---

## 구현 순서 (단계별)

### Day 1: Config + Database
```bash
# 1. Config
vim internal/app/config/config.go
vim internal/app/config/loader.go

# 2. Database
vim internal/app/infrastructure/database/connection.go

# 3. 테스트
go run -c internal/app/config/...
go run -c internal/app/infrastructure/database/...
```

### Day 2: Logger + Repository
```bash
# 1. Logger
vim internal/app/infrastructure/logger/logger.go
vim internal/app/infrastructure/logger/logrus_logger.go

# 2. Repository
vim internal/app/repository/task_repository.go

# 3. 테스트
go build -c internal/app/infrastructure/logger/...
go build -c internal/app/repository/...
```

### Day 3: Blockchain Services
```bash
# 1. Executor Interface
vim internal/app/service/blockchain/executor.go

# 2. Filecoin
vim internal/app/service/blockchain/filecoin/service.go

# 3. Ethereum
vim internal/app/service/blockchain/ethereum/service.go

# 4. 테스트
go build -c internal/app/service/blockchain/...
```

### Day 4: Queue Service
```bash
# 1. AddressGate
vim internal/app/service/queue/address_gate.go

# 2. Worker
vim internal/app/service/queue/worker.go

# 3. Fetcher
vim internal/app/service/queue/fetcher.go

# 4. Service
vim internal/app/service/queue/service.go

# 5. 테스트
go build -c internal/app/service/queue/...
```

### Day 5: Bootstrap + Main
```bash
# 1. Bootstrap
vim internal/app/bootstrap/app.go

# 2. Main
vim cmd/server_v2/main.go

# 3. 실행
cp .env.example .env
go run cmd/server_v2/main.go
```

---

## 전체 백그라운드 큐 프로세스 실행 흐름 (다시 정리)

### 시나리오: 사용자가 FIL Deposit 요청 (VASP에서 입금)

```
[1] gRPC 요청
    CodePostOnChainTransfer(transferId="tr-abc", txid="bafy...", amount="100")
    
    ↓ Handler에서 처리
    
[2] Handler: 비즈니스 레코드 + Task 생성 (DB Transaction 시작)
    BEGIN TRANSACTION;
    
    // ===== Step 2-1: VASP Deposit Record 업데이트 =====
    UPDATE vasp_deposit_record 
    SET tx_id = "bafy...",
        transfer_status = 'pending',
        updated_at = NOW()
    WHERE transfer_id = "tr-abc";
    
    // ===== Step 2-2: Transaction Record 생성 =====
    // 사용자 트랜잭션 기록 (모든 트랜잭션의 기본 정보)
    INSERT INTO transaction_records_fil_fil (
        user_uuid = "user123",
        tx_uuid = "uuid-12345",
        created_at = NOW(),
        tx_hash = "bafy...",
        type = "deposit",
        amount = 100,
        status = "pending"
    );
    
    // ===== Step 2-3: Deposit Transaction Record 생성 =====
    // 입금 트랜잭션 상세 정보
    INSERT INTO deposit_transaction_record_fil_fil (
        tx_uuid = "uuid-12345",
        created_at = NOW(),
        transfer_id = "tr-abc",
        from_address = "f1vasp...",
        to_address = "f1abc...",
        requested_amount = 100,
        executed_amount = 99.5,    -- 수수료 제외
        company_fee = 0.5,          -- 회사 고정 수수료
        tx_fee = 0,                 -- 온체인 수수료 (나중에 업데이트)
        trade_price = 99500         -- 거래 당시 가격 (KRW)
    );
    
    // ===== Step 2-4: Syncer Task 생성 =====
    // 온체인 트랜잭션 실행을 위한 Task
    INSERT INTO syncer_task (
        tx_uuid = "uuid-12345",
        tx_type = "user_pool_deposit",
        task_status = 0,  -- Ready
        tx_network = "FIL",
        tx_currency = "FIL",
        tx_variables = {
            "transferId": "tr-abc",
            "txUuid": "uuid-12345",
            "fromAddress": "f1abc...",     -- 유저 KMS 지갑
            "toAddress": "f3cold...",      -- 콜드 월렛
            "amount": "99500000000000000000",  -- 실제 전송 금액 (Wei 단위)
            "keyId": "kms-key-123",
            "network": "FIL",
            "currency": "FIL",
            "tradePrice": "99500"
        },
        next_run_at = NOW()
    );
    
    COMMIT;
    [원자성 보장: 
     1. 비즈니스 레코드 (transaction_record, deposit_transaction_record) 저장
     2. Task (syncer_task) 저장
     모두 성공하거나 모두 실패]
    
    ↓ 백그라운드에서 자동으로 처리 시작
    
[3] TaskFetcher (100ms 간격)
    SELECT * FROM syncer_task 
    WHERE task_status = 0 AND next_run_at <= NOW()
    LIMIT 50;
    
    → task를 taskChannel로 전송
    
    ↓
    
[4] Worker-5 (20개 Worker 중 하나)
    taskChannel에서 task 수신
    
    Step 4-1: Preflight
        executor.Preflight(task)
        → TxVariables 검증
        → fromAddress = "f1abc..." 추출
        
    Step 4-2: AddressGate 획득
        addressGate.Acquire("FIL", "f1abc...")
        → 같은 주소의 다른 트랜잭션이 완료될 때까지 대기
        [nonce 충돌 방지]
        
    Step 4-3: Execute
        executor.Execute(task)
        → JustSendMessage() // Message 생성
        → SignMessageFilecoin() // KMS 서명
        → MpoolPush() // 브로드캐스트
        → transactionHash = "bafy2bzaceb..."
        
    Step 4-4: DB 업데이트
        UPDATE syncer_task 
        SET task_status = 2,  -- WaitConfirm
            tx_message = "bafy2bzaceb..."
        WHERE id = task.ID;
        
    Step 4-5: BlockListener에 Watcher 등록
        currentBlockHeight = 1000
        targetBlockHeight = 1000 + 5 = 1005  // confirmBlock
        
        blockListener.RegisterWatcher(1005, func() {
            finalizer.Run(task)
        })
        
    Step 4-6: AddressGate 해제
        addressGate.Release("FIL", "f1abc...")
        [다음 트랜잭션 처리 가능]
    
    ↓ 블록 확정 대기 (약 2.5분, Filecoin 기준)
    
[5] BlockListener (1초 간격 Polling)
    currentBlockHeight = GetChainHeadHeight()
    
    Block 1001... 아직
    Block 1002... 아직
    Block 1003... 아직
    Block 1004... 아직
    Block 1005... 도달!
    
    → Watcher 콜백 실행
    → finalizer.Run(task)
    
    ↓
    
[6] Finalizer: 최종 확정 (DB Transaction 시작)
    BEGIN TRANSACTION;
    
    Step 6-1: Receipt 조회
        receipt ← StateSearchMsg("bafy2bzaceb...")
        actualTxFee ← 0.0001 FIL  // Receipt에서 추출
        
    Step 6-2: Receipt 검증 및 비즈니스 레코드 업데이트
        if receipt.ExitCode == 0:  // 성공
            
            // ===== 비즈니스 레코드 업데이트 =====
            
            // 1. Transaction Record 상태 업데이트
            UPDATE transaction_records_fil_fil
            SET status = 'completed',
                updated_at = NOW()
            WHERE tx_uuid = 'uuid-12345';
            
            // 2. Deposit Transaction Record - 실제 수수료 업데이트
            UPDATE deposit_transaction_record_fil_fil
            SET tx_fee = 0.0001,
                updated_at = NOW()
            WHERE tx_uuid = 'uuid-12345';
            
            // 3. VASP Deposit Record 상태 업데이트
            UPDATE vasp_deposit_record
            SET transfer_status = 'completed',
                updated_at = NOW()
            WHERE transfer_id = 'tr-abc';
            
            // 4. 사용자 Deposit Info 업데이트
            UPDATE deposit_info_fil_fil
            SET status = 'completed',
                confirmed_at = NOW(),
                total_deposit = total_deposit + 99.5
            WHERE user_uuid = 'user123';
            
            // 5. 전체 Deposit Info 업데이트
            UPDATE total_deposit_info
            SET total_amount = total_amount + 99.5,
                updated_at = NOW()
            WHERE network = 'FIL' AND currency = 'FIL';
            
            // ===== Syncer Task 완료 처리 =====
            
            // 6. syncer_task 완료
            UPDATE syncer_task
            SET task_status = 4,  -- Done
                updated_at = NOW()
            WHERE id = task.ID;
            
        else:  // 실패
            
            // ===== 실패 처리 =====
            
            // 1. Transaction Record 실패 처리
            UPDATE transaction_records_fil_fil
            SET status = 'failed',
                updated_at = NOW()
            WHERE tx_uuid = 'uuid-12345';
            
            // 2. VASP Deposit Record 실패 처리
            UPDATE vasp_deposit_record
            SET transfer_status = 'failed',
                updated_at = NOW()
            WHERE transfer_id = 'tr-abc';
            
            // 3. syncer_task 실패 처리
            UPDATE syncer_task
            SET task_status = -1,  -- Failed
                updated_at = NOW()
            WHERE id = task.ID;
    
    COMMIT;
    [원자성 보장: 
     1. 비즈니스 레코드 업데이트
     2. syncer_task 상태 업데이트
     모두 성공하거나 모두 롤백]
    
[7] 완료!
    사용자 잔액 업데이트 완료
    트랜잭션 기록 저장 완료
    비즈니스 레코드 모두 업데이트됨
```

---

### 시나리오 2: 사용자 출금 요청 (Withdraw)

출금은 입금과 달리 Multisig 승인 과정이 필요합니다.

```
[1] gRPC 요청
    PostUserWithdrawRequest(
        userUuid="user123",
        network="FIL",
        amount="50",
        toWalletAddress="f1external...",
        vaspName="Upbit"
    )
    
    ↓ Handler에서 처리
    
[2] Handler: 비즈니스 레코드 생성 (승인 대기 상태)
    BEGIN TRANSACTION;
    
    // ===== Step 2-1: Transaction Record 생성 =====
    INSERT INTO transaction_records_fil_fil (
        user_uuid = "user123",
        tx_uuid = "uuid-67890",
        created_at = NOW(),
        tx_hash = "",               -- 아직 없음
        type = "withdraw",
        amount = 50,
        status = "verified"         -- 출금 요청 검증됨
    );
    
    // ===== Step 2-2: Withdraw Transaction Record 생성 =====
    INSERT INTO withdraw_transaction_record_fil_fil (
        tx_uuid = "uuid-67890",
        created_at = NOW(),
        transfer_id = "tr-xyz",
        from_address = "f3hot...",  -- 핫 월렛
        to_address = "f1external...",
        requested_amount = 50,
        executed_amount = 49.5,     -- 수수료 제외
        company_fee = 0.5,
        tx_fee = 0,
        trade_price = 49500,
        high_value_reason = ""
    );
    
    // ===== Step 2-3: Msig Transaction Queue 생성 =====
    // Multisig Admin 주소들의 승인 과정을 추적하는 큐
    // 1차, 2차 승인자가 누구인지, 언제 승인했는지 기록
    INSERT INTO msig_transaction_queue (
        user_uuid = "user123",
        tx_uuid = "uuid-67890",
        transfer_id = "tr-xyz",
        created_at = NOW(),
        network = "FIL",
        currency = "FIL",
        tx_id = "",
        tx_type = "withdraw",
        opposite_vasp = "Upbit",
        from_address = "f3hot...",
        to_address = "f1external...",
        requested_amount = 49.5,
        trade_price = 49500,
        approval_status = "verified",        -- 검증 완료, 승인 대기
        first_approver_address = NULL,       -- 1차 승인자 (아직 없음)
        second_approver_address = NULL,      -- 2차 승인자 (아직 없음)
        first_approved_at = NULL,
        second_approved_at = NULL,
        high_value_withdrawal_reason = ""
    );
    
    COMMIT;
    [원자성 보장: 출금 요청 레코드 저장]
    
    ↓ Admin이 승인할 때까지 대기
    
[3] Admin 승인 프로세스 (1차, 2차 승인)
    
    // ===== Admin 페이지에서 승인 대기 목록 조회 =====
    // msig_transaction_queue를 조회하여 승인 필요한 트랜잭션 표시
    SELECT * FROM msig_transaction_queue 
    WHERE approval_status = 'verified'  -- 승인 대기
    ORDER BY created_at DESC;
    
    ↓
    
    // ===== 1차 승인자가 승인 =====
    UPDATE msig_transaction_queue
    SET approval_status = 'approved_first',
        first_approver_address = 'f3admin1...',  -- 1차 승인자 기록
        first_approved_at = NOW()
    WHERE tx_uuid = 'uuid-67890';
    
    ↓
    
    // ===== Admin 페이지에서 1차 승인 완료 목록 조회 =====
    SELECT * FROM msig_transaction_queue 
    WHERE approval_status = 'approved_first'  -- 2차 승인 대기
    ORDER BY created_at DESC;
    
    ↓
    
    // ===== 2차 승인자가 승인 → syncer_task 생성 =====
    BEGIN TRANSACTION;
    
    // 2차 승인 기록
    UPDATE msig_transaction_queue
    SET approval_status = 'approved_second',
        second_approver_address = 'f3admin2...',  -- 2차 승인자 기록
        second_approved_at = NOW()
    WHERE tx_uuid = 'uuid-67890';
    
    // CODE VASP에 PreliminaryTransfer 요청
    // RequestPreliminaryTransfer(transferId, ...)
    
    // ===== syncer_task 생성 =====
    // 이제 온체인 트랜잭션 실행 준비 완료
    INSERT INTO syncer_task (
        tx_uuid = "uuid-67890",
        tx_type = "lp_approve_withdraw",
        task_status = 0,  -- Ready
        tx_network = "FIL",
        tx_currency = "FIL",
        tx_variables = {
            "transferId": "tr-xyz",
            "txUuid": "uuid-67890",
            "fromAddress": "f3hot...",
            "toAddress": "f1external...",
            "amount": "49500000000000000000",
            "proposerId": "f3admin1...",    -- Multisig Proposer
            "approverId": "f3admin2...",    -- Multisig Approver
            "keyId": "kms-key-456"
        },
        next_run_at = NOW()
    );
    
    COMMIT;
    [원자성 보장: 
     1. msig_transaction_queue에 2차 승인 기록
     2. syncer_task 생성
     모두 성공하거나 모두 실패]
    
    ↓ 백그라운드에서 처리 시작
    
[4] Worker가 Task 처리 (입금과 동일한 프로세스)
    - Preflight
    - AddressGate
    - Execute (Multisig Propose → Approve)
    - 상태 업데이트 (WaitConfirm)
    - BlockListener 등록
    
[5] Finalizer: 최종 확정
    BEGIN TRANSACTION;
    
    if receipt.ExitCode == 0:  // 성공
        
        // 1. Transaction Record 완료
        UPDATE transaction_records_fil_fil
        SET status = 'completed',
            tx_hash = 'bafy...',
            updated_at = NOW()
        WHERE tx_uuid = 'uuid-67890';
        
        // 2. Withdraw Transaction Record 수수료 업데이트
        UPDATE withdraw_transaction_record_fil_fil
        SET tx_fee = 0.0002,
            updated_at = NOW()
        WHERE tx_uuid = 'uuid-67890';
        
        // 3. Msig Transaction Queue 완료
        UPDATE msig_transaction_queue
        SET tx_id = 'bafy...',
            approval_status = 'completed',
            updated_at = NOW()
        WHERE tx_uuid = 'uuid-67890';
        
        // 4. 사용자 Withdraw Info 업데이트
        UPDATE withdraw_info_fil_fil
        SET status = 'completed',
            confirmed_at = NOW(),
            total_withdraw = total_withdraw + 49.5
        WHERE user_uuid = 'user123';
        
        // 5. CODE VASP에 OnChainTransfer 알림
        // RequestOnChainTransfer(transferId, txHash)
        
        // 6. syncer_task 완료
        UPDATE syncer_task
        SET task_status = 4
        WHERE id = task.ID;
        
    COMMIT;
    
[6] 완료!
    출금 완료
    외부 VASP에 전송됨
```

### DB 테이블 관계도 및 역할

```
[사용자/VASP 요청]
    ↓
┌─────────────────────────────────────────────────────────┐
│ 비즈니스 레코드 (사용자 관점의 트랜잭션 정보)              │
├─────────────────────────────────────────────────────────┤
│ transaction_records              # 모든 트랜잭션 기본 정보│
│   ├─ deposit_transaction_record  # 입금 상세             │
│   └─ withdraw_transaction_record # 출금 상세             │
└─────────────────────────────────────────────────────────┘
    ↓
┌─────────────────────────────────────────────────────────┐
│ 승인 관리 (Admin이 빠르게 조회하고 승인 처리)             │
├─────────────────────────────────────────────────────────┤
│ msig_transaction_queue           # Multisig 승인 추적   │
│   - approval_status: verified → approved_first          │
│                    → approved_second → completed        │
│   - first_approver_address: Admin1 주소                 │
│   - second_approver_address: Admin2 주소                │
│   - first_approved_at, second_approved_at               │
│                                                          │
│ 목적: Admin 페이지에서 빠른 조회 및 승인 과정 추적       │
└─────────────────────────────────────────────────────────┘
    ↓ (Admin 2차 승인 완료 후)
┌─────────────────────────────────────────────────────────┐
│ 온체인 실행 관리 (시스템 내부 관리용)                     │
├─────────────────────────────────────────────────────────┤
│ syncer_task                      # 온체인 실행 Task     │
│   - task_status: Ready → Pending → WaitConfirm          │
│                → Watching → Done / Failed               │
│   - tx_variables: 온체인 실행에 필요한 모든 파라미터     │
│   - tx_message: 실행된 트랜잭션 해시                     │
│                                                          │
│ 목적: 온체인 트랜잭션 생명주기 관리 (Worker가 처리)      │
└─────────────────────────────────────────────────────────┘
    ↓ (블록 확정 후)
┌─────────────────────────────────────────────────────────┐
│ 집계 정보 (잔액 및 통계)                                 │
├─────────────────────────────────────────────────────────┤
│ deposit_info / withdraw_info     # 사용자별 입출금 집계  │
│ total_deposit_info               # 전체 입출금 집계      │
└─────────────────────────────────────────────────────────┘

핵심 포인트:
1. transaction_records: 사용자가 볼 수 있는 트랜잭션 내역
2. msig_transaction_queue: Admin이 승인 관리하는 큐
   → SELECT WHERE approval_status='verified' (1차 승인 대기)
   → SELECT WHERE approval_status='approved_first' (2차 승인 대기)
3. syncer_task: 시스템이 온체인 실행 관리하는 큐
   → Worker가 처리, 사용자는 볼 수 없음
```

### 핵심 원칙

1. **두 번의 원자성 보장**
   - **Task 생성 시**: 
     - 비즈니스 레코드 (transaction_record, deposit/withdraw_transaction_record) INSERT
     - syncer_task INSERT
     - 모두 한 DB Transaction 안에서 처리
   
   - **Task 완료 시**: 
     - 비즈니스 레코드 UPDATE (status, tx_fee 등)
     - syncer_task UPDATE (task_status = Done)
     - 집계 테이블 UPDATE (deposit_info, total_deposit_info)
     - 모두 한 DB Transaction 안에서 처리

2. **온체인과 오프체인 분리**
   - **Handler**: 
     - 비즈니스 레코드 + Task 생성
     - 빠른 응답 (온체인 대기 없음)
   
   - **Worker**: 
     - 온체인 트랜잭션 실행
     - AddressGate로 직렬화
   
   - **Finalizer**: 
     - 블록 확정 후 Receipt 조회
     - 비즈니스 레코드 최종 업데이트
     - 사용자 잔액/집계 업데이트

3. **비즈니스 레코드와 Task 분리**
   - **transaction_records**: 사용자 관점의 트랜잭션 기록
     - 사용자 API에서 조회 가능
     - 입출금 내역 표시
   
   - **deposit/withdraw_transaction_record**: 트랜잭션 상세 정보
     - 수수료, 거래 가격, VASP 정보 등
   
   - **msig_transaction_queue**: Multisig Admin 승인 추적
     - Admin 페이지에서 빠른 조회
     - 1차, 2차 승인자 기록
     - 승인 상태별로 필터링 가능
   
   - **syncer_task**: 온체인 실행 Task (내부 관리용)
     - Worker가 처리
     - 사용자는 직접 볼 수 없음
   
   → 각 테이블이 명확한 역할을 가지고 분리됨

4. **주소별 직렬화**
   - AddressGate로 같은 주소는 순차 처리
   - nonce 충돌 절대 방지
   - 다른 주소는 병렬 처리

5. **상태 추적 (테이블별로 다른 상태)**
   - **syncer_task**: 
     - Ready → Pending → WaitConfirm → Watching → Done / Failed
     - 온체인 실행 생명주기
   
   - **transaction_record**: 
     - pending → completed / failed
     - 사용자가 보는 트랜잭션 상태
   
   - **msig_transaction_queue**: 
     - verified → approved_first → approved_second → completed / rejected
     - Admin 승인 진행 상태
     - Admin 페이지에서 각 상태별로 조회:
       - `WHERE approval_status='verified'` (1차 승인 대기)
       - `WHERE approval_status='approved_first'` (2차 승인 대기)
       - `WHERE approval_status='approved_second'` (온체인 실행 중)
       - `WHERE approval_status='completed'` (완료)
   
   - 각 단계에서 실패 시 Failed/rejected로 전환
   - 재시도 가능

---

## 다음 단계

1. **Handler 추가** (gRPC 요청 처리)
2. **gRPC Server 추가** (실제 서버 구동)
3. **Cron Service 추가** (정기 작업)
4. **테스트 코드 작성**
5. **기존 시스템과 병렬 실행**

---

## 핵심 포인트

### 변수명 규칙
- `cfg` → `configuration` ✅
- `log` → `logger` ✅
- `svc` → `service` ✅
- `repo` → `repository` ✅
- `ctx` → `context` (예외: context는 관례상 ctx 사용 가능)
- `wg` → `waitGroup` ✅
- `db` → `database` ✅

### 직관성
- 각 파일은 한 가지 책임만 가짐
- 함수명이 명확함 (무엇을 하는지 바로 알 수 있음)
- 주석이 한글로 상세하게 작성됨
- 단계별로 구현 가능

### 테스트 가능성
- 모든 의존성이 주입됨
- 인터페이스 사용으로 Mock 가능
- 전역변수 없음

---

## 구현 체크리스트 (새로운 세션에서 순서대로 실행)

### Phase 1: 기본 인프라 구조 (Step 1-3)

- [ ] **1.** 새로운 프로젝트 디렉토리 생성 (기존 코드와 분리)
  ```bash
  # 현재 디렉토리에서 새 프로젝트 디렉토리 생성
  cd /home/dylan
  mkdir new-fm-go-rpc
  cd new-fm-go-rpc
  
  # Go 모듈 초기화
  go mod init new-fm-go-rpc
  
  # 디렉토리 구조 생성
  mkdir -p internal/app/config
  mkdir -p internal/app/infrastructure/database
  mkdir -p internal/app/infrastructure/logger
  mkdir -p internal/app/infrastructure/monitoring
  mkdir -p internal/app/infrastructure/kms
  mkdir -p internal/app/infrastructure/codevasp
  mkdir -p internal/app/infrastructure/filecoin_rpc
  mkdir -p internal/app/repository
  mkdir -p internal/app/service/queue
  mkdir -p internal/app/service/blockchain/filecoin
  mkdir -p internal/app/service/blockchain/ethereum
  mkdir -p internal/app/server/handler
  mkdir -p internal/app/bootstrap
  mkdir -p proto/google/api
  mkdir -p pkg
  mkdir -p cmd/server_v2
  mkdir -p logs
  
  # 확인
  tree -L 4 -d
  ```

- [ ] **2.** Config 구조체 작성 (`internal/app/config/config.go`)
  - Config struct 정의 (Database, gRPC/HTTP ports, Queue, Blockchain, Log, Monitoring 설정)

- [ ] **3.** Config Loader 작성 (`internal/app/config/loader.go`)
  - LoadFromEnvironment() 함수
  - getEnvironmentVariable/Int/Duration/Bool 헬퍼 함수

- [ ] **4.** Database Connection 작성 (`internal/app/infrastructure/database/connection.go`)
  - NewConnection, GetDB, Close, CheckHealth, BeginTransaction 메서드

- [ ] **5.** Logger 인터페이스 작성 (`internal/app/infrastructure/logger/logger.go`)
  - Logger interface 정의 (Debug, Info, Warn, Error, WithPrefix)

- [ ] **6.** Logger 구현 with Lumberjack (`internal/app/infrastructure/logger/logrus_logger.go`)
  - NewLogrusLogger, NewTransactionLogger 구현
  - 날짜별 rotation 설정 (MaxSize: 100MB, MaxBackups: 30, MaxAge: 30일)
  - 시스템 로그 / 트랜잭션 로그 분리

- [ ] **7.** Monitoring Metrics 작성 (`internal/app/infrastructure/monitoring/metrics.go`)
  - Metrics struct (HTTP, gRPC, Transaction, Queue, Blockchain, DB, KMS, CodeVASP)
  - NewMetrics, UpdateDbStats, RecordXXX 메서드

- [ ] **8.** Monitoring Server 작성 (`internal/app/infrastructure/monitoring/server.go`)
  - pprof 서버 (port 6060)
  - Prometheus 서버 (port 9090)
  - Start/Stop 메서드

- [ ] **9.** Monitoring Middleware 작성 (`internal/app/infrastructure/monitoring/middleware.go`)
  - MetricsMiddleware 구현
  - HTTP 요청 메트릭 수집 및 트랜잭션 로그 기록

### Phase 2: Repository Layer (Step 4)

- [ ] **10.** Repository 모델 정의 (`internal/app/repository/models.go`)
  - SyncerTask, TransactionRecord, DepositTransactionRecord
  - WithdrawTransactionRecord, MsigTransactionQueue struct 정의

- [ ] **11.** TaskRepository 구현 Part 1 (`internal/app/repository/task_repository.go`)
  - NewTaskRepository, InsertTask, GetReadyTasks, UpdateTaskStatus

- [ ] **12.** TaskRepository 구현 Part 2
  - GetTaskByUuid, UpdateTaskStage, IncrementRetryCount
  - DB 트랜잭션 처리

- [ ] **13.** TransactionRecordRepository (`internal/app/repository/transaction_record_repository.go`)
  - Insert, Update, GetByTxHash 메서드

- [ ] **14.** DepositTransactionRepository (`internal/app/repository/deposit_transaction_repository.go`)
  - Insert, Update, GetByTransferId 메서드

- [ ] **15.** WithdrawTransactionRepository (`internal/app/repository/withdraw_transaction_repository.go`)
  - Insert, Update, GetByWithdrawId 메서드

- [ ] **16.** MsigTransactionQueueRepository (`internal/app/repository/msig_transaction_queue_repository.go`)
  - Insert, Update, GetPendingByMsigAddress 메서드

### Phase 3: External Services (Step 5)

- [ ] **17.** KMS Client - User (`internal/app/infrastructure/kms/kms_client.go`)
  - NewUserKmsClient
  - SignFilecoinMessage, SignEthereumTransaction, GetPublicKey

- [ ] **18.** KMS Client - Admin (동일 파일)
  - NewAdminKmsClient (Multisig 트랜잭션 서명용)

- [ ] **19.** CodeVASP Client Part 1 (`internal/app/infrastructure/codevasp/codevasp_client.go`)
  - NewClient
  - PostAddressVerificationRequest, GetAddressVerificationResponse

- [ ] **20.** CodeVASP Client Part 2 (동일 파일)
  - PostPreliminaryTransfer, GetPreliminaryTransferResponse
  - PostOnChainTransfer, GetOnChainTransferResponse

- [ ] **21.** Filecoin RPC Client (`internal/app/infrastructure/filecoin_rpc/filecoin_rpc_client.go`)
  - NewClient
  - MpoolPushMessage, StateWaitMsg, ChainHead, ChainGetMessage

### Phase 4: Proto/gRPC 정의 (Step 6)

- [ ] **22.** Proto - WebFacade (`proto/web_facade.proto`)
  - WebFacadeService 정의
  - CodePostOnChainTransfer, PostUserWithdrawRequest
  - GetUserTransactions, GetUserBalance, GetUserDepositWithdrawHistory
  - HTTP annotation 추가

- [ ] **23.** Proto - CodeVasp (`proto/code_vasp.proto`)
  - CodeVaspService 정의
  - PostAddressVerification, PostPreliminaryTransfer, PostOnChainTransfer
  - HTTP annotation 추가

- [ ] **24.** Proto - Admin (`proto/admin.proto`)
  - AdminService 정의
  - GetPendingMultisigTransactions, ApproveMultisigTransaction
  - RejectMultisigTransaction, GetSystemMetrics
  - HTTP annotation 추가

- [ ] **25.** Proto - Filecoin (`proto/filecoin.proto`)
  - FilecoinService 정의 (내부 서비스용)
  - SendMessage, GetTransactionStatus, GetBlockHeight

- [ ] **26.** Proto - Ethereum (`proto/ethereum.proto`)
  - EthereumService 정의 (내부 서비스용)
  - SendTransaction, GetTransactionReceipt, GetBlockNumber, SendERC20Token

- [ ] **27.** Google API Proto 다운로드
  ```bash
  mkdir -p proto/google/api
  curl -o proto/google/api/annotations.proto https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto
  curl -o proto/google/api/http.proto https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto
  ```

- [ ] **28.** Proto 컴파일
  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
  
  protoc -I . -I proto \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    proto/*.proto
  ```

### Phase 5: gRPC Server & HTTP Gateway (Step 7)

- [ ] **29.** WebFacade Handler (`internal/app/server/handler/web_facade_handler.go`)
  - CodePostOnChainTransfer, PostUserWithdrawRequest 구현
  - Repository 의존성 주입

- [ ] **30.** CodeVasp Handler (`internal/app/server/handler/code_vasp_handler.go`)
  - PostAddressVerification, PostPreliminaryTransfer, PostOnChainTransfer 구현

- [ ] **31.** Admin Handler (`internal/app/server/handler/admin_handler.go`)
  - GetPendingMultisigTransactions, ApproveMultisigTransaction
  - RejectMultisigTransaction 구현

- [ ] **32.** gRPC Server (`internal/app/server/grpc_server.go`)
  - NewGrpcServer, Start, Stop 메서드
  - 모든 Handler 등록 (port 6001)

- [ ] **33.** HTTP Server - 사용자 API (`internal/app/server/http_server.go`)
  - gRPC-Gateway 사용
  - WebFacadeService, AdminService 등록 (port 6000)
  - CORS 및 로깅 미들웨어

- [ ] **34.** HTTP Server - CodeVASP (`internal/app/server/codevasp_http_server.go`)
  - gRPC-Gateway 사용
  - CodeVaspService만 등록 (port 7000)

### Phase 6: Queue System (Step 8)

- [ ] **35.** AddressGate (`internal/app/service/queue/address_gate.go`)
  - NewAddressGate, Acquire, Release 메서드
  - (network, fromAddress) 별 mutex 관리

- [ ] **36.** Task Router Interface (`internal/app/service/queue/router.go`)
  - Router interface 정의
  - Preflight, Executor, Finalizer 컴포넌트 인터페이스 정의

- [ ] **37.** Filecoin Preflight (`internal/app/service/blockchain/filecoin/preflight.go`)
  - ValidateTransaction 메서드
  - 온체인 트랜잭션 실행 가능 여부 검증

- [ ] **38.** Filecoin Executor (`internal/app/service/blockchain/filecoin/executor.go`)
  - ExecuteTransaction 메서드
  - MpoolPushMessage 호출, TxHash 및 ConfirmBlock 기록

- [ ] **39.** Filecoin Finalizer (`internal/app/service/blockchain/filecoin/finalizer.go`)
  - FinalizeTransaction 메서드
  - StateWaitMsg로 Receipt 조회, DB 최종 업데이트

- [ ] **40.** Ethereum Preflight (`internal/app/service/blockchain/ethereum/preflight.go`)
  - ValidateTransaction 메서드
  - nonce, gas, balance 검증

- [ ] **41.** Ethereum Executor (`internal/app/service/blockchain/ethereum/executor.go`)
  - ExecuteTransaction 메서드
  - eth_sendRawTransaction 호출

- [ ] **42.** Ethereum Finalizer (`internal/app/service/blockchain/ethereum/finalizer.go`)
  - FinalizeTransaction 메서드
  - eth_getTransactionReceipt 조회, DB 업데이트

- [ ] **43.** Task Router 구현 (`internal/app/service/queue/router_impl.go`)
  - Route 메서드 구현
  - network/command별로 적절한 Preflight/Executor/Finalizer 선택

- [ ] **44.** Queue Worker (`internal/app/service/queue/worker.go`)
  - NewWorker, Start, Stop, processTask 메서드
  - AddressGate 사용, Router 호출, 메트릭 기록

- [ ] **45.** Queue Fetcher (`internal/app/service/queue/fetcher.go`)
  - NewFetcher, Start, Stop, fetchTasks 메서드
  - TaskRepository.GetReadyTasks 호출, Worker에게 분배

- [ ] **46.** Queue Service 통합 (`internal/app/service/queue/service.go`)
  - NewService, Start, Stop 메서드
  - Fetcher 및 Worker pool 관리

### Phase 7: BlockListener (Step 9)

- [ ] **47.** Filecoin BlockListener (`internal/app/service/blockchain/filecoin/block_listener.go`)
  - NewBlockListener, Start, Stop, pollBlocks 메서드
  - ChainHead 주기적 호출

- [ ] **48.** Ethereum BlockListener (`internal/app/service/blockchain/ethereum/block_listener.go`)
  - NewBlockListener, Start, Stop, subscribeNewHeads 메서드
  - WebSocket 사용

- [ ] **49.** BlockListener Service 통합
  - 각 BlockListener에서 확정 블록 도달 시 Finalizer 호출
  - TaskRepository 상태 업데이트

### Phase 8: Application Bootstrap (Step 10)

- [ ] **50.** Application 구조체 정의 (`internal/app/bootstrap/application.go`)
  - Application struct 정의
  - config, logger, transactionLogger, db, repositories, services, servers, metrics, monitoringServer 포함

- [ ] **51.** NewApplication Part 1 (동일 파일)
  - Config 로드, Logger 초기화 (시스템/트랜잭션)
  - Database 연결, Monitoring 초기화

- [ ] **52.** NewApplication Part 2 (동일 파일)
  - Repository 생성 (Task, TransactionRecord, Deposit, Withdraw, MsigQueue)
  - External Services 생성 (KMS, CodeVASP, Filecoin RPC)

- [ ] **53.** NewApplication Part 3 (동일 파일)
  - Blockchain Services 생성 (Filecoin/Ethereum Preflight/Executor/Finalizer)
  - Queue Service 생성, BlockListener 생성

- [ ] **54.** Application Start (동일 파일)
  - 서버 시작 순서:
    1. gRPC Server (6001)
    2. HTTP Server (6000)
    3. CodeVASP HTTP Server (7000)
    4. Monitoring Server (6060, 9090)
    5. Queue Service
    6. BlockListener

- [ ] **55.** Application Stop (동일 파일)
  - Graceful Shutdown 순서:
    1. BlockListener
    2. Queue Service
    3. Monitoring Server
    4. HTTP/gRPC Servers
    5. Database

### Phase 9: Main Entry Point (Step 11)

- [ ] **56.** Main 함수 작성 (`cmd/server_v2/main.go`)
  - main 함수 구현
  - bootstrap.NewApplication 호출, Start 실행

- [ ] **57.** Signal Handling 추가 (동일 파일)
  - os.Signal 처리
  - SIGINT/SIGTERM 받으면 app.Stop() 호출
  - 로깅 추가

### Phase 10: 환경설정 & 의존성 (Step 12)

- [ ] **58.** 환경변수 파일 작성 (`.env.example`)
  - 모든 설정 변수 포함:
    - Database (HOST, PORT, NAME, USER, PASSWORD, MAX_CONNECTIONS)
    - Servers (GRPC_PORT=6001, HTTP_PORT=6000, CODEVASP_HTTP_PORT=7000)
    - Queue (WORKER_COUNT, FETCH_BATCH_SIZE, FETCH_INTERVAL, MAX_RETRY)
    - Blockchain (FILECOIN_RPC_URL, ETHEREUM_RPC_URL, CONFIRM_BLOCK)
    - Log (LEVEL, FORMAT, DIRECTORY)
    - Monitoring (PPROF_ENABLED, PPROF_PORT, PROMETHEUS_ENABLED, PROMETHEUS_PORT)

- [ ] **59.** Go 의존성 설치
  ```bash
  go get github.com/sirupsen/logrus
  go get gopkg.in/natefinch/lumberjack.v2
  go get github.com/prometheus/client_golang/prometheus
  go get github.com/prometheus/client_golang/prometheus/promauto
  go get github.com/prometheus/client_golang/prometheus/promhttp
  go get google.golang.org/grpc
  go get github.com/grpc-ecosystem/grpc-gateway/v2/runtime
  go get google.golang.org/genproto/googleapis/api/annotations
  go get github.com/go-sql-driver/mysql
  go get github.com/aws/aws-sdk-go/aws
  go get github.com/aws/aws-sdk-go/service/kms
  ```

### Phase 11: 테스트 & 실행 (Step 13)

- [ ] **60.** 컴파일 테스트
  ```bash
  go build cmd/server_v2/main.go
  # 컴파일 에러 수정
  ```

- [ ] **61.** 로컬 환경 설정
  ```bash
  cp .env.example .env
  vim .env  # 실제 값으로 수정
  mkdir -p logs
  ```

- [ ] **62.** 서버 실행 테스트
  ```bash
  go run cmd/server_v2/main.go
  # 로그 확인
  # 각 포트 리스닝 확인 (6000, 6001, 7000, 6060, 9090)
  ```

- [ ] **63.** Health Check 테스트
  ```bash
  # pprof
  curl http://localhost:6060/debug/pprof/
  
  # Prometheus
  curl http://localhost:9090/metrics
  
  # gRPC (grpcurl 필요)
  grpcurl -plaintext localhost:6001 list
  
  # HTTP REST
  curl http://localhost:6000/
  curl http://localhost:7000/
  ```

- [ ] **64.** 단위 테스트 작성
  - Repository 레이어 테스트
  - Service 레이어 테스트
  - Mock 사용

- [ ] **65.** 통합 테스트
  - 입금 시나리오 End-to-End 테스트
  - 출금 시나리오 End-to-End 테스트
  - 로그 파일 확인 (logs/system-YYYY-MM-DD.log, logs/transaction-YYYY-MM-DD.log)
  - 메트릭 확인 (http://localhost:9090/metrics)

---

## 시작하기

새로운 세션에서 이 체크리스트를 순서대로 따라하면, 전역변수 없는 클린한 서버 애플리케이션을 구현할 수 있습니다.

### 기존 코드는 그대로 두고 새로 시작

**중요:** `copy-fm-go-rpc`는 백업으로 두고, 완전히 새로운 디렉토리에서 작업합니다.

**첫 번째 명령:**
```bash
# 1. 새 프로젝트 디렉토리 생성
cd /home/dylan
mkdir new-fm-go-rpc
cd new-fm-go-rpc

# 2. Go 모듈 초기화
go mod init new-fm-go-rpc

# 3. 전체 디렉토리 구조 생성
mkdir -p internal/app/config
mkdir -p internal/app/infrastructure/{database,logger,monitoring,kms,codevasp,filecoin_rpc}
mkdir -p internal/app/repository
mkdir -p internal/app/service/queue
mkdir -p internal/app/service/blockchain/{filecoin,ethereum}
mkdir -p internal/app/server/handler
mkdir -p internal/app/bootstrap
mkdir -p proto/google/api
mkdir -p pkg
mkdir -p cmd/server_v2
mkdir -p logs

# 4. 구조 확인
tree -L 4 -d

# 5. 이 가이드 문서를 new-fm-go-rpc/docs/ 디렉토리에 복사
mkdir -p docs
cp /home/dylan/copy-fm-go-rpc/docs/complete-server-refactoring-guide.md docs/
```

**디렉토리 구조:**
```
/home/dylan/
├── copy-fm-go-rpc/          # 기존 코드 (백업, 건드리지 않음)
│   ├── internal/
│   ├── server/
│   └── ...
│
└── new-fm-go-rpc/           # 새로운 클린 코드 (여기서 작업)
    ├── internal/
    │   └── app/
    │       ├── config/
    │       ├── infrastructure/
    │       ├── repository/
    │       ├── service/
    │       ├── server/
    │       └── bootstrap/
    ├── proto/
    ├── pkg/
    ├── cmd/
    ├── logs/
    ├── docs/
    ├── go.mod
    └── .env
```

**문서 참조:** 각 단계의 상세 구현은 위의 Step 1~10 섹션을 참조하세요.

**작업 순서:**
1. ✅ 새 디렉토리 생성 및 구조 설정
2. 📝 Phase 1~11의 체크리스트를 순서대로 진행
3. 🧪 단계별로 컴파일 및 테스트
4. 🚀 완성 후 기존 시스템과 비교/교체
