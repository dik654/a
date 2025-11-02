package crypto

import (
	"bytes"
	"encoding/base64"
	"fmt"
	math "math/rand"
	"time"

	"golang.org/x/crypto/ed25519"
)

// SignatureContainer는 생성된 서명 정보를 담는 구조체입니다.
type SignatureContainer struct {
	Nonce     int    // 고유한 nonce 값
	Signature string // Base64로 인코딩된 서명
	DateTime  string // ISO 8601 형식의 UTC 시간
}

// GenerateSignature는 요청 body 문자열과 개인키를 사용하여 서명을 생성합니다.
// 서명 데이터는 DateTime + RequestBody + Nonce로 구성됩니다.
func GenerateSignature(body string, base64PrivateKey string) (*SignatureContainer, error) {
	// 랜덤 nonce 생성 (0-10000)
	r := math.New(math.NewSource(time.Now().UnixNano()))
	nonce := r.Intn(10000)

	// UTC 시간 생성 (ISO 8601 형식: 2006-01-02T15:04:05-0700)
	now := time.Now().UTC()
	dateTime := now.Format("2006-01-02T15:04:05-0700")

	// 서명 데이터 구성: DateTime + RequestBody + Nonce
	buffer := new(bytes.Buffer)
	buffer.WriteString(dateTime)
	buffer.WriteString(body)
	buffer.Write(ToBytes(nonce))

	// 개인키 디코딩
	privateKeyBytes, err := base64.StdEncoding.DecodeString(base64PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key: %w", err)
	}

	// Ed25519 개인키 생성
	var privateKey ed25519.PrivateKey

	switch len(privateKeyBytes) {
	case ed25519.SeedSize: // 32 bytes - seed
		privateKey = ed25519.NewKeyFromSeed(privateKeyBytes)
	case ed25519.PrivateKeySize: // 64 bytes - full private key
		privateKey = privateKeyBytes
	default:
		return nil, fmt.Errorf("invalid private key length: got %d, want %d or %d",
			len(privateKeyBytes), ed25519.SeedSize, ed25519.PrivateKeySize)
	}

	// 서명 생성
	signatureBytes := ed25519.Sign(privateKey, buffer.Bytes())
	signatureBase64 := base64.StdEncoding.EncodeToString(signatureBytes)

	return &SignatureContainer{
		Nonce:     nonce,
		Signature: signatureBase64,
		DateTime:  dateTime,
	}, nil
}

// ToBytes는 정수를 4바이트 big-endian 바이트 배열로 변환합니다.
func ToBytes(i int) []byte {
	result := make([]byte, 4)
	result[0] = byte(i >> 24)
	result[1] = byte(i >> 16)
	result[2] = byte(i >> 8)
	result[3] = byte(i)
	return result
}

