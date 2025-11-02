# CodeVASP 암복호화 모듈 마이그레이션 가이드

이 문서는 기존 `_hint/codevasp_cipher` 코드를 새로운 통합 암복호화 모듈로 마이그레이션하는 방법을 설명합니다.

## 목차
- [개요](#개요)
- [변경 사항 요약](#변경-사항-요약)
- [마이그레이션 단계](#마이그레이션-단계)
- [코드 변경 예제](#코드-변경-예제)
- [API 매핑](#api-매핑)
- [주의사항](#주의사항)

---

## 개요

### 기존 구조 (_hint/codevasp_cipher)
기존 코드는 `crypto_utils.go`에 암복호화 함수들이 있고, 각 API 호출마다 직접 HTTP 요청을 생성하는 방식이었습니다.

**문제점**:
- 암복호화 로직이 여러 곳에 중복
- HTTP 헤더 생성 로직이 각 파일마다 반복
- 재시도, 로깅 등 공통 기능 부재
- 공개키 캐싱 미지원

### 새로운 구조
새로운 구조는 3계층으로 분리되어 있습니다:

```
1. crypto 패키지 (핵심 암복호화)
   - crypto.go: Curve25519 + AES-256-GCM
   - keys.go: 키 관리 및 변환
   - signature.go: Ed25519 서명

2. client 패키지 (HTTP 통신 + 캐시)
   - client.go: HTTP 클라이언트
   - signed_request.go: 서명된 요청
   - encrypt.go: 암호화 헬퍼

3. service 패키지 (비즈니스 로직)
   - codevasp_service.go: API 메서드
```

---

## 변경 사항 요약

| 기능 | 기존 (_hint) | 새로운 모듈 | 비고 |
|------|--------------|-------------|------|
| **암호화 알고리즘** | NaCl Box (Curve25519) | Curve25519 ECDH + AES-256-GCM | 동일한 보안 수준 |
| **서명 알고리즘** | Ed25519 | Ed25519 | 동일 |
| **키 변환** | `extra25519` | `extra25519` | 동일 |
| **HTTP 클라이언트** | 직접 구현 | `CodeVASPClient` | 통합 |
| **헤더 생성** | 각 파일마다 반복 | `buildRequestHeaders()` | 중앙화 |
| **공개키 캐싱** | ❌ 없음 | ✅ 24시간 TTL | 신규 |
| **재시도** | ❌ 없음 | ✅ 설정 가능 | 신규 |
| **로깅** | ❌ 없음 | ✅ 통합 로거 | 신규 |

---

## 마이그레이션 단계

### Step 1: 의존성 확인

기존과 동일한 의존성을 사용합니다:
```go
require (
    github.com/agl/ed25519 v0.0.0-20170116200512-5312a6153412
    golang.org/x/crypto v0.31.0
)
```

### Step 2: Import 변경

**기존 코드**:
```go
import (
    crypto "github.com/codevasp-lab/go-example/utils"
    "github.com/agl/ed25519/extra25519"
)
```

**새로운 코드**:
```go
import (
    "new-fm-go-rpc/internal/app/infrastructure/codevasp"
    cvservice "new-fm-go-rpc/internal/app/service/codevasp"
    codevasp_crypto "new-fm-go-rpc/internal/app/infrastructure/codevasp/crypto"
)
```

### Step 3: 클라이언트 초기화

**기존 코드** (초기화 없음, 매번 직접 HTTP 요청):
```go
client := &http.Client{}
req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
// ... 헤더 설정 ...
resp, err := client.Do(req)
```

**새로운 코드**:
```go
// 한 번만 초기화
client, err := codevasp.NewCodeVASPClient(config, logger)
service := cvservice.NewCodeVaspService(config.BaseUrl, logger, client)

// 이후 간단하게 사용
response, err := service.RequestVerifyAddress(ctx, currency, address, remotePublicKey)
```

---

## 코드 변경 예제

### 예제 1: 공개키 생성

**기존 코드** (`_hint/codevasp_cipher/utils/crypto_utils.go`):
```go
func GetPublicKey(base64OwnPrivateKey string) (string, error) {
    privateKeyBytes, err := base64.StdEncoding.DecodeString(base64OwnPrivateKey)
    if err != nil {
        return "", fmt.Errorf("failed to decode private key: %v", err)
    }

    if len(privateKeyBytes) != ed25519.SeedSize {
        return "", fmt.Errorf("invalid private key length: got %d, want %d", len(privateKeyBytes), ed25519.SeedSize)
    }

    privateKey := ed25519.NewKeyFromSeed(privateKeyBytes)
    publicKey := privateKey.Public().(ed25519.PublicKey)
    base64PublicKey := base64.StdEncoding.EncodeToString(publicKey)

    return base64PublicKey, nil
}
```

**새로운 코드**:
```go
import codevasp_crypto "new-fm-go-rpc/internal/app/infrastructure/codevasp/crypto"

publicKey, err := codevasp_crypto.GetPublicKey(base64OwnPrivateKey)
```

동일한 함수, 동일한 인터페이스!

### 예제 2: 서명 생성

**기존 코드**:
```go
signature, err := crypto.GenerateSignature(requestBodyJsonString, base64OwnPrivateKey)
fmt.Printf("Signature: %s\n", signature.Signature)
fmt.Printf("Nonce: %d\n", signature.Nonce)
fmt.Printf("DateTime: %s\n", signature.DateTime)
```

**새로운 코드**:
```go
signature, err := codevasp_crypto.GenerateSignature(requestBodyJsonString, base64OwnPrivateKey)
// 동일한 구조체 반환
fmt.Printf("Signature: %s\n", signature.Signature)
fmt.Printf("Nonce: %d\n", signature.Nonce)
fmt.Printf("DateTime: %s\n", signature.DateTime)
```

### 예제 3: 페이로드 암호화 (가장 큰 변경점)

**기존 코드** (`_hint/codevasp_cipher/asset_transfer_authorization_test.go`):
```go
// 1. Ed25519 → Curve25519 수동 변환
senderPrivateKey, _ := base64.StdEncoding.DecodeString(base64OwnPrivateKey)
senderPrivateKey = crypto.PaddingShift(senderPrivateKey, 64)
receiverPublicKey, _ := base64.StdEncoding.DecodeString(base64RemotePublicKey)

var curve25519SenderPrivateKey [32]byte
extra25519.PrivateKeyToCurve25519(&curve25519SenderPrivateKey, (*[64]byte)(senderPrivateKey))
var curve25519ReceiverPublicKey [32]byte
extra25519.PublicKeyToCurve25519(&curve25519ReceiverPublicKey, (*[32]byte)(receiverPublicKey))

// 2. NaCl Box 생성
newRequest, err := crypto.Sodium(
    base64.StdEncoding.EncodeToString(curve25519SenderPrivateKey[:]),
    base64.StdEncoding.EncodeToString(curve25519ReceiverPublicKey[:]),
)

// 3. 암호화
jsonString := string(jsonData)
encryptedMessage, err := newRequest.Encrypt(jsonString)
base64Encrypted := base64.StdEncoding.EncodeToString(encryptedMessage)

// 4. 요청 바디에 추가
requestBody["payload"] = base64Encrypted
```

**새로운 코드**:
```go
// 서비스 레이어에서 자동 처리!
response, err := service.RequestPreliminaryTransfer(
    ctx,
    transferID,
    "mainnet",
    "BTC",
    address,
    "0.1",
    "50000",
    remotePublicKey,  // 상대방 공개키만 제공
    ivmsPayload,      // 암호화할 payload
)
// 내부적으로 자동으로:
// 1. Ed25519 → Curve25519 변환
// 2. Payload 암호화
// 3. 서명된 요청 전송
// 4. 응답 복호화
```

### 예제 4: 페이로드 복호화

**기존 코드** (`_hint/codevasp_cipher/decrypt_payload_test.go`):
```go
privateKey, _ := base64.StdEncoding.DecodeString(ownPrivateKey)
privateKey = crypto.PaddingShift(privateKey, 64)
remotePublicKey, _ := base64.StdEncoding.DecodeString(reqPubkey)

// Curve25519 변환
var curve25519SenderPrivateKey [32]byte
extra25519.PrivateKeyToCurve25519(&curve25519SenderPrivateKey, (*[64]byte)(privateKey))
var curve25519ReceiverPublicKey [32]byte
extra25519.PublicKeyToCurve25519(&curve25519ReceiverPublicKey, (*[32]byte)(remotePublicKey))

// 복호화
decodedPayload, _ := base64.StdEncoding.DecodeString(payload)
newResponse, err := crypto.Sodium(
    base64.StdEncoding.EncodeToString(curve25519SenderPrivateKey[:]),
    base64.StdEncoding.EncodeToString(curve25519ReceiverPublicKey[:]),
)
decrypted, err := newResponse.Decrypt(decodedPayload)

// JSON 파싱
var objPayload interface{}
json.Unmarshal(decrypted, &objPayload)
```

**새로운 코드**:
```go
// 서비스 레이어에서 자동 복호화!
response, err := service.RequestPreliminaryTransfer(...)
// response.Payload가 이미 복호화되어 있음

// 또는 직접 복호화가 필요하면
responseMap := map[string]interface{}{
    "payload": base64EncryptedPayload,
}
decryptedResponse, err := client.DecryptResponsePayload(responseMap, remotePublicKey)
```

### 예제 5: 주소 검증 API

**기존 코드** (`_hint/internal/codevasp/repository/code_verify_address.go`):
```go
// 1. 헤더 생성
reqPubKey := os.Getenv("YOUR_VASP_PUBLIC_KEY")
reqSignature := "YOUR_REQUEST_SIGNATURE"
reqOrigin := fmt.Sprintf("code:%s", yourVaspEntityID)
reqDatetime := time.Now().UTC().Format("2006-01-02T15:04:05Z")
nonceBigInt, _ := rand.Int(rand.Reader, big.NewInt(2147483647))
reqNonce := int32(nonceBigInt.Int64())

// 2. 요청 바디 생성
lookupParams := models.VaspLookupRequest{
    Currency:      "XRP",
    AddressNumber: "rHcFoo6a9qT5NHiVn1THQRhsEGcxtYCV4d:memo or tag",
    Network:       "XRP",
    RequestID:     uuid.New().String(),
    CallbackURL:   "https://your-callback-url.com/vasp-lookup-result",
}
jsonBody, _ := json.Marshal(lookupParams)

// 3. HTTP 요청 생성
client := &http.Client{}
req, _ := http.NewRequest("POST", VASP_LOOKUP_URL, bytes.NewBuffer(jsonBody))

// 4. 헤더 설정
req.Header.Set("Content-Type", "application/json")
req.Header.Set("Accept", "application/json")
req.Header.Set("X-Code-Req-PubKey", reqPubKey)
req.Header.Set("X-Code-Req-Signature", reqSignature)
req.Header.Set("X-Request-Origin", reqOrigin)
req.Header.Set("X-Code-Req-Datetime", reqDatetime)
req.Header.Set("X-Code-Req-Nonce", fmt.Sprintf("%d", reqNonce))

// 5. 요청 전송
resp, _ := client.Do(req)
defer resp.Body.Close()

// 6. 응답 처리
body, _ := ioutil.ReadAll(resp.Body)
var vaspResponse models.VaspLookupResponse
json.Unmarshal(body, &vaspResponse)
```

**새로운 코드**:
```go
// 한 줄로 끝!
response, err := service.RequestVerifyAddress(ctx, "XRP", address, remotePublicKey)
if err != nil {
    log.Fatal(err)
}

log.Printf("결과: %s", response.Result)
// 모든 헤더 생성, 서명, HTTP 요청이 자동으로 처리됨
```

---

## API 매핑

### 저수준 암복호화 함수 (직접 사용 가능)

| 기존 함수 | 새로운 함수 | 패키지 | 비고 |
|-----------|-------------|--------|------|
| `crypto.GetPublicKey()` | `codevasp_crypto.GetPublicKey()` | `crypto` | 동일 |
| `crypto.GenerateSignature()` | `codevasp_crypto.GenerateSignature()` | `crypto` | 동일 |
| `crypto.PaddingShift()` | `codevasp_crypto.PaddingShift()` | `crypto` | 동일 |
| `crypto.Sodium()` | `codevasp_crypto.NewCurve25519KeyPair()` | `crypto` | 함수명만 변경 |
| `Curve25519.Encrypt()` | `keyPair.Encrypt()` | `crypto` | 동일 |
| `Curve25519.Decrypt()` | `keyPair.Decrypt()` | `crypto` | 동일 |

### 고수준 서비스 함수 (권장)

| 기존 패턴 | 새로운 메서드 | 비고 |
|-----------|---------------|------|
| 수동 헤더 + HTTP 요청 | `service.RequestVerifyAddress()` | 주소 검증 |
| 수동 암호화 + HTTP 요청 | `service.RequestPreliminaryTransfer()` | 자산 이전 허가 |
| 수동 헤더 + HTTP 요청 | `service.FinishTransfer()` | 상태 업데이트 |
| 수동 헤더 + HTTP 요청 | `service.ReportTransferResult()` | TXID 전송 |
| ❌ 미구현 | `service.LookupVasp()` | **신규**: VASP 조회 |
| ❌ 미구현 | `client.GetCachedPublicKey()` | **신규**: 캐시 조회 |
| ❌ 미구현 | `client.SetCachedPublicKey()` | **신규**: 캐시 저장 |

---

## 주의사항

### 1. 암호화 알고리즘 변경

**기존**: NaCl Box (내부적으로 XSalsa20-Poly1305)
**새로운**: Curve25519 ECDH + AES-256-GCM

둘 다 Curve25519 기반이지만 **대칭 암호화 알고리즘이 다릅니다**.

⚠️ **중요**: 기존 암호화된 데이터는 새로운 모듈로 복호화할 수 없습니다!

**해결 방법**:
- 새로운 전송부터 새 모듈 사용
- 기존 데이터는 기존 모듈로 복호화 후 마이그레이션

### 2. 서명 DateTime 형식

**기존**:
```go
strDateTime := now.Format("2006-01-02T15:04:05-0700")  // RFC3339
```

**새로운**:
```go
dateTime := now.UTC().Format("2006-01-02T15:04:05Z")  // ISO 8601 (UTC)
```

UTC로 통일되어 있으므로 타임존 문제 없음.

### 3. 공개키 캐싱

기존에는 공개키를 매번 조회했지만, 새로운 모듈은 24시간 캐싱을 지원합니다.

**주의**: 상대방 VASP가 키를 변경하면 최대 24시간 지연 가능
- 필요시 `client.ClearPublicKeyCache()`로 수동 초기화

### 4. 에러 핸들링

**기존**:
```go
if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
}
```

**새로운**:
```go
response, err := service.RequestVerifyAddress(...)
if err != nil {
    // 시스템 에러
    return err
}

// 비즈니스 로직 에러는 response.Result로 확인
if response.Result != "VERIFIED" {
    return fmt.Errorf("검증 실패: %s", response.ReasonMsg)
}
```

---

## 마이그레이션 체크리스트

- [ ] 환경변수 설정 완료 (`CODEVASP_PRIVATE_KEY`, `CODEVASP_VASP_ENTITY_ID`)
- [ ] 클라이언트 초기화 코드 작성
- [ ] 서비스 레이어로 API 호출 변경
- [ ] 수동 헤더 생성 코드 제거
- [ ] 수동 암복호화 코드 제거 (서비스 레이어 사용)
- [ ] 기존 암호화된 데이터 마이그레이션 (필요시)
- [ ] 테스트 실행 및 검증
- [ ] 로깅 확인
- [ ] 에러 핸들링 확인

---

## 추가 리소스

- [통합 가이드](./CODEVASP_INTEGRATION_GUIDE.md) - 상세 사용법
- [README](./CODEVASP_README.md) - 프로젝트 개요
- [구현 요약](./CODEVASP_IMPLEMENTATION_SUMMARY.md) - 완료 내역

---

## 문의

마이그레이션 중 문제가 발생하면 개발팀에 문의하세요.
