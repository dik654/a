# CodeVASP 암복호화 통합 사양서

## 개요

이 문서는 CodeVASP 서버와의 통신을 위한 암복호화 라이브러리를 현재 프로젝트에 통합하는 방법을 설명합니다.

## 참고 자료

- API 문서: https://documenter.getpostman.com/view/28102909/2s93z3fkcF
- 예제 코드 위치: `_hint/codevasp_cipher/`
- 현재 클라이언트: `internal/app/infrastructure/codevasp/client.go`
- 현재 서비스: `internal/app/service/codevasp/codevasp_service.go`

## 암복호화 알고리즘

### 키 타입
- **서명용**: Ed25519 (32바이트 시드)
- **암호화용**: Curve25519 (Ed25519에서 변환)

### 암복호화 흐름

1. **키 생성**
   - Ed25519 개인키 생성 (32바이트 시드)
   - Ed25519 공개키 생성
   - Curve25519 키로 변환 (암호화에 사용)

2. **요청 암호화**
   - Payload를 JSON 문자열로 직렬화
   - 수신자의 공개키로 암호화 (Curve25519)
   - Base64 인코딩하여 요청 body에 포함

3. **서명 생성**
   - 서명 데이터 구성: `DateTime + RequestBody + Nonce`
   - Ed25519 개인키로 서명
   - Base64 인코딩

4. **응답 복호화**
   - 응답 body에서 `payload` 필드 추출
   - Base64 디코딩
   - Curve25519로 복호화
   - JSON 파싱

## HTTP 헤더 구조

CodeVASP API 요청 시 다음 헤더들이 필요합니다:

```
X-Code-Req-PubKey: <자신의 Ed25519 공개키 (Base64)>
X-Code-Req-Signature: <서명 (Base64)>
X-Request-Origin: code:<VASP Entity ID>
X-Code-Req-Datetime: <ISO 8601 형식 UTC 시간>
X-Code-Req-Nonce: <고유 정수>
X-Code-Req-Remote-PubKey: <상대방의 공개키 (Base64)>
Content-Type: application/json
Accept: application/json
```

### 헤더 생성 규칙

1. **X-Code-Req-PubKey**
   - Ed25519 개인키(시드)에서 공개키 생성
   - Base64 인코딩

2. **X-Code-Req-Signature**
   - 서명 데이터: `DateTime + RequestBody + Nonce`
   - DateTime: ISO 8601 형식 (예: `2006-01-02T15:04:05-0700`)
   - RequestBody: JSON 문자열 (압축 없음)
   - Nonce: 랜덤 정수 (0-10000)
   - Ed25519 개인키로 서명 후 Base64 인코딩

3. **X-Request-Origin**
   - 형식: `code:<VASP Entity ID>`
   - 환경변수에서 로드

4. **X-Code-Req-Datetime**
   - UTC 시간
   - 형식: `2006-01-02T15:04:05-0700`

5. **X-Code-Req-Nonce**
   - 랜덤 정수 (0-10000)
   - 문자열로 변환

6. **X-Code-Req-Remote-PubKey**
   - 상대방 VASP의 공개키
   - VASP 조회 API에서 얻거나 미리 알고 있어야 함

## 현재 코드 구조 분석

### 예제 코드 (`_hint/codevasp_cipher/`)

- `utils/crypto_utils.go`: 암복호화 핵심 로직
  - `GetPublicKey()`: Ed25519 공개키 생성
  - `GenerateSignature()`: 서명 생성
  - `Sodium()`: Curve25519 키 페어 생성
  - `Encrypt()`: 메시지 암호화
  - `Decrypt()`: 메시지 복호화
  - `PaddingShift()`: 키 패딩 조정

### 현재 구현 (`internal/app/`)

- `infrastructure/codevasp/client.go`:
  - 기본 HTTP 클라이언트 구현
  - **문제**: 암복호화 및 서명 미구현
  - Authorization Bearer 토큰 방식 사용 중 (CodeVASP API 규격과 불일치)

- `service/codevasp/codevasp_service.go`:
  - API 호출 로직 구현
  - **문제**: TODO 주석으로 표시된 플레이스홀더 헤더 사용
  - 실제 서명 및 암복호화 필요

## 통합 설계

### 1. 암복호화 모듈 통합

**위치**: `internal/app/infrastructure/codevasp/crypto/`

새로운 패키지를 생성하여 예제 코드를 프로젝트 구조에 맞게 리팩토링:

```
internal/app/infrastructure/codevasp/crypto/
├── crypto.go          # 주요 암복호화 함수
├── signature.go        # 서명 생성 함수
└── keys.go            # 키 관리 함수
```

### 2. 설정 확장

**파일**: `internal/app/config/config.go`

`CodeVASPConfig`에 다음 필드 추가:

```go
type CodeVASPConfig struct {
    BaseUrl          string `json:"base_url" env:"CODEVASP_BASE_URL"`
    ApiKey           string `json:"api_key" env:"CODEVASP_API_KEY"`
    Timeout          string `json:"timeout" env:"CODEVASP_TIMEOUT"`
    RetryCount       int    `json:"retry_count" env:"CODEVASP_RETRY_COUNT"`
    
    // 암복호화 관련 설정 추가
    PrivateKey       string `json:"private_key" env:"CODEVASP_PRIVATE_KEY"`        // Ed25519 개인키 (Base64)
    VaspEntityId     string `json:"vasp_entity_id" env:"CODEVASP_ENTITY_ID"`       // VASP Entity ID
}
```

### 3. 클라이언트 리팩토링

**파일**: `internal/app/infrastructure/codevasp/client.go`

변경 사항:
- 암복호화 모듈 import
- 요청 시 자동 서명 및 헤더 생성
- 응답 자동 복호화
- `makeRequest` 메서드를 `makeSignedRequest`로 확장

### 4. 서비스 레이어 업데이트

**파일**: `internal/app/service/codevasp/codevasp_service.go`

변경 사항:
- TODO 주석 제거
- 실제 서명 및 헤더 생성 로직 구현
- 응답 payload 복호화 로직 추가

## 구현 세부 사항

### 키 관리

1. **개인키 저장**
   - 환경변수 또는 KMS에서 로드
   - 메모리에만 저장 (로깅 금지)
   - Base64 형식으로 저장

2. **공개키 관리**
   - 개인키에서 동적 생성 (`GetPublicKey()`)
   - 캐싱 가능 (변하지 않으므로)

3. **원격 공개키 관리**
   - VASP 조회 API 응답에서 얻음
   - 캐시 또는 DB에 저장
   - API별로 다른 원격 키 필요 가능

### 서명 생성 프로세스

```go
// 1. RequestBody를 JSON 문자열로 변환 (압축 없음)
requestBodyStr := string(requestBodyJSON)

// 2. 서명 생성
signature := GenerateSignature(requestBodyStr, privateKey)
// 결과: {Nonce, Signature, DateTime}

// 3. 헤더 구성
headers := map[string]string{
    "X-Code-Req-PubKey": publicKey,
    "X-Code-Req-Signature": signature.Signature,
    "X-Request-Origin": "code:" + vaspEntityId,
    "X-Code-Req-Datetime": signature.DateTime,
    "X-Code-Req-Nonce": strconv.Itoa(signature.Nonce),
    "X-Code-Req-Remote-PubKey": remotePublicKey,
}
```

### 암호화 프로세스

```go
// 1. Payload를 JSON 문자열로 변환
payloadJSON, _ := json.Marshal(payload)
payloadStr := string(payloadJSON)

// 2. Ed25519 키를 Curve25519로 변환
var curve25519PrivateKey [32]byte
var curve25519PublicKey [32]byte
extra25519.PrivateKeyToCurve25519(&curve25519PrivateKey, ed25519PrivateKey)
extra25519.PublicKeyToCurve25519(&curve25519PublicKey, remotePublicKey)

// 3. 암호화
cryptoInstance := Sodium(curve25519PrivateKeyBase64, curve25519PublicKeyBase64)
encrypted, _ := cryptoInstance.Encrypt(payloadStr)

// 4. Base64 인코딩하여 request body에 포함
requestBody["payload"] = base64.StdEncoding.EncodeToString(encrypted)
```

### 복호화 프로세스

```go
// 1. 응답에서 payload 추출
var response map[string]interface{}
json.Unmarshal(responseBody, &response)

encryptedPayloadBase64 := response["payload"].(string)
encryptedPayload, _ := base64.StdEncoding.DecodeString(encryptedPayloadBase64)

// 2. 복호화
cryptoInstance := Sodium(curve25519PrivateKeyBase64, curve25519PublicKeyBase64)
decrypted, _ := cryptoInstance.Decrypt(encryptedPayload)

// 3. JSON 파싱
var payload interface{}
json.Unmarshal(decrypted, &payload)
```

## API 엔드포인트별 구현

### 1. VerifyAddress

- **암호화 필요**: 없음 (요청 body에 payload 없음)
- **서명 필요**: 있음 (요청 body 전체)
- **복호화 필요**: 없음 (응답에 payload 없음)

### 2. PreliminaryTransfer (Asset Transfer Authorization)

- **암호화 필요**: 있음 (ivms101 payload)
- **서명 필요**: 있음 (요청 body 전체)
- **복호화 필요**: 있음 (응답 payload)

### 3. FinishTransfer (Transfer Status Update)

- **암호화 필요**: 없음
- **서명 필요**: 있음 (요청 body 전체)
- **복호화 필요**: 없음

### 4. ReportTransferResult (TXID 전송)

- **암호화 필요**: 없음
- **서명 필요**: 있음 (요청 body 전체)
- **복호화 필요**: 없음

## 에러 처리

1. **키 관련 에러**
   - 개인키 로드 실패: 애플리케이션 시작 시점에 에러 반환
   - 공개키 생성 실패: 즉시 에러 반환

2. **암복호화 에러**
   - 암호화 실패: API 호출 전에 에러 반환
   - 복호화 실패: 응답 처리 시 에러 반환 및 로깅

3. **서명 에러**
   - 서명 생성 실패: API 호출 전에 에러 반환

## 보안 고려사항

1. **개인키 보호**
   - 환경변수 또는 KMS 사용
   - 로그에 출력 금지
   - 메모리에서 사용 후 즉시 제거 (가능한 경우)

2. **Nonce 관리**
   - 매 요청마다 새로운 nonce 생성
   - 재전송 공격 방지

3. **타임스탬프**
   - UTC 시간 사용
   - 타임스탬프 검증 (서버 측에서)

## 테스트 전략

1. **단위 테스트**
   - 암복호화 함수 테스트
   - 서명 생성/검증 테스트
   - 키 변환 테스트

2. **통합 테스트**
   - 실제 CodeVASP API 호출 테스트
   - 모든 헤더가 올바르게 생성되는지 확인
   - 응답 복호화 테스트

3. **엔드투엔드 테스트**
   - 전체 플로우 테스트
   - 여러 API 연속 호출 테스트

## 마이그레이션 계획

1. **Phase 1: 암복호화 모듈 통합**
   - 예제 코드를 프로젝트 구조에 맞게 리팩토링
   - 단위 테스트 작성

2. **Phase 2: 설정 확장**
   - Config 구조체 확장
   - 환경변수 추가

3. **Phase 3: 클라이언트 리팩토링**
   - 암복호화 로직 통합
   - 기존 코드와의 호환성 유지

4. **Phase 4: 서비스 레이어 업데이트**
   - 실제 서명 및 헤더 생성
   - 응답 복호화

5. **Phase 5: 테스트 및 검증**
   - 통합 테스트
   - 실제 환경 테스트

## 의존성

필요한 Go 패키지:
- `golang.org/x/crypto/ed25519`: Ed25519 서명
- `golang.org/x/crypto/nacl/box`: Curve25519 암복호화
- `github.com/agl/ed25519/extra25519`: Ed25519 → Curve25519 변환

현재 예제 코드에서 사용 중인 패키지와 호환됨.

## 참고 사항

- Postman API 문서를 확인하여 최신 API 규격 확인 필요
- VASP Entity ID는 CodeVASP에서 발급받은 식별자 사용
- 원격 공개키는 VASP 조회 API 또는 미리 공유된 키 사용
- 환경별(dev, staging, production)로 다른 키 사용 가능

