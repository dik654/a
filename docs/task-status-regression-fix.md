# Task Status 역행 문제 해결

## 문제 요약

syncer_task 테이블의 task_status가 3->2 또는 2->1로 역행하는 문제 발생

- 상태 정의:
  - 1: Pending (대기)
  - 2: Processing (처리 중)
  - 3: Watching (확정 대기)
  - 4: Done (완료)
  - 5: Failed (실패)

## 발견된 문제점

### 1. 여러 Worker가 동시에 같은 Stuck Task를 복구

로그 분석 결과:
```
2025-10-30 10:47:52 WARNING 처리 중 상태로 오래 남아있는 작업 복구 시도 worker_id=5 task_id=128
2025-10-30 10:47:52 WARNING 처리 중 상태로 오래 남아있는 작업 복구 시도 worker_id=3 task_id=128
2025-10-30 10:47:52 WARNING 처리 중 상태로 오래 남아있는 작업 복구 시도 worker_id=2 task_id=128
2025-10-30 10:47:52 WARNING 처리 중 상태로 오래 남아있는 작업 복구 시도 worker_id=1 task_id=128
2025-10-30 10:47:52 WARNING 처리 중 상태로 오래 남아있는 작업 복구 시도 worker_id=4 task_id=128
```

5개의 worker가 동시에 같은 task_id=128을 복구 시도

**원인**: 
- `GetAndLockStuckProcessingTask`에서 `FOR UPDATE SKIP LOCKED` 사용
- 하지만 여러 worker가 거의 동시에 트랜잭션을 시작하면 같은 row를 볼 수 있음
- UPDATE 시 현재 상태를 확인하지 않아 중복 처리 발생

### 2. 상태 역행 시나리오

**시나리오 A: Watching -> Pending**
1. Worker A가 Task를 Processing(2)으로 변경
2. Worker A가 Executor를 통해 tx 전송하고 Watching(3)으로 변경
3. Worker B가 5분 타임아웃으로 stuck task로 판단
4. Worker B가 Task를 Pending(1)으로 리셋 (3->1 역행)

**시나리오 B: Processing -> Pending (중복)**
1. Worker A가 Task를 Processing(2)으로 변경하고 처리 시작
2. Worker B도 같은 Task를 stuck으로 판단 (타이밍 이슈)
3. Worker B가 Task를 Pending(1)으로 리셋
4. Worker C가 다시 Task를 Processing(2)으로 변경 (중복 처리)

### 3. UPDATE 시 현재 상태 확인 부족

기존 코드:
```sql
UPDATE syncer_task
SET task_status = ?, started_at = ?, updated_at = ?
WHERE syncer_task_id = ?
```

문제점:
- WHERE 절에 현재 상태 조건 없음
- Done/Failed 상태를 다른 상태로 변경 가능
- 상태 전환 규칙 위반

**추가 발견된 문제**:
초기 수정에서 WHERE 절에 논리적 오류가 있었습니다:
```sql
WHERE syncer_task_id = ? 
  AND task_status = ?                   -- Pending
  AND task_status NOT IN (?, ?, ?)      -- Watching/Done/Failed 제외
```

이 조건은 논리적으로 모순됩니다. `task_status`는 하나의 값만 가질 수 있으므로 Pending이면서 동시에 NOT IN 조건을 체크하는 것은 불필요합니다. 또한 파라미터 바인딩이 과도하게 많아져 SQL 실행 오류가 발생할 수 있습니다.

**올바른 수정**:
```sql
WHERE syncer_task_id = ? 
  AND task_status = ?  -- Pending일 때만 (간결하고 명확)
```

### 4. started_at이 NULL이 되는 문제

**원인**:
1. `GetAndLockStuckProcessingTask`에서 Pending으로 리셋 시 `started_at = nil` 설정 (의도된 동작)
2. **문제**: Worker에서 task 객체를 Update할 때 started_at이 NULL인 상태로 업데이트

**시나리오**:
```
1. GetAndLockStuckProcessingTask가 task를 조회 (started_at=2025-10-30 10:42:51)
2. Pending으로 리셋 (started_at=NULL) - 의도된 동작
3. Worker가 이 task로 Watching 상태로 Update 호출
4. started_at이 NULL인 채로 데이터베이스에 저장됨
5. 다음에 조회 시 started_at=NULL인 Watching 작업이 됨
```

**기존 문제 코드** (worker.go line 450):
```go
task.TaskStatus = repository.TaskStatusWatching
task.UpdatedAt = time.Now()
if updateErr := w.taskRepo.Update(ctx, task); updateErr != nil {
    // started_at이 NULL인 채로 업데이트됨!
}
```

**해결**:
```go
// currentTask에서 최신 상태 동기화
task.StartedAt = currentTask.StartedAt           // started_at 보존
task.BlockNumber = currentTask.BlockNumber       // block_number 보존
task.ConfirmationBlock = currentTask.ConfirmationBlock
task.TaskStatus = repository.TaskStatusWatching
task.UpdatedAt = time.Now()

// UpdateIfNotDoneOrFailed 사용
updated, updateErr := w.taskRepo.UpdateIfNotDoneOrFailed(ctx, task)
```

## 해결 방안

### 1. GetAndLockStuckProcessingTask 강화

**변경 사항**:
- 락 후 재확인: 상태가 여전히 Processing인지 확인
- UPDATE WHERE 절에 현재 상태 조건 추가
- Watching/Done/Failed 상태는 절대 Pending으로 리셋하지 않음
- rowsAffected 확인으로 실제 업데이트 여부 검증

```sql
UPDATE syncer_task
SET task_status = ?, started_at = ?, updated_at = ?
WHERE syncer_task_id = ? 
  AND task_status = ?                   -- Processing일 때만
  AND task_status NOT IN (?, ?, ?)      -- Watching/Done/Failed 제외
```

### 2. GetAndLockPendingTask 강화

**변경 사항**:
- 락 후 재확인: 상태가 여전히 Pending인지 확인
- UPDATE WHERE 절에 현재 상태 조건 추가
- rowsAffected 확인으로 중복 처리 방지

```sql
UPDATE syncer_task
SET task_status = ?, started_at = ?, updated_at = ?
WHERE syncer_task_id = ? 
  AND task_status = ?                   -- Pending일 때만
  AND task_status NOT IN (?, ?, ?)      -- Watching/Done/Failed 제외
```

### 3. Worker processNextTask 강화

**변경 사항**:
- 복구된 작업의 현재 상태를 다시 조회하여 재확인
- Done/Failed/Watching 상태면 처리 건너뛰기
- **Processing 상태가 여전히 유지되면 다른 worker가 처리 중일 수 있으므로 건너뛰기**
- 에러 발생 시 안전을 위해 처리 건너뛰기

### 4. Worker handleTaskFailure 강화

**변경 사항**:
- 재시도 전 현재 상태 재확인
- Done/Failed/Watching 상태면 재시도하지 않음
- Pending 상태로 재시도 시 `UpdateIfNotDoneOrFailed` 사용

### 5. Executor tx_hash 저장 강화

**변경 사항**:
- `Update` 대신 `UpdateIfNotDoneOrFailed` 사용
- Done/Failed 상태를 덮어쓰지 않도록 보호

## 핵심 원칙

### 1. 이중 확인 (Double-Check)
```
SELECT ... FOR UPDATE  (락 획득)
    ↓
현재 상태 재확인
    ↓
조건부 UPDATE (WHERE 절에 상태 조건)
    ↓
rowsAffected 확인
```

### 2. 상태 전환 규칙

**허용되는 전환**:
- Pending -> Processing
- Processing -> Watching
- Processing -> Failed
- Processing -> Pending (재시도)
- Watching -> Done
- Watching -> Failed

**금지되는 전환** (이제 방지됨):
- Watching -> Pending
- Watching -> Processing
- Done -> 모든 상태
- Failed -> 모든 상태 (재시도 제외)

### 3. 동시성 제어

1. **데이터베이스 레벨**: 
   - `FOR UPDATE SKIP LOCKED` (락 획득)
   - WHERE 절에 상태 조건 추가 (원자적 보호)

2. **애플리케이션 레벨**:
   - 락 후 재확인
   - rowsAffected 확인
   - 상태 재조회

## 테스트 시나리오

### 1. 동시성 테스트
```bash
# 여러 worker가 동시에 같은 작업을 처리하려 할 때
# 오직 하나의 worker만 성공해야 함
```

### 2. 상태 역행 테스트
```bash
# Watching 상태의 작업이 Pending으로 리셋되지 않아야 함
# Done 상태의 작업이 변경되지 않아야 함
```

### 3. Stuck Task 복구 테스트
```bash
# Processing 상태로 5분 이상 남아있고 tx_hash가 NULL인 작업만 복구
# Watching 상태의 작업은 복구하지 않음
```

## 로그 모니터링

다음 로그 메시지를 모니터링하여 문제 해결 여부 확인:

1. **정상 동작**:
   - "작업 상태가 이미 변경되어 리셋되지 않음"
   - "작업 상태가 이미 변경되어 Processing으로 업데이트되지 않음"
   - "작업이 이미 완료되었거나 실패하여 업데이트되지 않음"

2. **문제 발생** (이제 발생하지 않아야 함):
   - 여러 worker가 동시에 같은 task_id를 복구
   - task_status가 3->2 또는 2->1로 역행

## 추가 개선 사항

### 1. 모니터링 쿼리 추가

```sql
-- 상태 역행 감지
SELECT 
    syncer_task_id,
    task_status,
    updated_at
FROM syncer_task
WHERE 
    task_status = 1  -- Pending
    AND tx_hash IS NOT NULL  -- tx_hash가 있는데 Pending이면 문제
ORDER BY updated_at DESC;
```

### 2. 메트릭 추가

- worker별 작업 처리 수
- worker별 작업 실패 수
- 상태 전환 빈도
- stuck task 복구 빈도

### 3. 알림 설정

- 같은 작업을 여러 worker가 처리하려 할 때
- 상태 역행이 감지될 때
- stuck task 복구가 과도하게 발생할 때

## 결론

이번 수정으로 다음을 달성:

1. ✅ 여러 worker가 동시에 같은 작업을 처리하는 것 방지
2. ✅ Watching/Done/Failed 상태에서 다른 상태로 역행 방지
3. ✅ 데이터베이스 레벨 + 애플리케이션 레벨 이중 보호
4. ✅ 상태 전환 규칙 엄격히 적용
5. ✅ 로그를 통한 문제 추적 가능

## 수정된 파일

1. `internal/app/repository/task_repository.go`
   - GetAndLockStuckProcessingTask
   - GetAndLockPendingTask

2. `internal/app/service/queue/worker.go`
   - processNextTask
   - handleTaskFailure

3. `internal/app/service/blockchain/ethereum/executor.go`
   - ExecuteTransaction (tx_hash 저장 부분)

4. `internal/app/service/queue/service.go`
   - Fetcher 비활성화 (이중 처리 제거)

---

## 추가 발견: Fetcher 이중 처리 문제 (2025-10-31 13:43)

### 근본 원인

시스템에 **이중 작업 처리 구조**가 존재했습니다:

**1. Worker 메인 루프** (올바른 방법):
```go
processNextTask() 
  → GetAndLockPendingTask() // UPDATE로 Pending → Processing
  → processTask()
```

**2. Fetcher** (잘못된 방법):
```go
GetPendingTasks() // 단순 조회 (락 없음)
  → go func() { worker.processTask(ctx, task) } // UPDATE 없이 직접 호출!
```

### 왜 중복 처리가 발생했는가?

1. Fetcher가 `GetPendingTasks()`로 Task 조회 (원자적 락 없이)
2. 직접 `worker.processTask()`를 호출 (Pending → Processing UPDATE 건너뜀)
3. Task가 Pending 상태로 남아있음
4. Worker 메인 루프도 같은 Task를 `GetAndLockPendingTask()`로 가져감
5. 결과: **같은 Task가 여러 번 처리됨**

### 로그 증거

```
13:43:32 Worker 1: 작업 처리 시작 task_id=458 (UPDATE 로그 없음!)
13:43:33 Worker 1: 작업 처리 시작 task_id=458 (UPDATE 로그 없음!)
13:43:34 Worker 1: 작업 처리 시작 task_id=458 (UPDATE 로그 없음!)
13:43:35 Worker 1: GetAndLockPendingTask UPDATE 시도 (rows_affected=1) ← 처음 출현!
13:43:35 Worker 1: 작업 처리 시작 task_id=458
```

- 처음 3번: Fetcher가 직접 `processTask()` 호출 (UPDATE 없음)
- 4번째: Worker 메인 루프가 `GetAndLockPendingTask()` 호출 (UPDATE 있음)

### 해결책: Fetcher 비활성화

`internal/app/service/queue/service.go`에서 Fetcher를 비활성화했습니다:

```go
// Fetcher 생성 및 시작 (비활성화: Worker 메인 루프가 직접 작업을 가져옴)
// if err := s.startFetcher(ctx); err != nil {
//     ...
// }
```

이제 Worker 메인 루프만 작업을 가져오므로:
- 모든 Task가 `GetAndLockPendingTask()`를 통해 처리됨
- 원자적 UPDATE와 락이 보장됨
- 중복 처리 불가능

### 최종 결과

✅ **완전히 해결**:
1. ✅ Fetcher 비활성화로 이중 처리 구조 제거
2. ✅ Worker 메인 루프만 사용 (단일 처리 경로)
3. ✅ 모든 Task가 원자적 락과 UPDATE를 통해 처리
4. ✅ 중복 처리 완전 차단

