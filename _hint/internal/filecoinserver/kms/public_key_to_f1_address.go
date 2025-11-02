package kms

import (
	"encoding/asn1"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/filecoin-project/go-address"
)

func PublicKeyToF1Address(derPublicKey []byte) (string, error) {
	var pubKeyInfo types.PublicKeyInfo
	_, err := asn1.Unmarshal(derPublicKey, &pubKeyInfo)
	if err != nil {
		return "", err
	}
	pubKeyBytes := pubKeyInfo.PublicKey.Bytes

	addr, err := address.NewSecp256k1Address(pubKeyBytes[:])
	if err != nil {
		return "", fmt.Errorf("failed to create f1 address: %v", err)
	}

	return addr.String(), nil
}
