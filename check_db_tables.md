# DB 테이블 구조 확인 필요

현재 코드가 기대하는 테이블 구조와 실제 DB 구조를 비교해야 합니다.

## 필요한 테이블 및 컬럼 정보

### 1. user_wallet_address_info
현재 코드가 기대하는 컬럼:
- user_uuid (VARCHAR)
- network (VARCHAR)
- kms_key_id (VARCHAR)
- eth_address (VARCHAR)
- fil_address (VARCHAR)
- created_at (TIMESTAMP)
- updated_at (TIMESTAMP)

### 2. company_fee_info
필요한 컬럼:
- currency (VARCHAR)
- current_deposit_fee (DECIMAL)
- current_withdraw_fee (DECIMAL)
- current_repay_fee (DECIMAL)
- 등

### 3. company_msig_info
필요한 컬럼:
- network (VARCHAR)
- chain_id (BIGINT)
- hot_msig_address (VARCHAR)
- cold_msig_address (VARCHAR)

### 4. transaction_records
필요한 컬럼:
- transaction_id (VARCHAR)
- user_id (VARCHAR)
- type (VARCHAR)
- network (VARCHAR)
- from_address (VARCHAR)
- to_address (VARCHAR)
- amount (VARCHAR)
- tx_hash (VARCHAR, NULL)
- block_number (BIGINT UNSIGNED, NULL)
- status (VARCHAR)
- created_at (TIMESTAMP)
- updated_at (TIMESTAMP)

### 5. withdraw_transaction_records
필요한 컬럼:
- withdraw_id (VARCHAR)
- user_id (VARCHAR)
- network (VARCHAR)
- from_address (VARCHAR)
- to_address (VARCHAR)
- amount (VARCHAR)
- status (VARCHAR)
- created_at (TIMESTAMP)
- updated_at (TIMESTAMP)

### 6. msig_transaction_queue
필요한 컬럼:
- msig_address (VARCHAR)
- transaction_id (VARCHAR)
- proposer_address (VARCHAR)
- to_address (VARCHAR)
- amount (VARCHAR)
- status (VARCHAR)
- created_at (TIMESTAMP)
- updated_at (TIMESTAMP)

### 7. user_deposit_info
필요한 컬럼:
- user_uuid (VARCHAR)
- network (VARCHAR)
- currency (VARCHAR)
- user_total_balance (DECIMAL)
- user_locked_balance (DECIMAL)
- user_withdrawable_balance (DECIMAL)
- user_withdrawn_balance (DECIMAL)
- user_total_rewards (DECIMAL)

## 다음 SQL 쿼리로 테이블 구조 확인

\`\`\`sql
-- 각 테이블의 구조 확인
SHOW CREATE TABLE user_wallet_address_info;
SHOW CREATE TABLE company_fee_info;
SHOW CREATE TABLE company_msig_info;
SHOW CREATE TABLE transaction_records;
SHOW CREATE TABLE withdraw_transaction_records;
SHOW CREATE TABLE msig_transaction_queue;
SHOW CREATE TABLE user_deposit_info;
\`\`\`

또는

\`\`\`sql
DESCRIBE user_wallet_address_info;
DESCRIBE company_fee_info;
DESCRIBE company_msig_info;
DESCRIBE transaction_records;
DESCRIBE withdraw_transaction_records;
DESCRIBE msig_transaction_queue;
DESCRIBE user_deposit_info;
\`\`\`
