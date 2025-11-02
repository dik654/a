package repository

import (
	"database/sql"
	"fm-go-rpc/types"
	"fmt"
	"time"
)

func UpsertUserKmsKeyIdInfo(userUuid, keyIdType, network, keyId string) error {
	now := time.Now()

	var (
		depositKeyID, repayKeyID           sql.NullString
		depositCreatedAt, depositUpdatedAt sql.NullTime
		repayCreatedAt, repayUpdatedAt     sql.NullTime
		updateClause                       string
	)

	switch keyIdType {
	case "deposit":
		depositKeyID = sql.NullString{String: keyId, Valid: true}
		depositCreatedAt = sql.NullTime{Time: now, Valid: true}
		depositUpdatedAt = sql.NullTime{Time: now, Valid: true}
		updateClause = `
			deposit_key_id = VALUES(deposit_key_id),
			deposit_key_id_updated_at = VALUES(deposit_key_id_updated_at),
			deposit_key_id_created_at = IF(deposit_key_id_created_at IS NULL, VALUES(deposit_key_id_created_at), deposit_key_id_created_at)
		`
	case "repay":
		repayKeyID = sql.NullString{String: keyId, Valid: true}
		repayCreatedAt = sql.NullTime{Time: now, Valid: true}
		repayUpdatedAt = sql.NullTime{Time: now, Valid: true}
		updateClause = `
			repay_key_id = VALUES(repay_key_id),
			repay_key_id_updated_at = VALUES(repay_key_id_updated_at),
			repay_key_id_created_at = IF(repay_key_id_created_at IS NULL, VALUES(repay_key_id_created_at), repay_key_id_created_at)
		`
	default:
		return fmt.Errorf("invalid keyIdType: %s", keyIdType)
	}

	query := fmt.Sprintf(`
INSERT INTO user_kms_key_id_info (
	user_uuid, network,
	deposit_key_id, deposit_key_id_created_at, deposit_key_id_updated_at,
	repay_key_id, repay_key_id_created_at, repay_key_id_updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
	%s;
`, updateClause)

	_, err := types.DB.Exec(query,
		userUuid,
		network,
		depositKeyID, depositCreatedAt, depositUpdatedAt,
		repayKeyID, repayCreatedAt, repayUpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("kms repository: failed to upsert user_kms_key_id_info: %w", err)
	}

	return nil
}
