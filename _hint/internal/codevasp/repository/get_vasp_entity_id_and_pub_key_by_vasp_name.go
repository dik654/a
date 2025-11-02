package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func GetVaspEntityIdAndPubKeyByVaspName(ctx context.Context, vaspName string) (*models.VaspListInfo, error) {
	query := `
		SELECT
			vasp_entity_id, 
			vasp_name,
			vasp_legal_name, 
			health,
			country, 
			alliance_name,
			pubkey
		FROM vasp_list_info
		WHERE vasp_name = ?
		LIMIT 1;
	`

	var record models.VaspListInfo
	err := types.DB.QueryRowContext(ctx, query, vaspName).Scan(
		&record.VaspEntityId,
		&record.VaspName,
		&record.VaspLegalName,
		&record.Health,
		&record.Country,
		&record.AllianceName,
		&record.Pubkey,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errs.Wrap(errs.ErrDBNotFound, fmt.Errorf("GetVaspDepositRecordByTransferId not found")) // not found
		}
		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("GetVaspDepositRecordByTransferId failed: %v", err))
	}
	return &record, nil
}
