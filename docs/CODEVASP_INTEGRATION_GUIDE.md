# CodeVASP 통합 가이드

이 문서는 CodeVASP API와의 통합 방법과 암복호화 기능 사용법을 설명합니다.

## 목차
- [개요](#개요)
- [설정](#설정)
- [클라이언트 초기화](#클라이언트-초기화)
- [주요 기능](#주요-기능)
- [전체 워크플로우](#전체-워크플로우)
- [에러 핸들링](#에러-핸들링)
- [보안 고려사항](#보안-고려사항)

## 개요

CodeVASP는 가상자산 서비스 사업자(VASP) 간의 안전한 정보 교환을 위한 프로토콜입니다.
이 통합은 다음 기능을 제공합니다:

- **Ed25519 기반 서명**: 요청 무결성 보장
- **Curve25519 기반 암복호화**: 민감한 데이터 보호
- **VASP 조회**: 상대방 VASP의 공개키 조회 및 캐싱
- **자동 재시도**: 네트워크 장애 대응

## 설정

### 환경변수

```bash
# CodeVASP API 기본 설정
CODEVASP_BASE_URL=https://api.codevasp.io
CODEVASP_API_KEY=your-api-key-here
CODEVASP_TIMEOUT=30s
CODEVASP_RETRY_COUNT=3

# 암복호화 설정 (필수)
CODEVASP_PRIVATE_KEY=your-ed25519-private-key-base64
CODEVASP_VASP_ENTITY_ID=your-vasp-entity-id
```

### 설정 구조체

```go
type CodeVASPConfig struct {
    BaseUrl      string
    ApiKey       string
    Timeout      string
    RetryCount   int
    PrivateKey   string  // Ed25519 개인키 (Base64)
    VaspEntityId string  // VASP Entity ID
}
```

## 클라이언트 초기화

```go
import (
    "new-fm-go-rpc/internal/app/config"
    "new-fm-go-rpc/internal/app/infrastructure/codevasp"
    "new-fm-go-rpc/internal/app/service/codevasp"
)

// 1. 설정 로드
cfg := &config.CodeVASPConfig{
    BaseUrl:      "https://api.codevasp.io",
    ApiKey:       "your-api-key",
    Timeout:      "30s",
    RetryCount:   3,
    PrivateKey:   "your-private-key-base64",
    VaspEntityId: "your-entity-id",
}

// 2. 클라이언트 생성
client, err := codevasp.NewCodeVASPClient(cfg, logger)
if err != nil {
    log.Fatal(err)
}
defer client.Close()

// 3. 서비스 생성
service := codevasp.NewCodeVaspService(cfg.BaseUrl, logger, client)
```

## 주요 기능

### 1. VASP 조회 (공개키 획득)

```go
// 주소를 통해 상대방 VASP의 공개키를 조회
response, err := service.LookupVasp(
    ctx,
    "BTC",                    // currency
    "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh", // address
    "mainnet",                // network
)

if err != nil {
    log.Fatal(err)
}

if response.Result != "SUCCESS" {
    log.Printf("VASP 조회 실패: %s - %s", response.ReasonType, response.ReasonMsg)
    return
}

// 조회된 공개키를 캐시에 저장
remotePublicKey := response.BeneficiaryVaspPubKey
client.SetCachedPublicKey(address, response.BeneficiaryVaspEntityId, remotePublicKey)
```

### 2. 주소 검증

```go
// 캐시에서 공개키 조회 (선택사항)
remotePublicKey, cached := client.GetCachedPublicKey(address)
if !cached {
    // 캐시에 없으면 VASP 조회 수행
    // ... LookupVasp 호출
}

// 주소 검증 요청
response, err := service.RequestVerifyAddress(
    ctx,
    "BTC",           // currency
    address,         // address
    remotePublicKey, // 상대방 공개키 (빈 문자열이면 헤더에 포함되지 않음)
)

if err != nil {
    log.Fatal(err)
}

log.Printf("검증 결과: %s", response.Result)
```

### 3. 자산 이전 허가 요청 (암호화)

```go
// IVMS101 payload 준비 (선택사항, nil이면 기본값 사용)
ivmsPayload := map[string]interface{}{
    "ivms101": map[string]interface{}{
        "Originator": map[string]interface{}{
            "accountNumber": []string{withdrawAddress},
        },
        "OriginatingVASP": map[string]interface{}{
            // ... VASP 정보
        },
        "Beneficiary": map[string]interface{}{
            "accountNumber": []string{withdrawAddress},
        },
    },
}

// 자산 이전 허가 요청 (payload 자동 암호화)
response, err := service.RequestPreliminaryTransfer(
    ctx,
    "TRANSFER-001",     // transferID
    "mainnet",          // network
    "BTC",              // currency
    withdrawAddress,    // withdrawAddress
    "0.1",              // amount
    "50000",            // tokenPriceAtTime
    remotePublicKey,    // 상대방 공개키 (필수)
    ivmsPayload,        // 암호화할 payload (nil 가능)
)

if err != nil {
    log.Fatal(err)
}

// 응답의 payload는 자동으로 복호화됨
log.Printf("Transfer ID: %s", response.TransferID)
log.Printf("결과: %s", response.Result)
if response.Payload != nil {
    log.Printf("복호화된 Payload: %+v", response.Payload)
}
```

### 4. 전송 상태 업데이트

```go
response, err := service.FinishTransfer(
    ctx,
    "TRANSFER-001",     // transferID
    "CONFIRMED",        // status
    "COMPLETED",        // reasonType
    remotePublicKey,    // 상대방 공개키
)

if err != nil {
    log.Fatal(err)
}

log.Printf("상태 업데이트 결과: %s", response.Result)
```

### 5. TXID 전송

```go
response, err := service.ReportTransferResult(
    ctx,
    "TRANSFER-001",     // transferID
    "abc123...",        // txid
    "0",                // vout
    remotePublicKey,    // 상대방 공개키
)

if err != nil {
    log.Fatal(err)
}

log.Printf("TXID 전송 결과: %s", response.Result)
```

## 전체 워크플로우

```go
func ProcessTransfer(ctx context.Context, service *codevasp.CodeVaspService,
                     client *codevasp.CodeVASPClient, address, currency string) error {

    // Step 1: VASP 조회 및 공개키 획득
    vaspInfo, err := service.LookupVasp(ctx, currency, address, "mainnet")
    if err != nil {
        return fmt.Errorf("VASP 조회 실패: %w", err)
    }

    if vaspInfo.Result != "SUCCESS" {
        return fmt.Errorf("VASP를 찾을 수 없습니다: %s", vaspInfo.ReasonMsg)
    }

    remotePublicKey := vaspInfo.BeneficiaryVaspPubKey

    // 공개키 캐싱
    client.SetCachedPublicKey(address, vaspInfo.BeneficiaryVaspEntityId, remotePublicKey)

    // Step 2: 주소 검증
    verifyResp, err := service.RequestVerifyAddress(ctx, currency, address, remotePublicKey)
    if err != nil {
        return fmt.Errorf("주소 검증 실패: %w", err)
    }

    if verifyResp.Result != "VERIFIED" {
        return fmt.Errorf("주소 검증 실패: %s", verifyResp.ReasonMsg)
    }

    // Step 3: 자산 이전 허가 요청
    transferID := generateTransferID()
    transferResp, err := service.RequestPreliminaryTransfer(
        ctx,
        transferID,
        "mainnet",
        currency,
        address,
        "0.1",
        "50000",
        remotePublicKey,
        nil, // 기본 payload 사용
    )
    if err != nil {
        return fmt.Errorf("자산 이전 허가 요청 실패: %w", err)
    }

    if transferResp.Result != "ACCEPTED" {
        return fmt.Errorf("자산 이전 거부됨: %s", transferResp.ReasonMsg)
    }

    // Step 4: 블록체인 전송 수행
    txid, err := performBlockchainTransfer(ctx, address, "0.1")
    if err != nil {
        // 전송 실패 상태 업데이트
        service.FinishTransfer(ctx, transferID, "FAILED", "TX_FAILED", remotePublicKey)
        return fmt.Errorf("블록체인 전송 실패: %w", err)
    }

    // Step 5: TXID 전송
    txidResp, err := service.ReportTransferResult(ctx, transferID, txid, "0", remotePublicKey)
    if err != nil {
        return fmt.Errorf("TXID 전송 실패: %w", err)
    }

    // Step 6: 전송 완료 상태 업데이트
    finishResp, err := service.FinishTransfer(ctx, transferID, "CONFIRMED", "COMPLETED", remotePublicKey)
    if err != nil {
        return fmt.Errorf("상태 업데이트 실패: %w", err)
    }

    log.Printf("전송 완료: %s", finishResp.Result)
    return nil
}

func generateTransferID() string {
    return fmt.Sprintf("TRANSFER-%d", time.Now().Unix())
}

func performBlockchainTransfer(ctx context.Context, address, amount string) (string, error) {
    // 실제 블록체인 전송 로직
    return "0x123abc...", nil
}
```

## 에러 핸들링

```go
response, err := service.RequestPreliminaryTransfer(...)
if err != nil {
    // 네트워크 또는 시스템 에러
    log.Printf("시스템 에러: %v", err)
    return err
}

// 비즈니스 로직 에러는 response.Result로 확인
switch response.Result {
case "ACCEPTED":
    log.Println("요청 승인됨")
case "REJECTED":
    log.Printf("요청 거부됨: %s - %s", response.ReasonType, response.ReasonMsg)
case "PENDING":
    log.Println("요청 대기 중")
default:
    log.Printf("알 수 없는 결과: %s", response.Result)
}
```

## 보안 고려사항

### 1. 개인키 관리
- **절대 코드에 하드코딩하지 마세요**
- 환경변수나 보안 볼트(Vault)를 사용하세요
- 개인키는 Base64로 인코딩된 32바이트 또는 64바이트 Ed25519 키입니다

### 2. 공개키 검증
- 상대방 VASP의 공개키는 반드시 공식 CodeVASP API를 통해 조회하세요
- 캐시된 공개키는 24시간 후 자동 만료됩니다
- 필요시 `client.ClearPublicKeyCache()`로 캐시를 수동으로 초기화할 수 있습니다

### 3. 암호화된 Payload
- 민감한 정보(IVMS101 데이터)는 항상 암호화되어 전송됩니다
- 암호화는 Curve25519 ECDH + AES-256-GCM을 사용합니다
- 복호화는 자동으로 수행되므로 별도 처리가 불필요합니다

### 4. 서명 검증
- 모든 요청은 Ed25519 서명으로 무결성이 보장됩니다
- 서명에는 타임스탬프와 논스(nonce)가 포함되어 재전송 공격을 방지합니다

### 5. HTTPS 사용
- 프로덕션 환경에서는 반드시 HTTPS를 사용하세요
- API 키는 안전하게 관리하세요

## 테스트

암복호화 모듈 테스트:
```bash
go test ./internal/app/infrastructure/codevasp/crypto/... -v
```

전체 CodeVASP 모듈 빌드:
```bash
go build ./internal/app/infrastructure/codevasp/...
go build ./internal/app/service/codevasp/...
```

## 참고자료

- [CodeVASP 공식 문서](https://docs.codevasp.io)
- [Ed25519 서명](https://ed25519.cr.yp.to/)
- [Curve25519 암호화](https://cr.yp.to/ecdh.html)
- [IVMS101 표준](https://intervasp.org/)

## 문의

기술 지원이 필요하신 경우 다음으로 연락주세요:
- 이메일: support@example.com
- 이슈 트래커: https://github.com/your-org/new-fm-go-rpc/issues
