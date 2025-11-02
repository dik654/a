package awskms

import (
	"crypto/elliptic"
	"fm-go-rpc/internal/errs"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/filecoin-project/go-address"
	"github.com/minio/blake2b-simd"
)

func GetF1Address(pubKeyBytes []byte) (string, error) {
	// 공개 키를 ECDSA 공개 키로 변환합니다.
	pubKey, err := crypto.UnmarshalPubkey(pubKeyBytes)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("kms services: invalid public key"))
	}

	// 공개 키를 다시 Unmarshal하여 x, y 좌표를 추출합니다.
	x, y := elliptic.Unmarshal(crypto.S256(), pubKeyBytes)
	if x == nil || y == nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to extract x and y from public key"))
	}

	// 공개 키를 다시 직렬화 (Uncompressed 형식)
	pubKeyBytes = elliptic.Marshal(crypto.S256(), pubKey.X, pubKey.Y)

	// 공개 키의 해시 생성 (BLAKE2b-256 해시)
	hash := blake2b.Sum256(pubKeyBytes)

	// 해시를 사용하여 f1 주소 생성
	addr, err := address.NewSecp256k1Address(hash[:])
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to create f1 address: %v", err))
	}

	fmt.Printf("Filecoin f1 Address: %s\n", addr.String())
	return addr.String(), nil
}
