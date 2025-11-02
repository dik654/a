package database

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sync/atomic"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// Connection은 데이터베이스 연결을 관리하는 구조체입니다.
type Connection struct {
	db            *sql.DB
	config        *config.DatabaseConfig
	logger        logger.Logger
	tuner         *AutoTuner
	monitorLogger logger.Logger // 모니터링 전용 로거
}

// AutoTunerCfg는 적응형 커넥션 풀 튜너 설정입니다.
type AutoTunerCfg struct {
	MinOpen       int           // 최소 오픈 커넥션
	MaxOpen       int           // 최대 오픈 커넥션
	IdleRatio     float64       // MaxIdleConns = round(MaxOpenConns * IdleRatio)
	CheckInterval time.Duration // 지표 샘플링/조정 주기
	Window        time.Duration // 이동평균 창
	ScaleUpStep   int           // 증가 step
	ScaleDownStep int           // 감소 step
	HighUtil      float64       // 상향 트리거
	LowUtil       float64       // 하향 트리거
	MaxWaitP99    time.Duration // 대기시간 p99 임계
}

// AutoTuner는 적응형 커넥션 풀 튜너입니다.
type AutoTuner struct {
	db            *sql.DB
	cfg           AutoTunerCfg
	logger        logger.Logger
	monitorLogger logger.Logger // 모니터링 전용 로거
	stopCh        chan struct{}

	// 지표 누적
	sumInUse    int64
	sumOpen     int64
	sumWaitNs   int64
	sumWaitCnt  int64
	samples     int64
	lastApplied int64 // 현재 MaxOpenConns (원자성)
}

// NewConnection은 새로운 데이터베이스 연결을 생성합니다.
func NewConnection(config *config.DatabaseConfig, logger logger.Logger, monitorLogger logger.Logger) (*Connection, error) {
	// DSN (Data Source Name) 구성 - 타임아웃 설정 포함
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=3s&readTimeout=5s&writeTimeout=5s&interpolateParams=true",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Name,
	)

	// 데이터베이스 연결
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("데이터베이스 연결 실패: %w", err)
	}

	// 초기 연결 풀 설정
	db.SetMaxOpenConns(config.MaxConnections)
	db.SetMaxIdleConns(config.IdleConnections)
	db.SetConnMaxIdleTime(30 * time.Minute)
	db.SetConnMaxLifetime(0) // 서버에서 끊으면 자동 재생성

	// 워밍업: 풀에 미리 커넥션을 채워놓기
	if err := warmUp(db, 20); err != nil {
		logger.Warn("DB warm-up 중 일부 실패", map[string]interface{}{
			"error": err.Error(),
		})
	}

	// 연결 테스트
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("데이터베이스 연결 테스트 실패: %w", err)
	}

	conn := &Connection{
		db:            db,
		config:        config,
		logger:        logger,
		monitorLogger: monitorLogger,
	}

	// 적응형 커넥션 풀 튜너 설정
	tunerCfg := AutoTunerCfg{
		MinOpen:       20,
		MaxOpen:       90,
		IdleRatio:     0.3, // MaxIdle ≈ 30% of MaxOpen
		CheckInterval: 2 * time.Second,
		Window:        20 * time.Second,
		ScaleUpStep:   4,
		ScaleDownStep: 2,
		HighUtil:      0.70,                   // 70% 이상 사용 시 확장
		LowUtil:       0.35,                   // 35% 이하 사용 시 축소
		MaxWaitP99:    200 * time.Millisecond, // 대기 200ms 넘으면 민감하게 확장
	}

	conn.tuner = NewAutoTuner(db, tunerCfg, logger, monitorLogger)
	conn.tuner.Start()

	// 주기 헬스체크 시작
	go conn.startHealthPing(3 * time.Minute)

	// 주기적으로 풀 상태 로깅
	go conn.logDbStats(1 * time.Minute)

	logger.Info("MYSQL DB 연결 성공", map[string]interface{}{
		"host": config.Host,
		"port": config.Port,
		"name": config.Name,
	})

	return conn, nil
}

// GetDB는 데이터베이스 연결을 반환합니다.
func (c *Connection) GetDB() *sql.DB {
	return c.db
}

// Close는 데이터베이스 연결을 닫습니다.
func (c *Connection) Close() error {
	if c.tuner != nil {
		c.tuner.Stop()
	}
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

// NewAutoTuner는 새로운 AutoTuner를 생성합니다.
func NewAutoTuner(db *sql.DB, cfg AutoTunerCfg, logger logger.Logger, monitorLogger logger.Logger) *AutoTuner {
	return &AutoTuner{
		db:            db,
		cfg:           cfg,
		logger:        logger,
		monitorLogger: monitorLogger,
		stopCh:        make(chan struct{}),
	}
}

// Start는 AutoTuner를 시작합니다.
func (t *AutoTuner) Start() {
	// 초기 한 번 현재 값 세팅
	cur := t.db.Stats().MaxOpenConnections
	if cur <= 0 {
		cur = t.cfg.MinOpen
	}
	if cur < t.cfg.MinOpen {
		cur = t.cfg.MinOpen
	}
	if cur > t.cfg.MaxOpen {
		cur = t.cfg.MaxOpen
	}
	t.db.SetMaxOpenConns(cur)
	t.db.SetMaxIdleConns(int(math.Round(float64(cur) * t.cfg.IdleRatio)))
	atomic.StoreInt64(&t.lastApplied, int64(cur))

	ticker := time.NewTicker(t.cfg.CheckInterval)
	windowSamples := int(math.Max(1, math.Round(float64(t.cfg.Window)/float64(t.cfg.CheckInterval))))

	go func() {
		defer ticker.Stop()

		// 이전 샘플 기준의 Wait 누적치로부터 증분 계산
		var prevWaitNs int64
		var prevWaitCnt int64

		for {
			select {
			case <-ticker.C:
				s := t.db.Stats()

				// 샘플 누적
				atomic.AddInt64(&t.sumInUse, int64(s.InUse))
				atomic.AddInt64(&t.sumOpen, int64(s.OpenConnections))
				// WaitDuration/WaitCount는 누적값이므로 증분만 반영
				wd := int64(s.WaitDuration)
				wc := int64(s.WaitCount)
				atomic.AddInt64(&t.sumWaitNs, wd-prevWaitNs)
				atomic.AddInt64(&t.sumWaitCnt, wc-prevWaitCnt)
				prevWaitNs, prevWaitCnt = wd, wc

				n := atomic.AddInt64(&t.samples, 1)
				if n < int64(windowSamples) {
					continue
				}

				// 이동평균 계산
				sumInUse := atomic.SwapInt64(&t.sumInUse, 0)
				sumOpen := atomic.SwapInt64(&t.sumOpen, 0)
				sumWaitNs := atomic.SwapInt64(&t.sumWaitNs, 0)
				sumWaitCnt := atomic.SwapInt64(&t.sumWaitCnt, 0)
				atomic.StoreInt64(&t.samples, 0)

				avgInUse := float64(sumInUse) / float64(windowSamples)
				avgOpen := float64(sumOpen) / float64(windowSamples)
				if avgOpen <= 0 {
					continue
				}
				util := avgInUse / avgOpen // 평균 사용률

				var p99WaitMs float64
				if sumWaitCnt > 0 {
					// 매우 러프한 근사: 평균 대기시간을 p99 하한으로 활용(안전 측)
					p99WaitMs = float64(sumWaitNs/1e6) / float64(sumWaitCnt)
				}

				curOpen := int(atomic.LoadInt64(&t.lastApplied))
				target := curOpen

				// 히스테리시스 기반 스케일 결정
				switch {
				// 상향: 사용률이 높거나, 대기시간이 길면 스케일업
				case util >= t.cfg.HighUtil || (t.cfg.MaxWaitP99 > 0 && time.Duration(p99WaitMs)*time.Millisecond > t.cfg.MaxWaitP99):
					target = minInt(t.cfg.MaxOpen, curOpen+t.cfg.ScaleUpStep)

				// 하향: 사용률이 충분히 낮고 대기도 짧으면 스케일다운
				case util <= t.cfg.LowUtil && (t.cfg.MaxWaitP99 == 0 || time.Duration(p99WaitMs)*time.Millisecond <= t.cfg.MaxWaitP99/2):
					target = maxInt(t.cfg.MinOpen, curOpen-t.cfg.ScaleDownStep)
				}

				if target != curOpen {
					t.db.SetMaxOpenConns(target)
					t.db.SetMaxIdleConns(int(math.Round(float64(target) * t.cfg.IdleRatio)))
					atomic.StoreInt64(&t.lastApplied, int64(target))

					if t.monitorLogger != nil {
						t.monitorLogger.Info("커넥션 풀 크기 조정", map[string]interface{}{
							"old_size": curOpen,
							"new_size": target,
							"util":     util,
							"wait_ms":  p99WaitMs,
						})
					}
				}

			case <-t.stopCh:
				return
			}
		}
	}()
}

// Stop은 AutoTuner를 중지합니다.
func (t *AutoTuner) Stop() { close(t.stopCh) }

// warmUp은 풀에 idle 커넥션을 채웁니다.
func warmUp(db *sql.DB, n int) error {
	var lastErr error
	for i := 0; i < n; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		// Ping으로 실제 커넥션 생성/검증
		if err := db.PingContext(ctx); err != nil {
			lastErr = err
			cancel()
			continue
		}
		// 아주 가벼운 쿼리로 드라이버 경로까지 예열(선택)
		if _, err := db.ExecContext(ctx, "SELECT 1"); err != nil {
			lastErr = err
		}
		cancel()
	}
	return lastErr
}

// startHealthPing은 주기적인 헬스체크를 시작합니다.
func (c *Connection) startHealthPing(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = c.db.PingContext(ctx) // 실패해도 풀 자체가 Self-heal 하므로 로그만 필요시 추가
			cancel()
		}
	}()
}

// logDbStats는 주기적으로 DB 상태를 로깅합니다.
func (c *Connection) logDbStats(interval time.Duration) {
	t := time.NewTicker(interval)
	for range t.C {
		s := c.db.Stats()
		if c.monitorLogger != nil {
			c.monitorLogger.Info("DB Stats", map[string]interface{}{
				"open_connections": s.OpenConnections,
				"in_use":           s.InUse,
				"idle":             s.Idle,
				"wait_count":       s.WaitCount,
				"wait_duration":    s.WaitDuration.String(),
				"max_open":         s.MaxOpenConnections,
			})
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Ping은 데이터베이스 연결 상태를 확인합니다.
func (c *Connection) Ping(ctx context.Context) error {
	return c.db.PingContext(ctx)
}

// Stats는 데이터베이스 연결 통계를 반환합니다.
func (c *Connection) Stats() sql.DBStats {
	return c.db.Stats()
}

// BeginTx는 트랜잭션을 시작합니다.
func (c *Connection) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return c.db.BeginTx(ctx, opts)
}

// ExecContext는 쿼리를 실행합니다.
func (c *Connection) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return c.db.ExecContext(ctx, query, args...)
}

// QueryContext는 쿼리를 실행하고 결과를 반환합니다.
func (c *Connection) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return c.db.QueryContext(ctx, query, args...)
}

// QueryRowContext는 쿼리를 실행하고 단일 행을 반환합니다.
func (c *Connection) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return c.db.QueryRowContext(ctx, query, args...)
}

// PrepareContext는 prepared statement를 생성합니다.
func (c *Connection) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return c.db.PrepareContext(ctx, query)
}

// HealthCheck는 데이터베이스 상태를 확인합니다.
func (c *Connection) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := c.Ping(ctx); err != nil {
		return fmt.Errorf("데이터베이스 헬스체크 실패: %w", err)
	}

	return nil
}

// GetConfig는 데이터베이스 설정을 반환합니다.
func (c *Connection) GetConfig() *config.DatabaseConfig {
	return c.config
}
