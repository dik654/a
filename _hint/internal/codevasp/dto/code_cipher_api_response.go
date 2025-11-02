package dto

type CodeCipherApiPayloadResponse struct {
	Signature string `json:"signature"`
	Nonce     int64  `json:"nonce"`
	DateTime  string `json:"dateTime"`
	PublicKey string `json:"publicKey"`
	Body      string `json:"body"`
}
