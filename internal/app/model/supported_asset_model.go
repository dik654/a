package model

// SupportedAsset는 지원되는 자산 정보를 나타냅니다.
type SupportedAsset struct {
	ID           int64  `db:"id"`
	Network      string `db:"network"`
	Currency     string `db:"currency"`
	TokenAddress string `db:"token_address"`
	Decimals     int32  `db:"decimals"`
	IsEnabled    bool   `db:"is_enabled"`
}
