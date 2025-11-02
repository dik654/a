package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	fmt.Println("=== 로거 테스트 ===")

	// 로그 디렉토리 생성
	logDir := "./logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Fatalf("로그 디렉토리 생성 실패: %v", err)
	}

	// 시스템 로그 파일 설정
	systemLogFile := filepath.Join(logDir, fmt.Sprintf("system-%s.log", time.Now().Format("2006-01-02")))
	fmt.Printf("시스템 로그 파일: %s\n", systemLogFile)

	// Logrus 로거 생성
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		FullTimestamp:   true,
	})

	// 파일과 stdout 모두에 출력
	fileWriter := &lumberjack.Logger{
		Filename:   systemLogFile,
		MaxSize:    100,
		MaxAge:     30,
		MaxBackups: 10,
		Compress:   true,
	}

	logger.SetOutput(fileWriter)

	// 테스트 로그 출력
	logger.Info("시스템 로그 테스트 메시지")
	logger.Warn("경고 메시지")
	logger.Error("에러 메시지")

	fmt.Println("로그 테스트 완료")
	fmt.Printf("로그 파일 생성 확인: %s\n", systemLogFile)
}
