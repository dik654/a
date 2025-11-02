package errors

import (
	"errors"
	"fmt"
)

// ErrorCode는 에러 코드를 나타내는 타입입니다.
type ErrorCode string

const (
	// 일반 에러 (1000번대)
	ErrCodeUnknown         ErrorCode = "ERR_UNKNOWN"          // 1000: 알 수 없는 에러
	ErrCodeInvalidInput    ErrorCode = "ERR_INVALID_INPUT"    // 1001: 잘못된 입력
	ErrCodeNotFound        ErrorCode = "ERR_NOT_FOUND"        // 1002: 리소스를 찾을 수 없음
	ErrCodeAlreadyExists   ErrorCode = "ERR_ALREADY_EXISTS"   // 1003: 이미 존재함
	ErrCodeUnauthorized    ErrorCode = "ERR_UNAUTHORIZED"     // 1004: 인증 실패
	ErrCodeForbidden       ErrorCode = "ERR_FORBIDDEN"        // 1005: 권한 없음
	ErrCodeTimeout         ErrorCode = "ERR_TIMEOUT"          // 1006: 타임아웃
	ErrCodeRateLimitExceed ErrorCode = "ERR_RATE_LIMIT"       // 1007: 요청 제한 초과

	// 데이터베이스 에러 (2000번대)
	ErrCodeDatabaseConnection ErrorCode = "ERR_DB_CONNECTION"  // 2000: DB 연결 실패
	ErrCodeDatabaseQuery      ErrorCode = "ERR_DB_QUERY"       // 2001: DB 쿼리 실패
	ErrCodeDatabaseTransaction ErrorCode = "ERR_DB_TRANSACTION" // 2002: DB 트랜잭션 실패
	ErrCodeDatabaseConstraint  ErrorCode = "ERR_DB_CONSTRAINT"  // 2003: DB 제약 조건 위반

	// 블록체인 에러 (3000번대)
	ErrCodeBlockchainConnection ErrorCode = "ERR_BLOCKCHAIN_CONNECTION" // 3000: 블록체인 연결 실패
	ErrCodeBlockchainTxFailed   ErrorCode = "ERR_BLOCKCHAIN_TX_FAILED"  // 3001: 블록체인 트랜잭션 실패
	ErrCodeBlockchainTxNotFound ErrorCode = "ERR_BLOCKCHAIN_TX_NOT_FOUND" // 3002: 트랜잭션을 찾을 수 없음
	ErrCodeBlockchainInvalidTx  ErrorCode = "ERR_BLOCKCHAIN_INVALID_TX"  // 3003: 잘못된 트랜잭션
	ErrCodeInsufficientBalance  ErrorCode = "ERR_INSUFFICIENT_BALANCE"   // 3004: 잔액 부족

	// KMS 에러 (4000번대)
	ErrCodeKMSConnection ErrorCode = "ERR_KMS_CONNECTION" // 4000: KMS 연결 실패
	ErrCodeKMSSign       ErrorCode = "ERR_KMS_SIGN"       // 4001: KMS 서명 실패
	ErrCodeKMSDecrypt    ErrorCode = "ERR_KMS_DECRYPT"    // 4002: KMS 복호화 실패
	ErrCodeKMSKeyNotFound ErrorCode = "ERR_KMS_KEY_NOT_FOUND" // 4003: KMS 키를 찾을 수 없음

	// VASP/CodeVASP 에러 (5000번대)
	ErrCodeVASPConnection     ErrorCode = "ERR_VASP_CONNECTION"      // 5000: VASP 연결 실패
	ErrCodeVASPInvalidPayload ErrorCode = "ERR_VASP_INVALID_PAYLOAD" // 5001: 잘못된 페이로드
	ErrCodeVASPDecryptFailed  ErrorCode = "ERR_VASP_DECRYPT_FAILED"  // 5002: 페이로드 복호화 실패
	ErrCodeVASPEncryptFailed  ErrorCode = "ERR_VASP_ENCRYPT_FAILED"  // 5003: 페이로드 암호화 실패
	ErrCodeVASPNotFound       ErrorCode = "ERR_VASP_NOT_FOUND"       // 5004: VASP를 찾을 수 없음
	ErrCodeVASPNameMismatch   ErrorCode = "ERR_VASP_NAME_MISMATCH"   // 5005: 이름 불일치

	// Queue/Task 에러 (6000번대)
	ErrCodeQueueFull       ErrorCode = "ERR_QUEUE_FULL"        // 6000: 큐가 가득 찼음
	ErrCodeQueueEmpty      ErrorCode = "ERR_QUEUE_EMPTY"       // 6001: 큐가 비어있음
	ErrCodeTaskFailed      ErrorCode = "ERR_TASK_FAILED"       // 6002: 작업 실패
	ErrCodeTaskTimeout     ErrorCode = "ERR_TASK_TIMEOUT"      // 6003: 작업 타임아웃
	ErrCodeTaskNotFound    ErrorCode = "ERR_TASK_NOT_FOUND"    // 6004: 작업을 찾을 수 없음

	// 외부 서비스 에러 (7000번대)
	ErrCodeExternalService    ErrorCode = "ERR_EXTERNAL_SERVICE"     // 7000: 외부 서비스 에러
	ErrCodeJavaBackend        ErrorCode = "ERR_JAVA_BACKEND"         // 7001: Java Backend 에러
	ErrCodeSlackNotification  ErrorCode = "ERR_SLACK_NOTIFICATION"   // 7002: Slack 알림 실패
)

// AppError는 애플리케이션 에러를 나타내는 구조체입니다.
type AppError struct {
	Code       ErrorCode              // 에러 코드
	Message    string                 // 에러 메시지
	Err        error                  // 원본 에러
	Fields     map[string]interface{} // 추가 정보
	HTTPStatus int                    // HTTP 상태 코드 (optional)
}

// Error는 error 인터페이스를 구현합니다.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap은 원본 에러를 반환합니다.
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithField는 필드를 추가한 새로운 AppError를 반환합니다.
func (e *AppError) WithField(key string, value interface{}) *AppError {
	if e.Fields == nil {
		e.Fields = make(map[string]interface{})
	}
	e.Fields[key] = value
	return e
}

// WithFields는 여러 필드를 추가한 새로운 AppError를 반환합니다.
func (e *AppError) WithFields(fields map[string]interface{}) *AppError {
	if e.Fields == nil {
		e.Fields = make(map[string]interface{})
	}
	for k, v := range fields {
		e.Fields[k] = v
	}
	return e
}

// WithHTTPStatus는 HTTP 상태 코드를 설정합니다.
func (e *AppError) WithHTTPStatus(status int) *AppError {
	e.HTTPStatus = status
	return e
}

// New는 새로운 AppError를 생성합니다.
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Fields:  make(map[string]interface{}),
	}
}

// Wrap은 기존 에러를 AppError로 감쌉니다.
func Wrap(code ErrorCode, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
		Fields:  make(map[string]interface{}),
	}
}

// IsAppError는 에러가 AppError인지 확인합니다.
func IsAppError(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr)
}

// GetCode는 에러에서 ErrorCode를 추출합니다.
func GetCode(err error) ErrorCode {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ErrCodeUnknown
}

// GetFields는 에러에서 필드를 추출합니다.
func GetFields(err error) map[string]interface{} {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Fields
	}
	return nil
}

// HTTPStatusFromError는 에러에서 HTTP 상태 코드를 추출합니다.
func HTTPStatusFromError(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) && appErr.HTTPStatus != 0 {
		return appErr.HTTPStatus
	}

	// 기본 HTTP 상태 코드 매핑
	code := GetCode(err)
	switch code {
	case ErrCodeNotFound, ErrCodeBlockchainTxNotFound, ErrCodeKMSKeyNotFound, ErrCodeVASPNotFound, ErrCodeTaskNotFound:
		return 404
	case ErrCodeUnauthorized:
		return 401
	case ErrCodeForbidden:
		return 403
	case ErrCodeInvalidInput, ErrCodeBlockchainInvalidTx, ErrCodeVASPInvalidPayload:
		return 400
	case ErrCodeAlreadyExists:
		return 409
	case ErrCodeTimeout, ErrCodeTaskTimeout:
		return 408
	case ErrCodeRateLimitExceed:
		return 429
	case ErrCodeQueueFull, ErrCodeInsufficientBalance:
		return 503
	default:
		return 500
	}
}

// 자주 사용되는 에러들에 대한 헬퍼 함수들

// NewNotFoundError는 리소스를 찾을 수 없음 에러를 생성합니다.
func NewNotFoundError(resource string) *AppError {
	return New(ErrCodeNotFound, fmt.Sprintf("%s not found", resource)).WithHTTPStatus(404)
}

// NewInvalidInputError는 잘못된 입력 에러를 생성합니다.
func NewInvalidInputError(message string) *AppError {
	return New(ErrCodeInvalidInput, message).WithHTTPStatus(400)
}

// NewDatabaseError는 데이터베이스 에러를 생성합니다.
func NewDatabaseError(operation string, err error) *AppError {
	return Wrap(ErrCodeDatabaseQuery, fmt.Sprintf("database %s failed", operation), err).WithHTTPStatus(500)
}

// NewBlockchainError는 블록체인 에러를 생성합니다.
func NewBlockchainError(message string, err error) *AppError {
	return Wrap(ErrCodeBlockchainTxFailed, message, err).WithHTTPStatus(500)
}

// NewKMSError는 KMS 에러를 생성합니다.
func NewKMSError(operation string, err error) *AppError {
	return Wrap(ErrCodeKMSSign, fmt.Sprintf("KMS %s failed", operation), err).WithHTTPStatus(500)
}

// NewVASPError는 VASP 에러를 생성합니다.
func NewVASPError(message string, err error) *AppError {
	return Wrap(ErrCodeVASPConnection, message, err).WithHTTPStatus(500)
}
