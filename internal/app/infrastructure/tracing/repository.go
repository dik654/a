package tracing

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// TraceRepository는 워크플로우 추적 데이터를 관리하는 리포지토리입니다.
type TraceRepository struct {
	db     *sql.DB
	logger logger.Logger
}

// NewTraceRepository는 새로운 TraceRepository를 생성합니다.
func NewTraceRepository(db *sql.DB, logger logger.Logger) *TraceRepository {
	return &TraceRepository{
		db:     db,
		logger: logger,
	}
}

// SaveTrace는 워크플로우 추적을 저장합니다.
func (r *TraceRepository) SaveTrace(ctx context.Context, traceCtx *TraceContext, taskID *int64) error {
	query := `
		INSERT INTO workflow_traces (trace_id, task_id, operation, component, status, start_time, end_time, duration_ms, attributes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			status = VALUES(status),
			end_time = VALUES(end_time),
			duration_ms = VALUES(duration_ms),
			attributes = VALUES(attributes),
			updated_at = CURRENT_TIMESTAMP
	`

	status := "started"
	if traceCtx.EndTime != nil {
		status = "completed"
	}

	durationMs := int64(0)
	if traceCtx.EndTime != nil {
		durationMs = int64(traceCtx.EndTime.Sub(traceCtx.StartTime).Milliseconds())
	} else {
		durationMs = int64(time.Since(traceCtx.StartTime).Milliseconds())
	}

	attributesJSON, err := json.Marshal(traceCtx.Attributes)
	if err != nil {
		return fmt.Errorf("속성 JSON 변환 실패: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		string(traceCtx.TraceID),
		taskID,
		traceCtx.Operation,
		traceCtx.Component,
		status,
		traceCtx.StartTime,
		traceCtx.EndTime,
		durationMs,
		string(attributesJSON),
	)

	if err != nil {
		return fmt.Errorf("워크플로우 추적 저장 실패: %w", err)
	}

	return nil
}

// SaveSpan은 워크플로우 스팬을 저장합니다.
func (r *TraceRepository) SaveSpan(ctx context.Context, traceID TraceID, spanCtx *TraceContext) error {
	query := `
		INSERT INTO workflow_spans (trace_id, span_id, parent_span_id, operation, component, step, status, start_time, end_time, duration_ms, attributes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	status := "started"
	if spanCtx.EndTime != nil {
		status = "completed"
	}

	durationMs := int64(0)
	if spanCtx.EndTime != nil {
		durationMs = int64(spanCtx.EndTime.Sub(spanCtx.StartTime).Milliseconds())
	} else {
		durationMs = int64(time.Since(spanCtx.StartTime).Milliseconds())
	}

	attributesJSON, err := json.Marshal(spanCtx.Attributes)
	if err != nil {
		return fmt.Errorf("속성 JSON 변환 실패: %w", err)
	}

	var parentSpanID *string
	if spanCtx.ParentID != nil {
		parentID := string(*spanCtx.ParentID)
		parentSpanID = &parentID
	}

	_, err = r.db.ExecContext(ctx, query,
		string(traceID),
		string(spanCtx.SpanID),
		parentSpanID,
		spanCtx.Operation,
		spanCtx.Component,
		spanCtx.Operation, // step으로 사용
		status,
		spanCtx.StartTime,
		spanCtx.EndTime,
		durationMs,
		string(attributesJSON),
	)

	if err != nil {
		return fmt.Errorf("워크플로우 스팬 저장 실패: %w", err)
	}

	return nil
}

// SaveError는 워크플로우 에러를 저장합니다.
func (r *TraceRepository) SaveError(ctx context.Context, traceID TraceID, spanID *SpanID, taskID *int64, errorCode, errorMessage, errorType string, attributes map[string]interface{}) error {
	query := `
		INSERT INTO workflow_errors (trace_id, span_id, task_id, error_code, error_message, error_type, occurred_at, attributes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	attributesJSON, err := json.Marshal(attributes)
	if err != nil {
		return fmt.Errorf("속성 JSON 변환 실패: %w", err)
	}

	var spanIDStr *string
	if spanID != nil {
		spanIDStr = (*string)(spanID)
	}

	_, err = r.db.ExecContext(ctx, query,
		string(traceID),
		spanIDStr,
		taskID,
		errorCode,
		errorMessage,
		errorType,
		time.Now(),
		string(attributesJSON),
	)

	if err != nil {
		return fmt.Errorf("워크플로우 에러 저장 실패: %w", err)
	}

	return nil
}

// SaveMetric은 성능 메트릭을 저장합니다.
func (r *TraceRepository) SaveMetric(ctx context.Context, traceID TraceID, taskID *int64, metricName string, metricValue float64, metricUnit string, attributes map[string]interface{}) error {
	query := `
		INSERT INTO workflow_metrics (trace_id, task_id, metric_name, metric_value, metric_unit, recorded_at, attributes)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	attributesJSON, err := json.Marshal(attributes)
	if err != nil {
		return fmt.Errorf("속성 JSON 변환 실패: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		string(traceID),
		taskID,
		metricName,
		metricValue,
		metricUnit,
		time.Now(),
		string(attributesJSON),
	)

	if err != nil {
		return fmt.Errorf("성능 메트릭 저장 실패: %w", err)
	}

	return nil
}

// GetTraceByID는 ID로 워크플로우 추적을 조회합니다.
func (r *TraceRepository) GetTraceByID(ctx context.Context, traceID TraceID) (*TraceContext, error) {
	query := `
		SELECT trace_id, task_id, operation, component, status, start_time, end_time, duration_ms, attributes
		FROM workflow_traces
		WHERE trace_id = ?
	`

	var traceCtx TraceContext
	var taskID sql.NullInt64
	var endTime sql.NullTime
	var attributesJSON string

	err := r.db.QueryRowContext(ctx, query, string(traceID)).Scan(
		&traceCtx.TraceID,
		&taskID,
		&traceCtx.Operation,
		&traceCtx.Component,
		nil, // status는 무시
		&traceCtx.StartTime,
		&endTime,
		nil, // duration_ms는 무시
		&attributesJSON,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("추적을 찾을 수 없습니다: %s", traceID)
		}
		return nil, fmt.Errorf("워크플로우 추적 조회 실패: %w", err)
	}

	if endTime.Valid {
		traceCtx.EndTime = &endTime.Time
	}

	// JSON 속성 파싱
	if attributesJSON != "" {
		if err := json.Unmarshal([]byte(attributesJSON), &traceCtx.Attributes); err != nil {
			r.logger.Warn("속성 JSON 파싱 실패", map[string]interface{}{
				"trace_id": traceID,
				"error":    err.Error(),
			})
		}
	}

	return &traceCtx, nil
}

// GetTracesByTaskID는 작업 ID로 워크플로우 추적 목록을 조회합니다.
func (r *TraceRepository) GetTracesByTaskID(ctx context.Context, taskID int64) ([]*TraceContext, error) {
	query := `
		SELECT trace_id, task_id, operation, component, status, start_time, end_time, duration_ms, attributes
		FROM workflow_traces
		WHERE task_id = ?
		ORDER BY start_time DESC
	`

	rows, err := r.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("워크플로우 추적 목록 조회 실패: %w", err)
	}
	defer rows.Close()

	var traces []*TraceContext
	for rows.Next() {
		var traceCtx TraceContext
		var taskID sql.NullInt64
		var endTime sql.NullTime
		var attributesJSON string

		err := rows.Scan(
			&traceCtx.TraceID,
			&taskID,
			&traceCtx.Operation,
			&traceCtx.Component,
			nil, // status는 무시
			&traceCtx.StartTime,
			&endTime,
			nil, // duration_ms는 무시
			&attributesJSON,
		)

		if err != nil {
			return nil, fmt.Errorf("워크플로우 추적 스캔 실패: %w", err)
		}

		if endTime.Valid {
			traceCtx.EndTime = &endTime.Time
		}

		// JSON 속성 파싱
		if attributesJSON != "" {
			if err := json.Unmarshal([]byte(attributesJSON), &traceCtx.Attributes); err != nil {
				r.logger.Warn("속성 JSON 파싱 실패", map[string]interface{}{
					"trace_id": traceCtx.TraceID,
					"error":    err.Error(),
				})
			}
		}

		traces = append(traces, &traceCtx)
	}

	return traces, nil
}
