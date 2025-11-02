# 에러 처리 및 로깅 가이드

## 목차
1. [커스텀 에러 처리](#커스텀-에러-처리)
2. [구조화된 로깅](#구조화된-로깅)
3. [트랜잭션 추적](#트랜잭션-추적)
4. [민감 정보 마스킹](#민감-정보-마스킹)
5. [사용 예시](#사용-예시)

---

## 커스텀 에러 처리

### 에러 타입 개요

`internal/app/errors` 패키지는 표준화된 에러 처리를 제공합니다.

### 에러 코드 체계

| 범위 | 카테고리 | 설명 |
|------|----------|------|
| 1000번대 | 일반 에러 | INVALID_INPUT, NOT_FOUND, UNAUTHORIZED 등 |
| 2000번대 | 데이터베이스 에러 | DB_CONNECTION, DB_QUERY, DB_TRANSACTION 등 |
| 3000번대 | 블록체인 에러 | BLOCKCHAIN_TX_FAILED, INSUFFICIENT_BALANCE 등 |
| 4000번대 | KMS 에러 | KMS_SIGN, KMS_DECRYPT 등 |
| 5000번대 | VASP 에러 | VASP_DECRYPT_FAILED, VASP_NAME_MISMATCH 등 |
| 6000번대 | Queue/Task 에러 | TASK_FAILED, TASK_TIMEOUT 등 |
| 7000번대 | 외부 서비스 에러 | JAVA_BACKEND, SLACK_NOTIFICATION 등 |

### 에러 생성 예시

```go
import (
    "new-fm-go-rpc/internal/app/errors"
)

// 1. 간단한 에러 생성
err := errors.New(errors.ErrCodeNotFound, "User not found")

// 2. 기존 에러 래핑
err := errors.Wrap(errors.ErrCodeDatabaseQuery, "Failed to query user", dbErr)

// 3. 추가 정보와 함께 에러 생성
err := errors.New(errors.ErrCodeInvalidInput, "Invalid amount").
    WithField("amount", amount).
    WithField("currency", currency).
    WithHTTPStatus(400)

// 4. 헬퍼 함수 사용
err := errors.NewNotFoundError("User")
err := errors.NewInvalidInputError("Amount must be positive")
err := errors.NewDatabaseError("insert", dbErr)
```

### 에러 처리 예시

```go
// 에러 확인
if errors.IsAppError(err) {
    code := errors.GetCode(err)
    fields := errors.GetFields(err)
    httpStatus := errors.HTTPStatusFromError(err)

    logger.Error("Operation failed", err, fields)
    return httpStatus, err
}
```

---

## 구조화된 로깅

### 표준 필드 사용

`internal/app/infrastructure/logger` 패키지는 표준화된 로그 필드를 제공합니다.

#### 주요 표준 필드

| 필드 | 상수 | 설명 |
|------|------|------|
| trace_id | FieldTraceID | 트랜잭션 추적 ID |
| user_uuid | FieldUserUUID | 사용자 UUID |
| operation | FieldOperation | 작업 이름 |
| duration_ms | FieldDuration | 실행 시간 (밀리초) |
| tx_hash | FieldTxHash | 트랜잭션 해시 |
| network | FieldNetwork | 네트워크 |
| transfer_id | FieldTransferID | VASP 이전 ID |
| error_code | FieldErrorCode | 에러 코드 |

### FieldBuilder 사용

```go
import (
    "new-fm-go-rpc/internal/app/infrastructure/logger"
)

// 1. FieldBuilder로 구조화된 필드 생성
fields := logger.NewFieldBuilder().
    WithTraceID(traceID).
    WithUserUUID(userUUID).
    WithOperation("CreateWithdrawal").
    WithNetwork(network).
    WithCurrency(currency).
    WithAmount(amount).
    WithDuration(durationMs).
    Build()

log.Info("Withdrawal created successfully", fields)
```

### 표준 필드 헬퍼

```go
sf := logger.NewStandardFields()

// 블록체인 트랜잭션용 필드
fields := sf.ForBlockchainTx("ETH", "ETH", txHash)

// VASP 이전용 필드
fields := sf.ForVASPTransfer(transferID, "ETH", "ETH")

// Task용 필드
fields := sf.ForTask(taskID, "withdrawal", "pending")
```

---

## 트랜잭션 추적

### Context를 통한 추적

모든 요청은 고유한 추적 ID를 가져야 합니다.

#### 1. Context 초기화

```go
import (
    "new-fm-go-rpc/internal/app/infrastructure/logger"
)

// gRPC 핸들러 시작 시
ctx = logger.InitTraceContext(ctx)

// 또는 수동으로
traceID := logger.GenerateTraceID()  // 형식: 20250111123045-a1b2c3d4
ctx = logger.WithTraceID(ctx, traceID)
ctx = logger.WithStartTime(ctx, time.Now())
```

#### 2. Context에서 정보 추출

```go
// 추적 ID 가져오기
traceID := logger.GetTraceID(ctx)

// 사용자 UUID 저장 및 가져오기
ctx = logger.WithUserUUID(ctx, userUUID)
userUUID := logger.GetUserUUID(ctx)

// 실행 시간 계산
durationMs := logger.GetDurationMs(ctx)  // 밀리초
```

#### 3. Context 기반 로깅

```go
// Context에서 추적 정보를 자동으로 포함하는 로거
contextLogger := logger.LoggerWithContext(ctx, log)
contextLogger.Info("Processing withdrawal", nil)
// 로그 출력: trace_id=20250111123045-a1b2c3d4 request_id=uuid... msg="Processing withdrawal"

// 또는 ContextFieldsBuilder 사용
fields := logger.NewContextFieldsBuilder(ctx).
    WithContextInfo().        // trace_id, request_id, user_uuid 자동 추가
    WithDuration().          // 실행 시간 자동 계산
    WithOperation("CreateWithdrawal").
    WithComponent("WithdrawalHandler").
    Build()

log.Info("Withdrawal completed", fields)
```

### 전체 플로우 예시

```go
func (h *Handler) CreateWithdrawal(ctx context.Context, req *pb.CreateWithdrawalRequest) (*pb.CreateWithdrawalResponse, error) {
    // 1. Context 초기화
    ctx = logger.InitTraceContext(ctx)
    ctx = logger.WithUserUUID(ctx, req.UserUuid)

    // 2. Context 기반 로거 생성
    log := logger.LoggerWithContext(ctx, h.logger)

    log.Info("Starting withdrawal creation", map[string]interface{}{
        "network":  req.Network,
        "currency": req.Currency,
        "amount":   req.Amount,
    })

    // 3. 비즈니스 로직 실행
    result, err := h.service.CreateWithdrawal(ctx, req)
    if err != nil {
        // Context 정보가 자동으로 포함됨
        log.Error("Withdrawal creation failed", err, map[string]interface{}{
            "error_code": errors.GetCode(err),
        })
        return nil, err
    }

    // 4. 성공 로그 (실행 시간 자동 계산)
    fields := logger.NewContextFieldsBuilder(ctx).
        WithContextInfo().
        WithDuration().
        WithOperation("CreateWithdrawal").
        WithCustomFields(map[string]interface{}{
            "tx_hash": result.TxHash,
        }).
        Build()

    log.Info("Withdrawal created successfully", fields)

    return result, nil
}
```

---

## 민감 정보 마스킹

### 자동 마스킹

민감한 정보는 자동으로 마스킹됩니다.

#### 마스킹 대상

| 유형 | 패턴 | 마스킹 결과 |
|------|------|-------------|
| 개인키 | 64자리 16진수 | `[REDACTED_PRIVATE_KEY]` |
| 니모닉 | 12/24 단어 | `[REDACTED_MNEMONIC]` |
| 이메일 | user@domain.com | `us***@domain.com` |
| 전화번호 | 010-1234-5678 | `***-****-5678` |
| 신용카드 | 1234-5678-9012-3456 | `****-****-****-3456` |
| JWT 토큰 | eyJ... | `[REDACTED_JWT_TOKEN]` |
| API 키 | api_key: abc123... | `api_key: [REDACTED_API_KEY]` |

### 사용 방법

```go
import (
    "new-fm-go-rpc/internal/app/infrastructure/logger"
)

// 1. 문자열 마스킹
maskedString := logger.MaskSensitiveData(inputString)

// 2. 필드 맵 마스킹
fields := map[string]interface{}{
    "email":       "user@example.com",
    "private_key": "0x1234567890abcdef...",
    "amount":      "100.5",
}
maskedFields := logger.MaskSensitiveFields(fields)
// 결과:
// {
//     "email": "us***@example.com",
//     "private_key": "[REDACTED]",
//     "amount": "100.5"
// }

// 3. 로깅 전 자동 마스킹 (권장)
log.Info("User data", logger.MaskSensitiveFields(fields))
```

---

## 사용 예시

### 예시 1: 간단한 핸들러

```go
package handler

import (
    "context"

    "new-fm-go-rpc/internal/app/errors"
    "new-fm-go-rpc/internal/app/infrastructure/logger"
    pb "new-fm-go-rpc/proto/admin"
)

func (h *AdminHandler) GetTaskStatus(ctx context.Context, req *pb.GetTaskStatusRequest) (*pb.GetTaskStatusResponse, error) {
    // Context 초기화
    ctx = logger.InitTraceContext(ctx)
    log := logger.LoggerWithContext(ctx, h.logger)

    log.Info("Getting task status", map[string]interface{}{
        logger.FieldTaskID: req.TaskId,
    })

    // 검증
    if req.TaskId == "" {
        err := errors.NewInvalidInputError("task_id is required")
        log.Error("Validation failed", err, nil)
        return nil, err
    }

    // DB 조회
    task, err := h.taskRepo.GetByUUID(ctx, req.TaskId)
    if err != nil {
        err = errors.NewDatabaseError("get task", err).
            WithField(logger.FieldTaskID, req.TaskId)
        log.Error("Failed to get task", err, errors.GetFields(err))
        return nil, err
    }

    if task == nil {
        err := errors.NewNotFoundError("Task").
            WithField(logger.FieldTaskID, req.TaskId)
        log.Warn("Task not found", errors.GetFields(err))
        return nil, err
    }

    // 성공 로그
    fields := logger.NewContextFieldsBuilder(ctx).
        WithContextInfo().
        WithDuration().
        WithTaskID(req.TaskId).
        WithCustom(logger.FieldTaskStatus, task.TaskStatus.String()).
        Build()

    log.Info("Task status retrieved", fields)

    return &pb.GetTaskStatusResponse{
        // ... response
    }, nil
}
```

### 예시 2: 블록체인 트랜잭션 처리

```go
func (s *MultisigService) CreateProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (string, error) {
    // Context 초기화
    ctx = logger.InitTraceContext(ctx)
    log := logger.LoggerWithContext(ctx, s.logger)

    // 시작 로그
    fields := logger.NewFieldBuilder().
        WithNetwork(network).
        WithCurrency(currency).
        WithAddresses("", toAddress).
        WithAmount(amount).
        WithOperation("ProposeTransaction").
        WithComponent("MultisigService").
        Build()

    log.Info("Starting multisig propose transaction", fields)

    // 트랜잭션 생성
    tx, err := s.buildTransaction(ctx, network, toAddress, amount)
    if err != nil {
        err = errors.NewBlockchainError("failed to build transaction", err).
            WithFields(fields)
        log.Error("Transaction build failed", err, errors.GetFields(err))
        return "", err
    }

    // KMS 서명
    signedTx, err := s.kmsSigner.SignTransaction(tx, s.keyID, chainID)
    if err != nil {
        err = errors.NewKMSError("sign", err).
            WithField("key_id", s.keyID).
            WithFields(fields)
        log.Error("KMS signing failed", err, errors.GetFields(err))
        return "", err
    }

    // 전송
    txHash, err := s.rpcClient.SendTransaction(ctx, signedTx)
    if err != nil {
        err = errors.NewBlockchainError("failed to send transaction", err).
            WithFields(fields)
        log.Error("Transaction send failed", err, errors.GetFields(err))
        return "", err
    }

    // 성공 로그
    successFields := logger.NewContextFieldsBuilder(ctx).
        WithContextInfo().
        WithDuration().
        WithTxHash(txHash).
        WithCustomFields(fields).
        Build()

    log.Info("Multisig propose transaction completed", successFields)

    return txHash, nil
}
```

### 예시 3: VASP Webhook 처리

```go
func (h *CodeVaspHandler) CodePostPreliminaryTransfer(ctx context.Context, req *pb.CodePostPreliminaryTransferRequest) (*pb.CodePostPreliminaryTransferResponse, error) {
    // Context 초기화
    ctx = logger.InitTraceContext(ctx)
    log := logger.LoggerWithContext(ctx, h.logger)

    // 요청 로그 (민감 정보 자동 마스킹)
    requestFields := map[string]interface{}{
        logger.FieldTransferID: req.TransferId,
        logger.FieldCurrency:   req.Currency,
        logger.FieldAmount:     req.Amount,
        logger.FieldNetwork:    req.Network,
        "payload":              req.Payload,  // 자동 마스킹됨
    }
    log.Info("Preliminary transfer request received", logger.MaskSensitiveFields(requestFields))

    // Payload 복호화
    remotePublicKey := h.getRemoteVaspPublicKey(ctx, req.Currency, "", req.Network)
    decodedPayload, err := h.codeVaspClient.DecryptPayload(req.Payload, remotePublicKey)
    if err != nil {
        err = errors.NewVASPError("payload decryption failed", err).
            WithField(logger.FieldTransferID, req.TransferId).
            WithField("payload_length", len(req.Payload))
        log.Error("Decryption failed", err, errors.GetFields(err))
        return preliminaryTransferInvalidResp("UNKNOWN", err.Error(), req.TransferId, ""), nil
    }

    // ... 비즈니스 로직

    // 성공 로그
    fields := logger.NewContextFieldsBuilder(ctx).
        WithContextInfo().
        WithDuration().
        WithTransferID(req.TransferId).
        WithNetwork(req.Network).
        WithCurrency(req.Currency).
        WithAmount(req.Amount).
        Build()

    log.Info("Preliminary transfer processed successfully", fields)

    return response, nil
}
```

---

## 베스트 프랙티스

### 1. 항상 Context 기반 로깅 사용

```go
// ❌ Bad
h.logger.Info("Processing request", nil)

// ✅ Good
ctx = logger.InitTraceContext(ctx)
log := logger.LoggerWithContext(ctx, h.logger)
log.Info("Processing request", nil)
```

### 2. 구조화된 필드 사용

```go
// ❌ Bad
log.Info(fmt.Sprintf("User %s created withdrawal %s", userUUID, txHash), nil)

// ✅ Good
log.Info("Withdrawal created", map[string]interface{}{
    logger.FieldUserUUID: userUUID,
    logger.FieldTxHash:   txHash,
})
```

### 3. 에러에 충분한 컨텍스트 포함

```go
// ❌ Bad
return errors.New(errors.ErrCodeDatabaseQuery, "query failed")

// ✅ Good
return errors.Wrap(errors.ErrCodeDatabaseQuery, "failed to get user", err).
    WithField(logger.FieldUserUUID, userUUID).
    WithField("query", "SELECT * FROM users WHERE uuid = ?")
```

### 4. 민감 정보 자동 마스킹

```go
// ✅ Good - 자동 마스킹 사용
log.Info("User data", logger.MaskSensitiveFields(fields))
```

### 5. 실행 시간 측정

```go
// ✅ Good
fields := logger.NewContextFieldsBuilder(ctx).
    WithContextInfo().
    WithDuration().  // 자동으로 시작 시간부터 현재까지 계산
    Build()
```

---

## 요약

1. **에러 처리**: `errors` 패키지로 표준화된 에러 코드 및 컨텍스트 사용
2. **로깅**: `logger` 패키지의 FieldBuilder로 구조화된 로그 작성
3. **추적**: Context에 trace_id, request_id를 포함하여 전체 플로우 추적
4. **보안**: 민감 정보 자동 마스킹으로 로그 안전성 확보

모든 핸들러와 서비스는 위 가이드라인을 따라 일관된 에러 처리 및 로깅을 구현해야 합니다.
