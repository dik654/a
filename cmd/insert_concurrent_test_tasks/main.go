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
	fmt.Println("=== 동시 실행 테스트 작업 삽입 ===")
	fmt.Println("")
	fmt.Println("테스트 시나리오:")
	fmt.Println("1. 주소1 (address1) - ETH 트랜잭션 여러개: 같은 주소 같은 체인 -> 1개씩만 실행되어야 함")
	fmt.Println("2. 주소1 (address1) - FIL 트랜잭션 여러개: 같은 주소 다른 체인 -> 동시에 실행 가능")
	fmt.Println("3. 주소2 (address2) - ETH 트랜잭션 여러개: 다른 주소 -> 동시에 실행 가능")
	fmt.Println("4. 주소2 (address2) - FIL 트랜잭션 여러개: 다른 주소 -> 동시에 실행 가능")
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
	baseTimestamp := time.Now().Unix()

	// 테스트 주소 정의
	// ETH 주소 (0x 형식)
	ethAddress1 := "0x1111111111111111111111111111111111111111"
	ethAddress2 := "0x2222222222222222222222222222222222222222"
	ethToAddress := "0x9876543210987654321098765432109876543210"

	// FIL 주소 (f1 형식)
	filAddress1 := "f1test1111111111111111111111111111111111111"
	filAddress2 := "f1test2222222222222222222222222222222222222"
	filToAddress := "f1test9876543210987654321098765432109876543"

	amount := "1000000000000000000" // 1 ETH/FIL

	var insertedTasks []*repository.Task

	fmt.Println("")
	fmt.Println("=== 작업 삽입 시작 ===")
	fmt.Println("")

	// 시나리오 1: 주소1 - ETH 트랜잭션 5개 (같은 주소 같은 체인 -> 1개씩만 실행되어야 함)
	fmt.Println("시나리오 1: 주소1 - ETH 트랜잭션 5개 삽입 (같은 주소 같은 체인 -> 1개씩만 실행)")
	for i := 1; i <= 5; i++ {
		txMessage := fmt.Sprintf("테스트 작업 - 주소1 ETH #%d (같은 주소 같은 체인)", i)
		taskPayload := fmt.Sprintf(`{"type": "user_pool_deposit", "network": "ETH", "scenario": "same_address_same_chain", "index": %d}`, i)
		txUUID := fmt.Sprintf("test-addr1-eth-%d-%d", baseTimestamp, i)

		task := &repository.Task{
			TxUUID:      txUUID,
			TxType:      repository.TaskTypeUserPoolDeposit,
			TxMessage:   &txMessage,
			TaskStatus:  repository.TaskStatusPending,
			TxVariables: fmt.Sprintf(`{"scenario": "same_address_same_chain", "index": %d}`, i),
			TaskPayload: &taskPayload,
			TxCurrency:  "ETH",
			TxFrom:      &ethAddress1,
			TxNetwork:   "ETH",
			MaxRetries:  3,
			ToAddress:   ethToAddress,
			Amount:      amount,
			RetryCount:  0,
		}

		err = taskRepo.Insert(ctx, task)
		if err != nil {
			log.Fatalf("작업 삽입 실패: %v", err)
		}
		insertedTasks = append(insertedTasks, task)
		fmt.Printf("  [주소1-ETH-%d] 작업 ID: %d, UUID: %s\n", i, task.ID, task.TxUUID)
	}
	fmt.Println("")

	// 시나리오 2: 주소1 - FIL 트랜잭션 5개 (같은 주소 다른 체인 -> 동시에 실행 가능)
	fmt.Println("시나리오 2: 주소1 - FIL 트랜잭션 5개 삽입 (같은 주소 다른 체인 -> 동시에 실행 가능)")
	for i := 1; i <= 5; i++ {
		txMessage := fmt.Sprintf("테스트 작업 - 주소1 FIL #%d (같은 주소 다른 체인)", i)
		taskPayload := fmt.Sprintf(`{"type": "user_pool_deposit", "network": "FIL", "scenario": "same_address_different_chain", "index": %d}`, i)
		txUUID := fmt.Sprintf("test-addr1-fil-%d-%d", baseTimestamp, i)

		task := &repository.Task{
			TxUUID:      txUUID,
			TxType:      repository.TaskTypeUserPoolDeposit,
			TxMessage:   &txMessage,
			TaskStatus:  repository.TaskStatusPending,
			TxVariables: fmt.Sprintf(`{"scenario": "same_address_different_chain", "index": %d}`, i),
			TaskPayload: &taskPayload,
			TxCurrency:  "FIL",
			TxFrom:      &filAddress1,
			TxNetwork:   "FIL",
			MaxRetries:  3,
			ToAddress:   filToAddress,
			Amount:      amount,
			RetryCount:  0,
		}

		err = taskRepo.Insert(ctx, task)
		if err != nil {
			log.Fatalf("작업 삽입 실패: %v", err)
		}
		insertedTasks = append(insertedTasks, task)
		fmt.Printf("  [주소1-FIL-%d] 작업 ID: %d, UUID: %s\n", i, task.ID, task.TxUUID)
	}
	fmt.Println("")

	// 시나리오 3: 주소2 - ETH 트랜잭션 5개 (다른 주소 -> 동시에 실행 가능)
	fmt.Println("시나리오 3: 주소2 - ETH 트랜잭션 5개 삽입 (다른 주소 -> 동시에 실행 가능)")
	for i := 1; i <= 5; i++ {
		txMessage := fmt.Sprintf("테스트 작업 - 주소2 ETH #%d (다른 주소)", i)
		taskPayload := fmt.Sprintf(`{"type": "user_pool_deposit", "network": "ETH", "scenario": "different_address", "index": %d}`, i)
		txUUID := fmt.Sprintf("test-addr2-eth-%d-%d", baseTimestamp, i)

		task := &repository.Task{
			TxUUID:      txUUID,
			TxType:      repository.TaskTypeUserPoolDeposit,
			TxMessage:   &txMessage,
			TaskStatus:  repository.TaskStatusPending,
			TxVariables: fmt.Sprintf(`{"scenario": "different_address", "index": %d}`, i),
			TaskPayload: &taskPayload,
			TxCurrency:  "ETH",
			TxFrom:      &ethAddress2,
			TxNetwork:   "ETH",
			MaxRetries:  3,
			ToAddress:   ethToAddress,
			Amount:      amount,
			RetryCount:  0,
		}

		err = taskRepo.Insert(ctx, task)
		if err != nil {
			log.Fatalf("작업 삽입 실패: %v", err)
		}
		insertedTasks = append(insertedTasks, task)
		fmt.Printf("  [주소2-ETH-%d] 작업 ID: %d, UUID: %s\n", i, task.ID, task.TxUUID)
	}
	fmt.Println("")

	// 시나리오 4: 주소2 - FIL 트랜잭션 5개 (다른 주소 -> 동시에 실행 가능)
	fmt.Println("시나리오 4: 주소2 - FIL 트랜잭션 5개 삽입 (다른 주소 -> 동시에 실행 가능)")
	for i := 1; i <= 5; i++ {
		txMessage := fmt.Sprintf("테스트 작업 - 주소2 FIL #%d (다른 주소)", i)
		taskPayload := fmt.Sprintf(`{"type": "user_pool_deposit", "network": "FIL", "scenario": "different_address", "index": %d}`, i)
		txUUID := fmt.Sprintf("test-addr2-fil-%d-%d", baseTimestamp, i)

		task := &repository.Task{
			TxUUID:      txUUID,
			TxType:      repository.TaskTypeUserPoolDeposit,
			TxMessage:   &txMessage,
			TaskStatus:  repository.TaskStatusPending,
			TxVariables: fmt.Sprintf(`{"scenario": "different_address", "index": %d}`, i),
			TaskPayload: &taskPayload,
			TxCurrency:  "FIL",
			TxFrom:      &filAddress2,
			TxNetwork:   "FIL",
			MaxRetries:  3,
			ToAddress:   filToAddress,
			Amount:      amount,
			RetryCount:  0,
		}

		err = taskRepo.Insert(ctx, task)
		if err != nil {
			log.Fatalf("작업 삽입 실패: %v", err)
		}
		insertedTasks = append(insertedTasks, task)
		fmt.Printf("  [주소2-FIL-%d] 작업 ID: %d, UUID: %s\n", i, task.ID, task.TxUUID)
	}
	fmt.Println("")

	fmt.Println("=== 작업 삽입 완료! ===")
	fmt.Println("")
	fmt.Printf("총 %d개의 작업이 삽입되었습니다.\n", len(insertedTasks))
	fmt.Println("")
	fmt.Println("=== 테스트 체크리스트 ===")
	fmt.Println("")
	fmt.Println("서버 로그를 확인하여 다음을 검증하세요:")
	fmt.Println("")
	fmt.Println("1. 주소1 ETH 트랜잭션들 (같은 주소 같은 체인):")
	fmt.Println("   - 5개가 1개씩 순차적으로 실행되는지 확인")
	fmt.Println("   - 동시에 실행되지 않는지 확인")
	fmt.Println("   - 로그에서 '주소 게이트 락 획득' 메시지 확인")
	fmt.Println("")
	fmt.Println("2. 주소1 FIL 트랜잭션들 (같은 주소 다른 체인):")
	fmt.Println("   - ETH와는 독립적으로 동시에 실행 가능한지 확인")
	fmt.Println("   - 여러 개가 동시에 실행될 수 있는지 확인")
	fmt.Println("")
	fmt.Println("3. 주소2 ETH 트랜잭션들 (다른 주소):")
	fmt.Println("   - 주소1과 독립적으로 동시에 실행 가능한지 확인")
	fmt.Println("   - 여러 개가 동시에 실행될 수 있는지 확인")
	fmt.Println("")
	fmt.Println("4. 주소2 FIL 트랜잭션들 (다른 주소):")
	fmt.Println("   - 주소1과 독립적으로 동시에 실행 가능한지 확인")
	fmt.Println("   - 여러 개가 동시에 실행될 수 있는지 확인")
	fmt.Println("")
	fmt.Println("=== 모니터링 명령어 ===")
	fmt.Println("")
	fmt.Println("모든 작업 모니터링:")
	fmt.Println("  tail -f logs/system-*.log | grep -E '(주소 게이트|락 획득|락 해제|작업 처리 시작|작업 처리 완료)'")
	fmt.Println("")
	fmt.Println("특정 시나리오 필터링:")
	fmt.Printf("  tail -f logs/system-*.log | grep -E '(same_address_same_chain|same_address_different_chain|different_address)'\n")
	fmt.Println("")
	fmt.Println("작업 ID로 필터링 (예시):")
	for i, task := range insertedTasks {
		if i < 5 {
			fmt.Printf("  tail -f logs/system-*.log | grep 'task_id\":%d'\n", task.ID)
		}
	}
	if len(insertedTasks) > 5 {
		fmt.Printf("  ... 외 %d개 작업\n", len(insertedTasks)-5)
	}
	fmt.Println("")
	fmt.Println("=== 삽입된 작업 요약 ===")
	fmt.Println("")
	fmt.Println("시나리오별 작업 ID 목록:")
	fmt.Println("")
	fmt.Println("주소1 ETH (같은 주소 같은 체인):")
	for i := 0; i < 5; i++ {
		fmt.Printf("  - 작업 ID: %d, UUID: %s\n", insertedTasks[i].ID, insertedTasks[i].TxUUID)
	}
	fmt.Println("")
	fmt.Println("주소1 FIL (같은 주소 다른 체인):")
	for i := 5; i < 10; i++ {
		fmt.Printf("  - 작업 ID: %d, UUID: %s\n", insertedTasks[i].ID, insertedTasks[i].TxUUID)
	}
	fmt.Println("")
	fmt.Println("주소2 ETH (다른 주소):")
	for i := 10; i < 15; i++ {
		fmt.Printf("  - 작업 ID: %d, UUID: %s\n", insertedTasks[i].ID, insertedTasks[i].TxUUID)
	}
	fmt.Println("")
	fmt.Println("주소2 FIL (다른 주소):")
	for i := 15; i < 20; i++ {
		fmt.Printf("  - 작업 ID: %d, UUID: %s\n", insertedTasks[i].ID, insertedTasks[i].TxUUID)
	}
	fmt.Println("")
}
