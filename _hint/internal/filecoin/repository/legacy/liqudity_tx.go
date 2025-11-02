package repository

// import (
// 	"database/sql"
// 	"fmt"
// 	"strings"
// 	"time"

// 	"fm-go-rpc/internal/filecoin/models"
// 	"fm-go-rpc/types"
// )

// func UpdateLiquidityTxDetails(dbTx *sql.Tx, liquidityTx *models.LiquidityTx) error {
// 	// 업데이트할 필드를 동적으로 준비
// 	fields := []string{}
// 	params := []interface{}{}

// 	// 동적으로 필드를 추가
// 	if liquidityTx.FilAmount != nil {
// 		fields = append(fields, "fil_amount = ?")
// 		params = append(params, liquidityTx.FilAmount)
// 	}

// 	if liquidityTx.Status != nil {
// 		fields = append(fields, "status = ?")
// 		params = append(params, liquidityTx.Status)
// 	}

// 	if liquidityTx.Type != nil {
// 		fields = append(fields, "type = ?")
// 		params = append(params, liquidityTx.Type)
// 	}

// 	fields = append(fields, "reg_date = ?")
// 	params = append(params, time.Now().Format("2006-01-02 15:04:05"))

// 	if liquidityTx.TxMessage != nil {
// 		fields = append(fields, "tx_message = ?")
// 		params = append(params, liquidityTx.TxMessage)
// 	}

// 	if liquidityTx.ApproveStatus != nil {
// 		fields = append(fields, "approve_status = ?")
// 		params = append(params, liquidityTx.ApproveStatus)
// 	}

// 	if liquidityTx.MSigID != nil {
// 		fields = append(fields, "msig_id = ?")
// 		params = append(params, liquidityTx.MSigID)
// 	}

// 	if liquidityTx.ZfilAmount != nil {
// 		fields = append(fields, "zfil_amount = ?")
// 		params = append(params, liquidityTx.ZfilAmount)
// 	}

// 	if liquidityTx.LockedStatus != nil {
// 		fields = append(fields, "locked_status = ?")
// 		params = append(params, liquidityTx.LockedStatus)
// 	}

// 	if liquidityTx.Memo != nil {
// 		fields = append(fields, "memo = ?")
// 		params = append(params, liquidityTx.Memo)
// 	}

// 	// 업데이트할 필드가 없는 경우 에러 반환
// 	if len(fields) == 0 {
// 		return fmt.Errorf("no fields to update")
// 	}

// 	// SQL 쿼리 생성 (LiquidID로 WHERE 조건 설정)
// 	query := fmt.Sprintf("UPDATE %s.liquidity_tx SET %s WHERE liquid_id = ?",
// 		types.DB_NAME, strings.Join(fields, ", "))
// 	params = append(params, liquidityTx.LiquidID)

// 	// 준비된 문으로 쿼리 실행
// 	var stmt *sql.Stmt
// 	var err error
// 	if dbTx != nil {
// 		stmt, err = dbTx.Prepare(query)
// 	} else {
// 		stmt, err = types.DB.Prepare(query)
// 	}
// 	defer stmt.Close()
// 	if err != nil {
// 		return fmt.Errorf("prepare query error: %v", err)
// 	}
// 	// 안전하게 실행
// 	_, err = stmt.Exec(params...)
// 	if err != nil {
// 		return fmt.Errorf("exec update error: %v", err)
// 	}

// 	return nil
// }

// func GetTxIdFromLiquidityTxLiquidId(liquidId uint64) (txId string, err error) {
// 	query := fmt.Sprintf(`SELECT tx_id FROM %s.liquidity_tx WHERE liquid_id = ?`, types.DB_NAME)
// 	err = types.DB.QueryRow(query, liquidId).Scan(&txId)
// 	if err != nil {
// 		return "", fmt.Errorf("failed to retrieve user_id: %v", err)
// 	}
// 	return txId, nil
// }

// func GetTxDetailsFromLiquidityTxLiquidId(liquidId uint64) (txType, filAmount, uuid, status, msigId string, err error) {
// 	query := fmt.Sprintf(`
//         SELECT type, fil_amount, uuid, approve_status, msig_id
//         FROM %s.liquidity_tx
//         WHERE liquid_id = ?`, types.DB_NAME)
// 	err = types.DB.QueryRow(query, liquidId).Scan(&txType, &filAmount, &uuid, &status, &msigId)
// 	if err != nil {
// 		return "", "", "", "", "", fmt.Errorf("failed to retrieve tx details: %v", err)
// 	}

// 	return txType, filAmount, uuid, status, msigId, nil
// }
