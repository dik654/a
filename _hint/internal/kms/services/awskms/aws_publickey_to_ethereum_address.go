package awskms

import (
	"encoding/asn1"
	"fmt"

	"fm-go-rpc/types"

	"github.com/ethereum/go-ethereum/crypto"
)

// DER 인코딩된 공개키 → Ethereum 주소
func PublicKeyToEthereumAddress(derPublicKey []byte) (string, error) {
	var pubKeyInfo types.PublicKeyInfo
	_, err := asn1.Unmarshal(derPublicKey, &pubKeyInfo)
	if err != nil {
		return "", fmt.Errorf("asn1 unmarshal error: %v", err)
	}

	pubKeyBytes := pubKeyInfo.PublicKey.Bytes

	pubKey, err := crypto.UnmarshalPubkey(pubKeyBytes)
	if err != nil {
		return "", fmt.Errorf("invalid ECDSA public key: %v", err)
	}

	address := crypto.PubkeyToAddress(*pubKey)
	return address.Hex(), nil
}
