package filecoinserver

// import (
// 	"encoding/asn1"
// 	"encoding/json"
// 	"fmt"
// 	"math/big"
// 	"os"

// 	"github.com/KimDaeikk/fm-go-rpc/types"
// 	"github.com/KimDaeikk/fm-go-rpc/utils"
// 	"github.com/aws/aws-sdk-go/aws"
// 	"github.com/aws/aws-sdk-go/aws/credentials"
// 	"github.com/aws/aws-sdk-go/aws/session"
// 	"github.com/aws/aws-sdk-go/service/kms"
// 	"github.com/filecoin-project/go-address"
// 	"github.com/minio/blake2b-simd"
// )

// type ECDSASignature struct {
// 	R, S *big.Int
// }
// type AlgorithmIdentifier struct {
// 	Algorithm  asn1.ObjectIdentifier
// 	Parameters asn1.RawValue `asn1:"optional"`
// }
// type PublicKeyInfo struct {
// 	Algorithm AlgorithmIdentifier
// 	PublicKey asn1.BitString
// }

// func CreateKey() (string, error) {
// 	session := session.Must(session.NewSession(&aws.Config{
// 		Region:      aws.String("ap-northeast-2"),
// 		Credentials: credentials.NewStaticCredentials(os.Getenv("SUB_AWS_ACCESS_KEY"), os.Getenv("SUB_AWS_SECRET_ACCESS_KEY"), ""),
// 	}))
// 	kmsClient := kms.New(session)

// 	createKeyInput := &kms.CreateKeyInput{
// 		Description: aws.String("Key created for signing using secp256k1"),
// 		KeyUsage:    aws.String("SIGN_VERIFY"),
// 		KeySpec:     aws.String("ECC_SECG_P256K1"),
// 		Origin:      aws.String("AWS_KMS"),
// 	}
// 	result, err := kmsClient.CreateKey(createKeyInput)
// 	if err != nil {
// 		return "", fmt.Errorf("error creating key: %v", err)
// 	}
// 	return *result.KeyMetadata.KeyId, nil
// }

// func AliasKey(keyId string, userIndex string) error {
// 	session := session.Must(session.NewSession(&aws.Config{
// 		Region:      aws.String("ap-northeast-2"),
// 		Credentials: credentials.NewStaticCredentials(os.Getenv("SUB_AWS_ACCESS_KEY"), os.Getenv("SUB_AWS_SECRET_ACCESS_KEY"), ""),
// 	}))
// 	kmsClient := kms.New(session)

// 	alias := fmt.Sprintf("alias/user_%s", userIndex)
// 	createAliasInput := &kms.CreateAliasInput{
// 		AliasName:   aws.String(alias),
// 		TargetKeyId: aws.String(keyId),
// 	}

// 	_, err := kmsClient.CreateAlias(createAliasInput)
// 	if err != nil {
// 		return fmt.Errorf("error alias key: %v", err)
// 	}

// 	return nil
// }

// func DescribeKey(userIndex string) (string, error) {
// 	session := session.Must(session.NewSession(&aws.Config{
// 		Region:      aws.String("ap-northeast-2"),
// 		Credentials: credentials.NewStaticCredentials(os.Getenv("SUB_AWS_ACCESS_KEY"), os.Getenv("SUB_AWS_SECRET_ACCESS_KEY"), ""),
// 	}))
// 	kmsClient := kms.New(session)
// 	alias := fmt.Sprintf("alias/user_%s", userIndex)

// 	describeKeyInput := &kms.DescribeKeyInput{
// 		KeyId: aws.String(alias),
// 	}

// 	result, err := kmsClient.DescribeKey(describeKeyInput)
// 	if err != nil {
// 		return "", fmt.Errorf("Failed to describe key: %v", err)
// 	}
// 	keyId := aws.StringValue(result.KeyMetadata.KeyId)

// 	return keyId, nil
// }

// func DeleteKey(keyId string) (bool, error) {
// 	session := session.Must(session.NewSession(&aws.Config{
// 		Region:      aws.String("ap-northeast-2"),
// 		Credentials: credentials.NewStaticCredentials(os.Getenv("SUB_AWS_ACCESS_KEY"), os.Getenv("SUB_AWS_SECRET_ACCESS_KEY"), ""),
// 	}))
// 	kmsClient := kms.New(session)

// 	keyDeletionInput := &kms.ScheduleKeyDeletionInput{
// 		KeyId:               aws.String(keyId),
// 		PendingWindowInDays: aws.Int64(7),
// 	}

// 	_, err := kmsClient.ScheduleKeyDeletion(keyDeletionInput)
// 	if err != nil {
// 		return false, fmt.Errorf("error scheduling key deletion: %v", err)
// 	}

// 	return true, nil
// }

// func GetPublicKey(keyId string) ([]byte, error) {
// 	session := session.Must(session.NewSession(&aws.Config{
// 		Region:      aws.String("ap-northeast-2"),
// 		Credentials: credentials.NewStaticCredentials(os.Getenv("SUB_AWS_ACCESS_KEY"), os.Getenv("SUB_AWS_SECRET_ACCESS_KEY"), ""),
// 	}))
// 	kmsClient := kms.New(session)

// 	getPublicKeyInput := &kms.GetPublicKeyInput{
// 		KeyId: aws.String(keyId),
// 	}

// 	result, err := kmsClient.GetPublicKey(getPublicKeyInput)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return result.PublicKey, nil
// }

// func PublicKeyToF1Address(derPublicKey []byte) (string, error) {
// 	var pubKeyInfo PublicKeyInfo
// 	_, err := asn1.Unmarshal(derPublicKey, &pubKeyInfo)
// 	if err != nil {
// 		return "", err
// 	}
// 	pubKeyBytes := pubKeyInfo.PublicKey.Bytes

// 	addr, err := address.NewSecp256k1Address(pubKeyBytes[:])
// 	if err != nil {
// 		return "", fmt.Errorf("failed to create f1 address: %v", err)
// 	}

// 	return addr.String(), nil
// }

// func SignMessage(keyId string, message types.Message, messageCID []byte) (types.SignedMessage, error) {
// 	session := session.Must(session.NewSession(&aws.Config{
// 		Region:      aws.String("ap-northeast-2"),
// 		Credentials: credentials.NewStaticCredentials(os.Getenv("SUB_AWS_ACCESS_KEY"), os.Getenv("SUB_AWS_SECRET_ACCESS_KEY"), ""),
// 	}))

// 	kmsClient := kms.New(session)

// 	hashedMessage := blake2b.Sum256(messageCID)

// 	signature, err := utils.SignWithKMS(kmsClient, keyId, hashedMessage)
// 	if err != nil {
// 		return types.SignedMessage{}, fmt.Errorf("Error signing with KMS: %v", err)
// 	}

// 	fmt.Printf("signature: %+v\n", signature)

// 	signedMsg := types.SignedMessage{
// 		Message:   message,
// 		Signature: signature,
// 	}

// 	fmt.Printf("signedMsg: %+v\n", signedMsg)

// 	b, _ := json.MarshalIndent(signedMsg, " ", " ")
// 	fmt.Printf("Signed message: %+v\n", string(b))

// 	return signedMsg, nil
// }
