package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"new-fm-go-rpc/internal/app/bootstrap"
)

func main() {
	fmt.Println("=== 실시간 모니터링 로그 시작 ===")
	
	// 명령행 인수 처리
	var devMode = flag.Bool("dev", false, "개발 모드로 실행")
	var help = flag.Bool("help", false, "도움말 표시")
	flag.Parse()
	
	// 도움말 표시
	if *help {
		fmt.Println("사용법:")
		fmt.Println("  ./monitor                    - 프로덕션 모드로 실행")
		fmt.Println("  ./monitor -dev               - 개발 모드로 실행")
		fmt.Println("  ./monitor -help               - 이 도움말 표시")
		fmt.Println()
		fmt.Println("실시간 모니터링 방법:")
		fmt.Println("  ./monitor -dev > monitor.log &")
		fmt.Println("  tail -f monitor.log")
		fmt.Println()
		fmt.Println("주의: 프로젝트 루트 디렉토리에서 실행하세요.")
		return
	}
	
	// 개발 모드 설정
	if *devMode {
		os.Setenv("ENVIRONMENT", "test")
		fmt.Println("개발 모드로 실행 중...")
	}
	
	// 애플리케이션 초기화
	app, err := bootstrap.NewApplication()
	if err != nil {
		fmt.Printf("애플리케이션 초기화 실패: %v\n", err)
		os.Exit(1)
	}
	
	// 모니터링 시작
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// 시그널 처리
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		fmt.Println("모니터링 중지 중...")
		cancel()
	}()
	
	// 모니터링 실행
	if err := runMonitor(ctx, app); err != nil {
		fmt.Printf("모니터링 실행 실패: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("모니터링 종료")
}

// runMonitor는 실시간 모니터링을 실행합니다.
func runMonitor(ctx context.Context, app *bootstrap.Application) error {
	ticker := time.NewTicker(2 * time.Second) // 2초마다 업데이트
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := logMonitorData(ctx, app); err != nil {
				fmt.Printf("모니터링 데이터 로깅 실패: %v\n", err)
			}
		}
	}
}

// logMonitorData는 모니터링 데이터를 로그 형식으로 출력합니다.
func logMonitorData(ctx context.Context, app *bootstrap.Application) error {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	
	// Connection Pool 상태
	if err := logConnectionPoolStatus(ctx, app, timestamp); err != nil {
		fmt.Printf("Connection Pool 상태 로깅 실패: %v\n", err)
	}
	
	// Filecoin ChainHead
	if err := logFilecoinChainHead(ctx, app, timestamp); err != nil {
		fmt.Printf("Filecoin ChainHead 로깅 실패: %v\n", err)
	}
	
	// Ethereum GetLatestBlockNumber
	if err := logEthereumBlockNumber(ctx, app, timestamp); err != nil {
		fmt.Printf("Ethereum BlockNumber 로깅 실패: %v\n", err)
	}
	
	return nil
}

// logConnectionPoolStatus는 Connection Pool 상태를 로그 형식으로 출력합니다.
func logConnectionPoolStatus(ctx context.Context, app *bootstrap.Application, timestamp string) error {
	db := app.GetDatabase()
	if db == nil {
		fmt.Printf("[%s] CONNECTION_POOL: 데이터베이스 연결 없음\n", timestamp)
		return nil
	}
	
	stats := db.Stats()
	fmt.Printf("[%s] CONNECTION_POOL: OpenConnections=%d InUse=%d Idle=%d WaitCount=%d WaitDuration=%v\n", 
		timestamp, stats.OpenConnections, stats.InUse, stats.Idle, stats.WaitCount, stats.WaitDuration)
	
	return nil
}

// logFilecoinChainHead는 Filecoin ChainHead를 로그 형식으로 출력합니다.
func logFilecoinChainHead(ctx context.Context, app *bootstrap.Application, timestamp string) error {
	filecoinService := app.GetFilecoinService()
	if filecoinService == nil {
		fmt.Printf("[%s] FILECOIN_CHAINHEAD: 서비스 없음\n", timestamp)
		return nil
	}
	
	chainHead, err := filecoinService.GetChainHead(ctx)
	if err != nil {
		fmt.Printf("[%s] FILECOIN_CHAINHEAD: 조회 실패 - %v\n", timestamp, err)
		return err
	}
	
	fmt.Printf("[%s] FILECOIN_CHAINHEAD: Height=%d CidsCount=%d\n", 
		timestamp, chainHead.Height, len(chainHead.Cids))
	
	return nil
}

// logEthereumBlockNumber는 Ethereum 최신 블록 번호를 로그 형식으로 출력합니다.
func logEthereumBlockNumber(ctx context.Context, app *bootstrap.Application, timestamp string) error {
	ethereumService := app.GetEthereumService()
	if ethereumService == nil {
		fmt.Printf("[%s] ETHEREUM_BLOCKNUMBER: 서비스 없음\n", timestamp)
		return nil
	}
	
	blockNumber, err := ethereumService.GetLatestBlockNumber(ctx)
	if err != nil {
		fmt.Printf("[%s] ETHEREUM_BLOCKNUMBER: 조회 실패 - %v\n", timestamp, err)
		return err
	}
	
	fmt.Printf("[%s] ETHEREUM_BLOCKNUMBER: LatestBlockNumber=%d\n", 
		timestamp, blockNumber.Uint64())
	
	return nil
}