package repository

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
	"strconv"
)

func DeleteSupportedAssetsStatus(ctx context.Context, idStr string) error {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("invalid decimals: %v", err)
	}

	query := `DELETE FROM supported_assets WHERE id = ?`

	res, err := types.DB.ExecContext(ctx, query, id)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("delete failed: %v", err))
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("no asset found with id %d", id))
	}

	return nil
}
