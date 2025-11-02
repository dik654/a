package application

import "fm-go-rpc/types"

// BlockListeners: types 패키지에 전역 map과 Mutex가 있다고 가정
//   var BlockListeners = map[string]map[uint64][]func() error{}
//   var BlockListenersMu sync.Mutex

// 리스너 등록 (키: 체인/블록번호)
func RegisterBlockListener(chain string, blockNum uint64, cb func() error) {
	types.BlockListenersMu.Lock()
	defer types.BlockListenersMu.Unlock()

	if types.BlockListeners == nil {
		types.BlockListeners = make(map[string]map[uint64][]func() error)
	}
	if _, ok := types.BlockListeners[chain]; !ok {
		types.BlockListeners[chain] = make(map[uint64][]func() error)
	}
	types.BlockListeners[chain][blockNum] = append(types.BlockListeners[chain][blockNum], cb)
}
