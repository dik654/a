package repository

import (
	"fm-go-rpc/internal/codevasp/models"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"
	"fmt"
)

func InsertVaspApiRequestRecord(info *models.VaspApiRequestRecord) error {
	query := `
INSERT INTO vasp_api_request_records (
	created_at, request_url,
	request_origin, request_datetime,
	request_nonce, request_pubkey, request_remote_pubkey,
	request_signature, request_body
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);
`
	_, err := types.DB.Exec(query,
		info.CreatedAt,
		info.RequestUri,
		info.RequestOrigin,
		info.RequestDatetime,
		info.RequestNonce,
		info.RequestPubKey,
		info.RequestRemotePubKey,
		info.RequestSignature,
		info.RequestBody,
	)
	if err != nil {
		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("InsertVASPAPIRequestRecord failed: %v", err))
	}
	return nil
}
