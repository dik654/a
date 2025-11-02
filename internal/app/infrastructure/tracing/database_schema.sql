-- 워크플로우 추적을 위한 데이터베이스 스키마

-- 1. 워크플로우 추적 테이블
CREATE TABLE IF NOT EXISTS workflow_traces (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    trace_id VARCHAR(32) NOT NULL UNIQUE,
    task_id BIGINT,
    operation VARCHAR(100) NOT NULL,
    component VARCHAR(50) NOT NULL,
    status ENUM('started', 'in_progress', 'completed', 'failed') NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NULL,
    duration_ms INT NULL,
    attributes JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_trace_id (trace_id),
    INDEX idx_task_id (task_id),
    INDEX idx_component (component),
    INDEX idx_status (status),
    INDEX idx_start_time (start_time)
);

-- 2. 워크플로우 스팬 테이블 (세부 단계별 추적)
CREATE TABLE IF NOT EXISTS workflow_spans (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    trace_id VARCHAR(32) NOT NULL,
    span_id VARCHAR(16) NOT NULL,
    parent_span_id VARCHAR(16) NULL,
    operation VARCHAR(100) NOT NULL,
    component VARCHAR(50) NOT NULL,
    step VARCHAR(50) NOT NULL,
    status ENUM('started', 'completed', 'failed') NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NULL,
    duration_ms INT NULL,
    error_message TEXT NULL,
    attributes JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_trace_id (trace_id),
    INDEX idx_span_id (span_id),
    INDEX idx_parent_span_id (parent_span_id),
    INDEX idx_component (component),
    INDEX idx_step (step),
    INDEX idx_status (status),
    INDEX idx_start_time (start_time),
    
    FOREIGN KEY (trace_id) REFERENCES workflow_traces(trace_id) ON DELETE CASCADE
);

-- 3. 성능 메트릭 테이블
CREATE TABLE IF NOT EXISTS workflow_metrics (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    trace_id VARCHAR(32) NOT NULL,
    task_id BIGINT,
    metric_name VARCHAR(100) NOT NULL,
    metric_value DECIMAL(15,6) NOT NULL,
    metric_unit VARCHAR(20),
    recorded_at TIMESTAMP NOT NULL,
    attributes JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_trace_id (trace_id),
    INDEX idx_task_id (task_id),
    INDEX idx_metric_name (metric_name),
    INDEX idx_recorded_at (recorded_at),
    
    FOREIGN KEY (trace_id) REFERENCES workflow_traces(trace_id) ON DELETE CASCADE
);

-- 4. 에러 로그 테이블
CREATE TABLE IF NOT EXISTS workflow_errors (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    trace_id VARCHAR(32) NOT NULL,
    span_id VARCHAR(16) NULL,
    task_id BIGINT,
    error_code VARCHAR(50),
    error_message TEXT NOT NULL,
    error_type VARCHAR(50),
    stack_trace TEXT,
    occurred_at TIMESTAMP NOT NULL,
    attributes JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_trace_id (trace_id),
    INDEX idx_span_id (span_id),
    INDEX idx_task_id (task_id),
    INDEX idx_error_code (error_code),
    INDEX idx_occurred_at (occurred_at),
    
    FOREIGN KEY (trace_id) REFERENCES workflow_traces(trace_id) ON DELETE CASCADE
);

-- 5. 워크플로우 요약 뷰
CREATE OR REPLACE VIEW workflow_summary AS
SELECT 
    wt.trace_id,
    wt.task_id,
    wt.operation,
    wt.component,
    wt.status,
    wt.start_time,
    wt.end_time,
    wt.duration_ms,
    COUNT(ws.id) as total_spans,
    COUNT(CASE WHEN ws.status = 'completed' THEN 1 END) as completed_spans,
    COUNT(CASE WHEN ws.status = 'failed' THEN 1 END) as failed_spans,
    COUNT(we.id) as total_errors,
    AVG(ws.duration_ms) as avg_span_duration_ms
FROM workflow_traces wt
LEFT JOIN workflow_spans ws ON wt.trace_id = ws.trace_id
LEFT JOIN workflow_errors we ON wt.trace_id = we.trace_id
GROUP BY wt.trace_id, wt.task_id, wt.operation, wt.component, wt.status, wt.start_time, wt.end_time, wt.duration_ms;

-- 6. 성능 분석 뷰
CREATE OR REPLACE VIEW performance_analysis AS
SELECT 
    wt.trace_id,
    wt.task_id,
    wt.component,
    wt.duration_ms as total_duration_ms,
    ws.step,
    ws.duration_ms as step_duration_ms,
    ROUND((ws.duration_ms / wt.duration_ms) * 100, 2) as step_percentage,
    ws.attributes
FROM workflow_traces wt
JOIN workflow_spans ws ON wt.trace_id = ws.trace_id
WHERE wt.status = 'completed'
ORDER BY wt.start_time DESC, ws.start_time ASC;
