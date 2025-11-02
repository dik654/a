package logger

import (
	"fmt"
	"regexp"
	"strings"
)

// 표준 필드 키 상수
const (
	// 공통 필드
	FieldTraceID      = "trace_id"       // 트랜잭션 추적 ID
	FieldUserID       = "user_id"        // 사용자 ID
	FieldUserUUID     = "user_uuid"      // 사용자 UUID
	FieldRequestID    = "request_id"     // 요청 ID
	FieldSessionID    = "session_id"     // 세션 ID
	FieldComponent    = "component"      // 컴포넌트 이름
	FieldOperation    = "operation"      // 작업 이름
	FieldDuration     = "duration_ms"    // 실행 시간 (밀리초)
	FieldError        = "error"          // 에러 메시지
	FieldErrorCode    = "error_code"     // 에러 코드
	FieldStackTrace   = "stack_trace"    // 스택 트레이스

	// 블록체인 관련
	FieldNetwork      = "network"        // 네트워크 (ETH, FIL, etc)
	FieldCurrency     = "currency"       // 통화
	FieldTxHash       = "tx_hash"        // 트랜잭션 해시
	FieldTxID         = "tx_id"          // 트랜잭션 ID
	FieldBlockNumber  = "block_number"   // 블록 번호
	FieldFromAddress  = "from_address"   // 송신 주소
	FieldToAddress    = "to_address"     // 수신 주소
	FieldAmount       = "amount"         // 금액
	FieldGasPrice     = "gas_price"      // 가스 가격
	FieldGasUsed      = "gas_used"       // 사용된 가스

	// Queue/Task 관련
	FieldTaskID       = "task_id"        // 작업 ID
	FieldTaskType     = "task_type"      // 작업 타입
	FieldTaskStatus   = "task_status"    // 작업 상태
	FieldQueueName    = "queue_name"     // 큐 이름
	FieldWorkerID     = "worker_id"      // 워커 ID
	FieldRetryCount   = "retry_count"    // 재시도 횟수

	// VASP 관련
	FieldTransferID   = "transfer_id"    // 이전 ID
	FieldVASPEntityID = "vasp_entity_id" // VASP Entity ID
	FieldOriginatorVASP = "originator_vasp" // 송신 VASP
	FieldBeneficiaryVASP = "beneficiary_vasp" // 수신 VASP

	// HTTP 관련
	FieldHTTPMethod   = "http_method"    // HTTP 메서드
	FieldHTTPPath     = "http_path"      // HTTP 경로
	FieldHTTPStatus   = "http_status"    // HTTP 상태 코드
	FieldClientIP     = "client_ip"      // 클라이언트 IP
	FieldUserAgent    = "user_agent"     // User Agent
)

// 민감 정보 마스킹을 위한 정규식 패턴
var (
	// 개인키 패턴 (16진수 64자)
	privateKeyPattern = regexp.MustCompile(`(?i)(private[_-]?key|priv[_-]?key|secret[_-]?key)[\s:=]*([0-9a-fA-F]{64})`)

	// 니모닉 패턴 (12/24 단어)
	mnemonicPattern = regexp.MustCompile(`(?i)(mnemonic|seed[_-]?phrase)[\s:=]*([a-z]+(\s+[a-z]+){11,23})`)

	// 이메일 패턴
	emailPattern = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)

	// 전화번호 패턴 (한국)
	phonePattern = regexp.MustCompile(`01[0-9]-?[0-9]{4}-?[0-9]{4}`)

	// 신용카드 번호 패턴
	creditCardPattern = regexp.MustCompile(`\b\d{4}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`)

	// JWT 토큰 패턴
	jwtPattern = regexp.MustCompile(`eyJ[a-zA-Z0-9_-]*\.eyJ[a-zA-Z0-9_-]*\.[a-zA-Z0-9_-]*`)

	// API 키 패턴 (일반적인 형태)
	apiKeyPattern = regexp.MustCompile(`(?i)(api[_-]?key|access[_-]?token)[\s:=]*([a-zA-Z0-9_-]{20,})`)
)

// FieldBuilder는 구조화된 로그 필드를 빌드하는 헬퍼입니다.
type FieldBuilder struct {
	fields Fields
}

// NewFieldBuilder는 새로운 FieldBuilder를 생성합니다.
func NewFieldBuilder() *FieldBuilder {
	return &FieldBuilder{
		fields: make(Fields),
	}
}

// WithTraceID는 트랜잭션 추적 ID를 추가합니다.
func (b *FieldBuilder) WithTraceID(traceID string) *FieldBuilder {
	b.fields[FieldTraceID] = traceID
	return b
}

// WithUserUUID는 사용자 UUID를 추가합니다.
func (b *FieldBuilder) WithUserUUID(userUUID string) *FieldBuilder {
	b.fields[FieldUserUUID] = userUUID
	return b
}

// WithComponent는 컴포넌트 이름을 추가합니다.
func (b *FieldBuilder) WithComponent(component string) *FieldBuilder {
	b.fields[FieldComponent] = component
	return b
}

// WithOperation는 작업 이름을 추가합니다.
func (b *FieldBuilder) WithOperation(operation string) *FieldBuilder {
	b.fields[FieldOperation] = operation
	return b
}

// WithDuration는 실행 시간을 추가합니다 (밀리초).
func (b *FieldBuilder) WithDuration(durationMs int64) *FieldBuilder {
	b.fields[FieldDuration] = durationMs
	return b
}

// WithError는 에러 정보를 추가합니다.
func (b *FieldBuilder) WithError(err error) *FieldBuilder {
	if err != nil {
		b.fields[FieldError] = err.Error()
	}
	return b
}

// WithErrorCode는 에러 코드를 추가합니다.
func (b *FieldBuilder) WithErrorCode(code string) *FieldBuilder {
	b.fields[FieldErrorCode] = code
	return b
}

// WithTxHash는 트랜잭션 해시를 추가합니다.
func (b *FieldBuilder) WithTxHash(txHash string) *FieldBuilder {
	b.fields[FieldTxHash] = txHash
	return b
}

// WithNetwork는 네트워크를 추가합니다.
func (b *FieldBuilder) WithNetwork(network string) *FieldBuilder {
	b.fields[FieldNetwork] = network
	return b
}

// WithCurrency는 통화를 추가합니다.
func (b *FieldBuilder) WithCurrency(currency string) *FieldBuilder {
	b.fields[FieldCurrency] = currency
	return b
}

// WithTransferID는 이전 ID를 추가합니다.
func (b *FieldBuilder) WithTransferID(transferID string) *FieldBuilder {
	b.fields[FieldTransferID] = transferID
	return b
}

// WithTaskID는 작업 ID를 추가합니다.
func (b *FieldBuilder) WithTaskID(taskID string) *FieldBuilder {
	b.fields[FieldTaskID] = taskID
	return b
}

// WithAmount는 금액을 추가합니다.
func (b *FieldBuilder) WithAmount(amount string) *FieldBuilder {
	b.fields[FieldAmount] = amount
	return b
}

// WithAddresses는 송신/수신 주소를 추가합니다.
func (b *FieldBuilder) WithAddresses(from, to string) *FieldBuilder {
	if from != "" {
		b.fields[FieldFromAddress] = from
	}
	if to != "" {
		b.fields[FieldToAddress] = to
	}
	return b
}

// WithCustom는 커스텀 필드를 추가합니다.
func (b *FieldBuilder) WithCustom(key string, value interface{}) *FieldBuilder {
	b.fields[key] = value
	return b
}

// Build는 최종 Fields를 반환합니다.
func (b *FieldBuilder) Build() Fields {
	return b.fields
}

// MaskSensitiveData는 민감한 정보를 마스킹합니다.
func MaskSensitiveData(data string) string {
	if data == "" {
		return data
	}

	// 개인키 마스킹
	data = privateKeyPattern.ReplaceAllString(data, `$1: [REDACTED_PRIVATE_KEY]`)

	// 니모닉 마스킹
	data = mnemonicPattern.ReplaceAllString(data, `$1: [REDACTED_MNEMONIC]`)

	// 이메일 마스킹 (앞 2자리와 도메인만 남김)
	data = emailPattern.ReplaceAllStringFunc(data, func(email string) string {
		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			return email
		}
		local := parts[0]
		if len(local) > 2 {
			return local[:2] + "***@" + parts[1]
		}
		return "***@" + parts[1]
	})

	// 전화번호 마스킹 (뒤 4자리만 남김)
	data = phonePattern.ReplaceAllStringFunc(data, func(phone string) string {
		cleaned := strings.ReplaceAll(phone, "-", "")
		if len(cleaned) >= 11 {
			return "***-****-" + cleaned[len(cleaned)-4:]
		}
		return "***-****-****"
	})

	// 신용카드 번호 마스킹 (뒤 4자리만 남김)
	data = creditCardPattern.ReplaceAllStringFunc(data, func(card string) string {
		cleaned := strings.ReplaceAll(strings.ReplaceAll(card, " ", ""), "-", "")
		if len(cleaned) == 16 {
			return "****-****-****-" + cleaned[12:]
		}
		return "****-****-****-****"
	})

	// JWT 토큰 마스킹
	data = jwtPattern.ReplaceAllString(data, "[REDACTED_JWT_TOKEN]")

	// API 키 마스킹
	data = apiKeyPattern.ReplaceAllString(data, `$1: [REDACTED_API_KEY]`)

	return data
}

// MaskSensitiveFields는 Fields에서 민감한 정보를 마스킹합니다.
func MaskSensitiveFields(fields Fields) Fields {
	sensitiveKeys := []string{
		"password", "pwd", "passwd",
		"private_key", "priv_key", "secret_key",
		"mnemonic", "seed_phrase",
		"api_key", "access_token", "secret",
		"authorization", "auth_token",
	}

	masked := make(Fields)
	for key, value := range fields {
		// 키 이름이 민감한 정보인 경우
		isSensitive := false
		lowerKey := strings.ToLower(key)
		for _, sensitiveKey := range sensitiveKeys {
			if strings.Contains(lowerKey, sensitiveKey) {
				isSensitive = true
				break
			}
		}

		if isSensitive {
			masked[key] = "[REDACTED]"
		} else {
			// 값이 문자열인 경우 패턴 매칭으로 마스킹
			if strValue, ok := value.(string); ok {
				masked[key] = MaskSensitiveData(strValue)
			} else {
				masked[key] = value
			}
		}
	}

	return masked
}

// FormatFieldsForLog는 로그 출력을 위해 필드를 포맷팅합니다.
func FormatFieldsForLog(fields Fields) string {
	if len(fields) == 0 {
		return ""
	}

	var parts []string
	for key, value := range fields {
		parts = append(parts, fmt.Sprintf("%s=%v", key, value))
	}
	return strings.Join(parts, " ")
}

// StandardFields는 표준 필드들을 생성하는 헬퍼 함수입니다.
type StandardFields struct{}

// NewStandardFields는 새로운 StandardFields를 생성합니다.
func NewStandardFields() *StandardFields {
	return &StandardFields{}
}

// ForBlockchainTx는 블록체인 트랜잭션용 표준 필드를 생성합니다.
func (s *StandardFields) ForBlockchainTx(network, currency, txHash string) Fields {
	return NewFieldBuilder().
		WithNetwork(network).
		WithCurrency(currency).
		WithTxHash(txHash).
		Build()
}

// ForVASPTransfer는 VASP 이전용 표준 필드를 생성합니다.
func (s *StandardFields) ForVASPTransfer(transferID, network, currency string) Fields {
	return NewFieldBuilder().
		WithTransferID(transferID).
		WithNetwork(network).
		WithCurrency(currency).
		Build()
}

// ForTask는 작업용 표준 필드를 생성합니다.
func (s *StandardFields) ForTask(taskID, taskType, taskStatus string) Fields {
	fields := NewFieldBuilder().WithTaskID(taskID).Build()
	if taskType != "" {
		fields[FieldTaskType] = taskType
	}
	if taskStatus != "" {
		fields[FieldTaskStatus] = taskStatus
	}
	return fields
}
