package repository

import (
	"database/sql"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/kms/models"
	"fm-go-rpc/types"
	"fmt"
)

func GetUserKmsKeyIdInfo(userUuid, addressType, network string) (string, error) {
	query := `
SELECT
	user_uuid,
	network,
	deposit_key_id,
	deposit_key_id_created_at,
	deposit_key_id_updated_at,
	repay_key_id,
	repay_key_id_created_at,
	repay_key_id_updated_at
FROM user_kms_key_id_info
WHERE user_uuid = ? AND network = ?
LIMIT 1
`
	row := types.DB.QueryRow(query, userUuid, network)

	var info models.UserKmsKeyIdInfo
	err := row.Scan(
		&info.UserUuid,
		&info.Network,
		&info.DepositKeyID,
		&info.DepositKeyIDCreatedAt,
		&info.DepositKeyIDUpdatedAt,
		&info.RepayKeyID,
		&info.RepayKeyIDCreatedAt,
		&info.RepayKeyIDUpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", errs.Wrap(errs.ErrDBQuery, fmt.Errorf("kms repository: get user_kms_key_id_info failed: %v", err))
	}

	switch addressType {
	case "deposit":
		return info.DepositKeyID.String, nil
	case "repay":
		return info.RepayKeyID.String, nil
	default:
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("kms repository: get user_kms_key_id_info failed: %v", err))
	}
}
