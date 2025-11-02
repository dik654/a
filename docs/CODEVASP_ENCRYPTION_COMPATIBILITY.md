# CodeVASP 암호화 알고리즘 호환성 분석

## 목차
- [개요](#개요)
- [암호화 알고리즘 비교](#암호화-알고리즘-비교)
- [호환성 분석](#호환성-분석)
- [권장 사항](#권장-사항)
- [마이그레이션 전략](#마이그레이션-전략)

---

## 개요

기존 `_hint/codevasp_cipher`와 새로운 통합 모듈 간의 암호화 알고리즘 차이를 분석하고 호환성 문제를 설명합니다.

---

## 암호화 알고리즘 비교

### 공통점

| 구성요소 | 기존 | 새로운 | 상태 |
|---------|------|--------|------|
| **키 교환** | Curve25519 ECDH | Curve25519 ECDH | ✅ 동일 |
| **서명** | Ed25519 | Ed25519 | ✅ 동일 |
| **키 변환** | extra25519 | extra25519 | ✅ 동일 |
| **패딩** | PKCS#7 | PKCS#7 | ✅ 동일 |
| **인코딩** | Base64 | Base64 | ✅ 동일 |

### 차이점

| 구성요소 | 기존 (_hint) | 새로운 모듈 | 호환성 |
|---------|--------------|-------------|--------|
| **대칭 암호화** | NaCl Box<br/>(XSalsa20-Poly1305) | AES-256-GCM | ❌ **비호환** |
| **라이브러리** | `golang.org/x/crypto/nacl/box` | `crypto/aes` + `crypto/cipher` | - |
| **논스 크기** | 24 바이트 | 12 바이트 (GCM nonce) | - |
| **암호문 구조** | `[nonce(24)][ciphertext+tag]` | `[nonce(12)][ciphertext+tag]` | - |

---

## 호환성 분석

### 1. NaCl Box (기존)

**알고리즘**: XSalsa20-Poly1305
**구현**: `golang.org/x/crypto/nacl/box`

```go
// 기존 암호화
func (cc *Curve25519) Encrypt(msg string) ([]byte, error) {
    var nonce [24]byte  // 24바이트 논스
    rand.Read(nonce[:])

    // NaCl Box: XSalsa20으로 암호화, Poly1305로 인증
    encrypted := box.Seal(nonce[:], []byte(msg), &nonce, cc.PublicKey, cc.PrivateKey)
    return encrypted, nil
}

// 기존 복호화
func (cc *Curve25519) Decrypt(encrypted []byte) ([]byte, error) {
    var Nonce [24]byte
    copy(Nonce[:], encrypted[:24])

    decrypted, success := box.Open(nil, encrypted[24:], &Nonce, cc.PublicKey, cc.PrivateKey)
    if !success {
        return nil, fmt.Errorf("Failed to decrypt message")
    }
    return decrypted, nil
}
```

**암호문 구조**:
```
[24바이트 논스][XSalsa20 암호화된 데이터][Poly1305 태그]
```

### 2. AES-256-GCM (새로운)

**알고리즘**: AES-256-GCM
**구현**: `crypto/aes` + `crypto/cipher`

```go
// 새로운 암호화
func (kp *Curve25519KeyPair) Encrypt(plaintext string) ([]byte, error) {
    nonce := make([]byte, 12)  // 12바이트 논스 (GCM 표준)
    rand.Read(nonce)

    // AES-256-GCM 암호화
    ciphertext := aesgcm.Seal(nil, nonce, plaintextBytes, nil)

    // 논스와 암호문 결합
    result := append(nonce, ciphertext...)
    return result, nil
}

// 새로운 복호화
func (kp *Curve25519KeyPair) Decrypt(encrypted []byte) ([]byte, error) {
    nonce := encrypted[:12]
    ciphertext := encrypted[12:]

    plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
    return plaintext, err
}
```

**암호문 구조**:
```
[12바이트 논스][AES-GCM 암호화된 데이터+태그]
```

### 3. 왜 호환되지 않는가?

#### 논스 크기 차이
- **기존**: 24바이트 (XSalsa20 표준)
- **새로운**: 12바이트 (GCM 표준)

#### 암호화 알고리즘 차이
- **기존**: XSalsa20 (스트림 암호)
- **새로운**: AES-256 (블록 암호)

#### 인증 태그 처리 차이
- **기존**: Poly1305 (NaCl Box 내장)
- **새로운**: GMAC (GCM 내장)

**결론**: 동일한 키로도 서로 복호화 불가능

---

## 권장 사항

### ✅ 새로운 모듈 사용 권장 (AES-256-GCM)

#### 장점
1. **산업 표준**: AES-256-GCM은 NIST 승인 알고리즘
2. **하드웨어 가속**: 대부분의 CPU가 AES-NI 지원
3. **성능**: 하드웨어 가속으로 더 빠름
4. **인증 암호화**: AEAD (Authenticated Encryption with Associated Data)
5. **보안성**: 검증된 보안 강도

#### 단점
1. **논스 재사용 위험**: 12바이트 논스 (랜덤 생성으로 해결)
2. **기존 데이터 비호환**: 마이그레이션 필요

### ⚠️ 기존 모듈 (NaCl Box)

#### 장점
1. **간단함**: 고수준 API
2. **안전함**: Bernstein의 검증된 구현
3. **논스 충돌 저항**: 24바이트 논스

#### 단점
1. **비표준**: NIST 표준 아님
2. **성능**: 소프트웨어 전용
3. **호환성**: 제한적

---

## 마이그레이션 전략

### 전략 1: 클린 컷오버 (권장)

**시나리오**: 새로운 전송부터 새 모듈 사용

```
┌─────────────┬─────────────┐
│   기존 API  │   새 API    │
├─────────────┼─────────────┤
│ ~ 2025-11-01│ 2025-11-01~ │
│ NaCl Box    │ AES-256-GCM │
└─────────────┴─────────────┘
```

**장점**:
- 깔끔한 전환
- 복잡도 최소화

**단점**:
- 기존 데이터는 별도 처리 필요

**구현**:
```go
// 날짜 기준으로 분기
cutoverDate := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)

if transferDate.Before(cutoverDate) {
    // 기존 NaCl Box로 복호화
    decrypted = legacyDecrypt(encrypted)
} else {
    // 새로운 AES-GCM으로 복호화
    decrypted, err = client.DecryptResponsePayload(response, remotePublicKey)
}
```

### 전략 2: 이중 지원

**시나리오**: 일정 기간 두 모듈 모두 지원

```go
func DecryptPayload(encrypted []byte, remotePublicKey string) ([]byte, error) {
    // 논스 크기로 알고리즘 판별
    if len(encrypted) < 24 {
        return nil, fmt.Errorf("too short")
    }

    // 먼저 새로운 방식 시도 (12바이트 논스)
    if len(encrypted) >= 12 {
        decrypted, err := decryptWithAESGCM(encrypted, remotePublicKey)
        if err == nil {
            return decrypted, nil
        }
    }

    // 실패하면 기존 방식 시도 (24바이트 논스)
    decrypted, err := decryptWithNaClBox(encrypted, remotePublicKey)
    return decrypted, err
}
```

**장점**:
- 부드러운 전환
- 하위 호환성

**단점**:
- 코드 복잡도 증가
- 두 라이브러리 유지 필요

### 전략 3: 헤더 기반 식별 (권장)

**시나리오**: HTTP 헤더로 암호화 버전 표시

```go
// 요청 시
req.Header.Set("X-Encryption-Version", "AES-256-GCM-v1")

// 응답 처리 시
encVersion := resp.Header.Get("X-Encryption-Version")
switch encVersion {
case "NaCl-Box-v1":
    decrypted = decryptWithNaClBox(encrypted)
case "AES-256-GCM-v1":
    decrypted = decryptWithAESGCM(encrypted)
default:
    return fmt.Errorf("unknown encryption version: %s", encVersion)
}
```

**장점**:
- 명확한 식별
- 확장 가능

**단점**:
- CodeVASP 프로토콜 수정 필요
- 양쪽 VASP 동의 필요

---

## 기존 데이터 처리

### 옵션 1: 별도 복호화 함수 유지

기존 NaCl Box 복호화 함수를 `legacy_crypto.go`로 분리:

```go
// internal/app/infrastructure/codevasp/legacy_crypto.go
package codevasp

import (
    "golang.org/x/crypto/nacl/box"
)

func DecryptLegacyPayload(encrypted []byte, privateKey, publicKey string) ([]byte, error) {
    // 기존 NaCl Box 로직
    var nonce [24]byte
    copy(nonce[:], encrypted[:24])

    decrypted, success := box.Open(nil, encrypted[24:], &nonce, pub, priv)
    if !success {
        return nil, fmt.Errorf("decryption failed")
    }
    return decrypted, nil
}
```

### 옵션 2: 재암호화 유틸리티

기존 데이터를 새로운 형식으로 변환:

```go
func MigrateEncryptedData(oldEncrypted []byte, privateKey, publicKey, remotePublicKey string) ([]byte, error) {
    // 1. 기존 방식으로 복호화
    plaintext, err := DecryptLegacyPayload(oldEncrypted, privateKey, publicKey)
    if err != nil {
        return nil, err
    }

    // 2. 새로운 방식으로 재암호화
    newEncrypted, err := client.EncryptPayload(
        json.Unmarshal(plaintext),
        remotePublicKey,
    )
    return newEncrypted, err
}
```

---

## 보안 고려사항

### AES-256-GCM 논스 관리

GCM은 12바이트 논스를 사용하며, **동일한 키로 동일한 논스를 재사용하면 치명적**입니다.

**현재 구현**:
```go
nonce := make([]byte, 12)
if _, err := rand.Read(nonce); err != nil {
    return nil, fmt.Errorf("논스 생성 실패: %w", err)
}
```

✅ `crypto/rand`로 랜덤 생성 → 안전

**주의사항**:
- 2^32번 이상 암호화 시 논스 충돌 확률 증가
- 실무적으로 문제 없음 (세션마다 새 키 사용)

### NaCl Box 논스 관리

24바이트 논스는 충돌 확률이 극히 낮음 (2^96).

✅ 더 안전하지만, 실무적 차이는 미미

---

## 성능 비교

### 벤치마크 예상 결과

| 작업 | NaCl Box | AES-256-GCM (소프트웨어) | AES-256-GCM (하드웨어) |
|------|----------|-------------------------|----------------------|
| 암호화 (1KB) | ~10 µs | ~15 µs | ~2 µs |
| 복호화 (1KB) | ~10 µs | ~15 µs | ~2 µs |
| 암호화 (1MB) | ~10 ms | ~15 ms | ~2 ms |

**결론**: AES-NI 지원 CPU에서 AES-256-GCM이 5~7배 빠름

---

## 결론

### 새로운 모듈 사용 권장

1. **보안**: 동등한 보안 강도
2. **성능**: 하드웨어 가속으로 더 빠름
3. **표준**: NIST 승인 알고리즘
4. **유지보수**: 산업 표준으로 지원 용이

### 마이그레이션 방법

**권장**: 전략 1 (클린 컷오버)
- 2025-11-01부터 새 모듈 사용
- 기존 데이터는 별도 함수로 처리
- 필요시 재암호화 유틸리티 사용

**대안**: 전략 3 (헤더 기반 식별)
- CodeVASP 프로토콜에 버전 헤더 추가
- 양쪽 VASP 동의 필요

---

## 참고 자료

- [NaCl Box](https://nacl.cr.yp.to/box.html)
- [AES-GCM](https://en.wikipedia.org/wiki/Galois/Counter_Mode)
- [NIST SP 800-38D](https://nvlpubs.nist.gov/nistpubs/Legacy/SP/nistspecialpublication800-38d.pdf)
- [RFC 5116 (AEAD)](https://tools.ietf.org/html/rfc5116)
