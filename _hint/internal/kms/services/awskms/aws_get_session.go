package awskms

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
)

func GetAwsSession(accessKey, secretKey string) *session.Session {
	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(accessKey, secretKey, ""),
		// Endpoint:    aws.String("https://vpce-0054f789e5555f8ac-2jnsu4hi.kms.ap-northeast-2.vpce.amazonaws.com"),
		Endpoint: aws.String("https://kms.ap-northeast-2.amazonaws.com"),
	}))

	return session
}
