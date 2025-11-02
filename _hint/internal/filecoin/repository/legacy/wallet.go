package repository

// import (
// 	"fmt"
// 	"strings"
// 	"time"

// 	"fm-go-rpc/internal/filecoin/models"
// 	"fm-go-rpc/types"
// )

// func UpdateWalletDetails(wallet *models.Wallet) error {
// 	// 업데이트할 필드를 동적으로 준비
// 	fields := []string{}
// 	params := []interface{}{}

// 	// 동적으로 필드를 추가
// 	if wallet.Status != nil {
// 		fields = append(fields, "status = ?")
// 		params = append(params, wallet.Status)
// 	}

// 	fields = append(fields, "reg_date = ?")
// 	params = append(params, time.Now().Format("2006-01-02 15:04:05"))

// 	if wallet.LpKeyID != nil {
// 		fields = append(fields, "lp_key_id = ?")
// 		params = append(params, wallet.LpKeyID)
// 	}

// 	if wallet.LpF1Address != nil {
// 		fields = append(fields, "lp_f1_address = ?")
// 		params = append(params, wallet.LpF1Address)
// 	}

// 	if wallet.BpKeyID != nil {
// 		fields = append(fields, "bp_key_id = ?")
// 		params = append(params, wallet.BpKeyID)
// 	}

// 	if wallet.BpF1Address != nil {
// 		fields = append(fields, "bp_f1_address = ?")
// 		params = append(params, wallet.BpF1Address)
// 	}

// 	// 업데이트할 필드가 없는 경우 에러 반환
// 	if len(fields) == 0 {
// 		return fmt.Errorf("no fields to update")
// 	}

// 	// SQL 쿼리 생성 (UserID로 WHERE 조건 설정)
// 	query := fmt.Sprintf("UPDATE %s.wallet SET %s WHERE uuid = ?",
// 		types.LEDGER_DB_NAME, strings.Join(fields, ", "))
// 	params = append(params, wallet.Uuid)

// 	// 준비된 문으로 쿼리 실행
// 	stmt, err := types.DB.Prepare(query)
// 	if err != nil {
// 		return fmt.Errorf("prepare query error: %v", err)
// 	}
// 	defer stmt.Close()

// 	// 안전하게 실행
// 	_, err = stmt.Exec(params...)
// 	if err != nil {
// 		return fmt.Errorf("exec update error: %v", err)
// 	}

// 	return nil
// }
