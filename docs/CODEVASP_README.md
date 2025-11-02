# CodeVASP 암복호화 통합

이 프로젝트는 CodeVASP API와의 안전한 통신을 위한 암복호화 기능을 제공합니다.

## 주요 기능

### 🔐 암복호화 모듈
- **Ed25519 서명**: 요청 무결성 및 인증
- **Curve25519 암호화**: ECDH + AES-256-GCM 기반 페이로드 암호화
- **자동 키 변환**: Ed25519 ↔ Curve25519 자동 변환

### 📡 CodeVASP API 통합
- **주소 검증** (VerifyAddress)
- **자산 이전 허가** (PreliminaryTransfer) - 자동 암복호화
- **전송 상태 업데이트** (FinishTransfer)
- **TXID 전송** (ReportTransferResult)
- **VASP 조회** (LookupVasp) - 공개키 조회

### ⚡ 편의 기능
- 원격 VASP 공개키 캐싱 (24시간 TTL)
- 자동 재시도 (네트워크 장애 대응)
- 상세 로깅

## 프로젝트 구조

```
internal/app/
├── infrastructure/codevasp/
│   ├── crypto/                 # 암복호화 핵심 모듈
│   │   ├── crypto.go          # Curve25519 ECDH + AES-256-GCM
│   │   ├── keys.go            # Ed25519/Curve25519 키 관리
│   │   ├── signature.go       # Ed25519 서명 생성
│   │   └── *_test.go          # 단위 테스트
│   ├── client.go              # HTTP 클라이언트 + 캐시
│   ├── encrypt.go             # 암호화 헬퍼
│   └── signed_request.go      # 서명된 요청 헬퍼
├── service/codevasp/
│   └── codevasp_service.go    # 비즈니스 로직 서비스
└── config/
    └── codevasp_config.go     # 설정 구조체
```

## 빠른 시작

### 1. 환경변수 설정

```bash
export CODEVASP_BASE_URL="https://api.codevasp.io"
export CODEVASP_API_KEY="your-api-key"
export CODEVASP_PRIVATE_KEY="your-ed25519-private-key-base64"
export CODEVASP_VASP_ENTITY_ID="your-vasp-entity-id"
export CODEVASP_TIMEOUT="30s"
export CODEVASP_RETRY_COUNT="3"
```

### 2. 코드 예제

```go
import (
    "context"
    "new-fm-go-rpc/internal/app/infrastructure/codevasp"
    cvservice "new-fm-go-rpc/internal/app/service/codevasp"
)

// 클라이언트 초기화
client, err := codevasp.NewCodeVASPClient(config, logger)
if err != nil {
    log.Fatal(err)
}

// 서비스 초기화
service := cvservice.NewCodeVaspService(config.BaseUrl, logger, client)

// VASP 조회 (공개키 획득)
vaspInfo, err := service.LookupVasp(ctx, "BTC", address, "mainnet")
if err != nil {
    log.Fatal(err)
}
remotePublicKey := vaspInfo.BeneficiaryVaspPubKey

// 자산 이전 요청 (자동 암호화/복호화)
response, err := service.RequestPreliminaryTransfer(
    ctx,
    transferID,
    "mainnet",
    "BTC",
    address,
    "0.1",
    "50000",
    remotePublicKey,
    nil, // 기본 IVMS101 페이로드 사용
)
```

자세한 사용법은 [통합 가이드](./CODEVASP_INTEGRATION_GUIDE.md)를 참고하세요.

## 테스트

### 단위 테스트 실행
```bash
# 암복호화 모듈 테스트
go test ./internal/app/infrastructure/codevasp/crypto/... -v

# 전체 테스트
go test ./internal/app/infrastructure/codevasp/... -v
```

### 빌드 확인
```bash
go build ./internal/app/infrastructure/codevasp/...
go build ./internal/app/service/codevasp/...
```

## 보안

- ✅ Ed25519 서명으로 요청 무결성 보장
- ✅ Curve25519 ECDH로 안전한 키 교환
- ✅ AES-256-GCM으로 페이로드 암호화
- ✅ 타임스탬프 + 논스로 재전송 공격 방지
- ✅ 공개키 캐싱으로 중간자 공격 방지

⚠️ **중요**: 개인키는 절대 코드에 하드코딩하지 마세요. 반드시 환경변수나 보안 볼트를 사용하세요.

## API 엔드포인트

| API | 메서드 | 암호화 | 서명 | 설명 |
|-----|--------|--------|------|------|
| `/v1/code/FindVasp/codexchange` | POST | ❌ | ✅ | VASP 조회 (공개키 획득) |
| `/v1/code/VerifyAddress/codexchange` | POST | ❌ | ✅ | 주소 검증 |
| `/v1/code/transfer/codexchange` | POST | ✅ | ✅ | 자산 이전 허가 요청 |
| `/v1/code/transfer/codexchange-non-kor/status` | PUT | ❌ | ✅ | 전송 상태 업데이트 |
| `/v1/code/transfer/codexchange-non-kor/txid` | POST | ❌ | ✅ | TXID 전송 |

## 의존성

```go
require (
    github.com/agl/ed25519 v0.0.0-20170116200512-5312a6153412
    golang.org/x/crypto v0.31.0
)
```

## 문서

- 📖 [통합 가이드](./CODEVASP_INTEGRATION_GUIDE.md) - 상세 사용법 및 예제
- 📖 [환경변수 문서](./ENV_VARIABLES.md) - 설정 가이드
- 📖 [CodeVASP 공식 문서](https://docs.codevasp.io)

## 라이선스

이 프로젝트는 내부 사용을 위한 것입니다.

## 지원

문의사항이 있으시면 개발팀에 연락주세요.
