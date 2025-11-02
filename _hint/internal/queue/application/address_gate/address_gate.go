package address_gate

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrQueueFull = errors.New("address queue full")
)

type AddressGate struct {
	mu           sync.Mutex
	sem          map[string]chan struct{} // key별 세마포어(버퍼=1, 토큰=struct{}{})
	waiters      map[string]int           // key별 대기자 수(보유자는 포함하지 않음)
	globalQueued int                      // 전체 대기자 수 합계

	maxPerAddr int // 주소별 대기 상한
	globalCap  int // 전체 대기 상한
}

func NewAddressGate(maxPerAddr, globalCap int) *AddressGate {
	return &AddressGate{
		sem:        make(map[string]chan struct{}),
		waiters:    make(map[string]int),
		maxPerAddr: maxPerAddr,
		globalCap:  globalCap,
	}
}

func keyOf(network, from string) string {
	return fmt.Sprintf("%s|%s", network, from)
}

// Acquire: 주소별 동시 1개 실행, 초과는 대기. 대기 상한(주소/글로벌) 넘으면 ErrQueueFull.
// ctx 타임아웃/취소 시 획득 실패.
func (g *AddressGate) Acquire(ctx context.Context, network, from string) (func(), error) {
	if from == "" {
		// from이 없으면 의미 없는 게이트이므로 그냥 통과
		return func() {}, nil
	}
	key := keyOf(network, from)

	// 세마포어 준비 및 대기열 상한 검사/등록
	g.mu.Lock()
	ch, ok := g.sem[key]
	if !ok {
		ch = make(chan struct{}, 1)
		// 최초 생성 시 토큰 1개 투입 → 동시 1개 허용
		ch <- struct{}{}
		g.sem[key] = ch
	}

	// 대기열 상한 체크 (보유자는 waiters에 포함하지 않음)
	if g.waiters[key] >= g.maxPerAddr || g.globalQueued >= g.globalCap {
		g.mu.Unlock()
		return nil, ErrQueueFull
	}

	// 대기 등록
	g.waiters[key]++
	g.globalQueued++
	g.mu.Unlock()

	// 토큰 획득 대기 (보유자가 끝나면 토큰이 반환됨)
	select {
	case <-ctx.Done():
		// 대기 중 취소 → 대기자 카운트 되돌리기
		g.mu.Lock()
		g.waiters[key]--
		g.globalQueued--
		// 더 이상 대기자가 없고, 보유자도 없을 수 있으나(토큰은 채널에 남음) 메모리 정리는 대기자 0일 때만 시도
		if g.waiters[key] == 0 {
			// 채널 자체는 남겨둬도 무방하지만, 주소가 폭발적으로 생기는 환경이면 정리해도 됨
			// delete(g.sem, key) // 원하면 해제
		}
		g.mu.Unlock()
		return nil, ctx.Err()

	case <-ch:
		// 토큰 획득 성공 → 이제 실행 보유자
		g.mu.Lock()
		g.waiters[key]-- // 대기자에서 보유자로 전환
		g.globalQueued--
		g.mu.Unlock()
	}

	released := false
	release := func() {
		if released {
			return
		}
		released = true
		// 토큰 반납 → 다음 대기자(있다면)에게 권한이 넘어감
		select {
		case ch <- struct{}{}:
		default:
			// 이론상 발생 X (항상 비어 있어야 함)
		}
	}
	return release, nil
}

// 스냅샷(모니터링 용): 전체 대기자, key별 대기자 수 반환
func (g *AddressGate) Snapshot() (globalQ int, perKey map[string]int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	m := make(map[string]int, len(g.waiters))
	for k, v := range g.waiters {
		m[k] = v
	}
	return g.globalQueued, m
}
