# VASP 공개키 조회 문제 및 해결 방안

## 문제점

CodeVASP 프로토콜에서 payload 복호화를 위해서는 원격 VASP의 공개키가 필요합니다. 하지만 다음과 같은 chicken-and-egg 문제가 있습니다:

1. **VerifyAddress**: payload를 복호화해야 주소를 알 수 있지만, 공개키 조회를 위해서는 주소가 필요함
2. **PreliminaryTransfer**: 마찬가지로 payload를 먼저 복호화해야 정보를 얻을 수 있음
3. **OriginatorTransferData**: 이미 DB에 저장된 ToAddress를 사용할 수 있어서 해결 가능 ✅

## 현재 구현 상태

### 1. getRemoteVaspPublicKey 헬퍼 메서드
**위치**: `internal/app/server/handler/code_vasp_handler.go:70-109`

```go
func (h *CodeVaspHandler) getRemoteVaspPublicKey(ctx context.Context, currency, address, network string) string {
    const fallbackPublicKey = "8DJomhrvr0zD11+m3nwG3ZeO9OsSY8uLHdA7WgoaX0g="

    // VASP Registry가 있고 주소가 있는 경우 조회 시도
    if h.vaspRegistry != nil && address != "" {
        vaspInfo, err := h.vaspRegistry.LookupVaspByAddress(ctx, currency, address, network)
        if err == nil {
            if vaspData, ok := vaspInfo.(*vasp.VaspInfo); ok && vaspData.PublicKey != "" {
                return vaspData.PublicKey
            }
        }
    }

    // Fallback: 테스트용 하드코딩 키 사용
    return fallbackPublicKey
}
```

### 2. 각 엔드포인트별 적용 현황

#### ✅ CodeGetOriginatorTransferData (완전 해결)
- **상태**: VASP Registry 사용 중
- **방법**: DB의 WithdrawRecord에서 ToAddress 조회 → Registry에서 공개키 조회
- **코드**: `code_vasp_handler.go:1151`
```go
remotePublicKey := h.getRemoteVaspPublicKey(ctx, withdrawRecord.Currency, withdrawRecord.ToAddress, withdrawRecord.Network)
```

#### ⚠️ CodeGetVerifyAddress (부분 해결)
- **상태**: Fallback 키 사용
- **문제**: payload를 복호화해야 주소를 알 수 있음
- **코드**: `code_vasp_handler.go:292`
```go
// NOTE: 공개키 조회를 위한 주소가 없어서 Fallback 키 사용
remotePublicKey := h.getRemoteVaspPublicKey(ctx, req.Currency, "", "")
```

#### ⚠️ CodePostPreliminaryTransfer (부분 해결)
- **상태**: Fallback 키 사용
- **문제**: payload를 복호화해야 주소를 알 수 있음
- **코드**: `code_vasp_handler.go:415`
```go
// NOTE: Fallback 키 사용
remotePublicKey := h.getRemoteVaspPublicKey(ctx, req.Currency, "", req.Network)
```

## 해결 방안

### 방안 1: VASP Entity ID 기반 조회 (권장)

CodeVASP 프로토콜에서는 각 VASP가 고유한 Entity ID를 가지고 있습니다. 이를 활용하는 방법:

#### 구현 방법:
1. **HTTP 헤더에 VASP Entity ID 포함**
   ```go
   // 요청 측에서
   headers["X-VASP-Entity-ID"] = originatorVaspEntityId

   // 수신 측에서
   entityId := req.Header.Get("X-VASP-Entity-ID")
   vaspInfo, err := h.vaspRegistry.LookupVaspByEntityID(entityId)
   ```

2. **VaspRegistry에 Entity ID 조회 메서드 추가** (이미 구현됨 ✅)
   - `LookupVaspByEntityID(entityID string)` 메서드가 이미 존재
   - 캐시에서 조회하거나, CodeVASP API에 Entity ID 조회 기능 추가 필요

3. **gRPC 메타데이터 사용**
   ```go
   import "google.golang.org/grpc/metadata"

   md, ok := metadata.FromIncomingContext(ctx)
   if ok {
       entityIds := md.Get("x-vasp-entity-id")
       if len(entityIds) > 0 {
           entityId := entityIds[0]
           // Registry 조회
       }
   }
   ```

### 방안 2: 사전 등록된 VASP 목록 사용

운영 환경에서는 협력 VASP 목록을 사전에 등록하는 방식:

#### 구현 방법:
1. **DB 테이블 생성**: `trusted_vasps`
   ```sql
   CREATE TABLE trusted_vasps (
       entity_id VARCHAR(255) PRIMARY KEY,
       public_key TEXT NOT NULL,
       vasp_name VARCHAR(255),
       is_active BOOLEAN DEFAULT TRUE,
       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
       INDEX idx_entity_id (entity_id)
   );
   ```

2. **Repository 메서드 추가**
   ```go
   func (r *VaspRepository) GetPublicKeyByEntityID(ctx context.Context, entityID string) (string, error)
   ```

3. **VaspRegistry 확장**
   - DB 조회 → 캐시 → CodeVASP API 순으로 Fallback

### 방안 3: TLS 인증서 기반 상호 인증 (mTLS)

가장 안전하지만 구현이 복잡한 방법:

#### 장점:
- 공개키를 별도로 교환할 필요 없음
- TLS 인증서의 Subject Alternative Name (SAN)에서 Entity ID 추출 가능
- 중간자 공격(MITM) 방지

#### 구현 시 고려사항:
- gRPC TLS 설정 필요
- 인증서 관리 인프라 필요 (CA, 인증서 발급/갱신)
- CodeVASP 프로토콜 명세와의 호환성 확인 필요

### 방안 4: 하이브리드 접근법 (현재 구현 + 개선)

현재 구현을 기반으로 점진적 개선:

#### Phase 1: 현재 상태 (✅ 완료)
- Fallback 키 사용 (테스트 환경)
- CodeGetOriginatorTransferData에서 Registry 사용

#### Phase 2: Entity ID 헤더 추가 (다음 단계)
```go
// CodeVaspHandler에 메서드 추가
func (h *CodeVaspHandler) getRemoteVaspPublicKeyFromContext(ctx context.Context, req proto.Message) string {
    // 1. gRPC 메타데이터에서 Entity ID 조회
    if md, ok := metadata.FromIncomingContext(ctx); ok {
        if entityIds := md.Get("x-vasp-entity-id"); len(entityIds) > 0 {
            if vaspInfo, err := h.vaspRegistry.LookupVaspByEntityID(entityIds[0]); err == nil {
                if vaspData, ok := vaspInfo.(*vasp.VaspInfo); ok {
                    return vaspData.PublicKey
                }
            }
        }
    }

    // 2. Fallback to default
    return h.getRemoteVaspPublicKey(ctx, "", "", "")
}
```

#### Phase 3: Trusted VASP DB 구축 (운영 환경)
- 협력 VASP 사전 등록
- 주기적 공개키 갱신 메커니즘

## 권장 사항

### 개발/테스트 환경
- **현재 구현 유지**: Fallback 키 사용
- 로깅을 통해 Fallback 키 사용 추적

### 스테이징 환경
- **방안 1 구현**: Entity ID 헤더 추가
- Trusted VASP 목록 소규모 운영

### 운영 환경
- **방안 1 + 방안 2 조합**:
  1. HTTP/gRPC 헤더에서 Entity ID 조회 (1순위)
  2. Trusted VASP DB 조회 (2순위)
  3. VaspRegistry API 조회 (3순위)
  4. Fallback 키 사용 및 경고 로그 (최종)

## 구현 예시

### Entity ID 헤더 추가 구현

```go
// code_vasp_handler.go에 추가
func (h *CodeVaspHandler) getPublicKeyWithEntityID(ctx context.Context, currency, network string) string {
    // 1. gRPC 메타데이터에서 Entity ID 확인
    if md, ok := metadata.FromIncomingContext(ctx); ok {
        if entityIds := md.Get("x-vasp-entity-id"); len(entityIds) > 0 {
            entityID := entityIds[0]
            h.logger.Debug("Entity ID from metadata", map[string]interface{}{
                "entity_id": entityID,
            })

            if h.vaspRegistry != nil {
                vaspInfo, err := h.vaspRegistry.LookupVaspByEntityID(entityID)
                if err == nil {
                    if vaspData, ok := vaspInfo.(*vasp.VaspInfo); ok && vaspData.PublicKey != "" {
                        h.logger.Info("VASP 공개키 조회 성공 (Entity ID)", map[string]interface{}{
                            "entity_id": entityID,
                        })
                        return vaspData.PublicKey
                    }
                }
                h.logger.Warn("Entity ID로 공개키 조회 실패", map[string]interface{}{
                    "entity_id": entityID,
                    "error": err,
                })
            }
        }
    }

    // 2. Fallback
    return h.getRemoteVaspPublicKey(ctx, currency, "", network)
}
```

### VerifyAddress 업데이트 예시

```go
// Before
remotePublicKey := h.getRemoteVaspPublicKey(ctx, req.Currency, "", "")

// After
remotePublicKey := h.getPublicKeyWithEntityID(ctx, req.Currency, "")
```

## 테스트 계획

1. **단위 테스트**
   - Entity ID 헤더 있음/없음 케이스
   - Registry 조회 성공/실패 케이스
   - Fallback 동작 확인

2. **통합 테스트**
   - 실제 CodeVASP API와 연동 테스트
   - 캐시 동작 확인

3. **부하 테스트**
   - Registry 조회 성능 측정
   - 캐시 히트율 확인

## 참고 자료

- CodeVASP 공식 문서: https://docs.codevasp.com
- VASP Registry Service: `internal/app/service/vasp/registry_service.go`
- gRPC Metadata: https://grpc.io/docs/guides/metadata/
