package awskms

import (
	"encoding/asn1"
	"fm-go-rpc/internal/errs"
	"fmt"
	"math/big"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/kms"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type ecdsaSignature struct {
	R, S *big.Int
}

func AwsKmsSignEthereum(kmsClient *kms.KMS, keyId string, tx *ethtypes.Transaction, chainID *big.Int) (*ethtypes.Transaction, error) {
	signer := ethtypes.NewEIP155Signer(chainID)
	txHash := signer.Hash(tx)

	signInput := &kms.SignInput{
		KeyId:            &keyId,
		Message:          txHash.Bytes(),
		MessageType:      aws.String("DIGEST"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}
	signOutput, err := kmsClient.Sign(signInput)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("kms services: failed to sign via KMS: %v", err))
	}

	var sig ecdsaSignature
	_, err = asn1.Unmarshal(signOutput.Signature, &sig)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("kms services: failed to unmarshal signature: %v", err))
	}

	if sig.S.Cmp(new(big.Int).Rsh(crypto.S256().Params().N, 1)) > 0 {
		sig.S.Sub(crypto.S256().Params().N, sig.S)
	}

	rBytes := sig.R.FillBytes(make([]byte, 32))
	sBytes := sig.S.FillBytes(make([]byte, 32))
	sigBytes := append(rBytes, sBytes...)

	pubKey, err := GetPublicKey(kmsClient, keyId)
	if err != nil {
		return nil, err
	}

	recoveryID := CalculateRecoveryID(rBytes, sBytes, txHash.Bytes(), pubKey)
	if recoveryID == -1 {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("kms services: failed to calculate recovery ID"))
	}

	// V = recoveryID (0 or 1) → go-ethereum이 EIP-155로 내부에서 다시 계산해줌
	finalSig := append(sigBytes, byte(recoveryID)) // 정확히 65 bytes

	return tx.WithSignature(signer, finalSig)
}
