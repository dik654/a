package awskms

import (
	"fmt"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func CreateKey() (string, error) {
	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(types.USER_CONTROLLER_AWS_ACCESS_KEY, types.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY, ""),
		// Endpoint:    aws.String("https://vpce-0054f789e5555f8ac-2jnsu4hi.kms.ap-northeast-2.vpce.amazonaws.com"),
		Endpoint: aws.String("https://kms.ap-northeast-2.amazonaws.com"),
	}))
	kmsClient := kms.New(session)

	// 키 생성
	createKeyInput := &kms.CreateKeyInput{
		Description: aws.String("Key created for signing using secp256k1"),
		KeyUsage:    aws.String("SIGN_VERIFY"),
		KeySpec:     aws.String("ECC_SECG_P256K1"),
		Origin:      aws.String("AWS_KMS"),
	}
	result, err := kmsClient.CreateKey(createKeyInput)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("kms services: error creating key: %v", err))
	}

	// 정책 설정
	policy := `{
		"Version": "2012-10-17",
		"Id": "key-consolepolicy",
		"Statement": [
			{
				"Sid": "Enable ROOT Permissions",
				"Effect": "Allow",
				"Principal": {
					"AWS": "arn:aws:iam::058264374322:root"
				},
				"Action": "kms:*",
				"Resource": "*"
			},
			{
				"Sid": "DenyPolicyUpdatesForIAMUsers",
				"Effect": "Deny",
				"Principal": {
					"AWS": "*"
				},
				"Action": "kms:*",
				"Resource": "*",
				"Condition": {
					"StringNotEquals": {
						"aws:PrincipalArn": [
							"arn:aws:iam::058264374322:root",
							"arn:aws:iam::058264374322:user/filmountain_user_controller"
						]
					}
				}
			},
			{
				"Sid": "Allow use of the key",
				"Effect": "Allow",
				"Principal": {
					"AWS": "arn:aws:iam::058264374322:user/filmountain_user_controller"
				},
				"Action": [
					"kms:DescribeKey",
					"kms:GetPublicKey",
					"kms:Sign"
				],
				"Resource": "*"
			}
		]
	}`
	PutKeyPolicyInput := &kms.PutKeyPolicyInput{
		KeyId:      aws.String(*result.KeyMetadata.KeyId),
		PolicyName: aws.String("default"),
		Policy:     aws.String(policy),
	}
	_, err = kmsClient.PutKeyPolicy(PutKeyPolicyInput)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to set KMS key policy: %v", err))
	}
	return *result.KeyMetadata.KeyId, nil
}
