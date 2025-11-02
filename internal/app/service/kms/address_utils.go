package kms

import (
	"crypto/elliptic"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/filecoin-project/go-address"
	"github.com/minio/blake2b-simd"
)

// getEthereumAddressFromPublicKey는 공개 키에서 Ethereum 주소를 생성합니다.
func getEthereumAddressFromPublicKey(pubKeyBytes []byte) (string, error) {
	pubKey, err := crypto.UnmarshalPubkey(pubKeyBytes)
	if err != nil {
		return "", fmt.Errorf("잘못된 공개 키: %w", err)
	}

	address := crypto.PubkeyToAddress(*pubKey)
	return address.Hex(), nil
}

// getFilecoinAddressFromPublicKey는 공개 키에서 Filecoin 주소를 생성합니다.
func getFilecoinAddressFromPublicKey(pubKeyBytes []byte) (string, error) {
	pubKey, err := crypto.UnmarshalPubkey(pubKeyBytes)
	if err != nil {
		return "", fmt.Errorf("잘못된 공개 키: %w", err)
	}

	x, y := elliptic.Unmarshal(crypto.S256(), pubKeyBytes)
	if x == nil || y == nil {
		return "", fmt.Errorf("공개 키에서 x, y 좌표 추출 실패")
	}

	pubKeyBytes = elliptic.Marshal(crypto.S256(), pubKey.X, pubKey.Y)

	hash := blake2b.Sum256(pubKeyBytes)

	addr, err := address.NewSecp256k1Address(hash[:])
	if err != nil {
		return "", fmt.Errorf("Filecoin 주소 생성 실패: %w", err)
	}

	return addr.String(), nil
}
