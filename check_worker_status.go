package main

import (
	"context"
	"fmt"
	"log"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("=== 워커 상태 및 작업 현황 확인 도구 ===")
	fmt.Println("")

	// 1. .env 파일 로드
	fmt.Println("1. 환경 설정 로드...")
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("환경 설정 로드 실패: %v", err)
	}

	// 2. 설정 로드
	fmt.Println("2. 설정 로드...")
	loader := config.NewLoader()
	cfg, err := loader.Load()
	if err != nil {
		log.Fatalf("설정 로드 실패: %v", err)
	}

	// 3. 로거 초기화
	fmt.Println("3. 로거 초기화...")
	systemLogger, err := logger.NewLogrusLogger(&cfg.Logging)
	if err != nil {
		log.Fatalf("로거 초기화 실패: %v", err)
	}

	// 4. 데이터베이스 연결
	fmt.Println("4. 데이터베이스 연결...")
	db, err := database.NewConnection(&cfg.Database, systemLogger, systemLogger)
	if err != nil {
		log.Fatalf("데이터베이스 연결 실패: %v", err)
	}
	defer db.Close()

	// 5. TaskRepository 생성
	fmt.Println("5. TaskRepository 생성...")
	taskRepo, err := repository.NewTaskRepository(db, systemLogger)
	if err != nil {
		log.Fatalf("TaskRepository 생성 실패: %v", err)
	}

	ctx := context.Background()

	// 6. 작업 현황 조회
	fmt.Println("6. 작업 현황 조회...")
	fmt.Println("")

	// 전체 작업 수 조회
	allTasks, err := taskRepo.GetByFilter(ctx, &repository.TaskFilter{})
	if err != nil {
		log.Fatalf("전체 작업 조회 실패: %v", err)
	}

	// 상태별 작업 수 계산
	statusCount := make(map[repository.TaskStatus]int)
	for _, task := range allTasks {
		statusCount[task.TaskStatus]++
	}

	fmt.Println("=== 작업 현황 ===")
	fmt.Printf("전체 작업 수: %d\n", len(allTasks))
	fmt.Printf("대기 중 (PENDING): %d\n", statusCount[repository.TaskStatusPending])
	fmt.Printf("처리 중 (PROCESSING): %d\n", statusCount[repository.TaskStatusProcessing])
	fmt.Printf("감시 중 (WATCHING): %d\n", statusCount[repository.TaskStatusWatching])
	fmt.Printf("완료 (DONE): %d\n", statusCount[repository.TaskStatusDone])
	fmt.Printf("실패 (FAILED): %d\n", statusCount[repository.TaskStatusFailed])
	fmt.Println("")

	// 최근 작업들 조회
	fmt.Println("=== 최근 작업 목록 (최대 10개) ===")
	recentTasks := allTasks
	if len(recentTasks) > 10 {
		recentTasks = recentTasks[len(recentTasks)-10:]
	}

	for _, task := range recentTasks {
		statusText := getStatusText(task.TaskStatus)
		confirmBlock := "N/A"
		if task.ConfirmationBlock != nil {
			confirmBlock = fmt.Sprintf("%d", *task.ConfirmationBlock)
		}
		fmt.Printf("ID: %d | UUID: %s | 상태: %s | 타입: %s | 네트워크: %s | 확정블록: %s\n",
			task.ID, task.TxUUID, statusText, task.TxType.String(), task.TxNetwork, confirmBlock)
	}
	fmt.Println("")

	// 7. 대기 중인 작업 조회
	fmt.Println("=== 대기 중인 작업 목록 ===")
	pendingTasks, err := taskRepo.GetPendingTasks(ctx, 5)
	if err != nil {
		log.Fatalf("대기 중인 작업 조회 실패: %v", err)
	}

	if len(pendingTasks) == 0 {
		fmt.Println("대기 중인 작업이 없습니다.")
	} else {
		for _, task := range pendingTasks {
			fmt.Printf("ID: %d | UUID: %s | 타입: %s | 네트워크: %s | From: %s | To: %s | 금액: %s\n",
				task.ID, task.TxUUID, task.TxType.String(), task.TxNetwork, *task.TxFrom, task.ToAddress, task.Amount)
		}
	}
	fmt.Println("")

	// 8. 데이터베이스 연결 풀 상태
	fmt.Println("=== 데이터베이스 연결 풀 상태 ===")
	stats := db.Stats()
	fmt.Printf("활성 연결: %d\n", stats.InUse)
	fmt.Printf("유휴 연결: %d\n", stats.Idle)
	fmt.Printf("대기 중인 연결: %d\n", stats.WaitCount)
	fmt.Printf("연결 대기 시간: %v\n", stats.WaitDuration)
	fmt.Println("")

	fmt.Println("=== 모니터링 명령어 ===")
	fmt.Println("실시간 모니터링:")
	fmt.Println("  go run monitor_worker.go")
	fmt.Println("")
	fmt.Println("특정 작업 모니터링:")
	fmt.Println("  tail -f logs/system-2025-10-29.log | grep 'task_id\":[작업ID]'")
	fmt.Println("")
	fmt.Println("새 작업 삽입:")
	fmt.Println("  go run insert_test_task.go")
}

func getStatusText(status repository.TaskStatus) string {
	switch status {
	case repository.TaskStatusPending:
		return "대기 중"
	case repository.TaskStatusProcessing:
		return "처리 중"
	case repository.TaskStatusWatching:
		return "감시 중"
	case repository.TaskStatusDone:
		return "완료"
	case repository.TaskStatusFailed:
		return "실패"
	default:
		return "알 수 없음"
	}
}
