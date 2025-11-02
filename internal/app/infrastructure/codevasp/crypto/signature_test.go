package crypto

import (
	"encoding/base64"
	"testing"

	"golang.org/x/crypto/ed25519"
)

func TestGenerateSignature(t *testing.T) {
	// 테스트용 Ed25519 키 생성
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	// 시드를 Base64로 인코딩
	seed := privateKey.Seed()
	base64PrivateKey := base64.StdEncoding.EncodeToString(seed)

	body := `{"transferId":"test-id","status":"pending"}`

	signature, err := GenerateSignature(body, base64PrivateKey)
	if err != nil {
		t.Fatalf("failed to generate signature: %v", err)
	}

	if signature == nil {
		t.Fatal("signature is nil")
	}

	if signature.Signature == "" {
		t.Error("signature is empty")
	}

	if signature.DateTime == "" {
		t.Error("datetime is empty")
	}

	if signature.Nonce < 0 || signature.Nonce > 10000 {
		t.Errorf("nonce out of range: %d", signature.Nonce)
	}

	// 서명이 Base64 형식인지 확인
	_, err = base64.StdEncoding.DecodeString(signature.Signature)
	if err != nil {
		t.Errorf("signature is not valid base64: %v", err)
	}
}

func TestGenerateSignature_InvalidKey(t *testing.T) {
	body := `{"test":"data"}`

	_, err := GenerateSignature(body, "invalid-key")
	if err == nil {
		t.Error("expected error for invalid key")
	}

	_, err = GenerateSignature(body, "")
	if err == nil {
		t.Error("expected error for empty key")
	}
}

func TestToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected []byte
	}{
		{
			name:     "zero",
			input:    0,
			expected: []byte{0, 0, 0, 0},
		},
		{
			name:     "one",
			input:    1,
			expected: []byte{0, 0, 0, 1},
		},
		{
			name:     "max int",
			input:    0xFFFFFFFF,
			expected: []byte{255, 255, 255, 255},
		},
		{
			name:     "middle value",
			input:    0x12345678,
			expected: []byte{0x12, 0x34, 0x56, 0x78},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToBytes(tt.input)
			if len(result) != 4 {
				t.Errorf("expected length 4, got %d", len(result))
			}
			for i, b := range tt.expected {
				if result[i] != b {
					t.Errorf("byte[%d]: expected %d, got %d", i, b, result[i])
				}
			}
		})
	}
}

