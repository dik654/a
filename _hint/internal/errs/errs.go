package errs

import "errors"

var (
	// ✅ DB 관련 에러
	ErrDBConnection        = errors.New("db connection failure")         // 연결 불가, timeout 등
	ErrDBTransaction       = errors.New("db transaction failure")        // tx begin/commit/rollback 실패
	ErrDBQuery             = errors.New("db query failure")              // 쿼리 문법 오류, 스캔 실패 등
	ErrDBNotFound          = errors.New("db record not found")           // SELECT 결과 없음
	ErrDBDuplicate         = errors.New("db duplicate entry")            // UNIQUE 제약 조건 위반
	ErrDBNoEffect          = errors.New("db update affected 0 rows")     // UPDATE/DELETE 대상 없음
	ErrDBMigrationRequired = errors.New("db migration version mismatch") // 버전 불일치

	// ✅ 블록체인 관련 에러
	ErrChainConnection  = errors.New("blockchain connection failure")  // RPC 연결 실패
	ErrChainSendTx      = errors.New("blockchain transaction failure") // 트랜잭션 전송 실패
	ErrChainGasEstimate = errors.New("blockchain gas estimation failed")
	ErrChainTxConfirm   = errors.New("blockchain tx confirmation failed")
	ErrChainSignature   = errors.New("blockchain signature invalid")
	ErrChainSyncing     = errors.New("blockchain node still syncing")

	// ✅ 외부 REST API / HTTP 호출
	ErrRESTRequest      = errors.New("rest api request failed")   // request 실패 (timeout, DNS 등)
	ErrRESTResponse     = errors.New("rest api invalid response") // 400, 500 등 예외 응답
	ErrRESTDecode       = errors.New("rest api decode failed")    // JSON decode 실패
	ErrRESTUnauthorized = errors.New("rest api unauthorized")     // 401, 인증 실패
	ErrRESTRateLimit    = errors.New("rest api rate limited")     // 429

	// ✅ 인증/권한 관련
	ErrUnauthenticated  = errors.New("unauthenticated")
	ErrPermissionDenied = errors.New("permission denied")

	// ✅ 일반 애플리케이션 로직 에러
	ErrInvalidInput       = errors.New("invalid input value")
	ErrValidationFailed   = errors.New("input validation failed")
	ErrConflict           = errors.New("conflict - resource already exists")
	ErrPreconditionFailed = errors.New("precondition failed")

	// ✅ 시스템 내부 처리 에러
	ErrInternal   = errors.New("internal server error")
	ErrUnexpected = errors.New("unexpected error occurred")
	ErrTimeout    = errors.New("operation timeout")
)
