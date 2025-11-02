# CodeVASP 암복호화 통합 TODO

## Phase 1: 암복호화 모듈 통합

### 1.1 암복호화 패키지 생성
- [ ] `internal/app/infrastructure/codevasp/crypto/` 디렉토리 생성
- [ ] `crypto.go` 파일 생성 및 핵심 암복호화 함수 구현
  - [ ] `PaddingShift()` 함수 이동 및 개선
  - [ ] `Sodium()` 함수 이동 및 개선
  - [ ] `Encrypt()` 메서드 구현
  - [ ] `Decrypt()` 메서드 구현
- [ ] `signature.go` 파일 생성
  - [ ] `GenerateSignature()` 함수 구현
  - [ ] `SignatureContainer` 구조체 정의
  - [ ] `ToBytes()` 헬퍼 함수 구현
- [ ] `keys.go` 파일 생성
  - [ ] `GetPublicKey()` 함수 구현
  - [ ] Ed25519 → Curve25519 변환 함수 구현
- [ ] `go.mod`에 필요한 의존성 확인 및 추가
  - [ ] `golang.org/x/crypto` 확인
  - [ ] `github.com/agl/ed25519` 확인

### 1.2 단위 테스트 작성
- [ ] `crypto_test.go` 작성
  - [ ] 암호화/복호화 테스트
  - [ ] 키 변환 테스트
- [ ] `signature_test.go` 작성
  - [ ] 서명 생성 테스트
  - [ ] 서명 검증 테스트
- [ ] `keys_test.go` 작성
  - [ ] 공개키 생성 테스트

## Phase 2: 설정 확장

### 2.1 Config 구조체 확장
- [ ] `internal/app/config/config.go` 수정
  - [ ] `CodeVASPConfig`에 `PrivateKey` 필드 추가
  - [ ] `CodeVASPConfig`에 `VaspEntityId` 필드 추가
- [ ] `internal/app/config/loader.go` 수정
  - [ ] `loadCodeVASPConfig()` 함수에 새 필드 로드 로직 추가
  - [ ] 환경변수 이름: `CODEVASP_PRIVATE_KEY`, `CODEVASP_ENTITY_ID`

### 2.2 환경변수 문서 업데이트
- [ ] `env.example` 파일 업데이트
  - [ ] `CODEVASP_PRIVATE_KEY` 추가
  - [ ] `CODEVASP_ENTITY_ID` 추가
- [ ] 설정 검증 로직 추가
  - [ ] 애플리케이션 시작 시 필수 설정 확인

## Phase 3: 클라이언트 리팩토링

### 3.1 클라이언트 구조체 확장
- [ ] `internal/app/infrastructure/codevasp/client.go` 수정
  - [ ] `CodeVASPClient` 구조체에 암복호화 관련 필드 추가
    - [ ] `privateKey` 필드 추가
    - [ ] `vaspEntityId` 필드 추가
    - [ ] `publicKey` 필드 추가 (캐시)
  - [ ] `NewCodeVASPClient()` 함수 수정
    - [ ] 개인키 로드 및 검증
    - [ ] 공개키 생성 및 캐싱
    - [ ] VASP Entity ID 검증

### 3.2 요청 헤더 생성 함수 구현
- [ ] `buildRequestHeaders()` 함수 구현
  - [ ] 요청 body로 서명 생성
  - [ ] 모든 필수 헤더 생성
  - [ ] 원격 공개키 파라미터 받기
- [ ] `makeRequest()` → `makeSignedRequest()` 리팩토링
  - [ ] 기존 `makeRequest()` 호환성 유지 (deprecated)
  - [ ] 새로운 `makeSignedRequest()` 구현
    - [ ] 자동 서명 생성
    - [ ] 헤더 자동 추가
    - [ ] 원격 공개키 파라미터 추가

### 3.3 응답 복호화 함수 구현
- [ ] `decryptResponsePayload()` 함수 구현
  - [ ] 응답 body에서 payload 추출
  - [ ] Base64 디코딩
  - [ ] Curve25519 복호화
  - [ ] JSON 파싱
  - [ ] 복호화된 payload 반환

## Phase 4: 서비스 레이어 업데이트

### 4.1 RequestVerifyAddress 업데이트
- [ ] `internal/app/service/codevasp/codevasp_service.go` 수정
  - [ ] TODO 주석 제거
  - [ ] 실제 서명 및 헤더 생성 로직 구현
  - [ ] 원격 공개키 파라미터 추가 (VASP 조회 필요)
  - [ ] 에러 처리 개선

### 4.2 RequestPreliminaryTransfer 업데이트
- [ ] Payload 암호화 로직 추가
  - [ ] ivms101 payload 생성
  - [ ] Curve25519로 암호화
  - [ ] Base64 인코딩하여 request body에 포함
- [ ] 실제 서명 및 헤더 생성
- [ ] 응답 payload 복호화 로직 추가
  - [ ] 응답에서 payload 추출
  - [ ] 복호화 및 JSON 파싱

### 4.3 추가 API 메서드 업데이트
- [ ] FinishTransfer API 구현 (PUT `/v1/code/transfer/codexchange-non-kor/status`)
  - [ ] 서명 및 헤더 생성
  - [ ] 암호화 불필요 (payload 없음)
- [ ] ReportTransferResult API 구현 (POST `/v1/code/transfer/codexchange-non-kor/txid`)
  - [ ] 서명 및 헤더 생성
  - [ ] 암호화 불필요 (payload 없음)

## Phase 5: 원격 공개키 관리

### 5.1 VASP 조회 API 구현
- [ ] `FindVaspByAddress()` 또는 유사한 함수 구현
  - [ ] 주소로 VASP 정보 조회
  - [ ] 원격 공개키 추출
- [ ] 원격 공개키 캐싱
  - [ ] 메모리 캐시 또는 DB 저장
  - [ ] TTL 설정

### 5.2 원격 공개키 파라미터 처리
- [ ] API 메서드에 원격 공개키 파라미터 추가
- [ ] 자동 조회 로직 구현 (옵션)
- [ ] 수동 지정 옵션 유지

## Phase 6: 테스트 및 검증

### 6.1 통합 테스트 작성
- [ ] CodeVASP 개발 환경 연결 테스트
- [ ] VerifyAddress API 테스트
- [ ] PreliminaryTransfer API 테스트
- [ ] FinishTransfer API 테스트
- [ ] ReportTransferResult API 테스트

### 6.2 에러 시나리오 테스트
- [ ] 잘못된 키로 인한 에러 처리
- [ ] 네트워크 에러 처리
- [ ] 복호화 실패 처리
- [ ] 서명 검증 실패 처리

### 6.3 성능 테스트
- [ ] 암복호화 성능 측정
- [ ] 서명 생성 성능 측정
- [ ] 전체 API 호출 시간 측정

## Phase 7: 문서화 및 정리

### 7.1 코드 주석 추가
- [ ] 모든 공개 함수에 주석 추가
- [ ] 복잡한 로직에 인라인 주석 추가
- [ ] 예제 사용법 주석 추가

### 7.2 README 업데이트
- [ ] CodeVASP 암복호화 사용법 추가
- [ ] 환경변수 설정 가이드 추가
- [ ] API 사용 예제 추가

### 7.3 기존 TODO 주석 정리
- [ ] 모든 TODO 주석 제거
- [ ] 완료된 기능 확인

## Phase 8: 배포 준비

### 8.1 환경별 설정 확인
- [ ] 개발 환경 설정 확인
- [ ] 스테이징 환경 설정 확인
- [ ] 프로덕션 환경 설정 준비

### 8.2 롤백 계획
- [ ] 기존 코드 백업
- [ ] 기능 플래그 추가 (옵션)
- [ ] 점진적 배포 계획

## 우선순위

1. **높음**: Phase 1, 2, 3 (핵심 기능 구현)
2. **중간**: Phase 4, 5 (API 통합)
3. **낮음**: Phase 6, 7, 8 (테스트 및 배포)

## 주의사항

- 개인키는 절대 로그에 출력하지 않음
- 환경변수 또는 KMS에서만 로드
- 모든 암복호화 에러는 적절히 처리
- 기존 코드와의 호환성 유지
- Postman API 문서와 실제 구현 일치 확인

## 참고 파일

- 예제 코드: `_hint/codevasp_cipher/`
- 현재 클라이언트: `internal/app/infrastructure/codevasp/client.go`
- 현재 서비스: `internal/app/service/codevasp/codevasp_service.go`
- 설정 파일: `internal/app/config/config.go`
- API 문서: https://documenter.getpostman.com/view/28102909/2s93z3fkcF

