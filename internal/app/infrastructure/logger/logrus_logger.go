package logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sirupsen/logrus"

	"new-fm-go-rpc/internal/app/config"
)

// LogrusLogger는 Logrus를 사용한 Logger 구현입니다.
type LogrusLogger struct {
	logger *logrus.Logger
	level  Level
}

// CustomFormatter는 시간을 맨 앞에 표시하는 커스텀 포맷터입니다.
type CustomFormatter struct {
	TimestampFormat string
}

// Format은 로그 포맷을 정의합니다.
func (f *CustomFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	timestamp := entry.Time.Format(f.TimestampFormat)

	// 시간을 맨 앞에 배치
	var fields []string
	for key, value := range entry.Data {
		fields = append(fields, fmt.Sprintf("%s=%v", key, value))
	}

	var logLine string
	if len(fields) > 0 {
		logLine = fmt.Sprintf("%s %s %s %s\n", timestamp, strings.ToUpper(entry.Level.String()), entry.Message, strings.Join(fields, " "))
	} else {
		logLine = fmt.Sprintf("%s %s %s\n", timestamp, strings.ToUpper(entry.Level.String()), entry.Message)
	}

	return []byte(logLine), nil
}

// FileHook은 파일에 로그를 쓰는 Hook입니다.
type FileHook struct {
	file      *os.File
	formatter *CustomFormatter
}

// Levels는 Hook이 적용될 로그 레벨을 반환합니다.
func (hook *FileHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// Fire는 로그 이벤트를 처리합니다.
func (hook *FileHook) Fire(entry *logrus.Entry) error {
	line, err := hook.formatter.Format(entry)
	if err != nil {
		return err
	}
	_, err = hook.file.Write(line)
	if err != nil {
		return err
	}
	// 파일에 즉시 쓰기
	return hook.file.Sync()
}

// NewLogrusLogger는 새로운 LogrusLogger를 생성합니다.
func NewLogrusLogger(config *config.LoggingConfig) (*LogrusLogger, error) {
	logger := logrus.New()

	// 로그 레벨 설정
	level, err := parseLevel(config.Level)
	if err != nil {
		return nil, fmt.Errorf("로그 레벨 파싱 실패: %w", err)
	}

	// 우리의 Level을 Logrus Level로 변환
	var logrusLevel logrus.Level
	switch level {
	case DebugLevel:
		logrusLevel = logrus.DebugLevel
	case InfoLevel:
		logrusLevel = logrus.InfoLevel
	case WarnLevel:
		logrusLevel = logrus.WarnLevel
	case ErrorLevel:
		logrusLevel = logrus.ErrorLevel
	case FatalLevel:
		logrusLevel = logrus.FatalLevel
	default:
		logrusLevel = logrus.InfoLevel
	}
	logger.SetLevel(logrusLevel)

	// 로그 포맷 설정
	if strings.ToLower(config.Format) == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	} else {
		// 시간을 맨 앞에 표시하는 커스텀 포맷터 사용
		logger.SetFormatter(&CustomFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}

	// 로그 파일 설정
	if config.Directory != "" {
		if err := os.MkdirAll(config.Directory, 0755); err != nil {
			return nil, fmt.Errorf("로그 디렉토리 생성 실패: %w", err)
		}

		// 시스템 로그 파일 설정 (날짜별로 분리)
		logFile := filepath.Join(config.Directory, fmt.Sprintf("system-%s.log", time.Now().Format("2006-01-02")))

		// 파일 출력 설정 - 직접 파일 사용
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("로그 파일 열기 실패: %w", err)
		}

		// stdout으로만 출력
		logger.SetOutput(os.Stdout)

		// FileHook을 사용해서 파일에 로그 쓰기
		customFormatter := &CustomFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		}
		fileHook := &FileHook{
			file:      file,
			formatter: customFormatter,
		}
		logger.AddHook(fileHook)

		// 로그 파일 설정 확인을 위한 테스트 로그
		logger.Info("로거 초기화 완료 - 파일 출력 설정됨", map[string]interface{}{
			"log_file": logFile,
		})

		fmt.Printf("로그 파일 설정 완료: %s\n", logFile)
	} else {
		logger.SetOutput(os.Stdout)
		fmt.Println("로그 디렉토리가 설정되지 않음 - stdout으로만 출력")
	}

	return &LogrusLogger{
		logger: logger,
		level:  level,
	}, nil
}

// Debug는 디버그 레벨 로그를 출력합니다.
func (l *LogrusLogger) Debug(message string, fields map[string]interface{}) {
	l.logger.WithFields(convertFields(fields)).Debug(message)
}

// Info는 정보 레벨 로그를 출력합니다.
func (l *LogrusLogger) Info(message string, fields map[string]interface{}) {
	l.logger.WithFields(convertFields(fields)).Info(message)
}

// Warn은 경고 레벨 로그를 출력합니다.
func (l *LogrusLogger) Warn(message string, fields map[string]interface{}) {
	l.logger.WithFields(convertFields(fields)).Warn(message)
}

// Error는 에러 레벨 로그를 출력합니다.
func (l *LogrusLogger) Error(message string, err error, fields map[string]interface{}) {
	fieldsWithError := convertFields(fields)
	if err != nil {
		fieldsWithError["error"] = err.Error()
	}
	l.logger.WithFields(fieldsWithError).Error(message)
}

// Fatal은 치명적 에러 레벨 로그를 출력하고 프로그램을 종료합니다.
func (l *LogrusLogger) Fatal(message string, err error, fields map[string]interface{}) {
	fieldsWithError := convertFields(fields)
	if err != nil {
		fieldsWithError["error"] = err.Error()
	}
	l.logger.WithFields(fieldsWithError).Fatal(message)
}

// WithContext는 컨텍스트를 포함한 로거를 반환합니다.
func (l *LogrusLogger) WithContext(ctx context.Context) Logger {
	entry := l.logger.WithContext(ctx)
	return &LogrusLogger{
		logger: &logrus.Logger{
			Out:       entry.Logger.Out,
			Formatter: entry.Logger.Formatter,
			Hooks:     entry.Logger.Hooks,
			Level:     entry.Logger.Level,
			ExitFunc:  entry.Logger.ExitFunc,
		},
		level: l.level,
	}
}

// WithField는 필드를 포함한 로거를 반환합니다.
func (l *LogrusLogger) WithField(key string, value interface{}) Logger {
	entry := l.logger.WithField(key, value)
	return &LogrusLogger{
		logger: &logrus.Logger{
			Out:       entry.Logger.Out,
			Formatter: entry.Logger.Formatter,
			Hooks:     entry.Logger.Hooks,
			Level:     entry.Logger.Level,
			ExitFunc:  entry.Logger.ExitFunc,
		},
		level: l.level,
	}
}

// WithFields는 여러 필드를 포함한 로거를 반환합니다.
func (l *LogrusLogger) WithFields(fields map[string]interface{}) Logger {
	entry := l.logger.WithFields(convertFields(fields))
	return &LogrusLogger{
		logger: &logrus.Logger{
			Out:       entry.Logger.Out,
			Formatter: entry.Logger.Formatter,
			Hooks:     entry.Logger.Hooks,
			Level:     entry.Logger.Level,
			ExitFunc:  entry.Logger.ExitFunc,
		},
		level: l.level,
	}
}

// SetLevel은 로그 레벨을 설정합니다.
func (l *LogrusLogger) SetLevel(level Level) {
	l.level = level
	l.logger.SetLevel(logrus.Level(level))
}

// GetLevel은 현재 로그 레벨을 반환합니다.
func (l *LogrusLogger) GetLevel() Level {
	return l.level
}

// parseLevel은 문자열을 Level로 변환합니다.
func parseLevel(level string) (Level, error) {
	switch strings.ToLower(level) {
	case "debug":
		return DebugLevel, nil
	case "info":
		return InfoLevel, nil
	case "warn", "warning":
		return WarnLevel, nil
	case "error":
		return ErrorLevel, nil
	case "fatal":
		return FatalLevel, nil
	default:
		return InfoLevel, fmt.Errorf("알 수 없는 로그 레벨: %s", level)
	}
}

// convertFields는 Fields를 logrus.Fields로 변환합니다.
func convertFields(fields map[string]interface{}) logrus.Fields {
	if fields == nil {
		return logrus.Fields{}
	}
	return logrus.Fields(fields)
}

// GetLogrusLogger는 내부 logrus.Logger를 반환합니다.
func (l *LogrusLogger) GetLogrusLogger() *logrus.Logger {
	return l.logger
}
