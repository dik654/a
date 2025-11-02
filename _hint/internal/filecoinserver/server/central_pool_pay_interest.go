package server

import (
	"context"
	"fmt"
	"time"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query/models"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/view"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/shopspring/decimal"
)

func (s *FilecoinServer) CentralPoolPayInterest(ctx context.Context, req *fmpb.CentralPoolPayInterestRequest) (*fmpb.CentralPoolPayInterestResponse, error) {
	// req.Amount를 decimal 형식으로 변환하여 사용
	amount := view.RemoveDotFromNumberString(req.Amount)
	amountDecimal, err := decimal.NewFromString(req.Amount)
	if err != nil {
		types.JsonLog.Errorf("failed to parse request amount: %v", err)
		return &fmpb.CentralPoolPayInterestResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("failed to parse request amount: %v", err)
	}

	// message 생성
	msg, msgCID, err := message.CentralPoolPayInterestMessage(amount)
	if err != nil {
		types.JsonLog.Errorf("error to make message: %v", err)
		return &fmpb.CentralPoolPayInterestResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to make message: %v", err)
	}

	// TODO message에서 sendValueDB 가져와야함

	signedMessage, err := kms.SignMessage(0, types.MIDDLE_AWS_KEY_ID, msg, msgCID)
	if err != nil {
		types.JsonLog.Errorf("error to sign message: %v", err)
		return &fmpb.CentralPoolPayInterestResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to sign message: %v", err)
	}

	txCID, err := message.MpoolPush(signedMessage)
	if err != nil {
		types.JsonLog.Errorf("error to mpool push: %v", err)
		return &fmpb.CentralPoolPayInterestResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to mpool push: %v", err)
	}

	go func() {
		types.JsonLog.Printf("StateWaitMsg 시작: %s", txCID)
		receipt, err := view.CheckMessageStatus(txCID)
		if err != nil {
			types.JsonLog.Printf("메시지 상태 확인 오류: %v\n", err)
			return
		}
		types.JsonLog.Printf("StateWaitMsg 종료: %s", txCID)

		if receipt.ExitCode == 0 {
			ethReturnBytes, err := view.LotusDecodingCbor(receipt.Return)
			if err != nil {
				types.JsonLog.Errorf("failed to decoding cbor: %v", err)
				return
			}
			filAmount, err := view.AbiDecodingPoolPayInterest(ethReturnBytes)
			if err != nil {
				types.JsonLog.Errorf("failed to decoding abi: %v", err)
				return
			}

			filAmountDB := view.InsertDecimalPoint(filAmount.String())
			if err != nil {
				types.JsonLog.Errorf("failed to parse liquid id string to int64: %v", err)
				return
			}
			// 트랜잭션 시작
			tx, err := types.DB.Begin()
			if err != nil {
				types.JsonLog.Errorf("failed to begin transaction: %v", err)
				return
			}
			defer func() {
				if err != nil {
					tx.Rollback()
				} else {
					tx.Commit()
				}
			}()

			err = query.UpdateTotalLiquidityInfo(tx, &models.TotalLiquidityInfo{}, filAmountDB, "0", "0", "0", "0")
			if err != nil {
				types.JsonLog.Errorf("failed to update total liquidity info total hot: %v", err)
				return
			}

			// 1. total_liquidity_info 테이블에서 현재 잔액 조회 및 계산
			var currentBalanceStr string
			err = tx.QueryRow(`
		SELECT company_middle_wallet_balance 
		FROM total_liquidity_info
		LIMIT 1
	`).Scan(&currentBalanceStr)
			if err != nil {
				types.JsonLog.Errorf("failed to retrieve company_middle_wallet_balance: %v", err)
				return
			}

			currentBalance, _ := decimal.NewFromString(currentBalanceStr)
			newBalance := currentBalance.Sub(amountDecimal)

			// 잔액 업데이트
			_, err = tx.Exec(`
		UPDATE total_liquidity_info
		SET company_middle_wallet_balance = ?
	`, newBalance)
			if err != nil {
				types.JsonLog.Errorf("failed to update company_middle_wallet_balance in total_liquidity_info: %v", err)
				return
			}

			// 2. 업데이트할 user_id와 wallet_id 목록 조회 (FOR UPDATE)
			var userIDs []int
			rows, err := tx.Query(`
		SELECT li.user_id 
		FROM Liquidity_info li
		WHERE li.lp_user_total_zfil > 0
		FOR UPDATE
	`)
			if err != nil {
				types.JsonLog.Errorf("failed to query Liquidity_info: %v", err)
				return
			}
			defer rows.Close()

			for rows.Next() {
				var userID int
				if err := rows.Scan(&userID); err != nil {
					types.JsonLog.Errorf("failed to scan user_id: %v", err)
					return
				}
				userIDs = append(userIDs, userID)
			}

			// 3. 각 user_id에 대해 데이터를 조회하고 업데이트
			for _, userID := range userIDs {
				var walletID int
				var enableFilStr, lockedFilStr, lpUserTotalRewardsStr, f1Address string

				// 필요한 필드 조회
				err = tx.QueryRow(`
			SELECT li.wallet_id, li.enable_fil, li.locked_fil, li.lp_user_total_rewards, w.lp_f1_address
			FROM Liquidity_info li
			JOIN wallet w ON li.wallet_id = w.wallet_id
			WHERE li.user_id = ?
		`, userID).Scan(&walletID, &enableFilStr, &lockedFilStr, &lpUserTotalRewardsStr, &f1Address)
				if err != nil {
					types.JsonLog.Errorf("failed to scan Liquidity_info for user_id %d: %v", userID, err)
					continue
				}

				enableFil, _ := decimal.NewFromString(enableFilStr)
				lockedFil, _ := decimal.NewFromString(lockedFilStr)

				// f1 주소에서 인출 가능한 최대 금액 조회
				maxWithdrawAmountStr, err := view.UserPoolMaxWithdraw(f1Address)
				if err != nil {
					types.JsonLog.Errorf("failed to get max withdraw amount for %s: %v", f1Address, err)
					continue
				}

				maxWithdrawAmount, _ := decimal.NewFromString(view.InsertDecimalPoint(maxWithdrawAmountStr))

				// 보상 금액 계산
				rewardAmount := maxWithdrawAmount.Sub(enableFil.Add(lockedFil))
				if rewardAmount.IsNegative() {
					rewardAmount = decimal.Zero // 보상 금액이 음수일 경우 0으로 설정
				}

				// Liquidity_reward 테이블에 데이터 삽입
				_, err = tx.Exec(`
			INSERT INTO Liquidity_reward (user_id, wallet_id, reward_amount, reg_date)
			VALUES (?, ?, ?, ?)
		`, userID, walletID, rewardAmount, time.Now().Format("2006-01-02 15:04:05"))
				if err != nil {
					types.JsonLog.Errorf("failed to insert into Liquidity_reward for user_id %d: %v", userID, err)
					continue
				}

				// Liquidity_info 테이블 업데이트
				_, err = tx.Exec(`
			UPDATE Liquidity_info
			SET liquidity_amount = liquidity_amount + ?, enable_fil = enable_fil + ?, lp_user_total_rewards = lp_user_total_rewards + ?
			WHERE user_id = ?
		`, rewardAmount, rewardAmount, rewardAmount, userID)
				if err != nil {
					types.JsonLog.Errorf("failed to update Liquidity_info for user_id %d: %v", userID, err)
					continue
				}
			}
		}
	}()

	return &fmpb.CentralPoolPayInterestResponse{
		Success: true,
		Cid:     "txCID",
	}, nil
}
