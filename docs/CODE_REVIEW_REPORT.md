# 코드베이스 구조 점검 보고서

작성일: 2025-11-02
대상: new-fm-go-rpc 프로젝트

---

## 📋 목차
1. [전체 평가](#전체-평가)
2. [발견된 문제점](#발견된-문제점)
3. [개선 권장 사항](#개선-권장-사항)
4. [긍정적인 측면](#긍정적인-측면)
5. [우선순위별 액션 아이템](#우선순위별-액션-아이템)

---

## 전체 평가

### ✅ 양호한 점
- **전체적인 구조**: 계층화된 아키텍처 (Handler → Service → Repository) 잘 유지됨
- **의존성 주입**: Bootstrap 패턴을 통한 체계적인 의존성 관리
- **타입 안전성**: Go의 강타입을 잘 활용한 구조체 및 인터페이스 정의
- **최근 개선사항**: 에러 처리, 로깅, VASP 통합 등이 체계적으로 추가됨

### ⚠️ 주의가 필요한 점
- **파일 크기**: 일부 핸들러 파일이 너무 큼 (code_vasp_handler.go: 1512줄)
- **주석 정리 필요**: 완료되지 않은 TODO 주석 존재
- **디버그 코드**: fmt.Printf 등 디버그 출력문이 일부 남아있음
- **백업 파일**: .backup 파일이 저장소에 커밋되어 있음

---

## 발견된 문제점

### 1. 🔴 높은 우선순위 (즉시 수정 필요)

#### 1.1 디버그 출력문 제거 필요
**위치**: `internal/app/server/handler/code_vasp_handler.go:711`
```go
fmt.Printf("[DEBUG] Request: %+v\n", req)
```

**문제**:
- 프로덕션 코드에 디버그 출력문이 남아있음
- 민감한 정보가 stdout에 노출될 위험
- 구조화된 로깅으로 대체 필요

**권장 수정**:
```go
// 삭제하거나 또는:
h.logger.Debug("OnChain transfer request", map[string]interface{}{
    "transfer_id": req.TransferId,
    "txid":        req.Txid,
    "vout":        req.Vout,
})
```

#### 1.2 백업 파일 제거
**위치**:
- `/internal/app/server/handler/code_vasp_handler.go.backup`
- `/internal/app/repository/codevasp_repository.go.backup`

**문제**:
- 백업 파일이 저장소에 커밋되어 혼란 초래
- .gitignore에 추가하고 삭제 필요

**조치**:
```bash
git rm internal/app/server/handler/code_vasp_handler.go.backup
git rm internal/app/repository/codevasp_repository.go.backup
echo "*.backup" >> .gitignore
```

---

### 2. 🟡 중간 우선순위 (개선 권장)

#### 2.1 완료되지 않은 TODO 주석

**위치 1**: `internal/app/server/handler/admin_handler.go`
```go
// TODO: rejector_address가 관리자인지 확인하는 로직 추가
```
**권장**: 관리자 권한 검증 로직 추가 또는 이슈로 등록

**위치 2**: `internal/app/server/handler/code_vasp_handler.go:1001`
```go
// TODO: view.GetTransactionByHash(txId)으로 from, to, amount 확실한지 확인
```
**권장**: 온체인 검증 로직 강화 또는 이슈로 등록

**위치 3**: `internal/app/server/handler/code_vasp_handler.go` (2곳)
```go
// TODO: Java 백엔드 API로 이름 검증
// TODO: Java에 지갑주소 또는 유저 uuid를 넘겨줘서 이름 받아오기
```
**상태**: ✅ 실제로는 구현 완료됨 (line 362-393, 624-652)
**권장**: TODO 주석 제거

#### 2.2 파일 크기가 큰 핸들러

**통계**:
| 파일 | 라인 수 | 평가 |
|------|---------|------|
| code_vasp_handler.go | 1512 | ⚠️ 너무 큼 |
| web_facade_handler.go | 1209 | ⚠️ 큼 |
| admin_handler.go | 611 | ✅ 적절 |
| filecoin_handler.go | 307 | ✅ 적절 |
| ethereum_handler.go | 283 | ✅ 적절 |

**문제**:
- `code_vasp_handler.go`가 1500줄 이상으로 유지보수가 어려움
- 8개의 Webhook 메서드가 모두 한 파일에 존재

**권장**: 파일 분리
```
code_vasp_handler.go (기본 구조 및 헬퍼)
├── code_vasp_verify.go (VerifyAddress, VerifyTxid)
├── code_vasp_transfer.go (PreliminaryTransfer, OnChainTransfer)
├── code_vasp_status.go (GetOriginatorTransferStatus, PutBeneficiaryTransferStatus)
└── code_vasp_data.go (GetOriginatorTransferData)
```

#### 2.3 중복된 에러 응답 생성 함수

**발견**:
- `verifyAddressInvalidResp()`
- `preliminaryTransferInvalidResp()`
- `onchainTransferInvalidResp()`
- `beneficiaryTransferStatusInvalidResp()`

**패턴**:
```go
func xxxInvalidResp(reasonType, transferId string) *Response {
    return &Response{
        Result:     "error",
        ReasonType: wrapperspb.String(reasonType),
        TransferId: transferId,
    }
}
```

**권장**: 공통 헬퍼 함수로 통합
```go
func buildErrorResponse(result, reasonType, reasonMsg, transferId, payload string) interface{} {
    // 공통 에러 응답 빌더
}
```

---

### 3. 🟢 낮은 우선순위 (장기 개선)

#### 3.1 SimpleMonitorLogger 중복

**위치**: `internal/app/bootstrap/application.go:38-105`

**문제**:
- Bootstrap 패키지에 로거 구현체가 있음
- `logger` 패키지에 이미 LogrusLogger가 있는데 별도 구현

**권장**:
- 모니터링용 로거를 `logger` 패키지로 이동
- 또는 LogrusLogger를 재사용하도록 수정

#### 3.2 인터페이스 일관성

**AdminHandler의 로컬 인터페이스**:
```go
type QueueService interface {
    GetWorkerCount() int
    IsRunning() bool
}

type AdminWithdrawService interface {
    ProposeWithdraw(ctx context.Context, txUUID string) error
    ApproveWithdraw(ctx context.Context, txUUID string) error
}
```

**문제**:
- 핸들러 파일 내에 인터페이스 정의가 산재
- 재사용성 낮음

**권장**:
- 공통 인터페이스는 `internal/app/service/interfaces/` 패키지로 이동
- 각 서비스의 인터페이스를 한 곳에서 관리

---

## 개선 권장 사항

### 즉시 조치 (이번 세션)

#### 1. 디버그 코드 제거
```go
// code_vasp_handler.go:711
// 삭제: fmt.Printf("[DEBUG] Request: %+v\n", req)
```

#### 2. TODO 주석 정리
```go
// 이미 구현된 TODO 제거 (code_vasp_handler.go)
// - Java Backend 이름 검증: 이미 구현됨 (line 362-393, 624-652)
```

#### 3. 백업 파일 제거
```bash
git rm *.backup
echo "*.backup" >> .gitignore
```

---

### 단기 개선 (다음 스프린트)

#### 1. CodeVaspHandler 파일 분리
현재 1512줄인 파일을 기능별로 분리:
- `code_vasp_handler.go`: 핵심 구조 및 헬퍼
- `code_vasp_verify.go`: 검증 관련
- `code_vasp_transfer.go`: 이전 관련
- `code_vasp_status.go`: 상태 관리

#### 2. 공통 헬퍼 함수 추출
```go
// internal/app/server/handler/helpers.go (신규)
package handler

func BuildVASPErrorResponse(...) { }
func MaskPayloadForLog(...) { }
```

---

### 장기 개선 (백로그)

#### 1. 인터페이스 재구성
```
internal/app/service/interfaces/
├── queue.go          (이미 존재)
├── admin.go          (AdminWithdrawService)
├── multisig.go       (Proposer, Approver)
└── blockchain.go     (TransactionView, BlockListener)
```

#### 2. 테스트 커버리지 향상
- 현재 테스트 파일: `internal/app/service/test/service_test.go`
- 각 핸들러 및 서비스에 대한 유닛 테스트 추가

---

## 긍정적인 측면

### 1. 잘 설계된 아키텍처 ✅

```
Handler (gRPC/HTTP 엔드포인트)
    ↓
Service (비즈니스 로직)
    ↓
Repository (데이터 접근)
```

**예시**: AdminHandler
```go
type AdminHandler struct {
    logger                    logger.Logger           // 인프라
    taskRepository            repository.TaskRepository  // 데이터
    adminWithdrawService      AdminWithdrawService      // 비즈니스
    db                        *database.Connection      // 인프라
    queueService              QueueService              // 비즈니스
}
```

### 2. 체계적인 의존성 주입 ✅

**Bootstrap 패턴**:
```go
// application.go
type Application struct {
    // 모든 의존성을 한 곳에서 관리
    config                *config.Configuration
    logger                logger.Logger
    db                    *database.Connection
    // ... 100+ 의존성
}

func (app *Application) Start() error {
    // Part 1: 인프라 초기화
    // Part 2: Repository 초기화
    // Part 3: Service 초기화
    // Part 4: Handler 초기화
    // Part 5: Server 시작
}
```

### 3. 최근 추가된 개선사항 ✅

#### 에러 처리 표준화
```go
// internal/app/errors/errors.go
type AppError struct {
    Code       ErrorCode
    Message    string
    Err        error
    Fields     map[string]interface{}
    HTTPStatus int
}
```

#### 로깅 표준화
```go
// internal/app/infrastructure/logger/fields.go
fields := logger.NewFieldBuilder().
    WithTraceID(traceID).
    WithUserUUID(userUUID).
    WithOperation("CreateWithdrawal").
    Build()
```

#### 트랜잭션 추적
```go
// internal/app/infrastructure/logger/trace.go
ctx = logger.InitTraceContext(ctx)  // trace_id 자동 생성
```

### 4. 좋은 네이밍 컨벤션 ✅

**Handler 네이밍**:
- `AdminHandler`, `EthereumHandler`, `FilecoinHandler`
- 일관된 `New<Name>Handler()` 생성자

**Service 네이밍**:
- `MultisigService`, `QueueService`, `VaspRegistryService`
- 명확한 책임 분리

**Repository 네이밍**:
- `TaskRepository`, `MsigTransactionQueueRepository`
- CRUD 메서드 일관성 (`GetByUUID`, `Insert`, `Update`)

---

## 우선순위별 액션 아이템

### 🔴 High (이번 세션에 수정)

1. **디버그 출력문 제거**
   - [ ] `code_vasp_handler.go:711` fmt.Printf 삭제
   - 파일: `internal/app/server/handler/code_vasp_handler.go`

2. **백업 파일 제거**
   - [ ] `code_vasp_handler.go.backup` 삭제
   - [ ] `codevasp_repository.go.backup` 삭제
   - [ ] `.gitignore`에 `*.backup` 추가

3. **완료된 TODO 주석 제거**
   - [ ] `code_vasp_handler.go` Java Backend 관련 TODO 2개 제거
   - 실제로는 이미 구현 완료됨

---

### 🟡 Medium (다음 스프린트)

4. **CodeVaspHandler 파일 분리**
   - [ ] 파일 크기 1512줄 → 300-400줄씩 4개 파일로 분리
   - [ ] 기능별 응집도 향상

5. **미완성 TODO 이슈화**
   - [ ] Admin 권한 검증 로직 (GitHub Issue 생성)
   - [ ] 온체인 트랜잭션 검증 강화 (GitHub Issue 생성)

---

### 🟢 Low (백로그)

6. **테스트 커버리지 향상**
   - [ ] Handler 유닛 테스트 추가
   - [ ] Service 유닛 테스트 추가

7. **인터페이스 재구성**
   - [ ] `service/interfaces/` 패키지로 통합

8. **SimpleMonitorLogger 정리**
   - [ ] `logger` 패키지로 이동 또는 재사용

---

## 코드 품질 메트릭

### 파일 통계
```
총 Handler 파일: 5개
총 라인 수: 3,922줄
평균 라인 수: 784줄/파일

가장 큰 파일: code_vasp_handler.go (1512줄)
가장 작은 파일: ethereum_handler.go (283줄)
```

### 의존성 복잡도
```
AdminHandler: 6개 의존성 (적절)
CodeVaspHandler: 7개 의존성 (적절)
WebFacadeHandler: 10개+ 의존성 (높음, 점검 필요)
```

### TODO 주석
```
총 TODO: 4개
- 즉시 제거 가능: 2개 (이미 구현됨)
- 이슈화 필요: 2개 (Admin 권한, 온체인 검증)
```

---

## 결론

### ✅ 전체 평가: **양호 (Good)**

프로젝트는 전반적으로 잘 구조화되어 있으며, 최근 추가된 에러 처리 및 로깅 개선사항이 코드 품질을 크게 향상시켰습니다.

### 주요 강점
1. 계층화된 아키텍처 유지
2. 체계적인 의존성 주입
3. 타입 안전성 확보
4. 최근 개선사항이 모범적임

### 주요 개선 필요 사항
1. 디버그 코드 제거 (즉시)
2. 백업 파일 정리 (즉시)
3. 큰 파일 분리 (단기)
4. 테스트 추가 (장기)

### 권장 조치
즉시 수정 가능한 3가지 항목(디버그 코드, 백업 파일, TODO 정리)을 먼저 처리하고, 나머지는 우선순위에 따라 백로그에 추가하는 것을 권장합니다.

---

**검토자**: Claude AI
**검토일**: 2025-11-02
**다음 검토 예정일**: 2025-12-02 (1개월 후)
