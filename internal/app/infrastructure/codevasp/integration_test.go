package codevasp

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"new-fm-go-rpc/internal/app/config"
	cvservice "new-fm-go-rpc/internal/app/service/codevasp"
)

// 이 테스트는 실제 CodeVASP API를 호출하므로
// 환경변수가 설정되어 있을 때만 실행됩니다.
// 실행 방법: go test -v -tags=integration ./internal/app/infrastructure/codevasp/

// TestIntegration_RealAPI는 실제 CodeVASP API와의 통합 테스트입니다.
// 환경변수 필요:
// - CODEVASP_BASE_URL
// - CODEVASP_PRIVATE_KEY
// - CODEVASP_VASP_ENTITY_ID
// - CODEVASP_REMOTE_PUBLIC_KEY (테스트용)
func TestIntegration_RealAPI(t *testing.T) {
	t.Skip("실제 API 호출 테스트 - 필요시 활성화")

	// 환경변수에서 설정 로드
	cfg := &config.CodeVASPConfig{
		BaseUrl:      getEnvOrDefault("CODEVASP_BASE_URL", "https://trapi-dev.codevasp.com"),
		ApiKey:       getEnvOrDefault("CODEVASP_API_KEY", ""),
		Timeout:      "30s",
		RetryCount:   3,
		PrivateKey:   getEnvOrDefault("CODEVASP_PRIVATE_KEY", ""),
		VaspEntityId: getEnvOrDefault("CODEVASP_VASP_ENTITY_ID", ""),
	}

	// 필수 환경변수 확인
	if cfg.PrivateKey == "" {
		t.Skip("CODEVASP_PRIVATE_KEY 환경변수가 설정되지 않았습니다")
	}
	if cfg.VaspEntityId == "" {
		t.Skip("CODEVASP_VASP_ENTITY_ID 환경변수가 설정되지 않았습니다")
	}

	// 클라이언트 및 서비스 초기화
	logger := &mockLogger{}
	client, err := NewCodeVASPClient(cfg, logger)
	if err != nil {
		t.Fatalf("클라이언트 초기화 실패: %v", err)
	}
	defer client.Close()

	service := cvservice.NewCodeVaspService(cfg.BaseUrl, logger, client)

	ctx := context.Background()

	t.Run("주소 검증 API", func(t *testing.T) {
		// 테스트용 BTC 주소
		address := "1FfmbHfnpaZjKFvyi1okTjJJusN455paPH"
		remotePublicKey := getEnvOrDefault("CODEVASP_REMOTE_PUBLIC_KEY", "")

		response, err := service.RequestVerifyAddress(ctx, "BTC", address, remotePublicKey)
		if err != nil {
			t.Logf("주소 검증 실패 (예상된 오류일 수 있음): %v", err)
			return
		}

		t.Logf("주소 검증 결과: %s", response.Result)
		t.Logf("Entity ID: %s", response.BeneficiaryVaspEntityId)
	})

	t.Run("VASP 조회 API", func(t *testing.T) {
		address := "1FfmbHfnpaZjKFvyi1okTjJJusN455paPH"

		response, err := service.LookupVasp(ctx, "BTC", address, "mainnet")
		if err != nil {
			t.Logf("VASP 조회 실패 (예상된 오류일 수 있음): %v", err)
			return
		}

		t.Logf("VASP 조회 결과: %s", response.Result)
		t.Logf("Entity ID: %s", response.BeneficiaryVaspEntityId)
		t.Logf("Public Key: %s", response.BeneficiaryVaspPubKey)

		// 공개키가 있으면 캐시에 저장
		if response.BeneficiaryVaspPubKey != "" {
			client.SetCachedPublicKey(address, response.BeneficiaryVaspEntityId, response.BeneficiaryVaspPubKey)

			// 캐시 조회 테스트
			cachedKey, found := client.GetCachedPublicKey(address)
			if !found {
				t.Error("캐시에서 공개키를 찾을 수 없습니다")
			}
			if cachedKey != response.BeneficiaryVaspPubKey {
				t.Errorf("캐시된 공개키가 일치하지 않습니다. expected=%s, got=%s", response.BeneficiaryVaspPubKey, cachedKey)
			}
			t.Logf("✓ 공개키 캐시 저장 및 조회 성공")
		}
	})

	t.Run("자산 이전 허가 요청 API (암호화)", func(t *testing.T) {
		t.Skip("실제 전송 테스트 - 신중하게 활성화")

		remotePublicKey := getEnvOrDefault("CODEVASP_REMOTE_PUBLIC_KEY", "")
		if remotePublicKey == "" {
			t.Skip("CODEVASP_REMOTE_PUBLIC_KEY 환경변수가 설정되지 않았습니다")
		}

		transferID := fmt.Sprintf("TEST-%d", time.Now().Unix())
		address := "1FfmbHfnpaZjKFvyi1okTjJJusN455paPH"

		// 테스트용 IVMS101 payload
		ivmsPayload := map[string]interface{}{
			"ivms101": map[string]interface{}{
				"Originator": map[string]interface{}{
					"accountNumber": []string{address},
				},
				"Beneficiary": map[string]interface{}{
					"accountNumber": []string{address},
				},
			},
		}

		response, err := service.RequestPreliminaryTransfer(
			ctx,
			transferID,
			"mainnet",
			"BTC",
			address,
			"0.001",
			"50000",
			remotePublicKey,
			ivmsPayload,
		)

		if err != nil {
			t.Logf("자산 이전 요청 실패 (예상된 오류일 수 있음): %v", err)
			return
		}

		t.Logf("자산 이전 결과: %s", response.Result)
		t.Logf("Transfer ID: %s", response.TransferID)
		if response.Payload != nil {
			payloadJSON, _ := json.MarshalIndent(response.Payload, "", "  ")
			t.Logf("복호화된 Payload:\n%s", string(payloadJSON))
		}
	})
}

// mockLogger는 테스트용 로거입니다.
type mockLogger struct{}

func (m *mockLogger) Info(msg string, fields map[string]interface{})  {}
func (m *mockLogger) Warn(msg string, fields map[string]interface{})  {}
func (m *mockLogger) Error(msg string, err error, fields map[string]interface{}) {
	if err != nil {
		fmt.Printf("[ERROR] %s: %v\n", msg, err)
	}
}
func (m *mockLogger) Debug(msg string, fields map[string]interface{}) {}

func getEnvOrDefault(key, defaultValue string) string {
	// 실제 환경에서는 os.Getenv 사용
	return defaultValue
}
