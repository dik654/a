package config

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/ed25519"
)

// ValidateCodeVASPConfig는 CodeVASP 설정의 유효성을 검증합니다.
func ValidateCodeVASPConfig(config *CodeVASPConfig) error {
	// Base URL 검증
	if config.BaseUrl == "" {
		return fmt.Errorf("CodeVASP BaseUrl이 설정되지 않았습니다")
	}

	// 개인키 검증 (설정된 경우)
	if config.PrivateKey != "" {
		if err := validatePrivateKey(config.PrivateKey); err != nil {
			return fmt.Errorf("CodeVASP 개인키 검증 실패: %w", err)
		}
	}

	// VASP Entity ID 검증 (설정된 경우)
	if config.VaspEntityId != "" {
		if !isValidVaspEntityId(config.VaspEntityId) {
			return fmt.Errorf("CodeVASP VaspEntityId 형식이 올바르지 않습니다. 형식: code:your-entity-id")
		}
	}

	return nil
}

// validatePrivateKey는 Base64로 인코딩된 Ed25519 개인키의 유효성을 검증합니다.
func validatePrivateKey(base64PrivateKey string) error {
	// Base64 디코딩
	privateKeyBytes, err := base64.StdEncoding.DecodeString(base64PrivateKey)
	if err != nil {
		return fmt.Errorf("개인키 Base64 디코딩 실패: %w", err)
	}

	// 길이 검증 (32바이트 시드 또는 64바이트 전체 개인키)
	if len(privateKeyBytes) != ed25519.SeedSize && len(privateKeyBytes) != ed25519.PrivateKeySize {
		return fmt.Errorf("개인키 길이가 올바르지 않습니다: got %d, want %d or %d",
			len(privateKeyBytes), ed25519.SeedSize, ed25519.PrivateKeySize)
	}

	return nil
}

// isValidVaspEntityId는 VASP Entity ID 형식이 올바른지 검증합니다.
// 형식: code:your-entity-id
func isValidVaspEntityId(entityId string) bool {
	if len(entityId) == 0 {
		return false
	}

	// "code:" 접두사 확인
	if len(entityId) < 6 || entityId[:5] != "code:" {
		return false
	}

	// "code:" 뒤에 실제 ID가 있는지 확인
	if len(entityId) == 5 {
		return false
	}

	return true
}

