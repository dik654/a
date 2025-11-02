// internal/queue/models/task_status.go
package models

const (
	// 실패(-1) → syncer_failed_task 백업
	StatusFailed int = -1

	// 새로 들어온 작업
	StatusReady int = 0

	// 브로드캐스트 성공(=tx_message 보유)
	StatusPending int = 1

	// 포함 블록 계산 완료, 컨펌 블록 대기
	StatusWaitConfirm int = 2

	// 블록 리스너(또는 폴링) 등록 완료
	StatusWatching int = 3

	// 최종 DB 반영 완료(멱등)
	StatusDone int = 4
)
