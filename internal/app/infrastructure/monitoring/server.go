package monitoring

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Server는 모니터링 서버를 관리하는 구조체입니다.
type Server struct {
	metricsPort int
	pprofPort   int
	logger      logger.Logger
	server      *http.Server
}

// NewServer는 새로운 모니터링 서버를 생성합니다.
func NewServer(metricsPort, pprofPort int, logger logger.Logger) *Server {
	return &Server{
		metricsPort: metricsPort,
		pprofPort:   pprofPort,
		logger:      logger,
	}
}

// Start는 모니터링 서버를 시작합니다.
func (s *Server) Start(ctx context.Context) error {
	// Prometheus 메트릭 엔드포인트 설정
	mux := http.NewServeMux()

	// 메트릭 엔드포인트
	mux.Handle("/metrics", promhttp.Handler())

	// 헬스체크 엔드포인트
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})

	// 준비 상태 체크 엔드포인트
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})

	// 생존 상태 체크 엔드포인트
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"alive","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})

	// HTTP 서버 생성
	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.metricsPort),
		Handler: mux,
	}

	// 서버 시작
	go func() {
		s.logger.Info("Prometheus 메트릭 서버 시작", map[string]interface{}{
			"port": s.metricsPort,
		})

		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("Prometheus 메트릭 서버 시작 실패", err, map[string]interface{}{
				"port": s.metricsPort,
			})
		}
	}()

	// 컨텍스트 취소 대기
	go func() {
		<-ctx.Done()
		s.Stop()
	}()

	return nil
}

// Stop은 모니터링 서버를 중지합니다.
func (s *Server) Stop() error {
	if s.server == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.logger.Info("Prometheus 메트릭 서버 중지", map[string]interface{}{
		"port": s.metricsPort,
	})

	return s.server.Shutdown(ctx)
}
