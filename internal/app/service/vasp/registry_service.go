package vasp

import (
	"context"
	"fmt"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/service/codevasp"
)

// VaspInfo는 VASP의 정보를 담는 구조체입니다.
type VaspInfo struct {
	EntityID  string
	PublicKey string
	UpdatedAt time.Time
}

// GetPublicKey는 VASP의 공개키를 반환합니다.
func (v *VaspInfo) GetPublicKey() string {
	return v.PublicKey
}

// GetEntityID는 VASP의 Entity ID를 반환합니다.
func (v *VaspInfo) GetEntityID() string {
	return v.EntityID
}

// RegistryService는 VASP 레지스트리 조회 및 캐싱을 담당하는 서비스입니다.
type RegistryService struct {
	codeVaspService *codevasp.CodeVaspService
	logger          logger.Logger

	// 캐시: key = address (또는 entity_id), value = VaspInfo
	cache      map[string]*VaspInfo
	cacheMutex sync.RWMutex
	cacheTTL   time.Duration
}

// NewRegistryService는 새로운 RegistryService를 생성합니다.
func NewRegistryService(codeVaspService *codevasp.CodeVaspService, logger logger.Logger, cacheTTL time.Duration) *RegistryService {
	if cacheTTL <= 0 {
		cacheTTL = 1 * time.Hour // 기본값: 1시간
	}

	return &RegistryService{
		codeVaspService: codeVaspService,
		logger:          logger,
		cache:           make(map[string]*VaspInfo),
		cacheTTL:        cacheTTL,
	}
}

// LookupVaspByAddress는 주소를 통해 VASP 정보를 조회합니다.
// 캐시를 먼저 확인하고, 없으면 CodeVASP API를 호출합니다.
// 인터페이스 호환성을 위해 interface{}를 반환하지만 실제로는 *VaspInfo를 반환합니다.
func (s *RegistryService) LookupVaspByAddress(ctx context.Context, currency, address, network string) (interface{}, error) {
	cacheKey := fmt.Sprintf("%s:%s:%s", currency, network, address)

	// 캐시 확인
	s.cacheMutex.RLock()
	if cached, exists := s.cache[cacheKey]; exists {
		if time.Since(cached.UpdatedAt) < s.cacheTTL {
			s.cacheMutex.RUnlock()
			s.logger.Debug("VASP 정보 캐시 히트", map[string]interface{}{
				"cache_key": cacheKey,
				"entity_id": cached.EntityID,
			})
			return cached, nil
		}
	}
	s.cacheMutex.RUnlock()

	// 캐시 미스 - CodeVASP API 호출
	s.logger.Info("VASP 정보 조회 시작", map[string]interface{}{
		"currency": currency,
		"address":  address,
		"network":  network,
	})

	resp, err := s.codeVaspService.LookupVasp(ctx, currency, address, network)
	if err != nil {
		return nil, fmt.Errorf("VASP 조회 실패: %w", err)
	}

	if resp.Result != "SUCCESS" {
		return nil, fmt.Errorf("VASP 조회 실패: result=%s, reason=%s, msg=%s", resp.Result, resp.ReasonType, resp.ReasonMsg)
	}

	vaspInfo := &VaspInfo{
		EntityID:  resp.BeneficiaryVaspEntityId,
		PublicKey: resp.BeneficiaryVaspPubKey,
		UpdatedAt: time.Now(),
	}

	// 캐시 저장
	s.cacheMutex.Lock()
	s.cache[cacheKey] = vaspInfo
	s.cacheMutex.Unlock()

	s.logger.Info("VASP 정보 조회 완료", map[string]interface{}{
		"entity_id":  vaspInfo.EntityID,
		"public_key": vaspInfo.PublicKey[:20] + "...", // 로그에는 일부만 표시
	})

	return vaspInfo, nil
}

// LookupVaspByEntityID는 Entity ID를 통해 VASP 공개키를 조회합니다.
// 이 메서드는 Entity ID만 있을 때 사용하며, 주소를 통한 조회가 우선입니다.
// 주의: CodeVASP API는 Entity ID로 직접 조회하는 기능이 없을 수 있으므로,
// 이 메서드는 캐시에만 의존합니다.
// 인터페이스 호환성을 위해 interface{}를 반환하지만 실제로는 *VaspInfo를 반환합니다.
func (s *RegistryService) LookupVaspByEntityID(entityID string) (interface{}, error) {
	s.cacheMutex.RLock()
	defer s.cacheMutex.RUnlock()

	// 캐시에서 Entity ID로 검색
	for _, vaspInfo := range s.cache {
		if vaspInfo.EntityID == entityID {
			if time.Since(vaspInfo.UpdatedAt) < s.cacheTTL {
				return vaspInfo, nil
			}
		}
	}

	return nil, fmt.Errorf("Entity ID로 VASP 정보를 찾을 수 없습니다: %s (캐시에만 의존)", entityID)
}

// ClearCache는 캐시를 비웁니다.
func (s *RegistryService) ClearCache() {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()
	s.cache = make(map[string]*VaspInfo)
	s.logger.Info("VASP 레지스트리 캐시 초기화 완료", nil)
}

// GetCacheSize는 현재 캐시 크기를 반환합니다.
func (s *RegistryService) GetCacheSize() int {
	s.cacheMutex.RLock()
	defer s.cacheMutex.RUnlock()
	return len(s.cache)
}
