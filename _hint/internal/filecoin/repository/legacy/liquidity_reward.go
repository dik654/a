package repository

// import (
// 	"database/sql"
// 	"fmt"
// 	"strings"
// 	"time"

// 	"fm-go-rpc/internal/filecoin/models"
// 	"fm-go-rpc/types"
// )

// func UpdateLqRewardDetails(dbTx *sql.Tx, lqReward *models.LqReward) error {
// 	// 업데이트할 필드를 동적으로 준비
// 	fields := []string{}
// 	params := []interface{}{}

// 	// 동적으로 필드를 추가
// 	if lqReward.RewardAmount != nil {
// 		fields = append(fields, "reward_amount = ?")
// 		params = append(params, lqReward.RewardAmount)
// 	}

// 	if lqReward.Memo != nil {
// 		fields = append(fields, "memo = ?")
// 		params = append(params, lqReward.Memo)
// 	}

// 	if lqReward.WalletID != nil {
// 		fields = append(fields, "wallet_id = ?")
// 		params = append(params, lqReward.WalletID)
// 	}

// 	// reg_date를 현재 시간으로 설정
// 	fields = append(fields, "reg_date = ?")
// 	params = append(params, time.Now().Format("2006-01-02 15:04:05"))

// 	// 업데이트할 필드가 없는 경우 에러 반환
// 	if len(fields) == 0 {
// 		return fmt.Errorf("no fields to update")
// 	}

// 	// SQL 쿼리 생성 (lq_reward_id로 WHERE 조건 설정)
// 	query := fmt.Sprintf("UPDATE %s.liquidity_reward SET %s WHERE lq_reward_id = ?", types.DB_NAME, strings.Join(fields, ", "))
// 	params = append(params, lqReward.LqRewardID)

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
