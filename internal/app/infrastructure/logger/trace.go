package logger

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ContextKey는 context에 저장되는 키의 타입입니다.
type ContextKey string

const (
	// TraceIDKey는 트랜잭션 추적 ID를 저장하는 키입니다.
	TraceIDKey ContextKey = "trace_id"

	// RequestIDKey는 요청 ID를 저장하는 키입니다.
	RequestIDKey ContextKey = "request_id"

	// UserUUIDKey는 사용자 UUID를 저장하는 키입니다.
	UserUUIDKey ContextKey = "user_uuid"

	// StartTimeKey는 시작 시간을 저장하는 키입니다.
	StartTimeKey ContextKey = "start_time"
)

// GenerateTraceID는 새로운 추적 ID를 생성합니다.
// 형식: <timestamp>-<uuid>
func GenerateTraceID() string {
	timestamp := time.Now().Format("20060102150405")
	shortUUID := uuid.New().String()[:8]
	return fmt.Sprintf("%s-%s", timestamp, shortUUID)
}

// GenerateRequestID는 새로운 요청 ID를 생성합니다.
func GenerateRequestID() string {
	return uuid.New().String()
}

// WithTraceID는 context에 추적 ID를 추가합니다.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

// GetTraceID는 context에서 추적 ID를 가져옵니다.
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
		return traceID
	}
	return ""
}

// WithRequestID는 context에 요청 ID를 추가합니다.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}

// GetRequestID는 context에서 요청 ID를 가져옵니다.
func GetRequestID(ctx context.Context) string {
	if requestID, ok := ctx.Value(RequestIDKey).(string); ok {
		return requestID
	}
	return ""
}

// WithUserUUID는 context에 사용자 UUID를 추가합니다.
func WithUserUUID(ctx context.Context, userUUID string) context.Context {
	return context.WithValue(ctx, UserUUIDKey, userUUID)
}

// GetUserUUID는 context에서 사용자 UUID를 가져옵니다.
func GetUserUUID(ctx context.Context) string {
	if userUUID, ok := ctx.Value(UserUUIDKey).(string); ok {
		return userUUID
	}
	return ""
}

// WithStartTime는 context에 시작 시간을 추가합니다.
func WithStartTime(ctx context.Context, startTime time.Time) context.Context {
	return context.WithValue(ctx, StartTimeKey, startTime)
}

// GetStartTime는 context에서 시작 시간을 가져옵니다.
func GetStartTime(ctx context.Context) (time.Time, bool) {
	if startTime, ok := ctx.Value(StartTimeKey).(time.Time); ok {
		return startTime, true
	}
	return time.Time{}, false
}

// GetDurationMs는 context의 시작 시간부터 현재까지의 경과 시간을 밀리초로 반환합니다.
func GetDurationMs(ctx context.Context) int64 {
	if startTime, ok := GetStartTime(ctx); ok {
		return time.Since(startTime).Milliseconds()
	}
	return 0
}

// ContextFieldsBuilder는 context에서 로그 필드를 빌드하는 헬퍼입니다.
type ContextFieldsBuilder struct {
	ctx    context.Context
	fields *FieldBuilder
}

// NewContextFieldsBuilder는 새로운 ContextFieldsBuilder를 생성합니다.
func NewContextFieldsBuilder(ctx context.Context) *ContextFieldsBuilder {
	return &ContextFieldsBuilder{
		ctx:    ctx,
		fields: NewFieldBuilder(),
	}
}

// WithContextInfo는 context에서 추적 정보를 자동으로 추가합니다.
func (b *ContextFieldsBuilder) WithContextInfo() *ContextFieldsBuilder {
	if traceID := GetTraceID(b.ctx); traceID != "" {
		b.fields.WithTraceID(traceID)
	}
	if requestID := GetRequestID(b.ctx); requestID != "" {
		b.fields.WithCustom(FieldRequestID, requestID)
	}
	if userUUID := GetUserUUID(b.ctx); userUUID != "" {
		b.fields.WithUserUUID(userUUID)
	}
	return b
}

// WithDuration는 실행 시간을 자동으로 계산하여 추가합니다.
func (b *ContextFieldsBuilder) WithDuration() *ContextFieldsBuilder {
	if durationMs := GetDurationMs(b.ctx); durationMs > 0 {
		b.fields.WithDuration(durationMs)
	}
	return b
}

// WithOperation는 작업 이름을 추가합니다.
func (b *ContextFieldsBuilder) WithOperation(operation string) *ContextFieldsBuilder {
	b.fields.WithOperation(operation)
	return b
}

// WithComponent는 컴포넌트 이름을 추가합니다.
func (b *ContextFieldsBuilder) WithComponent(component string) *ContextFieldsBuilder {
	b.fields.WithComponent(component)
	return b
}

// WithError는 에러 정보를 추가합니다.
func (b *ContextFieldsBuilder) WithError(err error) *ContextFieldsBuilder {
	b.fields.WithError(err)
	return b
}

// WithCustomFields는 커스텀 필드들을 추가합니다.
func (b *ContextFieldsBuilder) WithCustomFields(fields Fields) *ContextFieldsBuilder {
	for k, v := range fields {
		b.fields.WithCustom(k, v)
	}
	return b
}

// Build는 최종 Fields를 반환합니다.
func (b *ContextFieldsBuilder) Build() Fields {
	return b.fields.Build()
}

// LoggerWithContext는 context에서 추적 정보를 가진 로거를 반환하는 헬퍼 함수입니다.
func LoggerWithContext(ctx context.Context, logger Logger) Logger {
	fields := NewContextFieldsBuilder(ctx).WithContextInfo().Build()
	if len(fields) > 0 {
		return logger.WithFields(fields)
	}
	return logger
}

// InitTraceContext는 새로운 추적 context를 초기화합니다.
func InitTraceContext(ctx context.Context) context.Context {
	ctx = WithTraceID(ctx, GenerateTraceID())
	ctx = WithRequestID(ctx, GenerateRequestID())
	ctx = WithStartTime(ctx, time.Now())
	return ctx
}
