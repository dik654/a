package repository

// import (
// 	"database/sql"
// 	"fmt"
// 	"strings"
// 	"time"

// 	"fm-go-rpc/internal/filecoin/models"
// 	"fm-go-rpc/types"
// )

// func UpdateBorrowTxDetails(dbTx *sql.Tx, borrow *models.BorrowTx) error {
// 	// 업데이트할 필드를 동적으로 준비
// 	fields := []string{}
// 	params := []interface{}{}

// 	// 동적으로 필드를 추가
// 	if borrow.BorrowAmount != nil {
// 		fields = append(fields, "borrow_amount = ?")
// 		params = append(params, borrow.BorrowAmount)
// 	}

// 	if borrow.BorrowStatus != nil {
// 		fields = append(fields, "borrow_status = ?")
// 		params = append(params, borrow.BorrowStatus)
// 	}

// 	if borrow.Type != nil {
// 		fields = append(fields, "type = ?")
// 		params = append(params, borrow.Type)
// 	}

// 	// reg_date를 현재 시간으로 설정
// 	fields = append(fields, "reg_date = ?")
// 	params = append(params, time.Now().Format("2006-01-02 15:04:05"))

// 	if borrow.TxMessage != nil {
// 		fields = append(fields, "tx_message = ?")
// 		params = append(params, borrow.TxMessage)
// 	}

// 	if borrow.ApproveStatus != nil {
// 		fields = append(fields, "approve_status = ?")
// 		params = append(params, borrow.ApproveStatus)
// 	}

// 	if borrow.OutsideAddress != nil {
// 		fields = append(fields, "outside_address = ?")
// 		params = append(params, borrow.OutsideAddress)
// 	}

// 	if borrow.MSigID != nil {
// 		fields = append(fields, "msig_id = ?")
// 		params = append(params, borrow.MSigID)
// 	}

// 	if borrow.Memo != nil {
// 		fields = append(fields, "memo = ?")
// 		params = append(params, borrow.Memo)
// 	}

// 	// 업데이트할 필드가 없는 경우 에러 반환
// 	if len(fields) == 0 {
// 		return fmt.Errorf("no fields to update")
// 	}

// 	// SQL 쿼리 생성 (borrow_id로 WHERE 조건 설정)
// 	query := fmt.Sprintf("UPDATE %s.borrow_tx SET %s WHERE borrow_id = ?", types.DB_NAME, strings.Join(fields, ", "))
// 	params = append(params, borrow.BorrowID)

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

// func GetTxDetailsFromBorrowTxBorrowId(borrowId uint64) (txType, filAmount, uuid, approveStatus, msigId string, err error) {
// 	query := fmt.Sprintf(`
//         SELECT borrow_amount, uuid, approve_status, type, msig_id
//         FROM %s.borrow_tx
//         WHERE borrow_id = ?`, types.DB_NAME)
// 	err = types.DB.QueryRow(query, borrowId).Scan(&filAmount, &uuid, &approveStatus, &txType, &msigId)
// 	if err != nil {
// 		return "", "", "", "", "", fmt.Errorf("failed to retrieve borrow details: %v", err)
// 	}
// 	return txType, filAmount, uuid, approveStatus, msigId, nil
// }

// func GetBpF1AddressFromBorrowTxBorrowId(borrowId uint64) (bpF1Address string, err error) {
// 	query := fmt.Sprintf(`
// 		SELECT w.bp_f1_address
//         FROM %s.borrow_tx b
//         JOIN %s.wallet w ON b.wallet_id = w.wallet_id
//         WHERE b.borrow_id = ?
// 	`, types.DB_NAME, types.LEDGER_DB_NAME)
// 	err = types.DB.QueryRow(query, borrowId).Scan(&bpF1Address)
// 	if err != nil {
// 		return "", fmt.Errorf("failed to retrieve bp_f1_address: %v", err)
// 	}
// 	return bpF1Address, nil
// }
