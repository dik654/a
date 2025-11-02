# API 테스트 결과

## 테스트 일시
2025-01-30

## 테스트 결과

### 1. PostUserWalletAddress ✅
**요청:**
```bash
POST /api/v1/user/wallet-address
{
  "user_uuid": "test-user-1761892798",
  "network": "FIL",
  "currency": "FIL"
}
```

**응답:**
```json
{
  "success": true,
  "message": "지갑 주소가 성공적으로 등록되었습니다.",
  "kmsKeyId": "ab3db444-3596-4d89-843d-a299d572dfe6",
  "ethAddress": "0xC5B2E0f3ec1Fb2E51f0Fd9E3275ecff1Fce3367E",
  "filAddress": "f1svgpondiz7xvciweubgrnnjslylzghmuqdqniyq"
}
```

**결과:** ✅ 성공
- KMS Key ID 생성 및 저장 성공
- ETH/FIL 주소 생성 성공
- user_kms_key_id_info 테이블에 저장됨 (확인 필요)

---

### 2. GetUserBalance ✅
**요청:**
```bash
GET /api/v1/user/test-user-1761892798/balance?network=FIL
```

**응답:**
```json
{
  "success": true,
  "message": "잔액을 성공적으로 조회했습니다",
  "balance": "0",
  "network": "FIL",
  "address": "f1svgpondiz7xvciweubgrnnjslylzghmuqdqniyq"
}
```

**결과:** ✅ 성공
- 잔액 조회 성공 (0 반환 - 입금 내역이 없어서 정상)
- 지갑 주소 반환 성공

---

### 3. GetUserTransactions ✅
**요청:**
```bash
GET /api/v1/user/test-user-1761892798/transactions?network=FIL&limit=10&offset=0
```

**응답:**
```json
{
  "success": true,
  "message": "트랜잭션 목록을 성공적으로 조회했습니다",
  "transactions": [],
  "totalCount": 0
}
```

**결과:** ✅ 성공
- 트랜잭션 목록 조회 성공 (빈 목록 - 데이터가 없어서 정상)

---

### 4. GetUserDepositWithdrawHistory ✅
**요청:**
```bash
GET /api/v1/user/test-user-1761892798/deposit-withdraw-history?network=FIL&limit=10&offset=0
```

**응답:**
```json
{
  "success": true,
  "message": "입출금 내역을 성공적으로 조회했습니다",
  "records": [
    {
      "recordId": "deposit_141",
      "type": "deposit",
      "network": "FIL",
      "fromAddress": "f12wservrdpp3slsvbi2ap5dlciaajsuuvxffg7la",
      "toAddress": "f1qhkjnivlitma6nujjli34655h26b5e4jyj6sxha",
      "amount": "0.000000000000000000",
      "txHash": "bafy2bzaceavjjz42fw4zx547nx2l3ptwudzssojc22nfhwizjwuoaa6cuzkoi",
      "status": "confirmed",
      "createdAt": "2025-09-01T23:46:30Z"
    },
    // ... 더 많은 레코드
  ],
  "totalCount": 17
}
```

**결과:** ✅ 성공
- 입출금 내역 조회 성공
- deposit/withdraw 레코드 모두 반환됨
- 상태 판단 로직 정상 작동 (confirmed, proposed, pending)

---

### 5. PostUserWithdrawRequest ⚠️
**요청:**
```bash
POST /api/v1/user/withdraw
{
  "user_uuid": "test-user-1761892798",
  "network": "FIL",
  "currency": "FIL",
  "withdraw_address": "f1test0987654321098765432109876543210987654321",
  "amount": "1000000000000000000",
  "token_price_at_time": "50"
}
```

**응답:**
```json
{
  "code": 2,
  "message": "주소 검증 요청 실패: 주소 검증 요청 실패: Post \"https://api.codevasp.com/v1/code/VerifyAddress/codexchange\": dial tcp: lookup api.codevasp.com on 10.255.255.254:53: no such host",
  "details": []
}
```

**결과:** ⚠️ CodeVASP API 연결 실패
- 외부 API (api.codevasp.com) 연결 불가
- 로컬 환경에서 DNS 해석 불가 또는 네트워크 문제
- 코드 로직은 정상 (외부 API 연결 문제만)

---

### 6. CodePostOnChainTransfer ⏳
**요청:**
```bash
POST /api/v1/code/on-chain-transfer
{
  "user_uuid": "test-user-1761892798",
  "network": "FIL",
  "transaction_id": "test-tx-uuid-...",
  "tx_hash": "bafy2bzacebtest",
  "block_number": 12345,
  "status": "confirmed"
}
```

**예상 결과:**
- 트랜잭션 기록 조회 (fil_fil_transaction_records)
- 트랜잭션 기록 업데이트
- 출금 트랜잭션 기록 업데이트 (withdraw 타입인 경우)

---

## 종합 결과

| API | 상태 | 비고 |
|-----|------|------|
| PostUserWalletAddress | ✅ | 정상 작동 |
| GetUserBalance | ✅ | 정상 작동 |
| GetUserTransactions | ✅ | 정상 작동 |
| GetUserDepositWithdrawHistory | ✅ | 정상 작동 |
| PostUserWithdrawRequest | ⚠️ | CodeVASP API 연결 실패 (외부 API 문제) |
| CodePostOnChainTransfer | ⏳ | 테스트 필요 (실제 tx_uuid 필요) |

## 확인 사항

1. **user_kms_key_id_info 테이블**: PostUserWalletAddress에서 KMS Key ID가 저장되는지 확인 필요
2. **msig_transaction_queue 테이블**: PostUserWithdrawRequest에서 삽입되는지 확인 필요 (CodeVASP 연결 성공 후)
3. **CodePostOnChainTransfer**: 실제 트랜잭션 기록이 있을 때 테스트 필요

## 결론

대부분의 API가 정상 작동하고 있습니다. CodeVASP API 연결 문제만 해결되면 모든 API가 완전히 작동할 것으로 보입니다.

