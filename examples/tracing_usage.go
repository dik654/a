package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/infrastructure/tracing"
	"new-fm-go-rpc/internal/app/repository"
)

// 예시: Worker에 추적 기능 추가
func ExampleWorkerWithTracing(
	ctx context.Context,
	tracer *tracing.WorkflowTracer,
	taskRepo *repository.TaskRepository,
	task *repository.Task,
) error {
	// 1. 전체 워크플로우 추적 시작
	return tracer.TraceWorkflow(ctx, "process_task", "worker", &task.ID, func(ctx context.Context) error {

		// 2. Preflight 단계 추적
		if err := tracer.TraceSpan(ctx, "validate_transaction", "preflight", tracing.StepPreflight, func(ctx context.Context) error {
			// Preflight 로직 실행
			time.Sleep(100 * time.Millisecond) // 시뮬레이션
			return nil
		}); err != nil {
			return err
		}

		// 3. Executor 단계 추적
		if err := tracer.TraceSpan(ctx, "execute_transaction", "executor", tracing.StepExecutor, func(ctx context.Context) error {
			// Executor 로직 실행
			time.Sleep(200 * time.Millisecond) // 시뮬레이션

			// 성능 메트릭 기록
			tracer.RecordMetric(ctx, "transaction_gas_used", 21000, "gas", map[string]interface{}{
				"transaction_type": "user_pool_deposit",
				"network":          "ETH",
			})

			return nil
		}); err != nil {
			return err
		}

		// 4. BlockListener 단계 추적
		if err := tracer.TraceSpan(ctx, "monitor_confirmation", "block_listener", tracing.StepBlockListener, func(ctx context.Context) error {
			// BlockListener 로직 실행
			time.Sleep(50 * time.Millisecond) // 시뮬레이션
			return nil
		}); err != nil {
			return err
		}

		// 5. Finalizer 단계 추적
		if err := tracer.TraceSpan(ctx, "finalize_transaction", "finalizer", tracing.StepFinalizer, func(ctx context.Context) error {
			// Finalizer 로직 실행
			time.Sleep(100 * time.Millisecond) // 시뮬레이션
			return nil
		}); err != nil {
			return err
		}

		return nil
	})
}

// 예시: 추적 시스템 초기화
func ExampleInitializeTracing(logger logger.Logger, db *sql.DB) (*tracing.WorkflowTracer, error) {
	// 1. 추적 컴포넌트 생성
	traceManager := tracing.NewTraceManager()
	workflowLogger := tracing.NewWorkflowLogger(logger)
	traceRepo := tracing.NewTraceRepository(db, logger)

	// 2. 워크플로우 추적기 생성
	tracer := tracing.NewWorkflowTracer(traceManager, workflowLogger, traceRepo, logger)

	return tracer, nil
}

// 예시: 추적 데이터 조회
func ExampleQueryTraces(traceRepo *tracing.TraceRepository, taskID int64) {
	ctx := context.Background()

	// 작업 ID로 추적 정보 조회
	traces, err := traceRepo.GetTracesByTaskID(ctx, taskID)
	if err != nil {
		fmt.Printf("추적 정보 조회 실패: %v\n", err)
		return
	}

	fmt.Printf("작업 %d의 추적 정보:\n", taskID)
	for _, trace := range traces {
		fmt.Printf("- Trace ID: %s\n", trace.TraceID)
		fmt.Printf("- Operation: %s\n", trace.Operation)
		fmt.Printf("- Component: %s\n", trace.Component)
		fmt.Printf("- Duration: %s\n", trace.GetDuration())
		fmt.Printf("- Attributes: %+v\n", trace.Attributes)
		fmt.Println()
	}
}

// 예시: 성능 분석 쿼리
func ExamplePerformanceAnalysis(db *sql.DB) {
	query := `
		SELECT 
			trace_id,
			task_id,
			component,
			total_duration_ms,
			step,
			step_duration_ms,
			step_percentage
		FROM performance_analysis
		WHERE task_id = ?
		ORDER BY start_time DESC
		LIMIT 10
	`

	// 실제 구현에서는 이 쿼리를 실행하여 성능 분석 결과를 조회
	fmt.Printf("성능 분석 쿼리: %s\n", query)
}
