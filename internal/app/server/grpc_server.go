package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/server/handler"
	"new-fm-go-rpc/proto/admin"
	"new-fm-go-rpc/proto/code_vasp"
	"new-fm-go-rpc/proto/ethereum"
	"new-fm-go-rpc/proto/filecoin"
	"new-fm-go-rpc/proto/web_facade"
)

// GrpcServer는 gRPC 서버를 관리합니다.
type GrpcServer struct {
	server   *grpc.Server
	listener net.Listener
	logger   logger.Logger
	port     string
}

// NewGrpcServer는 새로운 gRPC 서버를 생성합니다.
func NewGrpcServer(port string, logger logger.Logger) *GrpcServer {
	// gRPC 서버 생성
	grpcServer := grpc.NewServer(
	// grpc.UnaryInterceptor(logger.UnaryServerInterceptor()),
	)

	return &GrpcServer{
		server: grpcServer,
		logger: logger,
		port:   port,
	}
}

// RegisterServices는 모든 서비스를 등록합니다.
func (s *GrpcServer) RegisterServices(
	webFacadeHandler *handler.WebFacadeHandler,
	codeVaspHandler *handler.CodeVaspHandler,
	adminHandler *handler.AdminHandler,
	filecoinHandler *handler.FilecoinHandler,
	ethereumHandler *handler.EthereumHandler,
) {
	// WebFacadeService 등록
	web_facade.RegisterWebFacadeServiceServer(s.server, webFacadeHandler)

	// CodeVaspService 등록 (nil이 아닌 경우에만)
	if codeVaspHandler != nil {
		code_vasp.RegisterCodeVaspServiceServer(s.server, codeVaspHandler)
	}

	// AdminService 등록
	admin.RegisterAdminServiceServer(s.server, adminHandler)

	// FilecoinService 등록
	filecoin.RegisterFilecoinServiceServer(s.server, filecoinHandler)

	// EthereumService 등록
	ethereum.RegisterEthereumServiceServer(s.server, ethereumHandler)

	s.logger.Info("gRPC 서비스 등록 완료", map[string]interface{}{
		"services": []string{
			"WebFacadeService",
			"CodeVaspService",
			"AdminService",
			"FilecoinService",
			"EthereumService",
		},
	})
}

// Start는 gRPC 서버를 시작합니다.
func (s *GrpcServer) Start() error {
	// 리스너 생성
	listener, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("gRPC 서버 리스너 생성 실패: %w", err)
	}
	s.listener = listener

	// 서버 시작
	go func() {
		if err := s.server.Serve(listener); err != nil {
			s.logger.Error("gRPC 서버 시작 실패", err, nil)
		}
	}()

	s.logger.Info("gRPC 서버 시작 완료", map[string]interface{}{
		"port": s.port,
	})

	return nil
}

// Stop은 gRPC 서버를 중지합니다.
func (s *GrpcServer) Stop() error {
	if s.server != nil {
		s.server.GracefulStop()
	}
	if s.listener != nil {
		s.listener.Close()
	}

	s.logger.Info("gRPC 서버 중지 완료", nil)
	return nil
}

// HttpServer는 HTTP Gateway 서버를 관리합니다.
type HttpServer struct {
	server   *http.Server
	logger   logger.Logger
	port     string
	grpcPort string
}

// NewHttpServer는 새로운 HTTP Gateway 서버를 생성합니다.
func NewHttpServer(grpcPort, httpPort string, logger logger.Logger) *HttpServer {
	return &HttpServer{
		logger:   logger,
		port:     httpPort,
		grpcPort: grpcPort,
	}
}

// Start는 HTTP Gateway 서버를 시작합니다.
func (s *HttpServer) Start(ctx context.Context) error {
	// gRPC Gateway 마샬러 생성
	mux := runtime.NewServeMux()

	// gRPC 연결 설정
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// 서비스 등록
	if err := s.registerServices(ctx, mux, opts); err != nil {
		return fmt.Errorf("HTTP Gateway 서비스 등록 실패: %w", err)
	}

	// HTTP 서버 생성
	s.server = &http.Server{
		Addr:         ":" + s.port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 서버 시작
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("HTTP Gateway 서버 시작 실패", err, nil)
		}
	}()

	s.logger.Info("HTTP Gateway 서버 시작 완료", map[string]interface{}{
		"port":      s.port,
		"grpc_port": s.grpcPort,
	})

	return nil
}

// registerServices는 모든 서비스를 HTTP Gateway에 등록합니다.
func (s *HttpServer) registerServices(ctx context.Context, mux *runtime.ServeMux, opts []grpc.DialOption) error {
	grpcEndpoint := fmt.Sprintf("localhost:%s", s.grpcPort)

	// WebFacadeService 등록 (6000번 포트)
	if err := web_facade.RegisterWebFacadeServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts); err != nil {
		return fmt.Errorf("WebFacadeService 등록 실패: %w", err)
	}

	// AdminService 등록
	if err := admin.RegisterAdminServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts); err != nil {
		return fmt.Errorf("AdminService 등록 실패: %w", err)
	}

	// FilecoinService 등록
	if err := filecoin.RegisterFilecoinServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts); err != nil {
		return fmt.Errorf("FilecoinService 등록 실패: %w", err)
	}

	// EthereumService 등록
	if err := ethereum.RegisterEthereumServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts); err != nil {
		return fmt.Errorf("EthereumService 등록 실패: %w", err)
	}

	s.logger.Info("HTTP Gateway 서비스 등록 완료", map[string]interface{}{
		"grpc_endpoint": grpcEndpoint,
		"services": []string{
			"WebFacadeService",
			"AdminService",
			"FilecoinService",
			"EthereumService",
		},
	})

	return nil
}

// Stop은 HTTP Gateway 서버를 중지합니다.
func (s *HttpServer) Stop() error {
	if s.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := s.server.Shutdown(ctx); err != nil {
			return fmt.Errorf("HTTP Gateway 서버 중지 실패: %w", err)
		}
	}

	s.logger.Info("HTTP Gateway 서버 중지 완료", nil)
	return nil
}

// CodeVaspHttpServer는 CodeVASP 전용 HTTP 서버를 관리합니다.
type CodeVaspHttpServer struct {
	server   *http.Server
	logger   logger.Logger
	port     string
	grpcPort string
}

// NewCodeVaspHttpServer는 새로운 CodeVASP HTTP 서버를 생성합니다.
func NewCodeVaspHttpServer(grpcPort, httpPort string, logger logger.Logger) *CodeVaspHttpServer {
	return &CodeVaspHttpServer{
		logger:   logger,
		port:     httpPort,
		grpcPort: grpcPort,
	}
}

// Start는 CodeVASP HTTP 서버를 시작합니다.
func (s *CodeVaspHttpServer) Start(ctx context.Context) error {
	// gRPC Gateway 마샬러 생성
	mux := runtime.NewServeMux()

	// gRPC 연결 설정
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// CodeVaspService만 등록 (7000번 포트)
	grpcEndpoint := fmt.Sprintf("localhost:%s", s.grpcPort)
	if err := code_vasp.RegisterCodeVaspServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts); err != nil {
		return fmt.Errorf("CodeVaspService 등록 실패: %w", err)
	}

	// HTTP 서버 생성
	s.server = &http.Server{
		Addr:         ":" + s.port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 서버 시작
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("CodeVASP HTTP 서버 시작 실패", err, nil)
		}
	}()

	s.logger.Info("CodeVASP HTTP 서버 시작 완료", map[string]interface{}{
		"port":      s.port,
		"grpc_port": s.grpcPort,
		"services": []string{
			"CodeVaspService",
		},
	})

	return nil
}

// Stop은 CodeVASP HTTP 서버를 중지합니다.
func (s *CodeVaspHttpServer) Stop() error {
	if s.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := s.server.Shutdown(ctx); err != nil {
			return fmt.Errorf("CodeVASP HTTP 서버 중지 실패: %w", err)
		}
	}

	s.logger.Info("CodeVASP HTTP 서버 중지 완료", nil)
	return nil
}
