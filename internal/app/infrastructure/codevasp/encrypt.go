package codevasp

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	codevasp_crypto "new-fm-go-rpc/internal/app/infrastructure/codevasp/crypto"
	"github.com/agl/ed25519/extra25519"
	"golang.org/x/crypto/ed25519"
)

// EncryptPayload는 payload를 암호화하여 Base64 문자열로 반환합니다.
func (c *CodeVASPClient) EncryptPayload(payload map[string]interface{}, remotePublicKeyBase64 string) (string, error) {
	if c.privateKey == "" {
		return "", fmt.Errorf("개인키가 설정되지 않았습니다")
	}

	if remotePublicKeyBase64 == "" {
		return "", fmt.Errorf("원격 공개키가 제공되지 않았습니다")
	}

	// Payload를 JSON 문자열로 변환
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("payload 마샬링 실패: %w", err)
	}
	payloadStr := string(payloadJSON)

	// Ed25519 키를 Curve25519로 변환
	privateKeyBytes, err := base64.StdEncoding.DecodeString(c.privateKey)
	if err != nil {
		return "", fmt.Errorf("개인키 디코딩 실패: %w", err)
	}

	var ed25519PrivateKey ed25519.PrivateKey
	switch len(privateKeyBytes) {
	case ed25519.SeedSize:
		ed25519PrivateKey = ed25519.NewKeyFromSeed(privateKeyBytes)
	case ed25519.PrivateKeySize:
		ed25519PrivateKey = privateKeyBytes
	default:
		return "", fmt.Errorf("잘못된 개인키 길이: %d", len(privateKeyBytes))
	}

	remotePublicKeyBytes, err := base64.StdEncoding.DecodeString(remotePublicKeyBase64)
	if err != nil {
		return "", fmt.Errorf("원격 공개키 디코딩 실패: %w", err)
	}

	if len(remotePublicKeyBytes) != ed25519.PublicKeySize {
		return "", fmt.Errorf("잘못된 원격 공개키 길이: %d", len(remotePublicKeyBytes))
	}

	// Ed25519 → Curve25519 변환
	var curve25519PrivateKey [32]byte
	var curve25519RemotePublicKey [32]byte
	ed25519PrivateKeyArray := (*[64]byte)(ed25519PrivateKey)
	remotePublicKeyArray := (*[32]byte)(remotePublicKeyBytes)
	extra25519.PrivateKeyToCurve25519(&curve25519PrivateKey, ed25519PrivateKeyArray)
	extra25519.PublicKeyToCurve25519(&curve25519RemotePublicKey, remotePublicKeyArray)

	// Curve25519 키 페어 생성
	curve25519PrivateKeyBase64 := base64.StdEncoding.EncodeToString(curve25519PrivateKey[:])
	curve25519RemotePublicKeyBase64 := base64.StdEncoding.EncodeToString(curve25519RemotePublicKey[:])

	keyPair, err := codevasp_crypto.NewCurve25519KeyPair(
		curve25519PrivateKeyBase64,
		curve25519RemotePublicKeyBase64,
	)
	if err != nil {
		return "", fmt.Errorf("Curve25519 키 페어 생성 실패: %w", err)
	}

	// 암호화
	encrypted, err := keyPair.Encrypt(payloadStr)
	if err != nil {
		return "", fmt.Errorf("암호화 실패: %w", err)
	}

	// Base64 인코딩
	encryptedBase64 := base64.StdEncoding.EncodeToString(encrypted)

	return encryptedBase64, nil
}

// DecryptPayload는 Base64 인코딩된 암호화 payload를 복호화합니다.
func (c *CodeVASPClient) DecryptPayload(encryptedPayloadBase64 string, remotePublicKeyBase64 string) ([]byte, error) {
	if c.privateKey == "" {
		return nil, fmt.Errorf("개인키가 설정되지 않았습니다")
	}

	if remotePublicKeyBase64 == "" {
		return nil, fmt.Errorf("원격 공개키가 제공되지 않았습니다")
	}

	// Base64 디코딩
	encryptedPayload, err := base64.StdEncoding.DecodeString(encryptedPayloadBase64)
	if err != nil {
		return nil, fmt.Errorf("암호화된 payload 디코딩 실패: %w", err)
	}

	// Ed25519 키를 Curve25519로 변환
	privateKeyBytes, err := base64.StdEncoding.DecodeString(c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("개인키 디코딩 실패: %w", err)
	}

	var ed25519PrivateKey ed25519.PrivateKey
	switch len(privateKeyBytes) {
	case ed25519.SeedSize:
		ed25519PrivateKey = ed25519.NewKeyFromSeed(privateKeyBytes)
	case ed25519.PrivateKeySize:
		ed25519PrivateKey = privateKeyBytes
	default:
		return nil, fmt.Errorf("잘못된 개인키 길이: %d", len(privateKeyBytes))
	}

	remotePublicKeyBytes, err := base64.StdEncoding.DecodeString(remotePublicKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("원격 공개키 디코딩 실패: %w", err)
	}

	if len(remotePublicKeyBytes) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("잘못된 원격 공개키 길이: %d", len(remotePublicKeyBytes))
	}

	// Ed25519 → Curve25519 변환
	var curve25519PrivateKey [32]byte
	var curve25519RemotePublicKey [32]byte
	ed25519PrivateKeyArray := (*[64]byte)(ed25519PrivateKey)
	remotePublicKeyArray := (*[32]byte)(remotePublicKeyBytes)
	extra25519.PrivateKeyToCurve25519(&curve25519PrivateKey, ed25519PrivateKeyArray)
	extra25519.PublicKeyToCurve25519(&curve25519RemotePublicKey, remotePublicKeyArray)

	// Curve25519 키 페어 생성
	curve25519PrivateKeyBase64 := base64.StdEncoding.EncodeToString(curve25519PrivateKey[:])
	curve25519RemotePublicKeyBase64 := base64.StdEncoding.EncodeToString(curve25519RemotePublicKey[:])

	keyPair, err := codevasp_crypto.NewCurve25519KeyPair(
		curve25519PrivateKeyBase64,
		curve25519RemotePublicKeyBase64,
	)
	if err != nil {
		return nil, fmt.Errorf("Curve25519 키 페어 생성 실패: %w", err)
	}

	// 복호화
	decrypted, err := keyPair.Decrypt(encryptedPayload)
	if err != nil {
		return nil, fmt.Errorf("복호화 실패: %w", err)
	}

	return decrypted, nil
}

