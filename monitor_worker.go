package main

import (
	"bufio"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

func main() {
	fmt.Println("=== 워커 프로세스 실시간 모니터링 도구 ===")
	fmt.Println("")

	// 모니터링 옵션 선택
	fmt.Println("모니터링 옵션을 선택하세요:")
	fmt.Println("1. 전체 워커 활동 모니터링")
	fmt.Println("2. 특정 작업 ID 모니터링")
	fmt.Println("3. 에러만 모니터링")
	fmt.Println("4. 성공한 작업만 모니터링")
	fmt.Print("선택 (1-4): ")

	var choice string
	fmt.Scanln(&choice)

	var cmd *exec.Cmd
	var description string

	switch choice {
	case "1":
		cmd = exec.Command("tail", "-f", "logs/system-2025-10-29.log")
		description = "전체 워커 활동"
	case "2":
		fmt.Print("모니터링할 작업 ID를 입력하세요: ")
		var taskID string
		fmt.Scanln(&taskID)
		cmd = exec.Command("tail", "-f", "logs/system-2025-10-29.log")
		description = fmt.Sprintf("작업 ID %s", taskID)
	case "3":
		cmd = exec.Command("tail", "-f", "logs/system-2025-10-29.log")
		description = "에러만"
	case "4":
		cmd = exec.Command("tail", "-f", "logs/system-2025-10-29.log")
		description = "성공한 작업만"
	default:
		cmd = exec.Command("tail", "-f", "logs/system-2025-10-29.log")
		description = "전체 워커 활동"
	}

	fmt.Printf("\n=== %s 모니터링 시작 ===\n", description)
	fmt.Println("종료하려면 Ctrl+C를 누르세요")
	fmt.Println("")

	// 명령어 실행
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatalf("명령어 실행 실패: %v", err)
	}

	if err := cmd.Start(); err != nil {
		log.Fatalf("명령어 시작 실패: %v", err)
	}

	// 로그 스캐너
	scanner := bufio.NewScanner(stdout)

	// 색상 코드
	const (
		Reset  = "\033[0m"
		Red    = "\033[31m"
		Green  = "\033[32m"
		Yellow = "\033[33m"
		Blue   = "\033[34m"
		Purple = "\033[35m"
		Cyan   = "\033[36m"
	)

	for scanner.Scan() {
		line := scanner.Text()

		// 필터링 로직
		switch choice {
		case "2":
			// 특정 작업 ID만 표시
			if !strings.Contains(line, fmt.Sprintf("task_id\":%s", taskID)) {
				continue
			}
		case "3":
			// 에러만 표시
			if !strings.Contains(line, "ERROR") && !strings.Contains(line, "error") {
				continue
			}
		case "4":
			// 성공한 작업만 표시
			if !strings.Contains(line, "완료") && !strings.Contains(line, "성공") && !strings.Contains(line, "DONE") {
				continue
			}
		}

		// 색상 적용
		var coloredLine string
		if strings.Contains(line, "ERROR") || strings.Contains(line, "error") {
			coloredLine = Red + line + Reset
		} else if strings.Contains(line, "작업 처리 시작") {
			coloredLine = Green + line + Reset
		} else if strings.Contains(line, "완료") || strings.Contains(line, "성공") {
			coloredLine = Cyan + line + Reset
		} else if strings.Contains(line, "워커") {
			coloredLine = Blue + line + Reset
		} else if strings.Contains(line, "트랜잭션") {
			coloredLine = Purple + line + Reset
		} else if strings.Contains(line, "WARNING") || strings.Contains(line, "warning") {
			coloredLine = Yellow + line + Reset
		} else {
			coloredLine = line
		}

		fmt.Printf("[%s] %s\n", time.Now().Format("15:04:05"), coloredLine)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("스캔 오류: %v", err)
	}

	cmd.Wait()
}
