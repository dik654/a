package repository

import (
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func InsertVaspStatusRecord(info *models.VaspStatusRecord) error {
	query := `
INSERT INTO vasp_status_records (
	created_at,
	transfer_type, transfer_id,
	previous_status, new_status
) VALUES (?, ?, ?, ?, ?);
`
	_, err := types.DB.Exec(query,
		info.CreatedAt,
		info.TransferType,
		info.TransferID,
		info.PreviousStatus,
		info.NewStatus,
	)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("InsertVASPStatusRecord failed: %v", err))
	}
	return nil
}
