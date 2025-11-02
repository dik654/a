package logger

import (
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

// LogrusTransactionLogger는 logrus 기반 트랜잭션 전용 로거입니다.
type LogrusTransactionLogger struct {
	logger *logrus.Logger
}

// NewLogrusTransactionLogger는 새로운 LogrusTransactionLogger를 생성합니다.
func NewLogrusTransactionLogger(logDirectory string) *LogrusTransactionLogger {
	log := logrus.New()
	log.SetLevel(logrus.InfoLevel)
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	// 트랜잭션 로그 파일 설정 (날짜별로 분리)
	if logDirectory != "" {
		transactionLogFile := fmt.Sprintf("%s/transaction-%s.log", logDirectory, time.Now().Format("2006-01-02"))
		lumberjackLogger := &lumberjack.Logger{
			Filename:   transactionLogFile,
			MaxSize:    100, // megabytes
			MaxBackups: 3,
			MaxAge:     28, // days
			Compress:   true,
		}
		log.SetOutput(lumberjackLogger)
	}

	return &LogrusTransactionLogger{logger: log}
}

// LogTransaction은 트랜잭션 로그를 기록합니다.
func (tl *LogrusTransactionLogger) LogTransaction(
	level string,
	message string,
	taskID string,
	txHash string,
	network string,
	fields map[string]interface{},
) {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	fields["task_id"] = taskID
	fields["tx_hash"] = txHash
	fields["network"] = network
	fields["timestamp"] = time.Now().Format(time.RFC3339)

	switch level {
	case "info":
		tl.logger.WithFields(fields).Info(message)
	case "warn":
		tl.logger.WithFields(fields).Warn(message)
	case "error":
		tl.logger.WithFields(fields).Error(message)
	case "debug":
		tl.logger.WithFields(fields).Debug(message)
	default:
		tl.logger.WithFields(fields).Info(message)
	}
}

// LogTransactionStart는 트랜잭션 시작을 로깅합니다.
func (tl *LogrusTransactionLogger) LogTransactionStart(taskID, txHash, network string, fields map[string]interface{}) {
	tl.LogTransaction("info", "Transaction started", taskID, txHash, network, fields)
}

// LogTransactionEnd는 트랜잭션 종료를 로깅합니다.
func (tl *LogrusTransactionLogger) LogTransactionEnd(taskID, txHash, network string, success bool, fields map[string]interface{}) {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	fields["success"] = success

	status := "completed"
	if !success {
		status = "failed"
	}

	tl.LogTransaction("info", fmt.Sprintf("Transaction %s", status), taskID, txHash, network, fields)
}

// LogTransactionError는 트랜잭션 에러를 로깅합니다.
func (tl *LogrusTransactionLogger) LogTransactionError(taskID, txHash, network string, err error, fields map[string]interface{}) {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	fields["error"] = err.Error()

	tl.LogTransaction("error", "Transaction error", taskID, txHash, network, fields)
}
