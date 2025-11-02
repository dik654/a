package tracing

import (
	"context"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// WorkflowStep는 워크플로우 단계를 나타냅니다.
type WorkflowStep string

const (
	// 사용자 요청 단계
	StepUserRequest WorkflowStep = "user_request"
	StepTaskCreated WorkflowStep = "task_created"

	// Worker 처리 단계
	StepWorkerStart    WorkflowStep = "worker_start"
	StepPreflight      WorkflowStep = "preflight"
	StepExecutor       WorkflowStep = "executor"
	StepWorkerComplete WorkflowStep = "worker_complete"

	// BlockListener 단계
	StepBlockListener WorkflowStep = "block_listener"
	StepFinalizer     WorkflowStep = "finalizer"

	// 완료 단계
	StepCompleted WorkflowStep = "completed"
	StepFailed    WorkflowStep = "failed"
)

// WorkflowLogger는 워크플로우 추적을 위한 로거입니다.
type WorkflowLogger struct {
	logger logger.Logger
}

// NewWorkflowLogger는 새로운 WorkflowLogger를 생성합니다.
func NewWorkflowLogger(logger logger.Logger) *WorkflowLogger {
	return &WorkflowLogger{
		logger: logger,
	}
}

// LogWorkflowStep은 워크플로우 단계를 로깅합니다.
func (wl *WorkflowLogger) LogWorkflowStep(
	ctx context.Context,
	step WorkflowStep,
	message string,
	fields map[string]interface{},
) {
	traceCtx := GetTraceContext(ctx)
	if traceCtx == nil {
		// TraceContext가 없으면 기본 로깅
		wl.logger.Info(message, fields)
		return
	}

	// TraceContext 정보를 포함한 로깅
	logFields := map[string]interface{}{
		"workflow_step": string(step),
		"trace_id":      string(traceCtx.TraceID),
		"span_id":       string(traceCtx.SpanID),
		"component":     traceCtx.Component,
		"operation":     traceCtx.Operation,
	}

	// 기존 필드와 병합
	for k, v := range fields {
		logFields[k] = v
	}

	// 단계별 상세 정보 추가
	wl.addStepDetails(logFields, step, traceCtx)

	wl.logger.Info(message, logFields)
}

// LogWorkflowError는 워크플로우 에러를 로깅합니다.
func (wl *WorkflowLogger) LogWorkflowError(
	ctx context.Context,
	step WorkflowStep,
	err error,
	message string,
	fields map[string]interface{},
) {
	traceCtx := GetTraceContext(ctx)
	if traceCtx == nil {
		wl.logger.Error(message, err, fields)
		return
	}

	logFields := map[string]interface{}{
		"workflow_step": string(step),
		"trace_id":      string(traceCtx.TraceID),
		"span_id":       string(traceCtx.SpanID),
		"component":     traceCtx.Component,
		"operation":     traceCtx.Operation,
		"error":         err.Error(),
	}

	for k, v := range fields {
		logFields[k] = v
	}

	wl.addStepDetails(logFields, step, traceCtx)

	wl.logger.Error(message, err, logFields)
}

// addStepDetails는 단계별 상세 정보를 추가합니다.
func (wl *WorkflowLogger) addStepDetails(fields map[string]interface{}, step WorkflowStep, traceCtx *TraceContext) {
	fields["step_duration"] = traceCtx.GetDuration().String()
	fields["step_timestamp"] = time.Now().Format(time.RFC3339)

	// 단계별 특별한 정보 추가
	switch step {
	case StepUserRequest:
		fields["request_type"] = "user_pool_deposit"
		fields["request_source"] = "api"
	case StepTaskCreated:
		fields["task_status"] = "pending"
		fields["task_priority"] = "normal"
	case StepWorkerStart:
		fields["worker_action"] = "task_processing"
		fields["task_status"] = "processing"
	case StepPreflight:
		fields["validation_type"] = "transaction_validation"
		fields["validation_result"] = "success"
	case StepExecutor:
		fields["execution_type"] = "blockchain_transaction"
		fields["execution_result"] = "success"
	case StepBlockListener:
		fields["listener_action"] = "block_monitoring"
		fields["confirmation_status"] = "confirmed"
	case StepFinalizer:
		fields["finalization_type"] = "transaction_completion"
		fields["finalization_result"] = "success"
	case StepCompleted:
		fields["completion_status"] = "success"
		fields["total_duration"] = traceCtx.GetDuration().String()
	case StepFailed:
		fields["failure_reason"] = "processing_error"
		fields["retry_count"] = 0
	}
}

// LogWorkflowSummary는 워크플로우 요약을 로깅합니다.
func (wl *WorkflowLogger) LogWorkflowSummary(ctx context.Context, taskID int64, success bool) {
	traceCtx := GetTraceContext(ctx)
	if traceCtx == nil {
		return
	}

	summaryFields := map[string]interface{}{
		"workflow_summary": true,
		"trace_id":         string(traceCtx.TraceID),
		"task_id":          taskID,
		"success":          success,
		"total_duration":   traceCtx.GetDuration().String(),
		"start_time":       traceCtx.StartTime.Format(time.RFC3339),
		"end_time":         time.Now().Format(time.RFC3339),
		"component":        traceCtx.Component,
		"operation":        traceCtx.Operation,
	}

	if traceCtx.EndTime != nil {
		summaryFields["end_time"] = traceCtx.EndTime.Format(time.RFC3339)
	}

	// 모든 속성 포함
	for k, v := range traceCtx.Attributes {
		summaryFields[k] = v
	}

	if success {
		wl.logger.Info("워크플로우 완료", summaryFields)
	} else {
		wl.logger.Error("워크플로우 실패", fmt.Errorf("workflow failed"), summaryFields)
	}
}

// LogPerformanceMetrics는 성능 메트릭을 로깅합니다.
func (wl *WorkflowLogger) LogPerformanceMetrics(ctx context.Context, metrics map[string]interface{}) {
	traceCtx := GetTraceContext(ctx)
	if traceCtx == nil {
		return
	}

	perfFields := map[string]interface{}{
		"performance_metrics": true,
		"trace_id":            string(traceCtx.TraceID),
		"task_id":             metrics["task_id"],
		"total_duration":      traceCtx.GetDuration().String(),
	}

	// 성능 메트릭 추가
	for k, v := range metrics {
		perfFields[k] = v
	}

	wl.logger.Info("성능 메트릭", perfFields)
}
