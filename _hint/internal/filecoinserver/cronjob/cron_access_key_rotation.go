package cronjob

import (
	"context"
	"fmt"
	"os"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

func CronAccessKeyRotation() {
	// 매일 00시 00분에 실행되도록 설정 (cron 표현식 사용)
	// err := types.Cron.AddFunc("0 0 * * 5", func() {
	// 	query.UpdateDepositLockedFil()
	// })
	err := types.Cron.AddFunc("0 4 1 */3 *", func() {
		err := rotateAccessKey()
		if err != nil {
			types.Log.Errorf("fail to rotate iam access key: %v", err)
			return
		}
		fmadmin1, err := kms.GetIAMSecret("prod/iam/filmountain_admin1")
		if err != nil {
			types.Log.Errorf("Error get secret from secret manager: %v", err)
			return
		}
		fmt.Printf("%+v", fmadmin1)
		fmadmin2, err := kms.GetIAMSecret("prod/iam/filmountain_admin2")
		if err != nil {
			types.Log.Errorf("Error get secret from secret manager: %v", err)
			return
		}
		fmt.Printf("%+v", fmadmin1)
		fmuc, err := kms.GetIAMSecret("prod/iam/filmountain_user_controller")
		if err != nil {
			types.Log.Errorf("Error get secret from secret manager: %v", err)
			return
		}
		fmt.Printf("%+v", fmadmin1)
		types.MAIN_AWS_ACCESS_KEY = fmadmin2.AccessKey
		types.MAIN_AWS_SECRET_ACCESS_KEY = fmadmin2.SecretKey
		types.SUB_AWS_ACCESS_KEY = fmadmin1.AccessKey
		types.SUB_AWS_SECRET_ACCESS_KEY = fmadmin1.SecretKey
		types.USER_CONTROLLER_AWS_ACCESS_KEY = fmuc.AccessKey
		types.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY = fmuc.SecretKey
	})
	if err != nil {
		types.JsonLog.Errorf("Cron job 등록 실패: %v", err)
		return
	}
}

func rotateAccessKey() error {
	// IAM 사용자를 반복하며 각 사용자의 Access Key 회전 및 저장
	users := map[string]string{
		"filmountain_admin1":          "prod/iam/filmountain_admin1",
		"filmountain_admin2":          "prod/iam/filmountain_admin2",
		"filmountain_user_controller": "prod/iam/filmountain_user_controller",
	}

	err := os.Setenv("AWS_ACCESS_KEY_ID", types.AWS_ACCESS_KEY_ID)
	if err != nil {
		return fmt.Errorf("fail to unset env: %v", err)
	}
	err = os.Setenv("AWS_SECRET_ACCESS_KEY", types.AWS_SECRET_ACCESS_KEY)
	if err != nil {
		return fmt.Errorf("fail to unset env %v", err)
	}

	for iamUserName, secretName := range users {
		cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-northeast-2"))
		if err != nil {
			return fmt.Errorf("unable to load SDK config, %v", err)
		}

		iamClient := iam.NewFromConfig(cfg)
		secretsClient := secretsmanager.NewFromConfig(cfg)

		// Step 1: List and delete old Access Keys
		listInput := &iam.ListAccessKeysInput{
			UserName: aws.String(iamUserName),
		}
		keys, err := iamClient.ListAccessKeys(context.TODO(), listInput)
		if err != nil {
			return fmt.Errorf("unable to list access keys, %v", err)
		}
		for _, key := range keys.AccessKeyMetadata {
			_, err := iamClient.DeleteAccessKey(context.TODO(), &iam.DeleteAccessKeyInput{
				UserName:    aws.String(iamUserName),
				AccessKeyId: key.AccessKeyId,
			})
			if err != nil {
				return fmt.Errorf("unable to delete old access key, %v", err)
			}
		}

		// Step 2: Create new Access Key
		newKey, err := iamClient.CreateAccessKey(context.TODO(), &iam.CreateAccessKeyInput{
			UserName: aws.String(iamUserName),
		})
		if err != nil {
			return fmt.Errorf("unable to create new access key, %v", err)
		}

		// Step 3: Store new Access Key in Secrets Manager
		secretValue := fmt.Sprintf(`{"AWS_ACCESS_KEY_ID": "%s", "AWS_SECRET_ACCESS_KEY": "%s"}`, *newKey.AccessKey.AccessKeyId, *newKey.AccessKey.SecretAccessKey)
		_, err = secretsClient.PutSecretValue(context.TODO(), &secretsmanager.PutSecretValueInput{
			SecretId:     aws.String(secretName),
			SecretString: aws.String(secretValue),
		})
		if err != nil {
			return fmt.Errorf("unable to store new key in secrets manager, %v", err)
		}

		types.Log.Printf("Access key for %s rotated successfully and stored in Secrets Manager", iamUserName)
	}
	err = os.Unsetenv("AWS_ACCESS_KEY_ID")
	if err != nil {
		return fmt.Errorf("fail to unset env: %v", err)
	}
	err = os.Unsetenv("AWS_SECRET_ACCESS_KEY")
	if err != nil {
		return fmt.Errorf("fail to unset env %v", err)
	}
	return nil
}
