package repository

// import (
// 	"fmt"

// 	"fm-go-rpc/types"
// )

// func InsertSignUp(userUuid string) error {
// 	var err error
// 	// 트랜잭션 시작
// 	dbTx, err := types.DB.Begin()
// 	if err != nil {
// 		return fmt.Errorf("failed to begin transaction: %v", err)
// 	}
// 	defer func() {
// 		if err != nil {
// 			dbTx.Rollback()
// 		} else {
// 			err = dbTx.Commit()
// 		}
// 	}()

// 	// INSERT wallet
// 	walletInsertQuery := fmt.Sprintf(`
// 		INSERT INTO %s.wallet (uuid)
// 		VALUES (?)`, types.LEDGER_DB_NAME)
// 	result, err := dbTx.Exec(walletInsertQuery, userUuid)
// 	if err != nil {
// 		return fmt.Errorf("wallet INSERT 실패: %v", err)
// 	}

// 	// 생성된 wallet_id 가져오기
// 	walletID, err := result.LastInsertId()
// 	if err != nil {
// 		return fmt.Errorf("wallet_id 가져오기 실패: %v", err)
// 	}

// 	// INSERT borrow_info
// 	borrowInfoInsertQuery := fmt.Sprintf(`
// 		INSERT INTO %s.borrow_info (uuid, wallet_id)
// 		VALUES (?, ?)`, types.LEDGER_DB_NAME)
// 	_, err = dbTx.Exec(borrowInfoInsertQuery, userUuid, walletID)
// 	if err != nil {
// 		return fmt.Errorf("borrow_info INSERT 실패: %v", err)
// 	}

// 	// INSERT liquidity_info
// 	liquidityInfoInsertQuery := fmt.Sprintf(`
// 		INSERT INTO %s.liquidity_info (uuid, wallet_id)
// 		VALUES (?, ?)`, types.LEDGER_DB_NAME)
// 	_, err = dbTx.Exec(liquidityInfoInsertQuery, userUuid, walletID)
// 	if err != nil {
// 		return fmt.Errorf("liquidity_info INSERT 실패: %v", err)
// 	}

// 	// 성공적으로 완료
// 	return nil
// }
