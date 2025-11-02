package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"new-fm-go-rpc/internal/app/bootstrap"
)

func main() {
	fmt.Println("=== FM Go RPC Server v2 시작 ===")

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

	// Application 생성
	app, err := bootstrap.NewApplication()
	if err != nil {
		fmt.Printf("Application 생성 실패: %v\n", err)
		os.Exit(1)
	}

	// Application 시작
	if err := app.Start(); err != nil {
		fmt.Printf("Application 시작 실패: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("=== FM Go RPC Server v2 시작 완료 ===")
	fmt.Println("서버가 실행 중입니다. 종료하려면 Ctrl+C를 누르세요.")

	// Signal Handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	fmt.Printf("\n종료 신호 수신: %v\n", sig)

	// Graceful Shutdown with timeout
	fmt.Println("서버 종료 중...")

	// Timeout을 사용한 종료 (최대 30초)
	done := make(chan error, 1)
	go func() {
		done <- app.Stop()
	}()

	select {
	case err := <-done:
		if err != nil {
			fmt.Printf("서버 종료 실패: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("=== FM Go RPC Server v2 종료 완료 ===")
	case <-time.After(30 * time.Second):
		fmt.Println("서버 종료 타임아웃: 강제 종료합니다")
		os.Exit(1)
	}
}
