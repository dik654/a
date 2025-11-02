package awskms

import (
	"encoding/asn1"

	"fm-go-rpc/types"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/btcsuite/btcd/btcec/v2"
)

var secp256k1N = btcec.S256().N

func GetPublicKey(kmsClient *kms.KMS, keyId string) ([]byte, error) {
	input := &kms.GetPublicKeyInput{
		KeyId: aws.String(keyId),
	}

	result, err := kmsClient.GetPublicKey(input)
	if err != nil {
		return nil, err
	}

	// ASN.1 데이터 디코딩
	var pubKeyInfo types.PublicKeyInfo
	_, err = asn1.Unmarshal(result.PublicKey, &pubKeyInfo)
	if err != nil {
		return nil, err
	}

	pubKeyBytes := pubKeyInfo.PublicKey.Bytes

	return pubKeyBytes, nil
}
