package logger

import (
	"context"
)

// Level은 로그 레벨을 나타내는 타입입니다.
type Level int

const (
	// DebugLevel은 디버그 레벨입니다.
	DebugLevel Level = iota
	// InfoLevel은 정보 레벨입니다.
	InfoLevel
	// WarnLevel은 경고 레벨입니다.
	WarnLevel
	// ErrorLevel은 에러 레벨입니다.
	ErrorLevel
	// FatalLevel은 치명적 에러 레벨입니다.
	FatalLevel
)

// String은 로그 레벨을 문자열로 변환합니다.
func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "debug"
	case InfoLevel:
		return "info"
	case WarnLevel:
		return "warn"
	case ErrorLevel:
		return "error"
	case FatalLevel:
		return "fatal"
	default:
		return "unknown"
	}
}

// Logger는 로깅 인터페이스입니다.
type Logger interface {
	// Debug는 디버그 레벨 로그를 출력합니다.
	Debug(message string, fields map[string]interface{})

	// Info는 정보 레벨 로그를 출력합니다.
	Info(message string, fields map[string]interface{})

	// Warn은 경고 레벨 로그를 출력합니다.
	Warn(message string, fields map[string]interface{})

	// Error는 에러 레벨 로그를 출력합니다.
	Error(message string, err error, fields map[string]interface{})

	// Fatal은 치명적 에러 레벨 로그를 출력하고 프로그램을 종료합니다.
	Fatal(message string, err error, fields map[string]interface{})

	// WithContext는 컨텍스트를 포함한 로거를 반환합니다.
	WithContext(ctx context.Context) Logger

	// WithField는 필드를 포함한 로거를 반환합니다.
	WithField(key string, value interface{}) Logger

	// WithFields는 여러 필드를 포함한 로거를 반환합니다.
	WithFields(fields map[string]interface{}) Logger

	// SetLevel은 로그 레벨을 설정합니다.
	SetLevel(level Level)

	// GetLevel은 현재 로그 레벨을 반환합니다.
	GetLevel() Level
}

// TransactionLogger는 트랜잭션 로깅 인터페이스입니다.
type TransactionLogger interface {
	// LogTransaction은 트랜잭션을 로깅합니다.
	LogTransaction(ctx context.Context, transactionType string, data map[string]interface{}) error

	// LogTransactionStart는 트랜잭션 시작을 로깅합니다.
	LogTransactionStart(ctx context.Context, transactionType string, data map[string]interface{}) error

	// LogTransactionEnd는 트랜잭션 종료를 로깅합니다.
	LogTransactionEnd(ctx context.Context, transactionType string, success bool, data map[string]interface{}) error

	// LogTransactionError는 트랜잭션 에러를 로깅합니다.
	LogTransactionError(ctx context.Context, transactionType string, err error, data map[string]interface{}) error
}

// Fields는 로그 필드를 나타내는 타입입니다.
type Fields map[string]interface{}

// Entry는 로그 엔트리를 나타내는 구조체입니다.
type Entry struct {
	Level   Level
	Message string
	Fields  Fields
	Error   error
}

// NewFields는 새로운 Fields를 생성합니다.
func NewFields() Fields {
	return make(Fields)
}

// Add는 필드를 추가합니다.
func (f Fields) Add(key string, value interface{}) Fields {
	f[key] = value
	return f
}

// AddFields는 여러 필드를 추가합니다.
func (f Fields) AddFields(fields Fields) Fields {
	for k, v := range fields {
		f[k] = v
	}
	return f
}

// Clone은 Fields의 복사본을 생성합니다.
func (f Fields) Clone() Fields {
	clone := make(Fields)
	for k, v := range f {
		clone[k] = v
	}
	return clone
}
