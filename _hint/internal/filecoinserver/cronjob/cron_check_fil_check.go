package cronjob

import (
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query"
	"github.com/KimDaeikk/fm-go-rpc/types"
)

func CronCheckBorrowerInterest() {
	// 매주 금요일 00시 00분
	err := types.Cron.AddFunc("0 0 * * 5", func() {
		query.CheckBorrowerPayInterest()
	})
	if err != nil {
		types.JsonLog.Errorf("cron job 등록 실패: %v", err)
		return
	}
}
