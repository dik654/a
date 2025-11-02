package blockchain

import (
	"context"
)

// BlockListener는 블록체인의 새로운 블록을 모니터링합니다.
type BlockListener interface {
	// Start는 블록 리스너를 시작합니다.
	Start(ctx context.Context) error

	// Stop은 블록 리스너를 중지합니다.
	Stop() error

	// RegisterWatcher는 특정 블록 높이에 도달했을 때 실행할 콜백을 등록합니다.
	RegisterWatcher(targetBlockHeight uint64, callback WatcherCallback)
}

// WatcherCallback은 블록이 확정되었을 때 실행되는 콜백 함수입니다.
type WatcherCallback func(currentBlockHeight uint64) error
