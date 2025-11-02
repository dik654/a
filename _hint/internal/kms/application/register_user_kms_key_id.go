package application

import (
	"fm-go-rpc/internal/errs"
	repository "fm-go-rpc/internal/kms/repository"
	"fm-go-rpc/internal/kms/services/awskms"
	"fmt"
)

func RegisterUserKmsKeyId(userUuid, addressType, network string) (string, error) {
	switch addressType {
	case "deposit", "repay":
		// key가 존재하는지 체크
		// 체인별로 aws, gcp 갈라야함
		switch network {
		case "ETH", "FIL":
			// kms에 존재하는지 검사
			keyId, err := awskms.DescribeKey(userUuid, addressType)
			if err != nil {
				return "", err
			}

			// kms에 이미 있다면 DB에 저장
			if keyId != "" {
				err = repository.UpsertUserKmsKeyIdInfo(userUuid, addressType, network, keyId)
				if err != nil {
					return "", err
				}
				return keyId, nil
			}

			// kme key Id 생성
			keyId, err = awskms.CreateKey()
			if err != nil {
				return "", err
			}

			// key id에 별칭 생성
			err = awskms.AliasKey(keyId, userUuid, addressType)
			if err != nil {
				return "", err
			}

			// kms key id를 db에 저장
			err = repository.UpsertUserKmsKeyIdInfo(userUuid, addressType, network, keyId)
			if err != nil {
				return "", err
			}
			return keyId, nil
		default:
			return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("kms application: invalid network"))
		}
	case "borrow":
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("kms application: borrow address type is invalid"))
	default:
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("kms application: invalid input"))
	}
}
