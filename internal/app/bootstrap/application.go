package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/codevasp"
	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/kms"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/infrastructure/monitoring"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/internal/app/server"
	"new-fm-go-rpc/internal/app/server/handler"
	"new-fm-go-rpc/internal/app/service/admin"
	"new-fm-go-rpc/internal/app/service/blockchain"
	"new-fm-go-rpc/internal/app/service/blockchain/ethereum"
	"new-fm-go-rpc/internal/app/service/blockchain/filecoin"
	"new-fm-go-rpc/internal/app/service/blockchain/interfaces"
	codevasp_service "new-fm-go-rpc/internal/app/service/codevasp"
	"new-fm-go-rpc/internal/app/service/java_backend"
	wallet_kms "new-fm-go-rpc/internal/app/service/kms"
	"new-fm-go-rpc/internal/app/service/multisig"
	"new-fm-go-rpc/internal/app/service/queue"
	"new-fm-go-rpc/internal/app/service/vasp"
)

// SimpleMonitorLogger는 모니터링 전용 간단한 로거입니다.
type SimpleMonitorLogger struct {
	file *os.File
}

// Debug는 디버그 로그를 기록합니다.
func (l *SimpleMonitorLogger) Debug(message string, fields map[string]interface{}) {
	// 모니터링에서는 디버그 로그를 사용하지 않음
}

// Info는 모니터링 정보를 로그 파일에 기록합니다.
func (l *SimpleMonitorLogger) Info(message string, fields map[string]interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")

	// 시간을 맨 앞에 표시하는 형식으로 출력
	if fields != nil && len(fields) > 0 {
		var fieldStrs []string
		for key, value := range fields {
			fieldStrs = append(fieldStrs, fmt.Sprintf("%s=%v", key, value))
		}
		logLine := fmt.Sprintf("%s INFO %s %s\n", timestamp, message, strings.Join(fieldStrs, " "))
		l.file.WriteString(logLine)
	} else {
		logLine := fmt.Sprintf("%s INFO %s\n", timestamp, message)
		l.file.WriteString(logLine)
	}
	l.file.Sync()
}

// Warn은 경고 로그를 기록합니다.
func (l *SimpleMonitorLogger) Warn(message string, fields map[string]interface{}) {
	l.Info(fmt.Sprintf("WARN: %s", message), fields)
}

// Error는 에러 로그를 기록합니다.
func (l *SimpleMonitorLogger) Error(message string, err error, fields map[string]interface{}) {
	l.Info(fmt.Sprintf("ERROR: %s - %v", message, err), fields)
}

// Fatal은 치명적 에러 로그를 기록합니다.
func (l *SimpleMonitorLogger) Fatal(message string, err error, fields map[string]interface{}) {
	l.Info(fmt.Sprintf("FATAL: %s - %v", message, err), fields)
}

// WithField는 필드를 추가한 로거를 반환합니다.
func (l *SimpleMonitorLogger) WithField(key string, value interface{}) logger.Logger {
	return l
}

// GetLevel은 로그 레벨을 반환합니다.
func (l *SimpleMonitorLogger) GetLevel() logger.Level {
	return logger.InfoLevel
}

// SetLevel은 로그 레벨을 설정합니다.
func (l *SimpleMonitorLogger) SetLevel(level logger.Level) {
	// 모니터링 로거는 레벨 변경을 지원하지 않음
}

// WithContext는 컨텍스트를 추가한 로거를 반환합니다.
func (l *SimpleMonitorLogger) WithContext(ctx context.Context) logger.Logger {
	return l
}

// WithFields는 여러 필드를 추가한 로거를 반환합니다.
func (l *SimpleMonitorLogger) WithFields(fields map[string]interface{}) logger.Logger {
	return l
}

// Application은 전체 애플리케이션을 관리하는 구조체입니다.
type Application struct {
	// Configuration
	config *config.Configuration

	// Logging
	logger            logger.Logger
	transactionLogger *logger.LogrusTransactionLogger

	// Database
	db *database.Connection

	// Repositories
	taskRepository         *repository.TaskRepository
	transactionRepository  *repository.TransactionRecordRepository
	depositRepository      *repository.DepositTransactionRecordRepository
	withdrawRepository     *repository.WithdrawTransactionRecordRepository
	msigQueueRepository    *repository.MsigTransactionQueueRepository
	walletRepository       *repository.UserWalletAddressRepository
	userKmsKeyIDRepository *repository.UserKMSKeyIDRepository
	companyFeeRepository   *repository.CompanyFeeRepository
	companyMsigRepository  *repository.CompanyMsigRepository

	// External Services
	userKmsClient           *kms.UserKMSClient
	adminKmsClient          *kms.AdminKMSClient
	secretsManagerClient    *kms.SecretsManagerClient
	iamSecretsManagerClient *kms.SecretsManagerClient
	kmsSigner               *kms.AWSKMSSigner      // Ethereum 트랜잭션 서명용 KMS Signer
	filKmsSigner            *kms.FilecoinKMSSigner // Filecoin 트랜잭션 서명용 KMS Signer
	userWalletService       *wallet_kms.UserWalletService
	codeVaspClient          *codevasp.CodeVASPClient
	codeVaspService         *codevasp_service.CodeVaspService
	filecoinRpcClient       *filecoin_rpc.FilecoinRPCClient
	ethereumRpcClient       *ethereum_rpc.EthereumRPCClient
	javaBackendClient       *java_backend.JavaBackendClient

	// Blockchain Services
	filecoinPreflight     *filecoin.Preflight
	filecoinExecutor      *filecoin.Executor
	filecoinFinalizer     *filecoin.Finalizer
	filecoinBlockListener blockchain.BlockListener

	ethereumPreflight     *ethereum.Preflight
	ethereumExecutor      *ethereum.Executor
	ethereumFinalizer     *ethereum.Finalizer
	ethereumBlockListener blockchain.BlockListener

	// Queue Service
	queueService    *queue.Service
	filecoinService *filecoin.Service
	ethereumService *ethereum.Service
	vaspRegistry    *vasp.RegistryService

	// Servers
	grpcServer         *server.GrpcServer
	httpServer         *server.HttpServer
	codeVaspHttpServer *server.CodeVaspHttpServer

	// Monitoring
	monitoringEnabled bool
	monitoringTicker  *time.Ticker
	monitorLogger     logger.Logger
	monitoringServer  *monitoring.Server
	metrics           *monitoring.Metrics

	// Lifecycle
	ctx        context.Context
	cancelFunc context.CancelFunc
	wg         sync.WaitGroup
	running    bool
	mu         sync.RWMutex
}

// NewApplication은 새로운 Application을 생성합니다.
func NewApplication() (*Application, error) {
	fmt.Println("=== Bootstrap 초기화 시작 ===")
	app := &Application{}

	// Part 1: Config 로드, Logger 초기화, Database 연결
	fmt.Println("Part 1 초기화 시작...")
	if err := app.initializePart1(); err != nil {
		fmt.Printf("Part 1 초기화 실패: %v\n", err)
		return nil, fmt.Errorf("Part 1 초기화 실패: %w", err)
	}
	fmt.Println("Part 1 초기화 완료")

	// Part 2: Repository 생성, External Services 생성
	fmt.Println("Part 2 초기화 시작...")
	if err := app.initializePart2(); err != nil {
		fmt.Printf("Part 2 초기화 실패: %v\n", err)
		return nil, fmt.Errorf("Part 2 초기화 실패: %w", err)
	}
	fmt.Println("Part 2 초기화 완료")

	// Part 3: Blockchain Services 생성, Queue Service 생성
	fmt.Println("Part 3 초기화 시작...")
	if err := app.initializePart3(); err != nil {
		fmt.Printf("Part 3 초기화 실패: %v\n", err)
		return nil, fmt.Errorf("Part 3 초기화 실패: %w", err)
	}
	fmt.Println("Part 3 초기화 완료")

	app.logger.Info("Application 초기화 완료", nil)
	fmt.Println("=== Bootstrap 초기화 완료 ===")
	return app, nil
}

// initializePart1은 Config 로드, Logger 초기화, Database 연결을 수행합니다.
func (app *Application) initializePart1() error {
	// 1. Config 로드
	fmt.Println("1.1 Config 로드 시작...")
	loader := config.NewLoader()
	config, err := loader.Load()
	if err != nil {
		fmt.Printf("1.1 Config 로드 실패: %v\n", err)
		return fmt.Errorf("설정 로드 실패: %w", err)
	}

	app.config = config
	fmt.Println("1.1 Config 로드 완료")

	// 2. Logger 초기화 (시스템 로거)
	fmt.Println("1.2 Logger 초기화 시작...")
	systemLogger, err := logger.NewLogrusLogger(&config.Logging)
	if err != nil {
		fmt.Printf("1.2 Logger 초기화 실패: %v\n", err)
		return fmt.Errorf("시스템 로거 초기화 실패: %w", err)
	}
	app.logger = systemLogger
	fmt.Println("1.2 Logger 초기화 완료")

	// 3. Transaction Logger 초기화
	fmt.Println("1.3 Transaction Logger 초기화 시작...")
	transactionLogger := logger.NewLogrusTransactionLogger(config.Logging.Directory)
	app.transactionLogger = transactionLogger
	fmt.Println("1.3 Transaction Logger 초기화 완료")

	// 4. Metrics 초기화
	fmt.Println("1.4 Metrics 초기화 시작...")
	app.metrics = monitoring.NewMetrics()
	fmt.Println("1.4 Metrics 초기화 완료")

	// 5. AWS 자격 증명 설정 및 Secrets Manager 클라이언트 초기화
	fmt.Println("1.5 AWS 자격 증명 설정 및 Secrets Manager 클라이언트 초기화 시작...")

	// DB 시크릿용 Secrets Manager 클라이언트 생성
	fmt.Println("1.4.1 DB 시크릿용 Secrets Manager 클라이언트 생성...")
	if config.AWS.EnvAccessKeyId != "" && config.AWS.EnvSecretAccessKey != "" {
		fmt.Println("1.4.1.1 DB용 AWS 자격 증명 설정...")
		os.Setenv("AWS_ACCESS_KEY_ID", config.AWS.EnvAccessKeyId)
		os.Setenv("AWS_SECRET_ACCESS_KEY", config.AWS.EnvSecretAccessKey)
		fmt.Println("1.4.1.1 DB용 AWS 자격 증명 설정 완료")
	} else {
		fmt.Println("1.4.1.1 DB용 AWS 자격 증명이 설정되지 않음, 기본 자격 증명 사용")
	}

	dbSecretsManagerClient, err := kms.NewSecretsManagerClient("ap-northeast-2", app.logger)
	if err != nil {
		fmt.Printf("1.4.1 DB용 Secrets Manager 클라이언트 생성 실패: %v\n", err)
		return fmt.Errorf("DB용 SecretsManagerClient 생성 실패: %w", err)
	}
	app.secretsManagerClient = dbSecretsManagerClient
	fmt.Println("1.4.1 DB용 Secrets Manager 클라이언트 생성 완료")

	// IAM 시크릿용 Secrets Manager 클라이언트 생성
	fmt.Println("1.4.2 IAM 시크릿용 Secrets Manager 클라이언트 생성...")
	if config.AWS.KmsAccessKeyId != "" && config.AWS.KmsSecretAccessKey != "" {
		fmt.Println("1.4.2.1 IAM용 AWS 자격 증명 설정...")
		os.Setenv("AWS_ACCESS_KEY_ID", config.AWS.KmsAccessKeyId)
		os.Setenv("AWS_SECRET_ACCESS_KEY", config.AWS.KmsSecretAccessKey)
		fmt.Println("1.4.2.1 IAM용 AWS 자격 증명 설정 완료")
	} else {
		fmt.Println("1.4.2.1 IAM용 AWS 자격 증명이 설정되지 않음")
	}

	iamSecretsManagerClient, err := kms.NewSecretsManagerClient("ap-northeast-2", app.logger)
	if err != nil {
		fmt.Printf("1.4.2 IAM용 Secrets Manager 클라이언트 생성 실패: %v\n", err)
		return fmt.Errorf("IAM용 SecretsManagerClient 생성 실패: %w", err)
	}
	app.iamSecretsManagerClient = iamSecretsManagerClient
	fmt.Println("1.4.2 IAM용 Secrets Manager 클라이언트 생성 완료")
	fmt.Println("1.4 Secrets Manager 클라이언트 초기화 완료")

	// 6. AWS Secrets Manager에서 DB 설정 로드
	fmt.Println("1.6 AWS Secrets Manager에서 DB 설정 로드 시작...")
	app.logger.Info("AWS Secrets Manager에서 DB 설정 로드 시도", map[string]interface{}{
		"environment": os.Getenv("ENVIRONMENT"),
	})

	dbConfig, err := app.loadDatabaseConfigFromSecrets(&config.Database)
	if err != nil {
		fmt.Printf("1.6 AWS Secrets Manager에서 DB 설정 로드 실패: %v\n", err)
		app.logger.Warn("AWS Secrets Manager에서 DB 설정 로드 실패, 환경변수 사용", map[string]interface{}{
			"error":         err.Error(),
			"fallback_host": config.Database.Host,
			"fallback_port": config.Database.Port,
		})
		// Secrets Manager 실패 시 기존 환경변수 설정 사용
		dbConfig = &config.Database
		fmt.Println("1.6 환경변수 설정으로 fallback")
	} else {
		fmt.Println("1.6 AWS Secrets Manager에서 DB 설정 로드 성공")
		app.logger.Info("AWS Secrets Manager에서 DB 설정 로드 성공", map[string]interface{}{
			"host": dbConfig.Host,
			"port": dbConfig.Port,
			"name": dbConfig.Name,
			"user": dbConfig.User,
		})
	}

	// 7. AWS Secrets Manager에서 IAM 시크릿 로드
	fmt.Println("1.7 AWS Secrets Manager에서 IAM 시크릿 로드 시작...")
	if err := app.loadIAMSecretsFromSecretsManager(); err != nil {
		fmt.Printf("1.7 AWS Secrets Manager에서 IAM 시크릿 로드 실패: %v\n", err)
		app.logger.Warn("AWS Secrets Manager에서 IAM 시크릿 로드 실패, 환경변수 사용", map[string]interface{}{
			"error": err.Error(),
		})
		fmt.Println("1.7 환경변수 설정으로 fallback")
	} else {
		fmt.Println("1.7 AWS Secrets Manager에서 IAM 시크릿 로드 성공")
		app.logger.Info("AWS Secrets Manager에서 IAM 시크릿 로드 성공", map[string]interface{}{})
	}

	// 8. Database 연결
	fmt.Println("1.8 Database 연결 시작...")
	db, err := database.NewConnection(dbConfig, app.logger, app.monitorLogger)
	if err != nil {
		fmt.Printf("1.8 Database 연결 실패: %v\n", err)
		app.logger.Warn("데이터베이스 연결 실패, 개발 모드로 계속 진행", map[string]interface{}{
			"error": err.Error(),
		})
		app.db = nil // 데이터베이스 연결 없이 계속 진행
		fmt.Println("1.8 Database 연결 실패, 개발 모드로 계속 진행")
	} else {
		app.db = db
		fmt.Println("1.8 Database 연결 완료")
	}

	app.logger.Info("Part 1 초기화 완료", map[string]interface{}{
		"database_host": config.Database.Host,
		"grpc_port":     config.Server.GrpcPort,
		"http_port":     config.Server.HttpPort,
	})

	return nil
}

// initializePart2는 Repository 생성, External Services 생성을 수행합니다.
func (app *Application) initializePart2() error {
	// 1. Repository 생성
	fmt.Println("2.1 Repository 생성 시작...")

	// 데이터베이스가 연결되지 않은 경우 Repository 생성을 건너뜀
	if app.db == nil {
		fmt.Println("2.1 데이터베이스 연결 없음, Repository 생성 건너뜀")
		app.logger.Warn("데이터베이스 연결 없음, Repository 생성 건너뜀", nil)
	} else {
		fmt.Println("2.1.1 TaskRepository 생성 시작...")
		taskRepo, err := repository.NewTaskRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.1 TaskRepository 생성 실패: %v\n", err)
			return fmt.Errorf("TaskRepository 생성 실패: %w", err)
		}
		app.taskRepository = taskRepo
		fmt.Println("2.1.1 TaskRepository 생성 완료")

		fmt.Println("2.1.2 TransactionRecordRepository 생성 시작...")
		transactionRepo, err := repository.NewTransactionRecordRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.2 TransactionRecordRepository 생성 실패: %v\n", err)
			return fmt.Errorf("TransactionRecordRepository 생성 실패: %w", err)
		}
		app.transactionRepository = transactionRepo
		fmt.Println("2.1.2 TransactionRecordRepository 생성 완료")

		fmt.Println("2.1.3 DepositTransactionRecordRepository 생성 시작...")
		depositRepo, err := repository.NewDepositTransactionRecordRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.3 DepositTransactionRecordRepository 생성 실패: %v\n", err)
			return fmt.Errorf("DepositTransactionRecordRepository 생성 실패: %w", err)
		}
		app.depositRepository = depositRepo
		fmt.Println("2.1.3 DepositTransactionRecordRepository 생성 완료")

		fmt.Println("2.1.4 WithdrawTransactionRecordRepository 생성 시작...")
		withdrawRepo, err := repository.NewWithdrawTransactionRecordRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.4 WithdrawTransactionRecordRepository 생성 실패: %v\n", err)
			return fmt.Errorf("WithdrawTransactionRecordRepository 생성 실패: %w", err)
		}
		app.withdrawRepository = withdrawRepo
		fmt.Println("2.1.4 WithdrawTransactionRecordRepository 생성 완료")

		fmt.Println("2.1.5 MsigTransactionQueueRepository 생성 시작...")
		msigQueueRepo, err := repository.NewMsigTransactionQueueRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.5 MsigTransactionQueueRepository 생성 실패: %v\n", err)
			return fmt.Errorf("MsigTransactionQueueRepository 생성 실패: %w", err)
		}
		app.msigQueueRepository = msigQueueRepo
		fmt.Println("2.1.5 MsigTransactionQueueRepository 생성 완료")

		fmt.Println("2.1.6 UserWalletAddressRepository 생성 시작...")
		walletRepo, err := repository.NewUserWalletAddressRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.6 UserWalletAddressRepository 생성 실패: %v\n", err)
			return fmt.Errorf("UserWalletAddressRepository 생성 실패: %w", err)
		}
		app.walletRepository = walletRepo
		fmt.Println("2.1.6 UserWalletAddressRepository 생성 완료")

		fmt.Println("2.1.7 CompanyFeeRepository 생성 시작...")
		companyFeeRepo, err := repository.NewCompanyFeeRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.7 CompanyFeeRepository 생성 실패: %v\n", err)
			return fmt.Errorf("CompanyFeeRepository 생성 실패: %w", err)
		}
		app.companyFeeRepository = companyFeeRepo
		fmt.Println("2.1.7 CompanyFeeRepository 생성 완료")

		fmt.Println("2.1.8 CompanyMsigRepository 생성 시작...")
		companyMsigRepo, err := repository.NewCompanyMsigRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.8 CompanyMsigRepository 생성 실패: %v\n", err)
			return fmt.Errorf("CompanyMsigRepository 생성 실패: %w", err)
		}
		app.companyMsigRepository = companyMsigRepo

		userKmsKeyIDRepo, err := repository.NewUserKMSKeyIDRepository(app.db, app.logger)
		if err != nil {
			fmt.Printf("2.1.9 UserKMSKeyIDRepository 생성 실패: %v\n", err)
			return fmt.Errorf("UserKMSKeyIDRepository 생성 실패: %w", err)
		}
		app.userKmsKeyIDRepository = userKmsKeyIDRepo
		fmt.Println("2.1.9 UserKMSKeyIDRepository 생성 완료")

		fmt.Println("2.1 Repository 생성 완료")
	}

	// 2. External Services 생성
	fmt.Println("2.2 External Services 생성 시작...")

	fmt.Println("2.2.1 KMS 클라이언트 생성 시작...")

	// KMS 설정이 있는 경우에만 클라이언트 생성
	if os.Getenv("USER_CONTROLLER_AWS_ACCESS_KEY") != "" && os.Getenv("USER_CONTROLLER_AWS_SECRET_ACCESS_KEY") != "" && app.config.KMS.User.KeyId != "" {
		fmt.Println("2.2.1.1 UserKMSClient 생성 시작...")
		// IAM 시크릿에서 가져온 USER_CONTROLLER 자격 증명 사용
		userKmsConfig := &config.UserKMSConfig{
			Region:    "ap-northeast-2",
			AccessKey: os.Getenv("USER_CONTROLLER_AWS_ACCESS_KEY"),
			SecretKey: os.Getenv("USER_CONTROLLER_AWS_SECRET_ACCESS_KEY"),
			KeyId:     app.config.KMS.User.KeyId, // KeyId는 환경변수에서 가져옴
		}

		userKmsClient, err := kms.NewUserKMSClient(userKmsConfig, app.logger)
		if err != nil {
			fmt.Printf("2.2.1.1 UserKMSClient 생성 실패: %v\n", err)
			return fmt.Errorf("UserKMSClient 생성 실패: %w", err)
		}
		app.userKmsClient = userKmsClient
		fmt.Println("2.2.1.1 UserKMSClient 생성 완료")
	} else {
		fmt.Println("2.2.1.1 UserKMS 설정 불완전, UserKMSClient 생성 건너뜀")
		app.logger.Warn("UserKMS 설정 불완전, UserKMSClient 생성 건너뜀", map[string]interface{}{
			"has_access_key": os.Getenv("USER_CONTROLLER_AWS_ACCESS_KEY") != "",
			"has_secret_key": os.Getenv("USER_CONTROLLER_AWS_SECRET_ACCESS_KEY") != "",
			"has_key_id":     app.config.KMS.User.KeyId != "",
		})
	}

	fmt.Println("2.2.1.2 UserWalletService 생성 시작...")
	// UserWalletService 생성 (KMS 설정이 있는 경우에만)
	if os.Getenv("USER_CONTROLLER_AWS_ACCESS_KEY") != "" && os.Getenv("USER_CONTROLLER_AWS_SECRET_ACCESS_KEY") != "" {
		userWalletServiceConfig := &config.UserKMSConfig{
			Region:    "ap-northeast-2",
			AccessKey: os.Getenv("USER_CONTROLLER_AWS_ACCESS_KEY"),
			SecretKey: os.Getenv("USER_CONTROLLER_AWS_SECRET_ACCESS_KEY"),
			KeyId:     "", // KeyId는 필요 없음 (동적 생성)
		}

		userWalletService, err := wallet_kms.NewUserWalletService(userWalletServiceConfig, app.logger)
		if err != nil {
			fmt.Printf("2.2.1.2 UserWalletService 생성 실패: %v\n", err)
			return fmt.Errorf("UserWalletService 생성 실패: %w", err)
		}
		app.userWalletService = userWalletService
		fmt.Println("2.2.1.2 UserWalletService 생성 완료")
	} else {
		fmt.Println("2.2.1.2 UserKMS 설정 불완전, UserWalletService 생성 건너뜀")
		app.logger.Warn("UserKMS 설정 불완전, UserWalletService 생성 건너뜀", nil)
	}

	if os.Getenv("MAIN_AWS_ACCESS_KEY") != "" && os.Getenv("MAIN_AWS_SECRET_ACCESS_KEY") != "" && app.config.KMS.Admin.KeyId != "" {
		fmt.Println("2.2.1.2 AdminKMSClient 생성 시작...")
		// IAM 시크릿에서 가져온 MAIN 자격 증명 사용
		adminKmsConfig := &config.AdminKMSConfig{
			Region:    "ap-northeast-2",
			AccessKey: os.Getenv("MAIN_AWS_ACCESS_KEY"),
			SecretKey: os.Getenv("MAIN_AWS_SECRET_ACCESS_KEY"),
			KeyId:     app.config.KMS.Admin.KeyId, // KeyId는 환경변수에서 가져옴
		}

		adminKmsClient, err := kms.NewAdminKMSClient(adminKmsConfig, app.logger)
		if err != nil {
			fmt.Printf("2.2.1.2 AdminKMSClient 생성 실패: %v\n", err)
			return fmt.Errorf("AdminKMSClient 생성 실패: %w", err)
		}
		app.adminKmsClient = adminKmsClient
		fmt.Println("2.2.1.2 AdminKMSClient 생성 완료")
	} else {
		fmt.Println("2.2.1.2 AdminKMS 설정 불완전, AdminKMSClient 생성 건너뜀")
		app.logger.Warn("AdminKMS 설정 불완전, AdminKMSClient 생성 건너뜀", map[string]interface{}{
			"has_access_key": os.Getenv("MAIN_AWS_ACCESS_KEY") != "",
			"has_secret_key": os.Getenv("MAIN_AWS_SECRET_ACCESS_KEY") != "",
			"has_key_id":     app.config.KMS.Admin.KeyId != "",
		})
	}
	fmt.Println("2.2.1 KMS 클라이언트 생성 완료")

	fmt.Println("2.2.2 CodeVASP 클라이언트 생성 시작...")
	if app.config.CodeVASP.BaseUrl != "" {
		codeVaspClient, err := codevasp.NewCodeVASPClient(&app.config.CodeVASP, app.logger)
		if err != nil {
			fmt.Printf("2.2.2 CodeVASP 클라이언트 생성 실패: %v\n", err)
			return fmt.Errorf("CodeVASP 클라이언트 생성 실패: %w", err)
		}
		app.codeVaspClient = codeVaspClient
		fmt.Println("2.2.2 CodeVASP 클라이언트 생성 완료")
	} else {
		fmt.Println("2.2.2 CodeVASP BaseUrl 없음, CodeVASP 클라이언트 생성 건너뜀")
		app.logger.Warn("CodeVASP BaseUrl 없음, CodeVASP 클라이언트 생성 건너뜀", nil)
	}

	fmt.Println("2.2.2.1 CodeVaspService 생성 시작...")
	// CodeVaspService 생성 (CodeVASP BaseURL이 있는 경우에만)
	codeVaspBaseURL := os.Getenv("CODEVASP_BASE_URL")
	if codeVaspBaseURL == "" {
		// 기본값으로 설정 (환경변수가 없으면 빈 문자열로 생성)
		codeVaspBaseURL = "https://trapi-dev.codevasp.com"
	}
	// CodeVASPClient를 주입 (암복호화 기능 사용)
	codeVaspService := codevasp_service.NewCodeVaspService(codeVaspBaseURL, app.logger, app.codeVaspClient)
	app.codeVaspService = codeVaspService
	fmt.Println("2.2.2.1 CodeVaspService 생성 완료")

	fmt.Println("2.2.3 Filecoin RPC 클라이언트 생성 시작...")
	filecoinRpcClient, err := filecoin_rpc.NewFilecoinRPCClient(&app.config.Blockchain.Filecoin, app.logger, app.monitorLogger)
	if err != nil {
		fmt.Printf("2.2.3 Filecoin RPC 클라이언트 생성 실패: %v\n", err)
		return fmt.Errorf("Filecoin RPC 클라이언트 생성 실패: %w", err)
	}
	app.filecoinRpcClient = filecoinRpcClient
	fmt.Println("2.2.3 Filecoin RPC 클라이언트 생성 완료")

	fmt.Println("2.2.4 Ethereum RPC 클라이언트 생성 시작...")
	ethereumRpcClient, err := ethereum_rpc.NewEthereumRPCClient(&app.config.Blockchain.Ethereum, app.logger, app.monitorLogger)
	if err != nil {
		fmt.Printf("2.2.4 Ethereum RPC 클라이언트 생성 실패: %v\n", err)
		return fmt.Errorf("Ethereum RPC 클라이언트 생성 실패: %w", err)
	}
	app.ethereumRpcClient = ethereumRpcClient
	fmt.Println("2.2.4 Ethereum RPC 클라이언트 생성 완료")

	// 2.2.5 KMS Signer 생성 (시뮬레이션 모드가 아닐 때만)
	simulationMode := os.Getenv("SIMULATION_MODE") == "true"
	// IAM Secrets Manager에서 가져온 MAIN_AWS 자격 증명 사용
	mainAccessKey := os.Getenv("MAIN_AWS_ACCESS_KEY")
	mainSecretKey := os.Getenv("MAIN_AWS_SECRET_ACCESS_KEY")

	if !simulationMode && mainAccessKey != "" && mainSecretKey != "" {
		fmt.Println("2.2.5 KMS Signer 생성 시작...")

		// Ethereum KMS Signer
		kmsSigner, err := kms.NewAWSKMSSigner(
			mainAccessKey,
			mainSecretKey,
			"ap-northeast-2", // 리전은 고정
			app.logger,
		)
		if err != nil {
			fmt.Printf("2.2.5 Ethereum KMS Signer 생성 실패: %v\n", err)
			return fmt.Errorf("Ethereum KMS Signer 생성 실패: %w", err)
		}
		app.kmsSigner = kmsSigner

		// Filecoin KMS Signer
		filKmsSigner, err := kms.NewFilecoinKMSSigner(
			mainAccessKey,
			mainSecretKey,
			"ap-northeast-2",
			app.logger,
		)
		if err != nil {
			fmt.Printf("2.2.5 Filecoin KMS Signer 생성 실패: %v\n", err)
			return fmt.Errorf("Filecoin KMS Signer 생성 실패: %w", err)
		}
		app.filKmsSigner = filKmsSigner

		fmt.Println("2.2.5 KMS Signer 생성 완료 (Ethereum + Filecoin)")
		app.logger.Info("KMS Signer 생성 완료", map[string]interface{}{
			"region":   "ap-northeast-2",
			"ethereum": true,
			"filecoin": true,
		})
	} else {
		if simulationMode {
			fmt.Println("2.2.5 시뮬레이션 모드, KMS Signer 생성 건너뜀")
			app.logger.Info("시뮬레이션 모드, KMS Signer 생성 건너뜀", nil)
		} else {
			fmt.Println("2.2.5 KMS 자격 증명 없음, KMS Signer 생성 건너뜀")
			app.logger.Warn("KMS 자격 증명 없음, KMS Signer 생성 건너뜀", map[string]interface{}{
				"has_main_access_key": mainAccessKey != "",
				"has_main_secret_key": mainSecretKey != "",
			})
		}
	}

	// 2.2.6 Java Backend Client
	fmt.Println("2.2.6 Java Backend Client 생성 시작...")
	if app.config.JavaBackend.BaseUrl != "" {
		timeout, err := time.ParseDuration(app.config.JavaBackend.Timeout)
		if err != nil {
			fmt.Printf("2.2.6 Java Backend timeout 파싱 실패, 기본값 사용: %v\n", err)
			timeout = 30 * time.Second
		}

		app.javaBackendClient = java_backend.NewJavaBackendClient(
			app.config.JavaBackend.BaseUrl,
			app.logger,
			timeout,
		)

		fmt.Println("2.2.6 Java Backend Client 생성 완료")
		app.logger.Info("Java Backend Client 생성 완료", map[string]interface{}{
			"base_url": app.config.JavaBackend.BaseUrl,
			"timeout":  timeout,
		})
	} else {
		fmt.Println("2.2.6 Java Backend 설정 없음, 클라이언트 생성 건너뜀")
		app.logger.Warn("Java Backend 설정 없음, 클라이언트 생성 건너뜀", nil)
	}

	fmt.Println("2.2 External Services 생성 완료")

	app.logger.Info("Part 2 초기화 완료", map[string]interface{}{
		"repositories": []string{
			"TaskRepository",
			"TransactionRecordRepository",
			"DepositTransactionRecordRepository",
			"WithdrawTransactionRecordRepository",
			"MsigTransactionQueueRepository",
		},
		"external_services": []string{
			"UserKMSClient",
			"AdminKMSClient",
			"CodeVASPClient",
			"FilecoinRPCClient",
			"EthereumRPCClient",
		},
	})

	return nil
}

// initializePart3은 Blockchain Services 생성, Queue Service 생성을 수행합니다.
func (app *Application) initializePart3() error {
	// 1. Blockchain Services 생성
	// Filecoin Service 생성
	filecoinService, err := filecoin.NewService(app.filecoinRpcClient, app.logger, &app.config.Blockchain.Filecoin, app.filKmsSigner)
	if err != nil {
		return fmt.Errorf("Filecoin Service 생성 실패: %w", err)
	}
	app.filecoinService = filecoinService

	// 개별 컴포넌트들도 설정 (기존 코드 호환성을 위해)
	app.filecoinPreflight = filecoinService.GetPreflight()
	app.filecoinExecutor = filecoinService.GetExecutor()
	app.filecoinFinalizer = filecoinService.GetFinalizer()
	app.filecoinBlockListener = filecoinService.GetBlockListener()

	// Ethereum Service 생성
	ethereumService, err := ethereum.NewService(
		app.ethereumRpcClient,
		app.logger,
		app.taskRepository,
		app.kmsSigner,
		&app.config.Blockchain.Ethereum,
	)
	if err != nil {
		return fmt.Errorf("Ethereum Service 생성 실패: %w", err)
	}
	app.ethereumService = ethereumService

	// 개별 컴포넌트들도 설정 (기존 코드 호환성을 위해)
	app.ethereumPreflight = ethereumService.GetPreflight()
	app.ethereumExecutor = ethereumService.GetExecutor()
	app.ethereumFinalizer = ethereumService.GetFinalizer()
	app.ethereumBlockListener = ethereumService.GetBlockListener()

	// 2. Queue Service 생성
	if app.taskRepository != nil {
		// CodeVaspService를 어댑터로 감싸기
		var codeVaspClient queue.CodeVaspClient
		if app.codeVaspService != nil {
			codeVaspClient = queue.NewCodeVaspServiceAdapter(app.codeVaspService)
		}

		// VASP Registry Service 생성
		var vaspRegistry queue.VaspRegistry
		if app.codeVaspService != nil {
			app.vaspRegistry = vasp.NewRegistryService(app.codeVaspService, app.logger, 1*time.Hour)
			vaspRegistry = app.vaspRegistry
			app.logger.Info("VASP Registry Service 생성 완료", nil)
		}

		queueService, err := queue.NewService(
			app.filecoinPreflight,
			app.filecoinExecutor,
			app.filecoinFinalizer,
			app.filecoinBlockListener,
			app.ethereumPreflight,
			app.ethereumExecutor,
			app.ethereumFinalizer,
			app.ethereumBlockListener,
			app.taskRepository,
			app.msigQueueRepository,
			app.withdrawRepository,
			codeVaspClient,
			vaspRegistry,
			app.logger,
		)
		if err != nil {
			return fmt.Errorf("Queue Service 생성 실패: %w", err)
		}
		app.queueService = queueService
		fmt.Println("2.2 Queue Service 생성 완료")
	} else {
		fmt.Println("2.2 TaskRepository 없음, Queue Service 생성 건너뜀")
		app.logger.Warn("TaskRepository 없음, Queue Service 생성 건너뜀", nil)
	}

	// 3. Server 생성
	app.grpcServer = server.NewGrpcServer(fmt.Sprintf("%d", app.config.Server.GrpcPort), app.logger)
	app.httpServer = server.NewHttpServer(fmt.Sprintf("%d", app.config.Server.GrpcPort), fmt.Sprintf("%d", app.config.Server.HttpPort), app.logger)
	app.codeVaspHttpServer = server.NewCodeVaspHttpServer(fmt.Sprintf("%d", app.config.Server.GrpcPort), fmt.Sprintf("%d", app.config.Server.CodevaspHttpPort), app.logger)

	// 4. Monitoring Server 생성
	app.monitoringServer = monitoring.NewServer(app.config.Monitoring.MetricsPort, app.config.Monitoring.PprofPort, app.logger)

	// 4. Handler 생성 및 등록
	app.registerHandlers()

	app.logger.Info("Part 3 초기화 완료", map[string]interface{}{
		"blockchain_services": []string{
			"FilecoinPreflight",
			"FilecoinExecutor",
			"FilecoinFinalizer",
			"FilecoinBlockListener",
			"EthereumPreflight",
			"EthereumExecutor",
			"EthereumFinalizer",
			"EthereumBlockListener",
		},
		"queue_service": "QueueService",
		"servers": []string{
			"GrpcServer",
			"HttpServer",
			"CodeVaspHttpServer",
		},
	})

	return nil
}

// registerHandlers는 모든 핸들러를 생성하고 서버에 등록합니다.
func (app *Application) registerHandlers() {
	var webFacadeHandler *handler.WebFacadeHandler
	var adminHandler *handler.AdminHandler

	// Repository가 있는 경우에만 Handler 생성
	if app.taskRepository != nil && app.transactionRepository != nil &&
		app.depositRepository != nil && app.withdrawRepository != nil &&
		app.msigQueueRepository != nil {

		// Handler 생성
		var userWalletService handler.UserWalletService
		if app.userWalletService != nil {
			userWalletService = app.userWalletService
		}

		var codeVaspService handler.CodeVaspServiceInterface
		if app.codeVaspService != nil {
			codeVaspService = app.codeVaspService
		}

		webFacadeHandler = handler.NewWebFacadeHandler(
			app.logger,
			*app.taskRepository,
			*app.transactionRepository,
			*app.depositRepository,
			*app.withdrawRepository,
			app.walletRepository,
			app.userKmsKeyIDRepository,
			userWalletService,
			app.companyFeeRepository,
			app.companyMsigRepository,
			app.msigQueueRepository,
			codeVaspService,
			app.db,
		)

		// AdminWithdrawService용 Repository 생성
		var supportedAssetsRepoForAdmin *repository.SupportedAssetsRepository
		var companyFeeRepoForAdmin *repository.CompanyFeeRepository
		if app.db != nil {
			supportedAssetsRepoForAdmin = repository.NewSupportedAssetsRepository(app.db)
			companyFeeRepoForAdmin, _ = repository.NewCompanyFeeRepository(app.db, app.logger)
		}

		// AdminWithdrawService 생성
		adminWithdrawService, err := app.createAdminWithdrawService(
			supportedAssetsRepoForAdmin,
			companyFeeRepoForAdmin,
		)
		if err != nil {
			app.logger.Error("AdminWithdrawService 생성 실패", err, nil)
			// Service 생성 실패 시에도 핸들러는 생성하되 nil로 전달
			adminWithdrawService = nil
		}

		adminHandler = handler.NewAdminHandler(
			app.logger,
			*app.taskRepository,
			*app.msigQueueRepository,
			adminWithdrawService,
			app.db,
			app.queueService,
		)

		app.logger.Info("데이터베이스 관련 핸들러 생성 완료", map[string]interface{}{
			"handlers": []string{
				"WebFacadeHandler",
				"AdminHandler",
			},
		})
	} else {
		app.logger.Warn("Repository가 없어서 데이터베이스 관련 핸들러 생성 건너뜀", nil)
	}

	// CodeVASP Repository 생성
	var codeVaspRepo *repository.CodeVaspRepository
	var supportedAssetsRepo *repository.SupportedAssetsRepository
	var companyFeeRepo *repository.CompanyFeeRepository
	if app.db != nil {
		codeVaspRepo, _ = repository.NewCodeVaspRepository(app.db, app.logger)
		supportedAssetsRepo = repository.NewSupportedAssetsRepository(app.db)
		companyFeeRepo, _ = repository.NewCompanyFeeRepository(app.db, app.logger)
	}

	// 외부 서비스 핸들러는 설정이 있는 경우에만 생성
	var codeVaspHandler *handler.CodeVaspHandler
	if app.codeVaspClient != nil {
		// TransactionView 생성 (온체인 검증용)
		transactionViews, viewErr := app.createTransactionViews()
		if viewErr != nil {
			app.logger.Error("TransactionView 생성 실패", viewErr, nil)
			// TransactionView 생성 실패해도 CodeVaspHandler는 생성 (검증 기능만 비활성화)
			transactionViews = make(map[string]interfaces.TransactionView)
		}

		codeVaspHandler = handler.NewCodeVaspHandler(
			app.logger,
			app.db.GetDB(),
			app.codeVaspClient,
			codeVaspRepo,
			app.walletRepository,
			supportedAssetsRepo,
			companyFeeRepo,
			transactionViews,
			app.javaBackendClient,
			app.vaspRegistry,
		)
	}

	filecoinHandler := handler.NewFilecoinHandler(
		app.logger,
		*app.filecoinRpcClient,
	)

	ethereumHandler := handler.NewEthereumHandler(
		app.logger,
		*app.ethereumRpcClient,
	)

	// gRPC 서버에 모든 핸들러 등록
	app.grpcServer.RegisterServices(
		webFacadeHandler,
		codeVaspHandler,
		adminHandler,
		filecoinHandler,
		ethereumHandler,
	)

	app.logger.Info("핸들러 등록 완료", map[string]interface{}{
		"handlers": []string{
			"WebFacadeHandler",
			"CodeVaspHandler",
			"AdminHandler",
			"FilecoinHandler",
			"EthereumHandler",
		},
	})
}

// Start는 애플리케이션을 시작합니다.
func (app *Application) Start() error {
	app.mu.Lock()
	defer app.mu.Unlock()

	if app.running {
		return fmt.Errorf("Application이 이미 실행 중입니다")
	}

	app.running = true
	app.ctx, app.cancelFunc = context.WithCancel(context.Background())

	app.logger.Info("Application 시작", nil)

	// 모니터링 활성화
	app.EnableMonitoring()

	// 서버 시작 순서
	if err := app.startServers(); err != nil {
		app.running = false
		return fmt.Errorf("서버 시작 실패: %w", err)
	}

	// Queue Service 시작
	if app.queueService != nil {
		if err := app.queueService.Start(app.ctx); err != nil {
			app.stopServers()
			app.running = false
			return fmt.Errorf("Queue Service 시작 실패: %w", err)
		}
		fmt.Println("Queue Service 시작 완료")
	} else {
		fmt.Println("Queue Service 없음, 시작 건너뜀")
		app.logger.Warn("Queue Service 없음, 시작 건너뜀", nil)
	}

	app.logger.Info("Application 시작 완료", map[string]interface{}{
		"grpc_port":       app.config.Server.GrpcPort,
		"http_port":       app.config.Server.HttpPort,
		"codevasp_port":   app.config.Server.CodevaspHttpPort,
		"monitoring_port": app.config.Monitoring.PprofPort,
		"prometheus_port": app.config.Monitoring.MetricsPort,
	})

	return nil
}

// startServers는 모든 서버를 시작합니다.
func (app *Application) startServers() error {
	// 1. gRPC Server 시작 (6001)
	if err := app.grpcServer.Start(); err != nil {
		return fmt.Errorf("gRPC 서버 시작 실패: %w", err)
	}

	// 2. HTTP Server 시작 (6000)
	if err := app.httpServer.Start(app.ctx); err != nil {
		app.grpcServer.Stop()
		return fmt.Errorf("HTTP 서버 시작 실패: %w", err)
	}

	// 3. CodeVASP HTTP Server 시작 (7000)
	if err := app.codeVaspHttpServer.Start(app.ctx); err != nil {
		app.httpServer.Stop()
		app.grpcServer.Stop()
		return fmt.Errorf("CodeVASP HTTP 서버 시작 실패: %w", err)
	}

	// 4. Monitoring Server 시작 (9090)
	if err := app.monitoringServer.Start(app.ctx); err != nil {
		app.codeVaspHttpServer.Stop()
		app.httpServer.Stop()
		app.grpcServer.Stop()
		return fmt.Errorf("모니터링 서버 시작 실패: %w", err)
	}

	app.logger.Info("모든 서버 시작 완료", map[string]interface{}{
		"grpc_port":       app.config.Server.GrpcPort,
		"http_port":       app.config.Server.HttpPort,
		"codevasp_port":   app.config.Server.CodevaspHttpPort,
		"monitoring_port": app.config.Monitoring.PprofPort,
		"prometheus_port": app.config.Monitoring.MetricsPort,
	})

	return nil
}

// stopServers는 모든 서버를 중지합니다.
func (app *Application) stopServers() {
	app.logger.Info("서버 중지 시작", nil)

	// Monitoring Server 중지
	if app.monitoringServer != nil {
		if err := app.monitoringServer.Stop(); err != nil {
			app.logger.Error("모니터링 서버 중지 실패", err, nil)
		}
	}

	// CodeVASP HTTP Server 중지
	if app.codeVaspHttpServer != nil {
		if err := app.codeVaspHttpServer.Stop(); err != nil {
			app.logger.Error("CodeVASP HTTP 서버 중지 실패", err, nil)
		}
	}

	// HTTP Server 중지
	if app.httpServer != nil {
		if err := app.httpServer.Stop(); err != nil {
			app.logger.Error("HTTP 서버 중지 실패", err, nil)
		}
	}

	// gRPC Server 중지
	if app.grpcServer != nil {
		if err := app.grpcServer.Stop(); err != nil {
			app.logger.Error("gRPC 서버 중지 실패", err, nil)
		}
	}

	app.logger.Info("모든 서버 중지 완료", nil)
}

// stopQueueService는 Queue Service를 중지합니다.
func (app *Application) stopQueueService() {
	if app.queueService != nil {
		if err := app.queueService.Stop(); err != nil {
			app.logger.Error("Queue Service 중지 실패", err, nil)
		}
	}
}

// stopDatabase는 데이터베이스 연결을 종료합니다.
func (app *Application) stopDatabase() {
	if app.db != nil {
		if err := app.db.Close(); err != nil {
			app.logger.Error("데이터베이스 연결 종료 실패", err, nil)
		}
	}
}

// Stop은 애플리케이션을 중지합니다.
func (app *Application) Stop() error {
	app.mu.Lock()
	defer app.mu.Unlock()

	if !app.running {
		return fmt.Errorf("Application이 실행 중이 아닙니다")
	}

	app.logger.Info("Application 중지 요청", nil)

	// Graceful Shutdown 순서
	app.stopQueueService()
	app.stopServers()
	app.DisableMonitoring()
	app.stopDatabase()

	app.running = false
	app.logger.Info("Application 중지 완료", nil)

	return nil
}

// WaitForShutdown은 종료 신호를 기다립니다.
func (app *Application) WaitForShutdown() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	app.logger.Info("종료 신호 수신", map[string]interface{}{
		"signal": sig.String(),
	})

	if err := app.Stop(); err != nil {
		app.logger.Error("Application 중지 실패", err, nil)
	}
}

// IsRunning은 애플리케이션이 실행 중인지 확인합니다.
func (app *Application) IsRunning() bool {
	app.mu.RLock()
	defer app.mu.RUnlock()
	return app.running
}

// GetSecretsManagerClient는 Secrets Manager 클라이언트를 반환합니다.
func (app *Application) GetSecretsManagerClient() *kms.SecretsManagerClient {
	return app.secretsManagerClient
}

// GetDatabase는 데이터베이스 연결을 반환합니다.
func (app *Application) GetDatabase() *database.Connection {
	return app.db
}

// GetFilecoinService는 Filecoin 서비스를 반환합니다.
func (app *Application) GetFilecoinService() *filecoin.Service {
	return app.filecoinService
}

// GetEthereumService는 Ethereum 서비스를 반환합니다.
func (app *Application) GetEthereumService() *ethereum.Service {
	return app.ethereumService
}

// LoadIAMSecrets는 AWS Secrets Manager에서 IAM 시크릿을 로드합니다.
func (app *Application) LoadIAMSecrets(secretNames []string) (map[string]kms.IAMSecret, error) {
	secrets := make(map[string]kms.IAMSecret)

	for _, secretName := range secretNames {
		secret, err := app.secretsManagerClient.GetIAMSecret(secretName)
		if err != nil {
			return nil, fmt.Errorf("IAM secret %s 로드 실패: %w", secretName, err)
		}
		secrets[secretName] = secret
	}

	return secrets, nil
}

// LoadEnvSecrets는 AWS Secrets Manager에서 환경 시크릿을 로드합니다.
func (app *Application) LoadEnvSecrets(secretName string) (kms.EnvSecret, error) {
	return app.secretsManagerClient.GetEnvSecret(secretName)
}

// GetDatabaseConfig는 현재 사용 중인 데이터베이스 설정을 반환합니다.
func (app *Application) GetDatabaseConfig() config.DatabaseConfig {
	return app.config.Database
}

// loadIAMSecretsFromSecretsManager는 AWS Secrets Manager에서 IAM 시크릿을 로드합니다.
func (app *Application) loadIAMSecretsFromSecretsManager() error {
	// 환경에 따라 시크릿 이름 결정
	envPrefix := "prod"
	if os.Getenv("ENVIRONMENT") == "test" {
		// TODO: test 환경에서는 test 환경의 IAM 시크릿을 로드해야 합니다.
		envPrefix = "prod"
	}

	// IAM 시크릿 이름들
	secretNames := []string{
		fmt.Sprintf("%s/iam/filmountain_admin1", envPrefix),
		fmt.Sprintf("%s/iam/filmountain_admin2", envPrefix),
		fmt.Sprintf("%s/iam/filmountain_user_controller", envPrefix),
	}

	app.logger.Info("IAM 시크릿 로드 시도", map[string]interface{}{
		"secret_names": secretNames,
		"environment":  os.Getenv("ENVIRONMENT"),
	})

	// 각 IAM 시크릿 로드
	for _, secretName := range secretNames {
		iamSecret, err := app.iamSecretsManagerClient.GetIAMSecret(secretName)
		if err != nil {
			app.logger.Error("IAM 시크릿 로드 실패", err, map[string]interface{}{
				"secret_name": secretName,
			})
			return fmt.Errorf("IAM secret %s 로드 실패: %w", secretName, err)
		}

		// 환경변수로 설정
		switch secretName {
		case fmt.Sprintf("%s/iam/filmountain_admin1", envPrefix):
			os.Setenv("SUB_AWS_ACCESS_KEY", iamSecret.AccessKey)
			os.Setenv("SUB_AWS_SECRET_ACCESS_KEY", iamSecret.SecretKey)
			app.logger.Info("SUB AWS 자격 증명 설정 완료", map[string]interface{}{
				"secret_name": secretName,
			})
		case fmt.Sprintf("%s/iam/filmountain_admin2", envPrefix):
			os.Setenv("MAIN_AWS_ACCESS_KEY", iamSecret.AccessKey)
			os.Setenv("MAIN_AWS_SECRET_ACCESS_KEY", iamSecret.SecretKey)
			app.logger.Info("MAIN AWS 자격 증명 설정 완료", map[string]interface{}{
				"secret_name": secretName,
			})
		case fmt.Sprintf("%s/iam/filmountain_user_controller", envPrefix):
			os.Setenv("USER_CONTROLLER_AWS_ACCESS_KEY", iamSecret.AccessKey)
			os.Setenv("USER_CONTROLLER_AWS_SECRET_ACCESS_KEY", iamSecret.SecretKey)
			app.logger.Info("USER_CONTROLLER AWS 자격 증명 설정 완료", map[string]interface{}{
				"secret_name": secretName,
			})
		}
	}

	app.logger.Info("IAM 시크릿 로드 성공", map[string]interface{}{
		"loaded_secrets": len(secretNames),
	})

	return nil
}

// loadDatabaseConfigFromSecrets는 AWS Secrets Manager에서 데이터베이스 설정을 로드합니다.
func (app *Application) loadDatabaseConfigFromSecrets(defaultConfig *config.DatabaseConfig) (*config.DatabaseConfig, error) {
	// 환경에 따라 시크릿 이름 결정
	secretName := "prod/db/filledger"
	if os.Getenv("ENVIRONMENT") == "test" {
		secretName = "test/db/filledger"
	}

	app.logger.Info("DB 시크릿 로드 시도", map[string]interface{}{
		"secret_name": secretName,
		"environment": os.Getenv("ENVIRONMENT"),
	})

	// AWS Secrets Manager에서 DB 설정 로드
	envSecret, err := app.secretsManagerClient.GetEnvSecret(secretName)
	if err != nil {
		app.logger.Error("DB 시크릿 로드 실패", err, map[string]interface{}{
			"secret_name": secretName,
		})
		return nil, fmt.Errorf("DB 시크릿 로드 실패: %w", err)
	}

	app.logger.Info("DB 시크릿 로드 성공", map[string]interface{}{})

	// 기본 설정을 복사
	dbConfig := *defaultConfig

	// Secrets Manager에서 가져온 값으로 업데이트
	if envSecret.Host != "" {
		dbConfig.Host = envSecret.Host
	}
	if envSecret.Port != "" {
		if port, err := strconv.Atoi(envSecret.Port); err == nil {
			dbConfig.Port = port
		} else {
			app.logger.Warn("포트 변환 실패, 기본값 사용", map[string]interface{}{
				"port_string": envSecret.Port,
				"error":       err.Error(),
			})
		}
	}
	if envSecret.Username != "" {
		dbConfig.User = envSecret.Username
	}
	if envSecret.Password != "" {
		dbConfig.Password = envSecret.Password
	}
	if envSecret.DBname != "" {
		dbConfig.Name = envSecret.DBname
	}

	app.logger.Info("DB 설정 업데이트 완료", map[string]interface{}{
		"final_host": dbConfig.Host,
		"final_port": dbConfig.Port,
		"final_name": dbConfig.Name,
		"final_user": dbConfig.User,
	})

	return &dbConfig, nil
}

// initMonitorLogger는 모니터링 전용 로거를 초기화합니다.
func (app *Application) initMonitorLogger() {
	// 모니터링 전용 로그 파일 설정
	monitorLogFile := "./logs/monitor.log"

	// 로그 디렉토리 생성
	if err := os.MkdirAll("./logs", 0755); err != nil {
		app.logger.Error("모니터링 로그 디렉토리 생성 실패", err, nil)
		return
	}

	// 로그 파일 생성
	file, err := os.OpenFile(monitorLogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		app.logger.Error("모니터링 로그 파일 생성 실패", err, nil)
		return
	}

	// 간단한 로거 생성 (파일에만 출력)
	monitorLogger := &SimpleMonitorLogger{
		file: file,
	}

	app.monitorLogger = monitorLogger
	app.logger.Info("모니터링 로거 초기화 완료", map[string]interface{}{
		"log_file": monitorLogFile,
	})
}

// EnableMonitoring은 실시간 모니터링을 활성화합니다.
func (app *Application) EnableMonitoring() {
	// 모니터링 전용 로거 초기화
	if app.monitorLogger == nil {
		app.initMonitorLogger()
	}

	app.monitoringEnabled = true
	app.monitoringTicker = time.NewTicker(5 * time.Second) // 5초마다 업데이트

	app.wg.Add(1)
	go func() {
		defer app.wg.Done()
		app.runMonitoring()
	}()

	app.logger.Info("실시간 모니터링 활성화", map[string]interface{}{
		"interval": "5초",
	})
}

// DisableMonitoring은 실시간 모니터링을 비활성화합니다.
func (app *Application) DisableMonitoring() {
	app.monitoringEnabled = false
	if app.monitoringTicker != nil {
		app.monitoringTicker.Stop()
		app.monitoringTicker = nil
	}

	app.logger.Info("실시간 모니터링 비활성화", nil)
}

// runMonitoring은 실시간 모니터링을 실행합니다.
func (app *Application) runMonitoring() {
	for {
		select {
		case <-app.ctx.Done():
			return
		case <-app.monitoringTicker.C:
			if app.monitoringEnabled {
				timestamp := time.Now().Format("2006-01-02 15:04:05")

				// Connection Pool 상태
				app.logConnectionPoolStatus(timestamp)
				app.updateDatabaseMetrics()

				// Filecoin ChainHead
				app.logFilecoinChainHead(timestamp)
				app.updateFilecoinWatcherMetrics()

				// Ethereum GetLatestBlockNumber
				app.logEthereumBlockNumber(timestamp)
				app.updateEthereumWatcherMetrics()

				// Worker 메트릭 업데이트
				app.updateWorkerMetrics()
			}
		}
	}
}

// logConnectionPoolStatus는 Connection Pool 상태를 로그 형식으로 출력합니다.
func (app *Application) logConnectionPoolStatus(timestamp string) {
	if app.db == nil {
		app.logMonitorData("CONNECTION_POOL", "데이터베이스 연결 없음", timestamp)
		return
	}

	stats := app.db.Stats()
	app.logMonitorData("CONNECTION_POOL", fmt.Sprintf("OpenConnections=%d InUse=%d Idle=%d WaitCount=%d WaitDuration=%v",
		stats.OpenConnections, stats.InUse, stats.Idle, stats.WaitCount, stats.WaitDuration), timestamp)
}

// logFilecoinChainHead는 Filecoin ChainHead를 로그 형식으로 출력합니다.
func (app *Application) logFilecoinChainHead(timestamp string) {
	if app.filecoinService == nil {
		app.logMonitorData("FILECOIN_CHAINHEAD", "서비스 없음", timestamp)
		return
	}

	chainHead, err := app.filecoinService.GetChainHead(app.ctx)
	if err != nil {
		app.logMonitorData("FILECOIN_CHAINHEAD", fmt.Sprintf("조회 실패 - %v", err), timestamp)
		return
	}

	app.logMonitorData("FILECOIN_CHAINHEAD", fmt.Sprintf("Height=%d CidsCount=%d",
		chainHead.Height, len(chainHead.Cids)), timestamp)
}

// logEthereumBlockNumber는 Ethereum 최신 블록 번호를 로그 형식으로 출력합니다.
func (app *Application) logEthereumBlockNumber(timestamp string) {
	if app.ethereumService == nil {
		app.logMonitorData("ETHEREUM_BLOCKNUMBER", "서비스 없음", timestamp)
		return
	}

	blockNumber, err := app.ethereumService.GetLatestBlockNumber(app.ctx)
	if err != nil {
		app.logMonitorData("ETHEREUM_BLOCKNUMBER", fmt.Sprintf("조회 실패 - %v", err), timestamp)
		return
	}

	app.logMonitorData("ETHEREUM_BLOCKNUMBER", fmt.Sprintf("LatestBlockNumber=%d",
		blockNumber.Uint64()), timestamp)
}

// updateDatabaseMetrics는 데이터베이스 메트릭을 업데이트합니다.
func (app *Application) updateDatabaseMetrics() {
	if app.db == nil {
		return
	}

	stats := app.db.Stats()
	app.metrics.RecordDatabaseConnection("mariadb", stats.InUse, stats.Idle)
}

// updateFilecoinWatcherMetrics는 Filecoin Watcher 메트릭을 업데이트합니다.
func (app *Application) updateFilecoinWatcherMetrics() {
	if app.filecoinService == nil {
		return
	}

	// 실제 구현에서는 BlockListener에서 정보를 가져와야 함
	// 여기서는 예시로 고정값 사용
	app.metrics.RecordWatcherMetrics("filecoin", 3146223, 1)
}

// updateEthereumWatcherMetrics는 Ethereum Watcher 메트릭을 업데이트합니다.
func (app *Application) updateEthereumWatcherMetrics() {
	if app.ethereumService == nil {
		return
	}

	// 실제 구현에서는 BlockListener에서 정보를 가져와야 함
	// 여기서는 예시로 고정값 사용
	app.metrics.RecordWatcherMetrics("ethereum", 9513359, 1)
}

// updateWorkerMetrics는 워커 메트릭을 업데이트합니다.
func (app *Application) updateWorkerMetrics() {
	if app.queueService == nil {
		return
	}

	// Queue Service에서 워커 정보 가져오기
	workerCount := app.queueService.GetWorkerCount()
	app.metrics.SetWorkerCount("queue", workerCount)

	// 각 워커의 상태 확인 및 메트릭 업데이트
	app.checkWorkerStatus()
}

// checkWorkerStatus는 워커 상태를 확인하고 로그를 출력합니다.
func (app *Application) checkWorkerStatus() {
	if app.queueService == nil {
		return
	}

	// 워커 상태 확인
	workerStatuses := app.queueService.GetWorkerStatuses()

	for _, status := range workerStatuses {
		app.logger.Debug("워커 상태 확인", map[string]interface{}{
			"worker_id":       status.ID,
			"running":         status.Running,
			"tasks_processed": status.TasksProcessed,
			"tasks_failed":    status.TasksFailed,
		})
	}
}

// logMonitorData는 모니터링 데이터를 별도 파일에 로깅합니다.
func (app *Application) logMonitorData(metricType, data, timestamp string) {
	if app.monitorLogger != nil {
		app.monitorLogger.Info(fmt.Sprintf("%s: %s", metricType, data), nil)
	}
}

// createTransactionViews는 네트워크별 TransactionView를 생성합니다.
func (app *Application) createTransactionViews() (map[string]interfaces.TransactionView, error) {
	views := make(map[string]interfaces.TransactionView)

	// Filecoin TransactionView 생성
	if app.filecoinRpcClient != nil {
		filecoinView, err := filecoin.NewTransactionView(app.filecoinRpcClient, app.logger)
		if err != nil {
			return nil, fmt.Errorf("Filecoin TransactionView 생성 실패: %w", err)
		}
		views["filecoin"] = filecoinView
		views["FIL"] = filecoinView // 대문자 별칭
		app.logger.Info("Filecoin TransactionView 생성 완료", nil)
	}

	// Ethereum TransactionView 생성
	if app.ethereumRpcClient != nil {
		ethereumView, err := ethereum.NewTransactionView(app.ethereumRpcClient, app.logger, &app.config.Blockchain.Ethereum)
		if err != nil {
			return nil, fmt.Errorf("Ethereum TransactionView 생성 실패: %w", err)
		}
		views["ethereum"] = ethereumView
		views["ETH"] = ethereumView // 대문자 별칭
		app.logger.Info("Ethereum TransactionView 생성 완료", nil)
	}

	if len(views) == 0 {
		return nil, fmt.Errorf("사용 가능한 TransactionView가 없습니다")
	}

	app.logger.Info("TransactionView 초기화 완료", map[string]interface{}{
		"count": len(views) / 2, // 별칭 제외한 실제 개수
	})

	return views, nil
}

// createAdminWithdrawService는 AdminWithdrawService를 생성합니다.
func (app *Application) createAdminWithdrawService(
	supportedAssetsRepo *repository.SupportedAssetsRepository,
	companyFeeRepo *repository.CompanyFeeRepository,
) (*admin.AdminWithdrawService, error) {
	app.logger.Info("AdminWithdrawService 생성 시작", nil)

	// 필수 의존성 확인
	if app.db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 없습니다")
	}
	if app.msigQueueRepository == nil {
		return nil, fmt.Errorf("MsigQueueRepository가 없습니다")
	}
	if app.transactionRepository == nil {
		return nil, fmt.Errorf("TransactionRepository가 없습니다")
	}
	if app.taskRepository == nil {
		return nil, fmt.Errorf("TaskRepository가 없습니다")
	}
	if companyFeeRepo == nil {
		return nil, fmt.Errorf("CompanyFeeRepository가 없습니다")
	}
	if supportedAssetsRepo == nil {
		return nil, fmt.Errorf("SupportedAssetsRepository가 없습니다")
	}
	if app.companyMsigRepository == nil {
		return nil, fmt.Errorf("CompanyMsigRepository가 없습니다")
	}

	// MultisigService 생성
	// Filecoin: 실제 구현 사용
	var filecoinProposer multisig.FilecoinProposerService
	var filecoinApprover multisig.FilecoinApproverService
	if app.filecoinRpcClient != nil && app.filKmsSigner != nil {
		// Admin Key ID는 config에서 가져옴 (환경 변수: SUB_AWS_KEY_ID, MAIN_AWS_KEY_ID)
		subAdminKeyID := app.config.KMS.User.KeyId   // SUB_AWS_KEY_ID (Propose용)
		mainAdminKeyID := app.config.KMS.Admin.KeyId // MAIN_AWS_KEY_ID (Approve용)

		filecoinMultisigService, err := multisig.NewFilecoinMultisigService(
			app.logger,
			app.filecoinRpcClient,
			app.filKmsSigner,
			app.companyMsigRepository,
			subAdminKeyID,
			mainAdminKeyID,
		)
		if err != nil {
			app.logger.Warn("FilecoinMultisigService 생성 실패, stub 사용", map[string]interface{}{
				"error": err.Error(),
			})
			// Fallback to stub
			filecoinStub, _ := multisig.NewFilecoinMultisigStub(app.logger)
			filecoinProposer = filecoinStub
			filecoinApprover = filecoinStub
		} else {
			filecoinProposer = filecoinMultisigService
			filecoinApprover = filecoinMultisigService
		}
	} else {
		app.logger.Info("Filecoin RPC 또는 KMS Signer가 없어서 stub 사용", nil)
		filecoinStub, _ := multisig.NewFilecoinMultisigStub(app.logger)
		filecoinProposer = filecoinStub
		filecoinApprover = filecoinStub
	}

	// Ethereum: 실제 구현 사용
	var ethereumProposer multisig.EthereumProposerService
	var ethereumApprover multisig.EthereumApproverService
	if app.ethereumRpcClient != nil && app.kmsSigner != nil {
		// Admin Key ID는 config에서 가져옴 (환경 변수: SUB_AWS_KEY_ID, MAIN_AWS_KEY_ID)
		subAdminKeyID := app.config.KMS.User.KeyId   // SUB_AWS_KEY_ID (Propose용)
		mainAdminKeyID := app.config.KMS.Admin.KeyId // MAIN_AWS_KEY_ID (Approve용)

		ethereumMultisigService := multisig.NewEthereumMultisigService(
			app.ethereumRpcClient,
			app.kmsSigner,
			app.companyMsigRepository,
			app.logger,
			subAdminKeyID,
			mainAdminKeyID,
		)
		ethereumProposer = ethereumMultisigService
		ethereumApprover = ethereumMultisigService
	} else {
		app.logger.Info("Ethereum RPC 또는 KMS Signer가 없어서 stub 사용", nil)
		ethereumStub, _ := multisig.NewEthereumMultisigStub(app.logger)
		ethereumProposer = ethereumStub
		ethereumApprover = ethereumStub
	}

	multisigService, err := multisig.NewMultisigService(
		app.logger,
		filecoinProposer,
		filecoinApprover,
		ethereumProposer,
		ethereumApprover,
	)
	if err != nil {
		return nil, fmt.Errorf("MultisigService 생성 실패: %w", err)
	}

	// AdminWithdrawService 생성
	adminWithdrawService, err := admin.NewAdminWithdrawService(
		app.db,
		app.logger,
		app.msigQueueRepository,
		*app.transactionRepository,
		app.taskRepository,
		companyFeeRepo,
		supportedAssetsRepo,
		app.companyMsigRepository,
		multisigService,
		multisigService,
	)
	if err != nil {
		return nil, fmt.Errorf("AdminWithdrawService 생성 실패: %w", err)
	}

	app.logger.Info("AdminWithdrawService 생성 완료", nil)
	return adminWithdrawService, nil
}
