package models

type SupportedAsset struct {
	ID           int64
	Network      string
	Currency     string
	TokenAddress string
	Decimals     int32
	IsEnabled    bool
}
