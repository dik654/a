package awskms

import (
	"fm-go-rpc/internal/errs"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
)

// 공개키 바이트 배열 → 이더리움 주소 (0x... 형식)
func GetEthereumAddress(pubKeyBytes []byte) (string, error) {
	// 공개키 디코딩
	pubKey, err := crypto.UnmarshalPubkey(pubKeyBytes)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("invalid public key: %v", err))
	}

	// 이더리움 주소 생성
	address := crypto.PubkeyToAddress(*pubKey)
	return address.Hex(), nil
}
