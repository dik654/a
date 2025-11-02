# DB 스키마 기반 코드 수정 요약

## 완료된 수정사항

### 1. company_fee_info ✅
- ✅ `current_borrow_fee`, `current_repay_fee` 필드 추가
- ✅ `future_borrow_fee`, `future_repay_fee` 필드 추가

### 2. company_msig_info ✅
- ✅ `propose_admin_address`, `approve_admin_address` 필드 추가

### 3. Transaction Records (이미 완료)
- ✅ `fil_fil_transaction_records` 구조에 맞춤
- ✅ `fil_fil_deposit_transaction_records` 구조에 맞춤
- ✅ `fil_fil_withdraw_transaction_records` 구조에 맞춤

## 진행 중인 수정사항

### 4. msig_transaction_queue
- ⚠️ 구조가 완전히 변경됨:
  - PRIMARY KEY: `tx_uuid` (varchar(64))
  - 필드: `tx_uuid`, `user_uuid`, `transfer_id`, `created_at`, `network`, `currency`, `tx_type`, `opposite_vasp`, `tx_id`, `from_address`, `to_address`, `requested_amount`, `trade_price`, `approval_status`, `high_value_withdrawal_reason`
  - 기존: `id`, `msig_address`, `transaction_id`, `proposer_address`, `method`, `params`, `tx_hash`, `block_number`, `status`, `approval_count`, `required_approvals`, `updated_at`

### 5. user_kms_key_id_info
- ⚠️ KMS key ID를 저장하는 테이블이지만 현재 Repository가 없음
- 테이블 구조:
  - `id`, `user_uuid`, `network`
  - `deposit_key_id`, `deposit_key_id_created_at`, `deposit_key_id_updated_at`
  - `repay_key_id`, `repay_key_id_created_at`, `repay_key_id_updated_at`
- 현재 코드에서는 "메모리에만 저장"이라고 되어 있으나, 실제로는 이 테이블에 저장해야 함

### 6. user_deposit_info
- 확인 필요: 현재 Repository가 존재하는지 확인

## 다음 단계

1. `msig_transaction_queue_repository.go` 완전 재작성
2. `user_kms_key_id_info` Repository 생성
3. `PostUserWithdrawRequest`에서 `msig_transaction_queue` 삽입 로직 수정
4. `user_kms_key_id_info` 저장 로직 추가

