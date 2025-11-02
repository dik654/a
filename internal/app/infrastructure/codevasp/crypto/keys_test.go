package crypto

import (
	"encoding/base64"
	"testing"

	"golang.org/x/crypto/ed25519"
)

func TestGetPublicKey(t *testing.T) {
	// Ed25519 키 생성
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	// 시드를 Base64로 인코딩
	seed := privateKey.Seed()
	base64PrivateKey := base64.StdEncoding.EncodeToString(seed)

	// 공개키 생성
	base64PublicKey, err := GetPublicKey(base64PrivateKey)
	if err != nil {
		t.Fatalf("failed to get public key: %v", err)
	}

	// 생성된 공개키 디코딩
	decodedPublicKey, err := base64.StdEncoding.DecodeString(base64PublicKey)
	if err != nil {
		t.Fatalf("failed to decode public key: %v", err)
	}

	// 원본 공개키와 비교
	if len(decodedPublicKey) != len(publicKey) {
		t.Errorf("public key length mismatch: got %d, want %d", len(decodedPublicKey), len(publicKey))
	}

	for i := range publicKey {
		if decodedPublicKey[i] != publicKey[i] {
			t.Errorf("public key mismatch at index %d", i)
			break
		}
	}
}

func TestGetPublicKey_FullPrivateKey(t *testing.T) {
	// 전체 개인키로 테스트
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	base64PrivateKey := base64.StdEncoding.EncodeToString(privateKey)

	_, err = GetPublicKey(base64PrivateKey)
	if err != nil {
		t.Fatalf("failed to get public key from full private key: %v", err)
	}
}

func TestGetPublicKey_InvalidKey(t *testing.T) {
	_, err := GetPublicKey("invalid-key")
	if err == nil {
		t.Error("expected error for invalid key")
	}

	_, err = GetPublicKey("")
	if err == nil {
		t.Error("expected error for empty key")
	}

	// 잘못된 길이의 키
	shortKey := base64.StdEncoding.EncodeToString([]byte{1, 2, 3})
	_, err = GetPublicKey(shortKey)
	if err == nil {
		t.Error("expected error for invalid key length")
	}
}

func TestParseEd25519Keys(t *testing.T) {
	// Ed25519 키 생성
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	seed := privateKey.Seed()
	base64PrivateKey := base64.StdEncoding.EncodeToString(seed)
	base64PublicKey := base64.StdEncoding.EncodeToString(publicKey)

	keys, err := ParseEd25519Keys(base64PrivateKey, base64PublicKey)
	if err != nil {
		t.Fatalf("failed to parse keys: %v", err)
	}

	if keys == nil {
		t.Fatal("keys is nil")
	}

	if keys.PrivateKey == nil {
		t.Error("private key is nil")
	}

	if keys.PublicKey == nil {
		t.Error("public key is nil")
	}
}

func TestParseEd25519Keys_InvalidKeys(t *testing.T) {
	_, err := ParseEd25519Keys("invalid", "invalid")
	if err == nil {
		t.Error("expected error for invalid keys")
	}

	_, err = ParseEd25519Keys("", "")
	if err == nil {
		t.Error("expected error for empty keys")
	}
}

