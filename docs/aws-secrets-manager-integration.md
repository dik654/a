# AWS Secrets Manager 통합 가이드

새로운 아키텍처에서 AWS Secrets Manager 기능이 성공적으로 통합되었습니다. **데이터베이스 초기화가 자동으로 AWS Secrets Manager를 통해 수행됩니다.**

## 주요 변경사항

### 1. 새로운 Secrets Manager 클라이언트
- `internal/app/infrastructure/kms/secrets_manager.go` 추가
- AWS Secrets Manager v2 SDK 사용
- 사용자 정의 엔드포인트 리졸버 지원

### 2. Bootstrap 통합
- `Application` 구조체에 `SecretsManagerClient` 필드 추가
- **데이터베이스 초기화 시 자동으로 AWS Secrets Manager 사용**
- 초기화 과정에서 자동으로 Secrets Manager 클라이언트 생성
- 편리한 메서드 제공

### 3. 자동 DB 초기화
- 애플리케이션 초기화 시 자동으로 AWS Secrets Manager에서 DB 설정 로드
- 환경에 따라 시크릿 이름 자동 선택 (`prod/db/filledger` 또는 `test/db/filledger`)
- Secrets Manager 실패 시 환경변수로 fallback

## 사용법

### 자동 DB 초기화 (권장)

```go
// 애플리케이션 초기화 - DB 설정이 자동으로 AWS Secrets Manager에서 로드됩니다
app, err := bootstrap.NewApplication()
if err != nil {
    log.Fatalf("애플리케이션 초기화 실패: %v", err)
}

// DB 연결은 이미 AWS Secrets Manager 설정으로 초기화됨
// 추가 작업 없이 바로 사용 가능
```

### 수동 시크릿 로드

```go
// 애플리케이션 초기화
app, err := bootstrap.NewApplication()

// IAM 시크릿 로드
iamSecrets, err := app.LoadIAMSecrets([]string{
    "prod/iam/filmountain_admin1",
    "prod/iam/filmountain_admin2",
    "prod/iam/filmountain_user_controller",
})
if err != nil {
    log.Printf("IAM 시크릿 로드 실패: %v", err)
}

// 로드된 DB 설정 확인 (DB 설정은 이미 초기화됨)
dbInfo := app.GetLoadedDatabaseInfo()
log.Printf("DB 설정: Host=%s, Port=%d, Name=%s, User=%s", 
    dbInfo["host"], dbInfo["port"], dbInfo["name"], dbInfo["user"])
```

### 직접 클라이언트 사용

```go
// Secrets Manager 클라이언트 직접 생성
secretsClient, err := kms.NewSecretsManagerClient("ap-northeast-2", logger)
if err != nil {
    log.Fatalf("Secrets Manager 클라이언트 생성 실패: %v", err)
}

// IAM 시크릿 가져오기
iamSecret, err := secretsClient.GetIAMSecret("prod/iam/filmountain_admin1")
if err != nil {
    log.Printf("IAM 시크릿 가져오기 실패: %v", err)
}

// 환경 시크릿 가져오기
envSecret, err := secretsClient.GetEnvSecret("prod/db/filledger")
if err != nil {
    log.Printf("환경 시크릿 가져오기 실패: %v", err)
}
```

## 지원하는 시크릿 타입

### IAMSecret
```go
type IAMSecret struct {
    AccessKey string `json:"AWS_ACCESS_KEY_ID"`
    SecretKey string `json:"AWS_SECRET_ACCESS_KEY"`
}
```

### EnvSecret (DB 설정용)
```go
type EnvSecret struct {
    Host     string `json:"Host"`
    Port     string `json:"Port"`
    Username string `json:"Username"`
    Password string `json:"Password"`
    DBname   string `json:"DBname"`
}
```

## 환경별 시크릿 관리

### 환경 변수 설정
```bash
# 프로덕션 환경 (기본값)
export ENVIRONMENT=prod

# 테스트 환경
export ENVIRONMENT=test

# 개발 환경
export ENVIRONMENT=dev
```

### 시크릿 이름 자동 선택
- **프로덕션**: `prod/db/filledger`
- **테스트/개발**: `test/db/filledger`

## Application 메서드

### Secrets Manager 관련 메서드

- `GetSecretsManagerClient()`: Secrets Manager 클라이언트 반환
- `LoadIAMSecrets(secretNames []string)`: 여러 IAM 시크릿 로드
- `LoadEnvSecrets(secretName string)`: 환경 시크릿 로드

### 데이터베이스 관련 메서드

- `GetDatabaseConfig()`: 현재 데이터베이스 설정 반환
- `GetLoadedDatabaseInfo()`: 로드된 DB 정보 반환 (보안상 민감한 정보 제외)

### 사용 예제

```go
// 애플리케이션 초기화
app, err := bootstrap.NewApplication()

// 로드된 DB 정보 확인
dbInfo := app.GetLoadedDatabaseInfo()
log.Printf("DB Host: %s", dbInfo["host"])
log.Printf("DB Port: %d", dbInfo["port"])
log.Printf("DB Name: %s", dbInfo["name"])
log.Printf("DB User: %s", dbInfo["user"])
```

## 환경변수 관리

### 환경변수 설정
```go
err := kms.SetEnvironmentVariables(accessKey, secretKey)
if err != nil {
    log.Printf("환경변수 설정 실패: %v", err)
}
```

### 환경변수 해제
```go
err := kms.UnsetEnvironmentVariables()
if err != nil {
    log.Printf("환경변수 해제 실패: %v", err)
}
```

## DB 초기화 과정

1. **Secrets Manager 클라이언트 초기화**
2. **환경에 따른 시크릿 이름 결정**
3. **AWS Secrets Manager에서 DB 설정 로드**
4. **포트 문자열을 정수로 변환**
5. **기본 설정과 병합**
6. **데이터베이스 연결 생성**

### Fallback 메커니즘
- AWS Secrets Manager 실패 시 환경변수 설정 사용
- 포트 변환 실패 시 기본값 사용
- 모든 에러는 로그에 기록됨

## 기존 코드와의 호환성

기존 `awskms` 패키지의 기능이 새로운 아키텍처에 통합되었습니다:

- `GetIAMSecret()` → `secretsClient.GetIAMSecret()`
- `GetEnvSecret()` → `secretsClient.GetEnvSecret()`
- 환경변수 설정/해제 기능 유지
- **DB 초기화가 자동으로 AWS Secrets Manager 사용**

## 테스트

통합 테스트가 추가되어 Secrets Manager 기능을 검증합니다:

```bash
go test ./internal/app/integration_test/... -v
```

테스트 항목:
- `TestSecretsManagerIntegration`: Secrets Manager 클라이언트 초기화 테스트
- `TestDatabaseSecretsManagerIntegration`: DB Secrets Manager 통합 테스트

## 주의사항

1. **AWS 자격 증명**: AWS 자격 증명이 올바르게 설정되어 있어야 합니다.
2. **권한**: Secrets Manager에 대한 읽기 권한이 필요합니다.
3. **네트워크**: AWS 엔드포인트에 접근 가능해야 합니다.
4. **에러 처리**: 시크릿 로드 실패 시 적절한 에러 처리가 필요합니다.
5. **환경 설정**: `ENVIRONMENT` 환경변수로 올바른 시크릿 선택

## 마이그레이션 가이드

기존 코드에서 새로운 아키텍처로 마이그레이션:

### Before (기존)
```go
types.AWS_ACCESS_KEY_ID = os.Getenv("AWS_ACCESS_KEY_ID")
types.AWS_SECRET_ACCESS_KEY = os.Getenv("AWS_SECRET_ACCESS_KEY")

envSecrets, err := awskms.GetEnvSecret("prod/db/filledger")
fmadmin1, err := awskms.GetIAMSecret("prod/iam/filmountain_admin1")

// 별도로 DB 연결 설정
db, err := database.NewConnection(&config.Database, logger)
```

### After (새로운 아키텍처)
```go
// 애플리케이션 초기화 - DB 설정이 자동으로 AWS Secrets Manager에서 로드됨
app, err := bootstrap.NewApplication()
if err != nil {
    log.Fatalf("애플리케이션 초기화 실패: %v", err)
}

// IAM 시크릿 로드
iamSecrets, err := app.LoadIAMSecrets([]string{"prod/iam/filmountain_admin1"})

// DB 연결은 이미 AWS Secrets Manager 설정으로 초기화됨
```

## AWS Secrets Manager 시크릿 형식

### DB 시크릿 예제 (`prod/db/filledger`)
```json
{
  "Host": "your-db-host.amazonaws.com",
  "Port": "3306",
  "Username": "your-username",
  "Password": "your-password",
  "DBname": "your-database-name"
}
```

### IAM 시크릿 예제 (`prod/iam/filmountain_admin1`)
```json
{
  "AWS_ACCESS_KEY_ID": "AKIA...",
  "AWS_SECRET_ACCESS_KEY": "..."
}
```

이제 새로운 아키텍처에서 AWS Secrets Manager 기능을 안전하고 효율적으로 사용할 수 있으며, **데이터베이스 초기화가 자동으로 AWS Secrets Manager를 통해 수행됩니다!** 🎉
