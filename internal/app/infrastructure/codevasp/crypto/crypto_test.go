package crypto

import (
	"encoding/base64"
	"testing"
)

func TestPaddingShift(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		size     int
		expected int
	}{
		{
			name:     "exact size",
			input:    []byte{1, 2, 3, 4},
			size:     4,
			expected: 4,
		},
		{
			name:     "smaller than size",
			input:    []byte{1, 2},
			size:     4,
			expected: 4,
		},
		{
			name:     "larger than size",
			input:    []byte{1, 2, 3, 4, 5, 6},
			size:     4,
			expected: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PaddingShift(tt.input, tt.size)
			if len(result) != tt.expected {
				t.Errorf("expected length %d, got %d", tt.expected, len(result))
			}
		})
	}
}

func TestCurve25519KeyPair_EncryptDecrypt(t *testing.T) {
	// 테스트용 키 생성
	// 실제 사용 시에는 Ed25519에서 변환된 키를 사용합니다
	privateKey := [32]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16,
		17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}
	publicKey := [32]byte{33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48,
		49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64}

	kp := &Curve25519KeyPair{
		PrivateKey: &privateKey,
		PublicKey:  &publicKey,
	}

	message := "Hello, CodeVASP!"

	// 암호화
	encrypted, err := kp.Encrypt(message)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	if len(encrypted) < 24 {
		t.Fatal("encrypted message should be at least 24 bytes (nonce)")
	}

	// 복호화
	decrypted, err := kp.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("decryption failed: %v", err)
	}

	if string(decrypted) != message {
		t.Errorf("expected %q, got %q", message, string(decrypted))
	}
}

func TestNewCurve25519KeyPair(t *testing.T) {
	// 유효한 키 생성
	privateKey := [32]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16,
		17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}
	publicKey := [32]byte{33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48,
		49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64}

	base64PrivateKey := base64.StdEncoding.EncodeToString(privateKey[:])
	base64PublicKey := base64.StdEncoding.EncodeToString(publicKey[:])

	kp, err := NewCurve25519KeyPair(base64PrivateKey, base64PublicKey)
	if err != nil {
		t.Fatalf("failed to create key pair: %v", err)
	}

	if kp == nil {
		t.Fatal("key pair is nil")
	}

	// 잘못된 키 길이 테스트
	_, err = NewCurve25519KeyPair("invalid", base64PublicKey)
	if err == nil {
		t.Error("expected error for invalid private key")
	}

	_, err = NewCurve25519KeyPair(base64PrivateKey, "invalid")
	if err == nil {
		t.Error("expected error for invalid public key")
	}
}

