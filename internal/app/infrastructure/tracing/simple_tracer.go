package tracing

import (
	"context"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// SimpleTracer는 간단한 추적 기능을 제공합니다.
type SimpleTracer struct {
	logger logger.Logger
}

// NewSimpleTracer는 새로운 SimpleTracer를 생성합니다.
func NewSimpleTracer(logger logger.Logger) *SimpleTracer {
	return &SimpleTracer{
		logger: logger,
	}
}

// LogWorkflowStep은 워크플로우 단계를 로깅합니다.
func (st *SimpleTracer) LogWorkflowStep(
	ctx context.Context,
	traceID string,
	step string,
	component string,
	message string,
	fields map[string]interface{},
) {
	if fields == nil {
		fields = make(map[string]interface{})
	}

	// 추적 정보 추가
	fields["trace_id"] = traceID
	fields["workflow_step"] = step
	fields["component"] = component
	fields["timestamp"] = time.Now().Format(time.RFC3339)

	st.logger.Info(message, fields)
}

// LogWorkflowError는 워크플로우 에러를 로깅합니다.
func (st *SimpleTracer) LogWorkflowError(
	ctx context.Context,
	traceID string,
	step string,
	component string,
	err error,
	message string,
	fields map[string]interface{},
) {
	if fields == nil {
		fields = make(map[string]interface{})
	}

	// 추적 정보 추가
	fields["trace_id"] = traceID
	fields["workflow_step"] = step
	fields["component"] = component
	fields["error"] = err.Error()
	fields["timestamp"] = time.Now().Format(time.RFC3339)

	st.logger.Error(message, err, fields)
}

// LogWorkflowSummary는 워크플로우 요약을 로깅합니다.
func (st *SimpleTracer) LogWorkflowSummary(
	ctx context.Context,
	traceID string,
	taskID int64,
	success bool,
	duration time.Duration,
	fields map[string]interface{},
) {
	if fields == nil {
		fields = make(map[string]interface{})
	}

	// 요약 정보 추가
	fields["trace_id"] = traceID
	fields["task_id"] = taskID
	fields["workflow_summary"] = true
	fields["success"] = success
	fields["total_duration"] = duration.String()
	fields["total_duration_ms"] = duration.Milliseconds()
	fields["timestamp"] = time.Now().Format(time.RFC3339)

	if success {
		st.logger.Info("워크플로우 완료", fields)
	} else {
		st.logger.Error("워크플로우 실패", fmt.Errorf("workflow failed"), fields)
	}
}

// LogPerformanceMetric은 성능 메트릭을 로깅합니다.
func (st *SimpleTracer) LogPerformanceMetric(
	ctx context.Context,
	traceID string,
	metricName string,
	metricValue interface{},
	metricUnit string,
	fields map[string]interface{},
) {
	if fields == nil {
		fields = make(map[string]interface{})
	}

	// 메트릭 정보 추가
	fields["trace_id"] = traceID
	fields["metric_name"] = metricName
	fields["metric_value"] = metricValue
	fields["metric_unit"] = metricUnit
	fields["timestamp"] = time.Now().Format(time.RFC3339)

	st.logger.Info("성능 메트릭", fields)
}
