package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/agl/ed25519/extra25519"
	"golang.org/x/crypto/nacl/box"
)

// Curve25519KeyPair는 Curve25519 암복호화를 위한 키 페어입니다.
type Curve25519KeyPair struct {
	PrivateKey *[32]byte
	PublicKey  *[32]byte
}

// PaddingShift는 바이트 배열을 지정된 크기로 패딩하거나 자릅니다.
func PaddingShift(bb []byte, size int) []byte {
	l := len(bb)
	if l == size {
		return bb
	}
	if l > size {
		return bb[l-size:]
	}
	tmp := make([]byte, size)
	copy(tmp[size-l:], bb)
	return tmp
}

// NewCurve25519KeyPair는 Base64로 인코된 개인키와 공개키로 Curve25519KeyPair를 생성합니다.
func NewCurve25519KeyPair(base64PrivateKey, base64PublicKey string) (*Curve25519KeyPair, error) {
	privBytes, err := base64.StdEncoding.DecodeString(base64PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key: %w", err)
	}

	pubBytes, err := base64.StdEncoding.DecodeString(base64PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode public key: %w", err)
	}

	if len(privBytes) != 32 {
		return nil, fmt.Errorf("invalid private key length: got %d, want 32", len(privBytes))
	}

	if len(pubBytes) != 32 {
		return nil, fmt.Errorf("invalid public key length: got %d, want 32", len(pubBytes))
	}

	var privateKey [32]byte
	var publicKey [32]byte

	copy(privateKey[:], privBytes)
	copy(publicKey[:], pubBytes)

	return &Curve25519KeyPair{
		PrivateKey: &privateKey,
		PublicKey:  &publicKey,
	}, nil
}

// Encrypt는 메시지를 암호화합니다.
// 반환된 바이트 배열은 24바이트 nonce + 암호화된 메시지로 구성됩니다.
func (kp *Curve25519KeyPair) Encrypt(message string) ([]byte, error) {
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	encrypted := box.Seal(nonce[:], []byte(message), &nonce, kp.PublicKey, kp.PrivateKey)
	return encrypted, nil
}

// Decrypt는 암호화된 메시지를 복호화합니다.
// 입력 바이트 배열은 24바이트 nonce + 암호화된 메시지로 구성되어야 합니다.
func (kp *Curve25519KeyPair) Decrypt(encrypted []byte) ([]byte, error) {
	if len(encrypted) < 24 {
		return nil, fmt.Errorf("encrypted message too short: got %d bytes, want at least 24", len(encrypted))
	}

	var nonce [24]byte
	copy(nonce[:], encrypted[:24])

	decrypted, success := box.Open(nil, encrypted[24:], &nonce, kp.PublicKey, kp.PrivateKey)
	if !success {
		return nil, fmt.Errorf("failed to decrypt message")
	}

	return decrypted, nil
}

// ConvertEd25519ToCurve25519는 Ed25519 키를 Curve25519 키로 변환합니다.
type Ed25519Keys struct {
	PrivateKey *[64]byte // Ed25519 개인키 (64바이트)
	PublicKey  *[32]byte // Ed25519 공개키 (32바이트)
}

// ToCurve25519KeyPair는 Ed25519 키를 Curve25519 키로 변환합니다.
func (ed *Ed25519Keys) ToCurve25519KeyPair() (*Curve25519KeyPair, error) {
	var curve25519PrivateKey [32]byte
	var curve25519PublicKey [32]byte

	if ed.PrivateKey != nil {
		extra25519.PrivateKeyToCurve25519(&curve25519PrivateKey, ed.PrivateKey)
	}

	if ed.PublicKey != nil {
		extra25519.PublicKeyToCurve25519(&curve25519PublicKey, ed.PublicKey)
	}

	return &Curve25519KeyPair{
		PrivateKey: &curve25519PrivateKey,
		PublicKey:  &curve25519PublicKey,
	}, nil
}

