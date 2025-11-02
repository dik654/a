-- filmountain_ledger 데이터베이스의 전체 테이블 목록 조회
SHOW TABLES;

-- 특정 테이블의 상세 스키마 조회 (각 테이블마다 실행)
SHOW CREATE TABLE user_wallet_address_info;
SHOW CREATE TABLE company_fee_info;
SHOW CREATE TABLE company_msig_info;
SHOW CREATE TABLE transaction_records;
SHOW CREATE TABLE deposit_transaction_records;
SHOW CREATE TABLE withdraw_transaction_records;
SHOW CREATE TABLE msig_transaction_queue;
SHOW CREATE TABLE user_deposit_info;

-- 또는 모든 테이블의 구조를 한 번에 조회
SELECT 
    TABLE_NAME,
    COLUMN_NAME,
    DATA_TYPE,
    IS_NULLABLE,
    COLUMN_DEFAULT,
    COLUMN_KEY,
    EXTRA,
    COLUMN_TYPE
FROM 
    INFORMATION_SCHEMA.COLUMNS
WHERE 
    TABLE_SCHEMA = 'filmountain_ledger'
ORDER BY 
    TABLE_NAME, ORDINAL_POSITION;

