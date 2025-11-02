package models

type VaspLookupRequest struct {
	Currency      string `json:"currency"`
	AddressNumber string `json:"addressNumber"`
	Network       string `json:"network,omitempty"` // 옵션 필드
	RequestID     string `json:"requestId"`
	CallbackURL   string `json:"callbackUrl,omitempty"` // 옵션 필드
}

// VaspLookupResponse는 API 응답 바디를 정의합니다.
// 문서에 따라 필드가 다를 수 있으니, 정확한 필드를 확인하세요.
type VaspLookupResponse struct {
	Result    string `json:"result"`    // SUCCESS, NOT_FOUND_ADDRESS 등
	RequestID string `json:"requestId"` // 요청 시 보낸 고유 ID
	// 추가적인 응답 데이터가 Callback URL이나 '결과 조회' API를 통해 들어옵니다.
	// 이 API의 직접 응답에는 `result`와 `requestId`만 포함됩니다.
}
