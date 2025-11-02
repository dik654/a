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
)

func main() {
	fmt.Println("=== 간단한 테스트 작업 생성 도구 ===")

	// 1. 환경 설정 로드
	fmt.Println("1. 환경 설정 로드...")
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("설정 로드 실패: %v", err)
	}

	// 2. 로거 초기화
	fmt.Println("2. 로거 초기화...")
	logger, err := logger.NewLogger(cfg.Logging)
	if err != nil {
		log.Fatalf("로거 초기화 실패: %v", err)
	}

	// 3. 데이터베이스 연결
	fmt.Println("3. 데이터베이스 연결...")
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatalf("데이터베이스 연결 실패: %v", err)
	}

	// 4. TaskRepository 생성
	fmt.Println("4. TaskRepository 생성...")
	taskRepo := repository.NewTaskRepository(db, logger)

	// 5. 간단한 테스트 작업 생성
	fmt.Println("5. 간단한 테스트 작업 생성...")
	ctx := context.Background()

	task := &repository.Task{
		TxUUID:      fmt.Sprintf("simple-test-task-%d", time.Now().Unix()),
		TxType:      repository.TaskTypeUserPoolDeposit,
		TxMessage:   stringPtr("간단한 테스트 작업"),
		TaskStatus:  repository.TaskStatusPending,
		TxVariables: `{"test": true}`,
		TaskPayload: stringPtr(`{"type": "user_pool_deposit", "network": "ETH"}`),
		TxCurrency:  "ETH",
		TxFrom:      stringPtr("0x1234567890123456789012345678901234567890"),
		TxNetwork:   "ETH",
		ToAddress:   "0x9876543210987654321098765432109876543210",
		Amount:      "1000000000000000000", // 1 ETH in wei
		MaxRetries:  3,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 호환성 필드 설정
	task.UUID = task.TxUUID
	task.Network = task.TxNetwork
	task.FromAddress = *task.TxFrom

	// 작업 삽입 (간단한 필드만 사용)
	query := `
		INSERT INTO syncer_task (
			tx_uuid, tx_type, tx_message, task_status, tx_variables, 
			task_payload, tx_currency, tx_from, tx_network, 
			to_address, amount, max_retries, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = db.ExecContext(ctx, query,
		task.TxUUID,
		int(task.TxType),
		task.TxMessage,
		int(task.TaskStatus),
		task.TxVariables,
		task.TaskPayload,
		task.TxCurrency,
		task.TxFrom,
		task.TxNetwork,
		task.ToAddress,
		task.Amount,
		task.MaxRetries,
		task.CreatedAt,
		task.UpdatedAt,
	)

	if err != nil {
		logger.Error("작업 삽입 실패", err, map[string]interface{}{
			"tx_network": task.TxNetwork,
			"tx_type":    task.TxType.String(),
			"tx_uuid":    task.TxUUID,
		})
		log.Fatalf("작업 생성 실패: %v", err)
	}

	logger.Info("작업 삽입 완료", map[string]interface{}{
		"tx_network": task.TxNetwork,
		"tx_type":    task.TxType.String(),
		"tx_uuid":    task.TxUUID,
	})

	fmt.Println("\n=== 간단한 테스트 작업 생성 완료! ===")
	fmt.Printf("작업 UUID: %s\n", task.TxUUID)
	fmt.Printf("상태: Pending (0)\n")
	fmt.Printf("네트워크: %s\n", task.TxNetwork)
	fmt.Printf("금액: %s wei\n", task.Amount)
	fmt.Printf("생성 시간: %s\n", task.CreatedAt.Format("2006-01-02 15:04:05"))

	fmt.Println("\n이제 서버를 실행하여 전체 워크플로우를 확인하세요!")
	fmt.Println("예상 흐름: Pending → Processing → Watching → Done")
}

func stringPtr(s string) *string {
	return &s
}
