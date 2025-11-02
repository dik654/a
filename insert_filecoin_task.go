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
	fmt.Println("=== Filecoin 테스트 작업 삽입 ===")

	// 1. .env 파일 로드
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("환경 설정 로드 실패: %v", err)
	}

	// 2. 설정 로드
	loader := config.NewLoader()
	cfg, err := loader.Load()
	if err != nil {
		log.Fatalf("설정 로드 실패: %v", err)
	}

	// 3. 로거 초기화
	systemLogger, err := logger.NewLogrusLogger(&cfg.Logging)
	if err != nil {
		log.Fatalf("로거 초기화 실패: %v", err)
	}

	// 4. 데이터베이스 연결
	db, err := database.NewConnection(&cfg.Database, systemLogger, systemLogger)
	if err != nil {
		log.Fatalf("데이터베이스 연결 실패: %v", err)
	}
	defer db.Close()

	// 5. TaskRepository 생성
	taskRepo, err := repository.NewTaskRepository(db, systemLogger)
	if err != nil {
		log.Fatalf("TaskRepository 생성 실패: %v", err)
	}

	// 6. Filecoin 테스트 작업 생성
	txMessage := "Filecoin 실제 트랜잭션 테스트 (100 attoFIL)"
	taskPayload := `{"type": "user_pool_deposit", "network": "FIL"}`
	fromAddr := "f1wqh55eg767d6ap5hgyupttgblbs36ezpitiqyci" // MAIN_AWS_FIL_ADDRESS

	testTask := &repository.Task{
		TxType:      repository.TaskTypeUserPoolDeposit,
		TxMessage:   &txMessage,
		TaskStatus:  repository.TaskStatusPending,
		TxVariables: "{}",
		TaskPayload: &taskPayload,
		TxCurrency:  "FIL",
		TxFrom:      &fromAddr, // DB에 저장되는 필드
		TxNetwork:   "FIL",
		ToAddress:   "f1ovtqshwt7gahmsg7kxn4ztd6o5463e2fks5lyuq", // SUB_AWS_FIL_ADDRESS
		Amount:      "100000000000000000",                        // 0.1 FIL
		MaxRetries:  3,
		RetryCount:  0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 작업 삽입
	ctx := context.Background()
	err = taskRepo.Insert(ctx, testTask)
	if err != nil {
		log.Fatalf("작업 삽입 실패: %v", err)
	}

	fmt.Printf("\n=== 작업 삽입 성공 ===\n")
	fmt.Printf("Task ID: %d\n", testTask.ID)
	fmt.Printf("네트워크: %s\n", testTask.TxNetwork)
	fmt.Printf("From: %s\n", *testTask.TxFrom)
	fmt.Printf("To: %s\n", testTask.ToAddress)
	fmt.Printf("금액: %s attoFIL (0.1 FIL)\n", testTask.Amount)
	fmt.Printf("상태: %s\n", testTask.TaskStatus.String())
	fmt.Printf("\n작업이 자동으로 처리됩니다...\n")
}
