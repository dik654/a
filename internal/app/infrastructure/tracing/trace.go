package tracing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"
)

// TraceID는 고유한 추적 ID입니다.
type TraceID string

// SpanID는 개별 작업의 ID입니다.
type SpanID string

// TraceContext는 추적 컨텍스트를 담는 구조체입니다.
type TraceContext struct {
	TraceID    TraceID
	SpanID     SpanID
	ParentID   *SpanID
	StartTime  time.Time
	EndTime    *time.Time
	Operation  string
	Component  string
	Attributes map[string]interface{}
}

// TraceManager는 추적을 관리하는 구조체입니다.
type TraceManager struct {
	traces map[TraceID]*TraceContext
}

// NewTraceManager는 새로운 TraceManager를 생성합니다.
func NewTraceManager() *TraceManager {
	return &TraceManager{
		traces: make(map[TraceID]*TraceContext),
	}
}

// GenerateTraceID는 새로운 TraceID를 생성합니다.
func GenerateTraceID() TraceID {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return TraceID(hex.EncodeToString(bytes))
}

// GenerateSpanID는 새로운 SpanID를 생성합니다.
func GenerateSpanID() SpanID {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return SpanID(hex.EncodeToString(bytes))
}

// StartTrace는 새로운 추적을 시작합니다.
func (tm *TraceManager) StartTrace(operation string, component string) *TraceContext {
	traceID := GenerateTraceID()
	spanID := GenerateSpanID()

	ctx := &TraceContext{
		TraceID:    traceID,
		SpanID:     spanID,
		StartTime:  time.Now(),
		Operation:  operation,
		Component:  component,
		Attributes: make(map[string]interface{}),
	}

	tm.traces[traceID] = ctx
	return ctx
}

// StartSpan은 기존 추적에 새로운 스팬을 시작합니다.
func (tm *TraceManager) StartSpan(traceID TraceID, operation string, component string) *TraceContext {
	parent, exists := tm.traces[traceID]
	if !exists {
		return nil
	}

	spanID := GenerateSpanID()
	ctx := &TraceContext{
		TraceID:    traceID,
		SpanID:     spanID,
		ParentID:   &parent.SpanID,
		StartTime:  time.Now(),
		Operation:  operation,
		Component:  component,
		Attributes: make(map[string]interface{}),
	}

	return ctx
}

// EndSpan은 스팬을 종료합니다.
func (ctx *TraceContext) EndSpan() {
	now := time.Now()
	ctx.EndTime = &now
}

// AddAttribute는 속성을 추가합니다.
func (ctx *TraceContext) AddAttribute(key string, value interface{}) {
	ctx.Attributes[key] = value
}

// GetDuration은 스팬의 지속 시간을 반환합니다.
func (ctx *TraceContext) GetDuration() time.Duration {
	if ctx.EndTime == nil {
		return time.Since(ctx.StartTime)
	}
	return ctx.EndTime.Sub(ctx.StartTime)
}

// ToMap은 TraceContext를 맵으로 변환합니다.
func (ctx *TraceContext) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"trace_id":   string(ctx.TraceID),
		"span_id":    string(ctx.SpanID),
		"operation":  ctx.Operation,
		"component":  ctx.Component,
		"start_time": ctx.StartTime.Format(time.RFC3339),
		"duration":   ctx.GetDuration().String(),
	}

	if ctx.ParentID != nil {
		result["parent_id"] = string(*ctx.ParentID)
	}

	if ctx.EndTime != nil {
		result["end_time"] = ctx.EndTime.Format(time.RFC3339)
	}

	// Attributes 추가
	for k, v := range ctx.Attributes {
		result[k] = v
	}

	return result
}

// ContextKey는 컨텍스트 키입니다.
type ContextKey string

const (
	TraceContextKey ContextKey = "trace_context"
)

// WithTraceContext는 컨텍스트에 TraceContext를 추가합니다.
func WithTraceContext(ctx context.Context, traceCtx *TraceContext) context.Context {
	return context.WithValue(ctx, TraceContextKey, traceCtx)
}

// GetTraceContext는 컨텍스트에서 TraceContext를 가져옵니다.
func GetTraceContext(ctx context.Context) *TraceContext {
	if traceCtx, ok := ctx.Value(TraceContextKey).(*TraceContext); ok {
		return traceCtx
	}
	return nil
}
