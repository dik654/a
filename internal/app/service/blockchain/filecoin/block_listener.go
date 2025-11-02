package filecoin

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/service/blockchain"
)

// BlockListener는 Filecoin 블록체인을 모니터링합니다.
type BlockListener struct {
	rpcClient *filecoin_rpc.FilecoinRPCClient
	logger    logger.Logger

	// Watchers
	watchers      map[uint64][]blockchain.WatcherCallback
	watchersMutex sync.RWMutex

	// Lifecycle
	cancelFunc context.CancelFunc
	waitGroup  sync.WaitGroup

	// Poll interval
	pollInterval time.Duration

	// Simulation mode
	simulationMode       bool
	simulatedBlockHeight uint64
	simulationStartTime  time.Time
	initialHeight        uint64

	// Optional: external callback to process already-confirmed tasks every tick
	processConfirmedTasksCallback func(currentBlockHeight uint64) error
}

// NewBlockListener는 새로운 Filecoin BlockListener를 생성합니다.
func NewBlockListener(rpcClient *filecoin_rpc.FilecoinRPCClient, logger logger.Logger, pollInterval time.Duration) (*BlockListener, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Filecoin RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	// 기본 폴링 간격 설정
	if pollInterval == 0 {
		pollInterval = 30 * time.Second // Filecoin 블록 생성 시간에 맞춤
	}

	// 시뮬레이션 모드 확인
	simulationMode := os.Getenv("SIMULATION_MODE") == "true"

	return &BlockListener{
		rpcClient:           rpcClient,
		logger:              logger.WithField("component", "FilecoinBlockListener"),
		watchers:            make(map[uint64][]blockchain.WatcherCallback),
		pollInterval:        pollInterval,
		simulationMode:      simulationMode,
		initialHeight:       3149138,    // Filecoin 시뮬레이션 시작 블록
		simulationStartTime: time.Now(), // 시뮬레이션 시작 시간 초기화
	}, nil
}

// Start는 블록 리스너를 시작합니다.
func (listener *BlockListener) Start(ctx context.Context) error {
	if listener.simulationMode {
		listener.logger.Info("Filecoin BlockListener 시작 (시뮬레이션 모드)", nil)
		listener.simulationStartTime = time.Now()
		listener.simulatedBlockHeight = listener.initialHeight
	} else {
		listener.logger.Info("Filecoin BlockListener 시작", nil)
	}

	contextWithCancel, cancelFunc := context.WithCancel(ctx)
	listener.cancelFunc = cancelFunc

	listener.waitGroup.Add(1)
	go func() {
		defer listener.waitGroup.Done()
		listener.pollBlocks(contextWithCancel)
	}()

	return nil
}

// Stop은 블록 리스너를 중지합니다.
func (listener *BlockListener) Stop() error {
	listener.logger.Info("Filecoin BlockListener 중지", nil)

	if listener.cancelFunc != nil {
		listener.cancelFunc()
	}

	listener.waitGroup.Wait()

	return nil
}

// RegisterWatcher는 특정 블록에 대한 Watcher를 등록합니다.
func (listener *BlockListener) RegisterWatcher(targetBlockHeight uint64, callback blockchain.WatcherCallback) {
	listener.watchersMutex.Lock()
	defer listener.watchersMutex.Unlock()

	listener.watchers[targetBlockHeight] = append(listener.watchers[targetBlockHeight], callback)

	listener.logger.Debug("Watcher 등록", map[string]interface{}{
		"target_block": targetBlockHeight,
	})
}

// pollBlocks는 주기적으로 블록 높이를 확인합니다.
func (listener *BlockListener) pollBlocks(ctx context.Context) {
	ticker := time.NewTicker(listener.pollInterval)
	defer ticker.Stop()

	listener.logger.Info("블록 폴링 시작", map[string]interface{}{
		"poll_interval": listener.pollInterval.String(),
		"simulation":    listener.simulationMode,
	})

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			listener.checkAndTriggerWatchers(ctx)
		}
	}
}

// checkAndTriggerWatchers는 현재 블록 높이를 확인하고 Watcher를 실행합니다.
func (listener *BlockListener) checkAndTriggerWatchers(ctx context.Context) {
	var currentBlockHeight uint64

	if listener.simulationMode {
		// 시뮬레이션 모드: 빠르게 블록 높이 증가 (Filecoin은 30초당 1블록)
		currentBlockHeight = listener.getSimulatedBlockHeight()
	} else {
		// 실제 모드: RPC로 체인 헤드 조회
		chainHead, err := listener.rpcClient.ChainHead(ctx)
		if err != nil {
			listener.logger.Error("체인 헤드 조회 실패", err, nil)
			return
		}
		currentBlockHeight = chainHead.Height
	}

	// Call external callback first so already-confirmed tasks are handled every tick
	if listener.processConfirmedTasksCallback != nil {
		if err := listener.processConfirmedTasksCallback(currentBlockHeight); err != nil {
			listener.logger.Error("processConfirmedTasksCallback 실행 실패", err, map[string]interface{}{
				"current_block": currentBlockHeight,
			})
		}
	}

	listener.watchersMutex.Lock()
	defer listener.watchersMutex.Unlock()

	// 현재 블록보다 낮거나 같은 모든 Watcher 실행
	for targetBlock, callbacks := range listener.watchers {
		if currentBlockHeight >= targetBlock {
			listener.logger.Info("Filecoin Watcher 트리거", map[string]interface{}{
				"chain":          "filecoin",
				"target_block":   targetBlock,
				"current_block":  currentBlockHeight,
				"callback_count": len(callbacks),
				"simulation":     listener.simulationMode,
			})

			for _, callback := range callbacks {
				if err := callback(currentBlockHeight); err != nil {
					listener.logger.Error("Watcher 실행 실패", err, map[string]interface{}{
						"target_block": targetBlock,
					})
				}
			}

			// 실행 완료된 Watcher 제거
			delete(listener.watchers, targetBlock)
		}
	}
}

// SetProcessConfirmedTasksCallback sets an external callback invoked every poll tick
func (listener *BlockListener) SetProcessConfirmedTasksCallback(cb func(currentBlockHeight uint64) error) {
	listener.processConfirmedTasksCallback = cb
}

// GetCurrentBlockHeight는 현재 블록 높이를 반환합니다.
// 시뮬레이션 모드에서는 시뮬레이션 블록 높이를 반환하고, 실제 모드에서는 RPC를 호출합니다.
func (listener *BlockListener) GetCurrentBlockHeight(ctx context.Context) (uint64, error) {
	if listener.simulationMode {
		return listener.getSimulatedBlockHeight(), nil
	}

	// 실제 모드: RPC 호출
	chainHead, err := listener.rpcClient.ChainHead(ctx)
	if err != nil {
		return 0, fmt.Errorf("체인 헤드 조회 실패: %w", err)
	}

	return chainHead.Height, nil
}

// getSimulatedBlockHeight는 시뮬레이션 모드에서 블록 높이를 계산합니다.
func (listener *BlockListener) getSimulatedBlockHeight() uint64 {
	// 블록 증가 속도 조절 (초당 증가하는 블록 수)
	// SIMULATION_BLOCK_SPEED_PER_SEC 환경변수로 설정 가능, 기본값 100
	blockSpeedPerSec := getSimulationBlockSpeedPerSec(100) // Filecoin 기본값: 1초당 100블록

	elapsed := time.Since(listener.simulationStartTime).Seconds()
	blocksElapsed := uint64(elapsed * float64(blockSpeedPerSec))

	newHeight := listener.initialHeight + blocksElapsed

	// 최대 블록 높이 제한 (5만 블록)
	maxHeight := listener.initialHeight + 50000
	if newHeight > maxHeight {
		newHeight = maxHeight
	}

	listener.simulatedBlockHeight = newHeight

	listener.logger.Info("시뮬레이션 블록 높이 업데이트", map[string]interface{}{
		"simulated_height":    newHeight,
		"elapsed_seconds":     elapsed,
		"blocks_elapsed":      blocksElapsed,
		"block_speed_per_sec": blockSpeedPerSec,
	})

	return newHeight
}

// getSimulationBlockSpeedPerSec는 시뮬레이션 모드에서 초당 증가하는 블록 수를 반환합니다.
// SIMULATION_BLOCK_SPEED_PER_SEC 환경변수로 설정 가능하며, 기본값은 defaultSpeed입니다.
func getSimulationBlockSpeedPerSec(defaultSpeed int) int {
	speedStr := os.Getenv("SIMULATION_BLOCK_SPEED_PER_SEC")
	if speedStr == "" {
		return defaultSpeed
	}

	speed, err := strconv.Atoi(speedStr)
	if err != nil {
		return defaultSpeed
	}

	if speed < 1 {
		return defaultSpeed
	}

	return speed
}
