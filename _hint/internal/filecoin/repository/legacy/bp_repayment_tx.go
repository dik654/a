package repository

// import (
// 	"database/sql"
// 	"fmt"
// 	"strings"
// 	"time"

// 	"fm-go-rpc/internal/filecoin/models"
// 	"fm-go-rpc/types"
// )

// func UpdateRepaymentTxDetails(dbTx *sql.Tx, repaymentTx *models.RepaymentTx) error {
// 	// 업데이트할 필드를 동적으로 준비
// 	fields := []string{}
// 	params := []interface{}{}

// 	// 동적으로 필드를 추가
// 	if repaymentTx.RepaymentAmount != nil {
// 		fields = append(fields, "repayment_amount = ?")
// 		params = append(params, repaymentTx.RepaymentAmount)
// 	}

// 	if repaymentTx.Memo != nil {
// 		fields = append(fields, "memo = ?")
// 		params = append(params, repaymentTx.Memo)
// 	}

// 	if repaymentTx.TxMessage != nil {
// 		fields = append(fields, "tx_message = ?")
// 		params = append(params, repaymentTx.TxMessage)
// 	}

// 	if repaymentTx.RepaymentStatus != nil {
// 		fields = append(fields, "repayment_status = ?")
// 		params = append(params, repaymentTx.RepaymentStatus)
// 	}

// 	if repaymentTx.RepaymentType != nil {
// 		fields = append(fields, "repayment_type = ?")
// 		params = append(params, repaymentTx.RepaymentType)
// 	}

// 	if repaymentTx.OutsideAddress != nil {
// 		fields = append(fields, "outside_address = ?")
// 		params = append(params, repaymentTx.OutsideAddress)
// 	}

// 	// reg_date를 현재 시간으로 설정
// 	fields = append(fields, "reg_date = ?")
// 	params = append(params, time.Now().Format("2006-01-02 15:04:05"))

// 	// 업데이트할 필드가 없는 경우 에러 반환
// 	if len(fields) == 0 {
// 		return fmt.Errorf("no fields to update")
// 	}

// 	// SQL 쿼리 생성 (repayment_tx_id로 WHERE 조건 설정)
// 	query := fmt.Sprintf("UPDATE %s.bp_repayment_tx SET %s WHERE repayment_tx_id = ?", types.DB_NAME, strings.Join(fields, ", "))
// 	params = append(params, repaymentTx.RepaymentTxID)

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
