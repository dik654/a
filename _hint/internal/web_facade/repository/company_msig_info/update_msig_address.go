package repository

// 쿼리로 admin 페이지에서 조작할 경우 위험하다고 직접 DB에 삽입하는 방식으로 처리하자고 요청 받음
// // UpsertMsigAddress는 company_msig_info 테이블에 hot/cold 주소를 UPSERT한다
// func UpsertMsigAddress(network, chainIdStr, hotAddress, coldAddress string) error {
// 	chainId, err := strconv.ParseInt(chainIdStr, 10, 64)
// 	if err != nil {
// 		return fmt.Errorf("fail to parse chainId string to int64: %w", err)
// 	}

// 	query := `
// 		INSERT INTO company_msig_info (network, chain_id, hot_msig_address, cold_msig_address)
// 		VALUES (?, ?, ?, ?)
// 		ON DUPLICATE KEY UPDATE
// 			chain_id = VALUES(chain_id),
// 			hot_msig_address = VALUES(hot_msig_address),
// 			cold_msig_address = VALUES(cold_msig_address)
// 	`

// 	res, err := types.DB.Exec(query, network, chainId, hotAddress, coldAddress)
// 	if err != nil {
// 		return fmt.Errorf("upsert msig address failed: %w", err)
// 	}

// 	rowsAffected, err := res.RowsAffected()
// 	if err != nil {
// 		return fmt.Errorf("failed to check rows affected: %w", err)
// 	}
// 	if rowsAffected == 0 {
// 		return fmt.Errorf("upsert did not insert or update any row for network = %s, chain_id = %d", network, chainId)
// 	}

// 	return nil
// }
