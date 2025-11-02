# TODO 목록

## 구현 상태

### ✅ 완료된 항목
- [x] Filecoin Handler 기본 메서드들
  - [x] SendMessage 구현
  - [x] WaitForMessage 구현
  - [x] GetReceipt 구현
  - [x] GetBalance 구현
  - [x] ChainHead CIDs 변환
- [x] Admin Handler
  - [x] GetPendingMultisigTransactions - approval count 계산
- [x] CodeVASP Handler
  - [x] Network 분기 처리 (FIL/TFIL, ETH/TETH/SEPOLIA)
- [x] Queue Service
  - [x] handleWithdrawalCompletion 구현
- [x] Filecoin Multisig Service
  - [x] ProposeTransaction 구현 (KMS 서명 포함)
  - [x] ApproveTransaction 구현 (KMS 서명 포함)
- [x] Ethereum Multisig Service
  - [x] CreateProposeTransaction 구현 (KMS 서명 포함)
  - [x] CreateApproveTransaction 구현 (KMS 서명 포함)
  - [x] Bootstrap 통합 완료
- [x] VASP 공개키 레지스트리
  - [x] RegistryService 생성 (캐싱 메커니즘 포함)
  - [x] Queue Service 통합 완료
  - [x] 하드코딩된 공개키 제거
- [x] Admin Handler 상태 조회
  - [x] GetSystemStatus 구현 (DB, Queue, 작업 통계)
  - [x] GetQueueStatus 구현 (작업 수, 워커 수)
  - [x] GetTaskStatus 구현 (작업 상세 정보)
- [x] Admin Handler RejectMultisigTransaction
  - [x] 트랜잭션 검증 및 상태 확인
  - [x] msig_transaction_queue 상태 업데이트
  - [x] Task 상태 업데이트 (failed)
- [x] Ethereum Handler SendTransaction
  - [x] 단순 RPC 프록시로 구현 (서명은 application/service 레이어에서 처리)
- [x] Java Backend API 연동
  - [x] JavaBackendClient 생성 (HTTP 클라이언트)
  - [x] CheckUser API 메서드 구현 (이름 검증, IVMS101 반환)
  - [x] GetUserByUUID API 메서드 구현
  - [x] GetUserByAddress API 메서드 구현
  - [x] CodeVASP Handler에 통합 (의존성 주입)
  - [x] Config에 JavaBackend 설정 추가
  - [x] Bootstrap에서 초기화 완료
  - [x] CodeGetOriginatorTransferData에서 실제 사용 (더미 데이터 제거)
- [x] VASP Registry Service 통합
  - [x] CodeVaspHandler에 VaspRegistryService 추가
  - [x] getRemoteVaspPublicKey 헬퍼 메서드 구현
  - [x] CodeGetOriginatorTransferData에서 Registry 사용 (ToAddress 기반)
  - [x] VerifyAddress/PreliminaryTransfer에서 Registry 사용 (Fallback 키)
  - [x] Fallback 메커니즘 (Registry 조회 실패 시 테스트 키 사용)
  - [x] VASP 공개키 문제 해결 방안 문서화 (chicken-and-egg 문제)

---

## 🔴 높은 우선순위 (핵심 기능)

### 1. Ethereum Handler 기본 메서드들
**파일**: `internal/app/server/handler/ethereum_handler.go`

#### 1.1 SendTransaction 구현 ✅
- [x] 단순 RPC 프록시로 구현 (주의: 실제 서명은 application/service 레이어)
- [x] 직접 사용 불가 메시지 반환
- [x] WebFacade/MultisigTransaction API 사용 안내

#### 1.2 GetReceipt 구현 ✅
- [x] 트랜잭션 해시 검증
- [x] RPC를 통해 영수증 조회
- [x] 영수증 데이터 파싱 및 반환

#### 1.3 GetBalance 구현 ✅
- [x] 주소 검증
- [x] RPC를 통해 잔액 조회
- [x] Wei 단위로 반환 (변환은 클라이언트에서)

#### 1.4 GetTransactionCount (Nonce) 구현 ✅
- [x] 주소 검증
- [x] RPC를 통해 nonce 조회
- [x] 응답 반환

#### 1.5 GetBlockByNumber 구현 ✅
- [x] 블록 번호 검증
- [x] RPC를 통해 블록 조회
- [x] 블록 데이터 파싱 및 트랜잭션 변환

#### 1.6 GetLatestBlockNumber 구현 ✅
- [x] RPC를 통해 최신 블록 번호 조회
- [x] 응답 반환

---

### 2. Ethereum Multisig 구현 (Gnosis Safe) ✅
**파일**: `internal/app/service/multisig/ethereum_multisig_service.go`

#### 2.1 EthereumMultisigService 구조체 생성 ✅
- [x] 의존성 정의 (EthereumRPCClient, KMSSigner, Logger, Repository)
- [x] Constructor 구현

#### 2.2 CreateProposeTransaction 구현 ✅
- [x] CompanyMsigInfo 조회
- [x] Gnosis Safe submitETHTransaction 데이터 생성
- [x] Nonce 조회
- [x] 가스 추정
- [x] KMS 서명
- [x] 트랜잭션 전송

#### 2.3 CreateApproveTransaction 구현 ✅
- [x] TxID 검증
- [x] Gnosis Safe confirmTransaction 데이터 생성
- [x] Nonce 조회 및 가스 추정
- [x] KMS 서명
- [x] 트랜잭션 전송

#### 2.4 Bootstrap 통합 ✅
- [x] EthereumMultisigService 생성 및 의존성 주입
- [x] MultisigService에 Proposer/Approver 인터페이스 연결

---

### 3. VASP 공개키 레지스트리 조회
**파일**: `internal/app/service/vasp/registry_service.go`, `internal/app/service/queue/service.go`

#### 3.1 VASP 레지스트리 서비스 생성 ✅
- [x] `internal/app/service/vasp/registry_service.go` 생성
- [x] LookupVaspByAddress 메서드 구현 (주소 기반 조회)
- [x] LookupVaspByEntityId 메서드 구현 (캐시 조회)
- [x] 공개키 캐싱 메커니즘 (TTL: 1시간)
- [x] GetPublicKey, GetEntityID 헬퍼 메서드

#### 3.2 Queue Service 업데이트 ✅
- [x] handleWithdrawalCompletion에서 하드코딩된 키 제거
- [x] VASP 레지스트리 조회 로직 추가
- [x] ToAddress 기반 공개키 조회
- [x] Fallback 메커니즘 (조회 실패 시 기본값 사용)
- [x] Bootstrap에 VaspRegistry 통합

#### 3.3 CodeVASP Handler 업데이트 ✅
- [x] VerifyAddress에서 공개키 조회 (Fallback 키 사용)
- [x] PreliminaryTransfer에서 공개키 조회 (Fallback 키 사용)
- [x] getRemoteVaspPublicKey 헬퍼 메서드로 통합
- [x] VASP 공개키 문제 해결 방안 문서화 (docs/VASP_PUBLIC_KEY_SOLUTION.md)

---

## 🟡 중간 우선순위 (관리 기능)

### 4. Admin Handler 시스템/큐 상태 조회 ✅
**파일**: `internal/app/server/handler/admin_handler.go`

#### 4.1 GetSystemStatus 구현 ✅
- [x] 데이터베이스 연결 상태 체크 (Ping 사용)
- [x] 큐 서비스 상태 체크 (ActiveWorkers, IsRunning)
- [x] 작업 통계 조회 (Pending, Processing, Completed, Failed)
- [x] Uptime 계산 및 포맷팅
- [x] AdminHandler에 db, queueService 의존성 추가

#### 4.2 GetQueueStatus 구현 ✅
- [x] 대기 중인 작업 수 조회 (pending)
- [x] 처리 중인 작업 수 조회 (processing + watching)
- [x] 실패한 작업 수 조회 (failed)
- [x] 워커 수 조회 (GetWorkerCount)

#### 4.3 GetTaskStatus 구현 ✅
- [x] 작업 ID 검증
- [x] Task 테이블에서 조회 (GetByUUID)
- [x] 상세 정보 반환 (포인터 필드 안전 처리)
- [x] 타입 변환 (TaskType.String(), TaskStatus.String())

---

### 5. Admin Handler RejectMultisigTransaction ✅
**파일**: `internal/app/server/handler/admin_handler.go`

#### 5.1 RejectMultisigTransaction 구현 ✅
- [x] 트랜잭션 ID 검증
- [x] msig_transaction_queue에서 트랜잭션 조회 (GetByTxUUID)
- [x] 현재 상태 확인 (이미 처리된 경우 에러 반환)
- [x] msig_transaction_queue 상태 업데이트 (rejected)
- [x] Task 상태 업데이트 (TaskStatusFailed)
- [x] 거부 사유 기록 (ErrorMsg에 저장)
- [x] 로그 처리 및 응답 반환

---

## 🟢 낮은 우선순위 (완성도)

### 6. CodeVASP Handler Webhook들 ✅
**파일**: `internal/app/server/handler/code_vasp_handler.go`

#### 6.1 CodeGetVerifyAddress Webhook ✅
- [x] Payload 복호화
- [x] 주소 검증 로직
- [x] DB에 요청 저장
- [x] 응답 생성 및 암호화
- [x] Java Backend 이름 검증 연동

#### 6.2 CodePostPreliminaryTransfer Webhook ✅
- [x] Payload 복호화
- [x] Transfer 정보 검증
- [x] DB에 저장 (VaspDepositRecord)
- [x] BeneficiaryVASP 정보 추가
- [x] 응답 암호화 및 생성
- [x] Java Backend 이름 검증 연동

#### 6.3 CodePostOnChainTransfer Webhook ✅
- [x] txid, vout 검증
- [x] 블록체인에서 트랜잭션 조회 (verifyOnChainTransaction)
- [x] DB 업데이트 (TransactionRecord, DepositTransactionRecord)
- [x] 입금 처리 (userPoolDeposit)
- [x] Syncer Task 생성

#### 6.4 CodeGetOriginatorTransferStatus Webhook ✅
- [x] transfer_id로 DB 조회 (VaspWithdrawRecord)
- [x] 현재 상태 반환 (txid, vout 포함)

#### 6.5 CodePutBeneficiaryTransferStatus Webhook ✅
- [x] transfer_id로 DB 조회 (VaspDepositRecord)
- [x] 상태 업데이트 (pending/failed/processing/confirmed/canceled)
- [x] 상태 플로우 검증 (ILLEGAL_STATEFLOW)
- [x] 응답 반환

#### 6.6 CodeGetVerifyTxid Webhook ✅
- [x] 트랜잭션 ID 검증
- [x] 블록체인에서 트랜잭션 조회
- [x] DB에 요청 저장

#### 6.7 CodeGetOriginatorTransferData Webhook ✅
- [x] 송신자 이전 데이터 조회
- [x] Java Backend 사용자 정보 조회
- [x] IVMS101 형식 응답 생성
- [x] Payload 암호화

#### 6.8 CodeGetHealthCheck Webhook ✅
- [x] 헬스 체크 응답

---

### 7. Java 백엔드 API 연동 ✅
**파일**: `internal/app/service/java_backend/client.go`

#### 7.1 Java Backend Client 생성 ✅
- [x] HTTP 클라이언트 구조체
- [x] Constructor 및 설정

#### 7.2 사용자 이름 검증 API ✅
- [x] CheckUser 메서드 구현
- [x] 한글/영문 이름 검증
- [x] IVMS101 형식 반환

#### 7.3 사용자 정보 조회 API ✅
- [x] GetUserByUUID 메서드 구현
- [x] GetUserByAddress 메서드 구현
- [x] 사용자 상세 정보 반환

#### 7.4 CodeVASP Handler 통합 ✅
- [x] CodeVaspHandler 구조체에 javaBackendClient 추가
- [x] Bootstrap에서 의존성 주입
- [x] Config에 JavaBackend 설정 추가
- [x] CodeGetOriginatorTransferData에서 사용자 정보 조회 (GetUserByUUID 사용)
- [x] 더미 데이터 제거 및 Java Backend로 대체
- [x] Fallback 메커니즘 구현 (Java Backend 없을 시 더미 데이터)

---

### 8. 기타 개선 사항

#### 8.1 테스트 환경 IAM 시크릿 로드
**파일**: `internal/app/bootstrap/application.go`
- [ ] 환경별 시크릿 분리
- [ ] test 환경 시크릿 로드 로직

#### 8.2 에러 처리 개선 ✅
**파일**: `internal/app/errors/errors.go`
- [x] 커스텀 에러 타입 정의 (AppError)
- [x] 에러 코드 표준화 (1000~7000번대 체계)
- [x] HTTP 상태 코드 자동 매핑
- [x] 에러 래핑 및 컨텍스트 추가 (WithField, WithFields)
- [x] 헬퍼 함수 (NewNotFoundError, NewDatabaseError, 등)

#### 8.3 로깅 개선 ✅
**파일**: `internal/app/infrastructure/logger/fields.go`, `trace.go`
- [x] 구조화된 로그 필드 표준화 (FieldBuilder)
- [x] 트랜잭션 추적 ID 추가 (Context 기반)
- [x] 민감 정보 마스킹 (개인키, 이메일, 전화번호, 카드번호 등)
- [x] Context 기반 로깅 헬퍼 (ContextFieldsBuilder)
- [x] 실행 시간 자동 계산
- [x] 표준 필드 상수 정의 (FieldTraceID, FieldUserUUID, 등)

---

## 구현 진행 순서

1. **[완료]** Ethereum Handler 기본 메서드들 (1.1 ~ 1.6) ✅
2. **[완료]** Ethereum Multisig 구현 (2.1 ~ 2.4) ✅
3. **[완료]** VASP 공개키 레지스트리 조회 (3.1 ~ 3.3) ✅
4. **[완료]** Admin Handler 상태 조회 (4.1 ~ 4.3) ✅
5. **[완료]** Admin Handler Reject (5.1) ✅
6. **[완료]** CodeVASP Webhook (6.1 ~ 6.8) ✅
   - 모든 Webhook 구현 완료
   - Java Backend 이름 검증 연동 완료
7. **[완료]** Java 백엔드 연동 (7.1 ~ 7.4) ✅
8. **[다음]** 기타 개선 사항 (8.1 ~ 8.3)

---

## 참고 자료

- Hint 디렉토리: `_hint/internal/ethereum/`, `_hint/internal/filecoin/`
- Gnosis Safe 문서: https://docs.safe.global/
- Ethereum JSON-RPC: https://ethereum.org/en/developers/docs/apis/json-rpc/
- Filecoin 참고 구현: `internal/app/service/multisig/filecoin_multisig_service.go`
- VASP 공개키 해결 방안: `docs/VASP_PUBLIC_KEY_SOLUTION.md`
- 에러 처리 및 로깅 가이드: `docs/ERROR_HANDLING_AND_LOGGING.md`
- 코드 검토 보고서: `docs/CODE_REVIEW_REPORT.md`

---

## 최근 완료 항목 요약 (2025-11-02)

### 1. Admin Handler 모니터링 기능 ✅
- GetSystemStatus, GetQueueStatus, GetTaskStatus 구현
- RejectMultisigTransaction 구현 (상태 검증 및 업데이트)

### 2. Java Backend API 연동 ✅
- HTTP 클라이언트 구현 (CheckUser, GetUserByUUID, GetUserByAddress)
- CodeVaspHandler 통합 (사용자 정보 조회 실제 사용)
- 한글/영문 이름 파싱 로직 구현
- Fallback 메커니즘 구현

### 3. VASP Registry Service 통합 완료 ✅
- getRemoteVaspPublicKey 헬퍼 메서드로 통합
- CodeGetOriginatorTransferData에서 ToAddress 기반 조회 성공
- VerifyAddress/PreliminaryTransfer에서 Fallback 키 사용
- Chicken-and-egg 문제 문서화 및 해결 방안 제시

### 4. CodeVASP Webhook 완전 구현 ✅
- 8개 Webhook 모두 구현 완료 확인
- VerifyAddress에 Java Backend 이름 검증 연동
- PreliminaryTransfer에 Java Backend 이름 검증 연동
- 모든 Webhook에서 payload 암복호화, DB 저장, 상태 관리 완료

### 5. 문서화 ✅
- [docs/VASP_PUBLIC_KEY_SOLUTION.md](docs/VASP_PUBLIC_KEY_SOLUTION.md) 작성
  - Chicken-and-egg 문제 분석
  - 4가지 해결 방안 제시 (Entity ID 기반, 사전 등록, mTLS, 하이브리드)
  - 구현 예시 및 테스트 계획
- [docs/ERROR_HANDLING_AND_LOGGING.md](docs/ERROR_HANDLING_AND_LOGGING.md) 작성
  - 커스텀 에러 처리 가이드
  - 구조화된 로깅 가이드
  - 트랜잭션 추적 가이드
  - 민감 정보 마스킹 가이드
  - 실제 사용 예시 및 베스트 프랙티스
- [docs/CODE_REVIEW_REPORT.md](docs/CODE_REVIEW_REPORT.md) 작성
  - 전체 코드베이스 구조 점검
  - 발견된 문제점 및 개선 권장사항
  - 우선순위별 액션 아이템

### 6. 코드 품질 개선 ✅
- [x] 디버그 출력문 제거 (fmt.Printf)
- [x] 백업 파일 제거 (.backup)
- [x] .gitignore 파일 생성
- [x] 빌드 검증 완료
- [x] 완료된 TODO 주석 제거 (2개)

### 7. 대형 핸들러 파일 리팩토링 ✅
- [x] code_vasp_handler.go 분리 (1494 lines → 5개 파일)
  - [x] code_vasp_handler.go (73 lines) - 핵심 구조체
  - [x] code_vasp_helpers.go (369 lines) - 헬퍼 함수들
  - [x] code_vasp_verify.go (250 lines) - 검증
  - [x] code_vasp_transfer.go (572 lines) - 전송
  - [x] code_vasp_status.go (353 lines) - 상태
- [x] web_facade_handler.go 분리 (1209 lines → 4개 파일)
  - [x] web_facade_handler.go (79 lines) - 핵심 구조체
  - [x] web_facade_transfer.go (610 lines) - 전송 작업
  - [x] web_facade_query.go (327 lines) - 조회 작업
  - [x] web_facade_wallet.go (222 lines) - 지갑 작업
- [x] 빌드 검증 완료
- [x] 리팩토링 보고서 작성 (docs/FILE_REFACTORING_SUMMARY.md)
