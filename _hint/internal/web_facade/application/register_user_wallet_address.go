package application

import (
	"context"
	"fm-go-rpc/internal/errs"
	kms_application "fm-go-rpc/internal/kms/application"
	kms_repository "fm-go-rpc/internal/kms/repository"
	repository "fm-go-rpc/internal/web_facade/repository/user_wallet_address_info"
	"fmt"
)

func RegisterUserWalletAddress(ctx context.Context, userUuid, addressType, network, currency, address string) (string, error) {
	// DB에 지갑 주소가 있는지 확인
	walletAddress, err := repository.GetUserWalletAddressInfo(ctx, addressType, userUuid, network)
	if err != nil {
		return "", err
	}

	// 이미 존재한다면 종료
	if walletAddress != "" {
		return walletAddress, nil
	}

	switch addressType {
	case "deposit", "repay":
		// DB에 지갑 주소가 없다면 DB에 kms key id가 있는지 확인
		keyId, err := kms_repository.GetUserKmsKeyIdInfo(ctx, userUuid, addressType, network)
		if err != nil {
			return "", err
		}

		// DB에 kms key id는 존재한다면
		if keyId != "" {
			// 해당 key id 바탕으로 address를 얻어 DB에 저장
			walletAddress, err := kms_application.GetWalletAddress(keyId, network, currency)
			if err != nil {
				return "", err
			}

			err = repository.UpsertUserWalletAddressInfo(ctx, userUuid, network, currency, addressType, walletAddress)
			if err != nil {
				return "", err
			}
		}

		// DB에 kms key id가 없다면 DB에 kms key id 등록
		keyId, err = kms_application.RegisterUserKmsKeyId(ctx, userUuid, addressType, network)
		if err != nil {
			return "", err
		}

		// 등록한 kms key id를 바탕으로 address 도출
		walletAddress, err = kms_application.GetWalletAddress(keyId, network, currency)
		if err != nil {
			return "", err
		}

		// 도출한 address를 wallet address db에 저장
		err = repository.UpsertUserWalletAddressInfo(ctx, userUuid, network, currency, addressType, walletAddress)
		if err != nil {
			return "", err
		}
		return walletAddress, nil

	case "borrow":
		if address == "" {
			return "", fmt.Errorf("register user wallet address: empty address")
		}
		err = repository.UpsertUserWalletAddressInfo(ctx, userUuid, network, currency, addressType, address)
		if err != nil {
			return "", err
		}
		return address, nil
	default:
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("web_facade application: invalid address type"))
	}

}
