# API 테스트 결과

## 테스트 일시
2024-10-31

## 테스트 결과 요약

### ✅ 성공한 API
1. **PostUserWalletAddress** - 사용자 지갑 주소 등록
   - 상태: 성공
   - 응답 예시:
   ```json
   {
     "success": true,
     "message": "지갑 주소가 성공적으로 등록되었습니다.",
     "kmsKeyId": "ac55f641-c243-4935-8651-9bc89f095ba9",
     "ethAddress": "0x35ae42d6206e8a8B6e57dAf6dC2648903F50145A",
     "filAddress": "f1kuyeca3f4d3hxijthmlrx6tz7x7bepvfex5shpy"
   }
   ```

### ❌ 실패한 API 및 원인

2. **GetUserBalance** - 사용자 잔액 조회
   - 상태: 실패
   - 오류: `Table 'filmountain_ledger.deposit_transaction_records' doesn't exist`
   - 원인: `deposit_transaction_records` 테이블이 없음

3. **GetUserTransactions** - 사용자 트랜잭션 조회
   - 상태: 실패
   - 오류: `Table 'filmountain_ledger.transaction_records' doesn't exist`
   - 원인: `transaction_records` 테이블이 없음

4. **GetUserDepositWithdrawHistory** - 입출금 내역 조회
   - 상태: 실패
   - 오류: `Table 'filmountain_ledger.deposit_transaction_records' doesn't exist`
   - 원인: `deposit_transaction_records` 테이블이 없음

5. **PostUserWithdrawRequest** - 사용자 출금 요청
   - 상태: 실패
   - 오류: `dial tcp: lookup api.codevasp.com on 10.255.255.254:53: no such host`
   - 원인: CodeVASP 외부 API 서비스 연결 불가 (실제 서비스가 없거나 네트워크 문제)

6. **CodePostOnChainTransfer** - 온체인 전송 처리
   - 미테스트 (transaction_id가 필요함, PostUserWithdrawRequest가 실패하여 테스트 불가)

## 필요한 DB 테이블

다음 테이블들이 필요합니다:

1. **transaction_records**
   - 컬럼: id, transaction_id, user_id, type, network, from_address, to_address, amount, tx_hash, block_number, status, created_at, updated_at

2. **deposit_transaction_records**
   - 컬럼: id, deposit_id, user_id, network, from_address, to_address, amount, tx_hash, block_number, confirmation_count, required_confirmations, status, created_at, updated_at

3. **withdraw_transaction_records**
   - 컬럼: id, withdraw_id, user_id, network, from_address, to_address, amount, tx_hash, block_number, confirmation_count, required_confirmations, status, created_at, updated_at

4. **company_fee_info**
   - 컬럼: currency, current_deposit_fee, current_withdraw_fee, current_repay_fee 등

5. **company_msig_info**
   - 컬럼: network, chain_id, hot_msig_address, cold_msig_address

6. **msig_transaction_queue**
   - 컬럼: msig_address, transaction_id, proposer_address, to_address, amount, status, created_at, updated_at

7. **user_deposit_info**
   - 컬럼: user_uuid, network, currency, user_total_balance, user_locked_balance, user_withdrawable_balance, user_withdrawn_balance, user_total_rewards

## 테스트 명령어

```bash
# 1. 지갑 주소 등록
curl -X POST "http://localhost:6000/api/v1/user/wallet-address" \
  -H "Content-Type: application/json" \
  -d '{"user_uuid": "test-user-1761891172", "network": "ETH", "currency": "ETH"}'

# 2. 잔액 조회 (테이블 필요)
curl -X GET "http://localhost:6000/api/v1/user/test-user-1761891172/balance?network=ETH"

# 3. 트랜잭션 조회 (테이블 필요)
curl -X GET "http://localhost:6000/api/v1/user/test-user-1761891172/transactions?network=ETH&limit=10&offset=0"

# 4. 입출금 내역 조회 (테이블 필요)
curl -X GET "http://localhost:6000/api/v1/user/test-user-1761891172/deposit-withdraw-history?network=ETH&limit=10&offset=0"
```

