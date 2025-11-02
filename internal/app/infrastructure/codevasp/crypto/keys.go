package crypto

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/ed25519"
)

// GetPublicKey는 Base64로 인코된 Ed25519 개인키(시드)에서 공개키를 생성합니다.
// 개인키는 32바이트 시드 또는 64바이트 전체 개인키일 수 있습니다.
func GetPublicKey(base64PrivateKey string) (string, error) {
	// Base64 디코딩
	privateKeyBytes, err := base64.StdEncoding.DecodeString(base64PrivateKey)
	if err != nil {
		return "", fmt.Errorf("failed to decode private key: %w", err)
	}

	// Ed25519 개인키 생성
	var privateKey ed25519.PrivateKey

	switch len(privateKeyBytes) {
	case ed25519.SeedSize: // 32 bytes - seed
		privateKey = ed25519.NewKeyFromSeed(privateKeyBytes)
	case ed25519.PrivateKeySize: // 64 bytes - full private key
		privateKey = privateKeyBytes
	default:
		return "", fmt.Errorf("invalid private key length: got %d, want %d or %d",
			len(privateKeyBytes), ed25519.SeedSize, ed25519.PrivateKeySize)
	}

	// 공개키 추출
	publicKey := privateKey.Public().(ed25519.PublicKey)

	// Base64 인코딩
	base64PublicKey := base64.StdEncoding.EncodeToString(publicKey)

	return base64PublicKey, nil
}

// ParseEd25519Keys는 Base64로 인코된 Ed25519 키를 파싱합니다.
// privateKey는 32바이트 시드 또는 64바이트 전체 개인키일 수 있습니다.
// publicKey는 32바이트 공개키입니다.
func ParseEd25519Keys(base64PrivateKey, base64PublicKey string) (*Ed25519Keys, error) {
	privBytes, err := base64.StdEncoding.DecodeString(base64PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key: %w", err)
	}

	pubBytes, err := base64.StdEncoding.DecodeString(base64PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode public key: %w", err)
	}

	var privateKey *[64]byte
	var publicKey [32]byte

	// 개인키 처리
	switch len(privBytes) {
	case ed25519.SeedSize: // 32 bytes - seed
		fullPrivateKey := ed25519.NewKeyFromSeed(privBytes)
		privateKey = (*[64]byte)(fullPrivateKey)
	case ed25519.PrivateKeySize: // 64 bytes - full private key
		privateKey = (*[64]byte)(privBytes)
	default:
		return nil, fmt.Errorf("invalid private key length: got %d, want %d or %d",
			len(privBytes), ed25519.SeedSize, ed25519.PrivateKeySize)
	}

	// 공개키 검증
	if len(pubBytes) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid public key length: got %d, want %d",
			len(pubBytes), ed25519.PublicKeySize)
	}

	copy(publicKey[:], pubBytes)

	return &Ed25519Keys{
		PrivateKey: privateKey,
		PublicKey:  &publicKey,
	}, nil
}

