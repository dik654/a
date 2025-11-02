package cronjob

import (
	"fm-go-rpc/types"
)

func CronUpdateDepositLockedFil() {
	// 매일 00시 00분에 실행되도록 설정 (cron 표현식 사용)
	// err := types.Cron.AddFunc("0 0 * * 5", func() {
	// 	query.UpdateDepositLockedFil()
	// })
	_, err := types.Cron.AddFunc("0 0 0 * *", func() {
		// repository.UpdateDepositLockedFil()
	})
	if err != nil {
		types.JsonLog.Errorf("Cron job 등록 실패: %v", err)
		return
	}
}
