package kms

import (
	"encoding/asn1"
	"fmt"
	"math/big"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/ethereum/go-ethereum/crypto"
)

// GetPublicKey는 KMS에서 공개키를 가져옵니다 (hint 방식과 동일).
func GetPublicKey(kmsClient *kms.KMS, keyId string) ([]byte, error) {
	input := &kms.GetPublicKeyInput{
		KeyId: aws.String(keyId),
	}

	result, err := kmsClient.GetPublicKey(input)
	if err != nil {
		return nil, fmt.Errorf("KMS 공개키 조회 실패: %w", err)
	}

	// DER 인코딩된 공개키를 ASN.1로 파싱
	var pubKeyInfo PublicKeyInfo
	_, err = asn1.Unmarshal(result.PublicKey, &pubKeyInfo)
	if err != nil {
		return nil, fmt.Errorf("공개키 ASN.1 파싱 실패: %w (DER length: %d)", err, len(result.PublicKey))
	}

	// BitString에서 실제 공개키 바이트 추출
	pubKeyBytes := pubKeyInfo.PublicKey.Bytes

	// 디버깅: 공개키 길이 확인
	if len(pubKeyBytes) != 65 {
		return nil, fmt.Errorf("공개키 길이가 잘못되었습니다: %d bytes (expected 65)", len(pubKeyBytes))
	}

	return pubKeyBytes, nil
}

// CalculateRecoveryID는 서명으로부터 recovery ID를 계산합니다 (hint 방식과 동일).
func CalculateRecoveryID(rBytes, sBytes, hash []byte, pubKeyBytes []byte) int {
	// recovery ID는 0~3까지 시도
	for v := 0; v < 4; v++ {
		sig := append(rBytes, sBytes...)
		sig = append(sig, byte(v))

		recoveredPubKey, err := crypto.SigToPub(hash, sig)
		if err != nil {
			continue
		}

		// 복구된 공개키와 실제 공개키 비교
		recoveredPubKeyBytes := crypto.FromECDSAPub(recoveredPubKey)
		if string(recoveredPubKeyBytes) == string(pubKeyBytes) {
			return v
		}
	}

	return -1 // 실패
}

// ecdsaSignature는 ASN.1 인코딩된 ECDSA 서명 구조체입니다.
type ecdsaSignature struct {
	R, S *big.Int
}

// ParseECDSASignature는 ASN.1 인코딩된 서명을 파싱합니다.
func ParseECDSASignature(signature []byte) (*big.Int, *big.Int, error) {
	var sig ecdsaSignature
	_, err := asn1.Unmarshal(signature, &sig)
	if err != nil {
		return nil, nil, fmt.Errorf("서명 파싱 실패: %w", err)
	}

	// S 값이 너무 크면 조정 (low-S 규칙)
	if sig.S.Cmp(new(big.Int).Rsh(crypto.S256().Params().N, 1)) > 0 {
		sig.S.Sub(crypto.S256().Params().N, sig.S)
	}

	return sig.R, sig.S, nil
}
