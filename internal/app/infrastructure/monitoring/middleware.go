package monitoring

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// MetricsMiddleware는 HTTP 요청에 대한 메트릭을 수집하는 미들웨어입니다.
type MetricsMiddleware struct {
	metrics *Metrics
	logger  logger.Logger
}

// NewMetricsMiddleware는 새로운 MetricsMiddleware를 생성합니다.
func NewMetricsMiddleware(metrics *Metrics, logger logger.Logger) *MetricsMiddleware {
	return &MetricsMiddleware{
		metrics: metrics,
		logger:  logger,
	}
}

// HTTPMiddleware는 HTTP 요청에 대한 메트릭을 수집합니다.
func (m *MetricsMiddleware) HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 요청 시작 메트릭 기록
		method := r.Method
		endpoint := r.URL.Path
		m.metrics.RecordHTTPRequestInFlight(method, endpoint, 1)

		// ResponseWriter 래핑
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// 다음 핸들러 실행
		next.ServeHTTP(wrapped, r)

		// 요청 완료 메트릭 기록
		duration := time.Since(start)
		statusCode := strconv.Itoa(wrapped.statusCode)

		m.metrics.RecordHTTPRequest(method, endpoint, statusCode, duration)
		m.metrics.RecordHTTPRequestInFlight(method, endpoint, -1)

		// 로그 기록
		m.logger.Info("HTTP 요청 완료", map[string]interface{}{
			"method":      method,
			"endpoint":    endpoint,
			"status_code": statusCode,
			"duration_ms": duration.Milliseconds(),
			"user_agent":  r.UserAgent(),
			"remote_addr": r.RemoteAddr,
		})
	})
}

// PrometheusHandler는 Prometheus 메트릭 엔드포인트를 반환합니다.
func (m *MetricsMiddleware) PrometheusHandler() http.Handler {
	return promhttp.Handler()
}

// HealthCheckHandler는 헬스체크 엔드포인트를 반환합니다.
func (m *MetricsMiddleware) HealthCheckHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})
}

// ReadinessHandler는 준비 상태 체크 엔드포인트를 반환합니다.
func (m *MetricsMiddleware) ReadinessHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})
}

// LivenessHandler는 생존 상태 체크 엔드포인트를 반환합니다.
func (m *MetricsMiddleware) LivenessHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"alive","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})
}

// responseWriter는 ResponseWriter를 래핑하여 상태 코드를 추적합니다.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader는 상태 코드를 기록합니다.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write는 응답을 작성합니다.
func (rw *responseWriter) Write(b []byte) (int, error) {
	if rw.statusCode == 0 {
		rw.statusCode = http.StatusOK
	}
	return rw.ResponseWriter.Write(b)
}

// GRPCMetricsInterceptor는 gRPC 요청에 대한 메트릭을 수집하는 인터셉터입니다.
type GRPCMetricsInterceptor struct {
	metrics *Metrics
	logger  logger.Logger
}

// NewGRPCMetricsInterceptor는 새로운 GRPCMetricsInterceptor를 생성합니다.
func NewGRPCMetricsInterceptor(metrics *Metrics, logger logger.Logger) *GRPCMetricsInterceptor {
	return &GRPCMetricsInterceptor{
		metrics: metrics,
		logger:  logger,
	}
}

// UnaryInterceptor는 단일 요청에 대한 메트릭을 수집합니다.
func (i *GRPCMetricsInterceptor) UnaryInterceptor() func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		// 요청 시작 메트릭 기록
		service := info.FullMethod
		method := info.FullMethod
		i.metrics.RecordGRPCRequestInFlight(service, method, 1)

		// 핸들러 실행
		resp, err := handler(ctx, req)

		// 요청 완료 메트릭 기록
		duration := time.Since(start)
		statusCode := "OK"
		if err != nil {
			statusCode = "ERROR"
		}

		i.metrics.RecordGRPCRequest(service, method, statusCode, duration)
		i.metrics.RecordGRPCRequestInFlight(service, method, -1)

		// 로그 기록
		i.logger.Info("gRPC 요청 완료", map[string]interface{}{
			"service":     service,
			"method":      method,
			"status_code": statusCode,
			"duration_ms": duration.Milliseconds(),
			"error":       err,
		})

		return resp, err
	}
}

// StreamInterceptor는 스트림 요청에 대한 메트릭을 수집합니다.
func (i *GRPCMetricsInterceptor) StreamInterceptor() func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()

		// 요청 시작 메트릭 기록
		service := info.FullMethod
		method := info.FullMethod
		i.metrics.RecordGRPCRequestInFlight(service, method, 1)

		// 핸들러 실행
		err := handler(srv, ss)

		// 요청 완료 메트릭 기록
		duration := time.Since(start)
		statusCode := "OK"
		if err != nil {
			statusCode = "ERROR"
		}

		i.metrics.RecordGRPCRequest(service, method, statusCode, duration)
		i.metrics.RecordGRPCRequestInFlight(service, method, -1)

		// 로그 기록
		i.logger.Info("gRPC 스트림 요청 완료", map[string]interface{}{
			"service":     service,
			"method":      method,
			"status_code": statusCode,
			"duration_ms": duration.Milliseconds(),
			"error":       err,
		})

		return err
	}
}


