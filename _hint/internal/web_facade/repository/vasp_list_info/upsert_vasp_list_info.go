package vasplistinfo

import (
	"database/sql"
	"fm-go-rpc/internal/codevasp/dto"
	"fmt"
	"time"
)

func UpsertVaspListInfo(db *sql.DB, vaspList *dto.GetVaspListResponse) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, v := range vaspList.Vasps {
		fmt.Printf("%+v", v)
		var pubkey any = nil
		var expiresAt any = nil

		if len(v.PubKeys) > 0 {
			pk := v.PubKeys[0]
			pubkey = pk.PubKey

			if pk.ExpiresAt != "" {
				t, err := time.Parse("2006-01-02T15:04:05", pk.ExpiresAt)
				if err != nil {
					return fmt.Errorf("❌ ExpiresAt 파싱 실패 (vasp: %s): %v", v.VaspEntityId, err)
				}
				expiresAt = t.Format("2006-01-02 15:04:05")
			}
		}

		_, err := tx.Exec(`
			INSERT INTO vasp_list_info
			(vasp_entity_id, vasp_name, vasp_legal_name, health, country, alliance_name, pubkey, pubkey_expires_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE
				vasp_name = VALUES(vasp_name),
				vasp_legal_name = VALUES(vasp_legal_name),
				health = VALUES(health),
				country = VALUES(country),
				alliance_name = VALUES(alliance_name),
				pubkey = VALUES(pubkey),
				pubkey_expires_at = VALUES(pubkey_expires_at),
				updated_at = CURRENT_TIMESTAMP
		`, v.VaspEntityId, v.VaspName, v.VaspLegalName, v.Health, v.CountryOfRegistration, v.AllianceName, pubkey, expiresAt)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
