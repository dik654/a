package kms

import (
	"encoding/asn1"
	"math/big"

	"github.com/btcsuite/btcd/btcec/v2"
)

var secp256k1N = btcec.S256().N

// ECDSASignature는 ASN.1 형식의 서명을 표현합니다.
type ECDSASignature struct {
	R, S *big.Int
}

// AlgorithmIdentifier는 알고리즘 식별자입니다.
type AlgorithmIdentifier struct {
	Algorithm  asn1.ObjectIdentifier
	Parameters asn1.RawValue `asn1:"optional"`
}

// PublicKeyInfo는 공개 키 정보입니다.
type PublicKeyInfo struct {
	Algorithm AlgorithmIdentifier
	PublicKey asn1.BitString
}
