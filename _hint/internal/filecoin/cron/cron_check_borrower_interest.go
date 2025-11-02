package cronjob

import (
	"fm-go-rpc/types"
)

func CronCheckBorrowerInterest() {
	// 매주 금요일 00시 00분
	_, err := types.Cron.AddFunc("0 0 * * 5", func() {
		// repository.CheckBorrowerPayInterest()
	})
	if err != nil {
		types.JsonLog.Errorf("cron job 등록 실패: %v", err)
		return
	}
}
