# API 테스트 명령어 모음

기본 서버 주소: `http://localhost:6000` (HTTP_PORT 기본값)
테스트용 UUID: `test-user-uuid-12345` (실제 테스트 시 변경 필요)

## 1. 사용자 지갑 주소 등록 (PostUserWalletAddress)

### curl 명령어
```bash
curl -X POST "http://localhost:6000/api/v1/user/test-user-uuid-12345/wallet-address" \
  -H "Content-Type: application/json" \
  -d '{
    "user_uuid": "test-user-uuid-12345",
    "network": "ETH"
  }'
```

### Postman 설정
- **Method**: POST
- **URL**: `http://localhost:6000/api/v1/user/{{user_uuid}}/wallet-address`
- **Headers**: 
  - `Content-Type: application/json`
- **Body** (raw JSON):
```json
{
  "user_uuid": "test-user-uuid-12345",
  "network": "ETH"
}
```

---

## 2. 사용자 출금 요청 (PostUserWithdrawRequest)

### curl 명령어
```bash
curl -X POST "http://localhost:6000/api/v1/user/withdraw" \
  -H "Content-Type: application/json" \
  -d '{
    "user_uuid": "test-user-uuid-12345",
    "from_address": "0x1234567890123456789012345678901234567890",
    "to_address": "0x9876543210987654321098765432109876543210",
    "amount": "1000000000000000000",
    "network": "ETH",
    "memo": "test withdraw",
    "currency": "ETH",
    "withdraw_address": "0x9876543210987654321098765432109876543210",
    "token_price_at_time": "2000"
  }'
```

### Postman 설정
- **Method**: POST
- **URL**: `http://localhost:6000/api/v1/user/withdraw`
- **Headers**: 
  - `Content-Type: application/json`
- **Body** (raw JSON):
```json
{
  "user_uuid": "test-user-uuid-12345",
  "from_address": "0x1234567890123456789012345678901234567890",
  "to_address": "0x9876543210987654321098765432109876543210",
  "amount": "1000000000000000000",
  "network": "ETH",
  "memo": "test withdraw",
  "currency": "ETH",
  "withdraw_address": "0x9876543210987654321098765432109876543210",
  "token_price_at_time": "2000"
}
```

---

## 3. 사용자 트랜잭션 조회 (GetUserTransactions)

### curl 명령어
```bash
# 기본 조회
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/transactions?network=ETH&limit=10&offset=0"

# 상태 필터 포함
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/transactions?network=ETH&status=verified&limit=10&offset=0"
```

### Postman 설정
- **Method**: GET
- **URL**: `http://localhost:6000/api/v1/user/{{user_uuid}}/transactions`
- **Params**:
  - `network`: ETH (또는 FIL)
  - `status`: verified (옵션)
  - `limit`: 10
  - `offset`: 0

---

## 4. 사용자 잔액 조회 (GetUserBalance)

### curl 명령어
```bash
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/balance?network=ETH"
```

### Postman 설정
- **Method**: GET
- **URL**: `http://localhost:6000/api/v1/user/{{user_uuid}}/balance`
- **Params**:
  - `network`: ETH (또는 FIL)

---

## 5. 사용자 입출금 내역 조회 (GetUserDepositWithdrawHistory)

### curl 명령어
```bash
# 전체 조회
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/deposit-withdraw-history?network=ETH&limit=10&offset=0"

# 입금만 조회
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/deposit-withdraw-history?network=ETH&type=deposit&limit=10&offset=0"

# 출금만 조회
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/deposit-withdraw-history?network=ETH&type=withdraw&limit=10&offset=0"
```

### Postman 설정
- **Method**: GET
- **URL**: `http://localhost:6000/api/v1/user/{{user_uuid}}/deposit-withdraw-history`
- **Params**:
  - `network`: ETH (또는 FIL)
  - `type`: deposit 또는 withdraw (옵션, 빈 값이면 전체)
  - `limit`: 10
  - `offset`: 0

---

## 6. 온체인 전송 처리 (CodePostOnChainTransfer)

### curl 명령어
```bash
curl -X POST "http://localhost:6000/api/v1/code/on-chain-transfer" \
  -H "Content-Type: application/json" \
  -d '{
    "user_uuid": "test-user-uuid-12345",
    "from_address": "0x1234567890123456789012345678901234567890",
    "to_address": "0x9876543210987654321098765432109876543210",
    "amount": "1000000000000000000",
    "network": "ETH",
    "transaction_id": "test-tx-uuid-12345",
    "tx_hash": "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
    "block_number": 12345,
    "status": "confirmed"
  }'
```

### Postman 설정
- **Method**: POST
- **URL**: `http://localhost:6000/api/v1/code/on-chain-transfer`
- **Headers**: 
  - `Content-Type: application/json`
- **Body** (raw JSON):
```json
{
  "user_uuid": "test-user-uuid-12345",
  "from_address": "0x1234567890123456789012345678901234567890",
  "to_address": "0x9876543210987654321098765432109876543210",
  "amount": "1000000000000000000",
  "network": "ETH",
  "transaction_id": "test-tx-uuid-12345",
  "tx_hash": "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
  "block_number": 12345,
  "status": "confirmed"
}
```

---

## 테스트 시나리오

### 1단계: 지갑 주소 등록
```bash
curl -X POST "http://localhost:6000/api/v1/user/test-user-uuid-12345/wallet-address" \
  -H "Content-Type: application/json" \
  -d '{"user_uuid": "test-user-uuid-12345", "network": "ETH"}'
```

응답 예시:
```json
{
  "success": true,
  "message": "지갑 주소가 성공적으로 등록되었습니다.",
  "kms_key_id": "arn:aws:kms:...",
  "eth_address": "0x...",
  "fil_address": "f1..."
}
```

### 2단계: 잔액 조회
```bash
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/balance?network=ETH"
```

### 3단계: 출금 요청
```bash
curl -X POST "http://localhost:6000/api/v1/user/withdraw" \
  -H "Content-Type: application/json" \
  -d '{
    "user_uuid": "test-user-uuid-12345",
    "from_address": "0x1234567890123456789012345678901234567890",
    "to_address": "0x9876543210987654321098765432109876543210",
    "amount": "1000000000000000000",
    "network": "ETH",
    "currency": "ETH",
    "withdraw_address": "0x9876543210987654321098765432109876543210",
    "token_price_at_time": "2000"
  }'
```

### 4단계: 트랜잭션 조회
```bash
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/transactions?network=ETH&limit=10&offset=0"
```

### 5단계: 입출금 내역 조회
```bash
curl -X GET "http://localhost:6000/api/v1/user/test-user-uuid-12345/deposit-withdraw-history?network=ETH&limit=10&offset=0"
```

---

## Postman Collection 변수

Postman에서 사용할 수 있는 변수들:

- `{{base_url}}`: `http://localhost:6000`
- `{{user_uuid}}`: `test-user-uuid-12345`
- `{{network}}`: `ETH` 또는 `FIL`

---

## 주의사항

1. **서버 실행 확인**: API를 테스트하기 전에 서버가 실행 중인지 확인하세요.
   ```bash
   # 서버 실행 확인
   curl http://localhost:6000/health  # health check 엔드포인트가 있다면
   ```

2. **데이터베이스 연결**: 모든 API는 데이터베이스 연결이 필요합니다.

3. **필수 필드**: 
   - `PostUserWithdrawRequest`의 `currency`, `withdraw_address`, `token_price_at_time`은 필수입니다.
   - `CodePostOnChainTransfer`의 `transaction_id`는 필수입니다.

4. **UUID 형식**: 실제 테스트 시에는 유효한 UUID 형식을 사용하세요.

5. **주소 형식**: 
   - Ethereum 주소는 `0x`로 시작하는 42자리 hex 문자열입니다.
   - Filecoin 주소는 `f1` 또는 `f3`로 시작합니다.

