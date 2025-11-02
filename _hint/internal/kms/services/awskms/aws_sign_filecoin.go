package awskms

import (
	"encoding/asn1"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
	"math/big"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/kms"
	ethcrypto "github.com/ethereum/go-ethereum/crypto"
	filcrypto "github.com/filecoin-project/go-state-types/crypto"
)

func AwsKmsSignWithFilecoin(kmsClient *kms.KMS, keyId string, message [32]byte) (filcrypto.Signature, error) {
	signInput := &kms.SignInput{
		KeyId:            aws.String(keyId),
		Message:          message[:],
		MessageType:      aws.String("DIGEST"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}

	signOutput, err := kmsClient.Sign(signInput)
	if err != nil {
		return filcrypto.Signature{}, err
	}

	var ecdsaSig types.ECDSASignature
	_, err = asn1.Unmarshal(signOutput.Signature, &ecdsaSig)
	if err != nil {
		return filcrypto.Signature{}, err
	}

	if ecdsaSig.S.Cmp(new(big.Int).Div(secp256k1N, big.NewInt(2))) > 0 {
		ecdsaSig.S.Sub(secp256k1N, ecdsaSig.S)
	}

	rBytes := ecdsaSig.R.FillBytes(make([]byte, 32))
	sBytes := ecdsaSig.S.FillBytes(make([]byte, 32))

	pubKeyBytes, err := GetPublicKey(kmsClient, keyId)
	if err != nil {
		return filcrypto.Signature{}, err
	}

	recoveryID := CalculateRecoveryID(rBytes, sBytes, message[:], pubKeyBytes)
	if recoveryID == -1 {
		return filcrypto.Signature{}, errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to calculate recovery ID"))
	}

	signature := append(rBytes, sBytes...)
	signature = append(signature, byte(recoveryID))

	return filcrypto.Signature{
		Type: filcrypto.SigTypeSecp256k1,
		Data: signature,
	}, nil
}

func CalculateRecoveryID(r []byte, s []byte, hash []byte, pubKeyBytes []byte) int {
	for v := 0; v < 4; v++ {
		pubkey, err := ethcrypto.SigToPub(hash, append(r, append(s, byte(v))...))
		if err != nil {
			continue
		}
		if string(ethcrypto.FromECDSAPub(pubkey)) == string(pubKeyBytes) {
			return v
		}
	}
	return -1
}
