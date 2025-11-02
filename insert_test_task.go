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
	fmt.Println("=== 테스트 작업 삽입 도구 ===")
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
	fmt.Println("6. 테스트 작업 생성...")

	// 사용자 입력 받기
	var taskType, network, fromAddress, toAddress, amount string

	fmt.Print("작업 타입 (user_pool_deposit, lp_approve, lp_deposit): ")
	fmt.Scanln(&taskType)
	if taskType == "" {
		taskType = "user_pool_deposit"
	}

	fmt.Print("네트워크 (ETH, FIL): ")
	fmt.Scanln(&network)
	if network == "" {
		network = "ETH"
	}

	fmt.Print("From 주소: ")
	fmt.Scanln(&fromAddress)
	if fromAddress == "" {
		fromAddress = "0x1234567890123456789012345678901234567890"
	}

	fmt.Print("To 주소: ")
	fmt.Scanln(&toAddress)
	if toAddress == "" {
		toAddress = "0x9876543210987654321098765432109876543210"
	}

	fmt.Print("금액 (wei 단위): ")
	fmt.Scanln(&amount)
	if amount == "" {
		amount = "1000000000000000000" // 1 ETH
	}

	// TaskType 변환
	var txType repository.TaskType
	switch taskType {
	case "user_pool_deposit":
		txType = repository.TaskTypeUserPoolDeposit
	case "lp_approve":
		txType = repository.TaskTypeLpApprove
	case "lp_deposit":
		txType = repository.TaskTypeLpDeposit
	default:
		txType = repository.TaskTypeUserPoolDeposit
	}

	// 테스트 작업 생성
	txMessage := fmt.Sprintf("테스트 작업 - %s", taskType)
	taskPayload := fmt.Sprintf(`{"type": "%s", "network": "%s"}`, taskType, network)

	testTask := &repository.Task{
		TxUUID:      fmt.Sprintf("test-task-%d", time.Now().Unix()),
		TxType:      txType,
		TxMessage:   &txMessage,
		TaskStatus:  repository.TaskStatusPending,
		TxVariables: `{"test": true}`,
		TaskPayload: &taskPayload,
		TxCurrency:  "ETH",
		TxFrom:      &fromAddress,
		TxNetwork:   network,
		MaxRetries:  3,
		ToAddress:   toAddress,
		Amount:      amount,
		RetryCount:  0,
	}

	// 7. 작업 삽입
	fmt.Println("7. 작업 삽입...")
	ctx := context.Background()
	err = taskRepo.Insert(ctx, testTask)
	if err != nil {
		log.Fatalf("작업 삽입 실패: %v", err)
	}

	fmt.Println("")
	fmt.Println("=== 작업 삽입 완료! ===")
	fmt.Printf("작업 ID: %d\n", testTask.ID)
	fmt.Printf("작업 UUID: %s\n", testTask.TxUUID)
	fmt.Printf("작업 타입: %s\n", taskType)
	fmt.Printf("네트워크: %s\n", network)
	fmt.Printf("From: %s\n", fromAddress)
	fmt.Printf("To: %s\n", toAddress)
	fmt.Printf("금액: %s wei\n", amount)
	fmt.Println("")
	fmt.Println("이제 서버 로그를 확인하여 워커가 이 작업을 처리하는 과정을 관찰하세요!")
	fmt.Println("모니터링 명령어:")
	fmt.Println("  tail -f logs/system-2025-10-29.log | grep -E '(작업|워커|트랜잭션|Executor|Finalizer|BlockListener)'")
	fmt.Println("")
	fmt.Println("또는 특정 작업 ID로 필터링:")
	fmt.Printf("  tail -f logs/system-2025-10-29.log | grep 'task_id\":%d'\n", testTask.ID)
}
