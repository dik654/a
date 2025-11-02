package ethereum

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/ethereum_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/service/blockchain"
)

// BlockListener는 Ethereum 블록체인을 모니터링합니다.
type BlockListener struct {
	rpcClient *ethereum_rpc.EthereumRPCClient
	logger    logger.Logger

	// Watchers
	watchers      map[uint64][]blockchain.WatcherCallback
	watchersMutex sync.RWMutex

	// Lifecycle
	cancelFunc context.CancelFunc
	waitGroup  sync.WaitGroup

	// Simulation mode
	simulationMode       bool
	simulatedBlockHeight uint64
	simulationStartTime  time.Time

	// Callback for processing confirmed tasks
	processConfirmedTasksCallback func(uint64) error

	// Poll interval
	pollInterval time.Duration
}

// NewBlockListener는 새로운 Ethereum BlockListener를 생성합니다.
func NewBlockListener(rpcClient *ethereum_rpc.EthereumRPCClient, logger logger.Logger, pollInterval time.Duration) (*BlockListener, error) {
	if rpcClient == nil {
		return nil, fmt.Errorf("Ethereum RPC 클라이언트가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	simulationMode := os.Getenv("SIMULATION_MODE") == "true"

	// 기본 폴링 간격 설정
	if pollInterval == 0 {
		pollInterval = 12 * time.Second // Ethereum 블록 생성 시간에 맞춤
	}

	return &BlockListener{
		rpcClient:            rpcClient,
		logger:               logger.WithField("component", "EthereumBlockListener"),
		watchers:             make(map[uint64][]blockchain.WatcherCallback),
		simulationMode:       simulationMode,
		simulatedBlockHeight: 9514063, // 시작 블록 높이
		simulationStartTime:  time.Now(),
		pollInterval:         pollInterval,
	}, nil
}

// Start는 블록 리스너를 시작합니다.
func (listener *BlockListener) Start(ctx context.Context) error {
	if listener.simulationMode {
		listener.logger.Info("Ethereum BlockListener 시작 (시뮬레이션 모드)", nil)
		// 시뮬레이션 모드에서는 시작 시 이미 확정된 작업들을 즉시 처리하기 위해 높은 블록 높이로 설정
		listener.simulatedBlockHeight = 10000000 // 충분히 높은 값으로 설정
	} else {
		listener.logger.Info("Ethereum BlockListener 시작", nil)
	}

	contextWithCancel, cancelFunc := context.WithCancel(ctx)
	listener.cancelFunc = cancelFunc

	// 시작 직후 즉시 한 번 체크하여 이미 확정된 작업들 처리
	listener.checkAndTriggerWatchers(contextWithCancel)

	listener.waitGroup.Add(1)
	go func() {
		defer listener.waitGroup.Done()
		listener.pollBlocks(contextWithCancel)
	}()

	return nil
}

// Stop은 블록 리스너를 중지합니다.
func (listener *BlockListener) Stop() error {
	listener.logger.Info("Ethereum BlockListener 중지", nil)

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

// SetProcessConfirmedTasksCallback은 확정된 작업들을 처리하는 콜백을 설정합니다.
func (listener *BlockListener) SetProcessConfirmedTasksCallback(callback func(uint64) error) {
	listener.processConfirmedTasksCallback = callback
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
		// 시뮬레이션 모드: 가짜 블록 높이 생성
		currentBlockHeight = listener.getSimulatedBlockHeight()
	} else {
		// 실제 모드: 기존 RPC 호출
		latestBlock, err := listener.rpcClient.GetLatestBlockNumber(ctx)
		if err != nil {
			listener.logger.Error("최신 블록 번호 조회 실패", err, nil)
			return
		}
		currentBlockHeight = latestBlock.Uint64()
	}

	// 이미 확정된 작업들을 처리하는 콜백이 있는지 확인
	// 이는 Finalizer의 processConfirmedTasks 함수를 호출하는 역할
	if listener.processConfirmedTasksCallback != nil {
		listener.logger.Debug("이미 확정된 작업들 처리 시도", map[string]interface{}{
			"current_block": currentBlockHeight,
			"simulation":    listener.simulationMode,
		})
		if err := listener.processConfirmedTasksCallback(currentBlockHeight); err != nil {
			listener.logger.Error("확정된 작업 처리 실패", err, map[string]interface{}{
				"current_block": currentBlockHeight,
			})
		}
	}

	listener.watchersMutex.Lock()
	defer listener.watchersMutex.Unlock()

	// 현재 블록보다 낮거나 같은 모든 Watcher 실행
	for targetBlock, callbacks := range listener.watchers {
		if currentBlockHeight >= targetBlock {
			listener.logger.Info("Ethereum Watcher 트리거", map[string]interface{}{
				"chain":          "ethereum",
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

// getSimulatedBlockHeight는 시뮬레이션 모드에서 가짜 블록 높이를 생성합니다.
func (listener *BlockListener) getSimulatedBlockHeight() uint64 {
	// 블록 증가 속도 조절 (초당 증가하는 블록 수)
	// SIMULATION_BLOCK_SPEED_PER_SEC 환경변수로 설정 가능, 기본값 10000
	blockSpeedPerSec := getSimulationBlockSpeedPerSec(10000) // Ethereum 기본값: 1초당 10000블록

	elapsed := time.Since(listener.simulationStartTime)

	blocksElapsed := uint64(elapsed.Seconds() * float64(blockSpeedPerSec))

	// 초기 블록 높이에서 경과 시간만큼 증가
	initialHeight := uint64(9514063) // 초기 블록 높이
	newHeight := initialHeight + blocksElapsed + 1

	// 최대 50000블록까지만 증가 (확정 블록 도달을 위해)
	if newHeight > initialHeight+50000 {
		newHeight = initialHeight + 50000
	}

	listener.simulatedBlockHeight = newHeight

	listener.logger.Info("시뮬레이션 블록 높이 업데이트", map[string]interface{}{
		"simulated_height":    newHeight,
		"elapsed_seconds":     elapsed.Seconds(),
		"blocks_elapsed":      blocksElapsed,
		"block_speed_per_sec": blockSpeedPerSec,
	})

	return newHeight
}

// GetCurrentBlockHeight는 현재 블록 높이를 반환합니다.
// 시뮬레이션 모드에서는 시뮬레이션 블록 높이를 반환하고, 실제 모드에서는 RPC를 호출합니다.
func (listener *BlockListener) GetCurrentBlockHeight(ctx context.Context) (uint64, error) {
	if listener.simulationMode {
		return listener.getSimulatedBlockHeight(), nil
	}

	// 실제 모드: RPC 호출
	latestBlock, err := listener.rpcClient.GetLatestBlockNumber(ctx)
	if err != nil {
		return 0, fmt.Errorf("최신 블록 번호 조회 실패: %w", err)
	}

	return latestBlock.Uint64(), nil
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
