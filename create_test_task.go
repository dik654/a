package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("=== 전체 워크플로우 테스트 작업 생성 도구 ===")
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

	// 6. 테스트 작업 생성
	fmt.Println("6. 전체 워크플로우 테스트 작업 생성...")

	// 새로운 테스트 작업 생성
	taskUUID := fmt.Sprintf("workflow-test-task-%d", time.Now().Unix())

	task := &repository.Task{
		TxUUID:      taskUUID,
		TxType:      repository.TaskTypeUserPoolDeposit,
		TxMessage:   stringPtr("테스트 작업 - 전체 워크플로우 확인"),
		TaskStatus:  repository.TaskStatusPending,
		TxVariables: `{"test": true, "description": "전체 워크플로우 테스트 - Pending → Processing → Watching → Done"}`,
		TaskPayload: stringPtr(`{"type": "user_pool_deposit", "network": "ETH"}`),
		TxCurrency:  "ETH",
		TxFrom:      stringPtr("0x1234567890123456789012345678901234567890"),
		TxNetwork:   "ETH",
		ToAddress:   "0x9876543210987654321098765432109876543210",
		Amount:      "1000000000000000000", // 1 ETH in wei
		MaxRetries:  3,
	}

	// 작업 삽입
	ctx := context.Background()
	err = taskRepo.Insert(ctx, task)
	if err != nil {
		log.Fatalf("작업 생성 실패: %v", err)
	}

	fmt.Printf("\n=== 새로운 테스트 작업 생성 완료! ===\n")
	fmt.Printf("작업 ID: %d\n", task.ID)
	fmt.Printf("작업 UUID: %s\n", task.TxUUID)
	fmt.Printf("상태: Pending (0)\n")
	fmt.Printf("네트워크: %s\n", task.TxNetwork)
	fmt.Printf("금액: %s wei\n", task.Amount)
	fmt.Printf("생성 시간: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("\n이제 서버를 실행하여 전체 워크플로우를 확인하세요!\n")
	fmt.Printf("예상 흐름: Pending → Processing → Watching → Done\n")
}

// stringPtr은 문자열 포인터를 생성하는 헬퍼 함수입니다.
func stringPtr(s string) *string {
	return &s
}
