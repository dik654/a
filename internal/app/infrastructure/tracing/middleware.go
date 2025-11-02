package tracing

import (
	"context"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// WorkflowTracer는 워크플로우 추적을 위한 미들웨어입니다.
type WorkflowTracer struct {
	traceManager   *TraceManager
	workflowLogger *WorkflowLogger
	traceRepo      *TraceRepository
	logger         logger.Logger
}

// NewWorkflowTracer는 새로운 WorkflowTracer를 생성합니다.
func NewWorkflowTracer(
	traceManager *TraceManager,
	workflowLogger *WorkflowLogger,
	traceRepo *TraceRepository,
	logger logger.Logger,
) *WorkflowTracer {
	return &WorkflowTracer{
		traceManager:   traceManager,
		workflowLogger: workflowLogger,
		traceRepo:      traceRepo,
		logger:         logger,
	}
}

// TraceWorkflow는 워크플로우 전체를 추적합니다.
func (wt *WorkflowTracer) TraceWorkflow(
	ctx context.Context,
	operation string,
	component string,
	taskID *int64,
	fn func(ctx context.Context) error,
) error {
	// 워크플로우 추적 시작
	traceCtx := wt.traceManager.StartTrace(operation, component)
	if taskID != nil {
		traceCtx.AddAttribute("task_id", *taskID)
	}

	// 컨텍스트에 추적 정보 추가
	ctx = WithTraceContext(ctx, traceCtx)

	// 워크플로우 로깅
	wt.workflowLogger.LogWorkflowStep(ctx, StepUserRequest, "워크플로우 시작", map[string]interface{}{
		"operation": operation,
		"component": component,
	})

	// 데이터베이스에 추적 정보 저장
	if err := wt.traceRepo.SaveTrace(ctx, traceCtx, taskID); err != nil {
		wt.logger.Warn("추적 정보 저장 실패", map[string]interface{}{
			"trace_id": traceCtx.TraceID,
			"error":    err.Error(),
		})
	}

	// 워크플로우 실행
	startTime := time.Now()
	err := fn(ctx)
	duration := time.Since(startTime)

	// 추적 완료
	traceCtx.EndSpan()
	traceCtx.AddAttribute("duration_ms", duration.Milliseconds())
	traceCtx.AddAttribute("success", err == nil)

	// 최종 상태 업데이트
	if err != nil {
		wt.workflowLogger.LogWorkflowError(ctx, StepFailed, err, "워크플로우 실패", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		wt.workflowLogger.LogWorkflowStep(ctx, StepCompleted, "워크플로우 완료", map[string]interface{}{
			"duration_ms": duration.Milliseconds(),
		})
	}

	// 데이터베이스 업데이트
	if err := wt.traceRepo.SaveTrace(ctx, traceCtx, taskID); err != nil {
		wt.logger.Warn("추적 정보 업데이트 실패", map[string]interface{}{
			"trace_id": traceCtx.TraceID,
			"error":    err.Error(),
		})
	}

	// 워크플로우 요약 로깅
	wt.workflowLogger.LogWorkflowSummary(ctx, *taskID, err == nil)

	return err
}

// TraceSpan은 개별 스팬을 추적합니다.
func (wt *WorkflowTracer) TraceSpan(
	ctx context.Context,
	operation string,
	component string,
	step WorkflowStep,
	fn func(ctx context.Context) error,
) error {
	parentTraceCtx := GetTraceContext(ctx)
	if parentTraceCtx == nil {
		// 부모 추적이 없으면 기본 로깅만 수행
		return fn(ctx)
	}

	// 스팬 시작
	spanCtx := wt.traceManager.StartSpan(parentTraceCtx.TraceID, operation, component)
	spanCtx.AddAttribute("step", string(step))

	// 스팬 컨텍스트로 함수 실행
	spanCtx.AddAttribute("start_time", time.Now().Format(time.RFC3339))

	wt.workflowLogger.LogWorkflowStep(ctx, step, fmt.Sprintf("%s 시작", operation), map[string]interface{}{
		"span_id":        spanCtx.SpanID,
		"parent_span_id": parentTraceCtx.SpanID,
	})

	// 데이터베이스에 스팬 저장
	if err := wt.traceRepo.SaveSpan(ctx, parentTraceCtx.TraceID, spanCtx); err != nil {
		wt.logger.Warn("스팬 저장 실패", map[string]interface{}{
			"trace_id": parentTraceCtx.TraceID,
			"span_id":  spanCtx.SpanID,
			"error":    err.Error(),
		})
	}

	// 스팬 실행
	startTime := time.Now()
	err := fn(ctx)
	duration := time.Since(startTime)

	// 스팬 완료
	spanCtx.EndSpan()
	spanCtx.AddAttribute("duration_ms", duration.Milliseconds())
	spanCtx.AddAttribute("success", err == nil)
	spanCtx.AddAttribute("end_time", time.Now().Format(time.RFC3339))

	// 스팬 로깅
	if err != nil {
		wt.workflowLogger.LogWorkflowError(ctx, step, err, fmt.Sprintf("%s 실패", operation), map[string]interface{}{
			"span_id": spanCtx.SpanID,
			"error":   err.Error(),
		})

		// 에러 저장
		if err := wt.traceRepo.SaveError(ctx, parentTraceCtx.TraceID, &spanCtx.SpanID, nil, "EXECUTION_ERROR", err.Error(), "processing_error", spanCtx.Attributes); err != nil {
			wt.logger.Warn("에러 저장 실패", map[string]interface{}{
				"trace_id": parentTraceCtx.TraceID,
				"span_id":  spanCtx.SpanID,
				"error":    err.Error(),
			})
		}
	} else {
		wt.workflowLogger.LogWorkflowStep(ctx, step, fmt.Sprintf("%s 완료", operation), map[string]interface{}{
			"span_id":     spanCtx.SpanID,
			"duration_ms": duration.Milliseconds(),
		})
	}

	// 스팬 업데이트
	if err := wt.traceRepo.SaveSpan(ctx, parentTraceCtx.TraceID, spanCtx); err != nil {
		wt.logger.Warn("스팬 업데이트 실패", map[string]interface{}{
			"trace_id": parentTraceCtx.TraceID,
			"span_id":  spanCtx.SpanID,
			"error":    err.Error(),
		})
	}

	return err
}

// RecordMetric은 성능 메트릭을 기록합니다.
func (wt *WorkflowTracer) RecordMetric(
	ctx context.Context,
	metricName string,
	metricValue float64,
	metricUnit string,
	attributes map[string]interface{},
) {
	traceCtx := GetTraceContext(ctx)
	if traceCtx == nil {
		return
	}

	// 메트릭 속성에 추적 정보 추가
	if attributes == nil {
		attributes = make(map[string]interface{})
	}
	attributes["trace_id"] = string(traceCtx.TraceID)
	attributes["component"] = traceCtx.Component
	attributes["operation"] = traceCtx.Operation

	// 데이터베이스에 메트릭 저장
	if err := wt.traceRepo.SaveMetric(ctx, traceCtx.TraceID, nil, metricName, metricValue, metricUnit, attributes); err != nil {
		wt.logger.Warn("메트릭 저장 실패", map[string]interface{}{
			"trace_id":     traceCtx.TraceID,
			"metric_name":  metricName,
			"metric_value": metricValue,
			"error":        err.Error(),
		})
	}

	// 워크플로우 로거로 메트릭 로깅
	wt.workflowLogger.LogPerformanceMetrics(ctx, map[string]interface{}{
		"metric_name":  metricName,
		"metric_value": metricValue,
		"metric_unit":  metricUnit,
	})
}
