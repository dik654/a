#!/bin/bash

# filmountain_ledger 데이터베이스의 전체 테이블 목록과 스키마를 출력하는 스크립트

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-3306}"
DB_USER="${DB_USER:-root}"
DB_PASS="${DB_PASS:-}"
DB_NAME="filmountain_ledger"

echo "=== 데이터베이스: $DB_NAME ==="
echo ""

# MySQL/MariaDB 명령어
if [ -z "$DB_PASS" ]; then
    MYSQL_CMD="mysql -h $DB_HOST -P $DB_PORT -u $DB_USER"
else
    MYSQL_CMD="mysql -h $DB_HOST -P $DB_PORT -u $DB_USER -p$DB_PASS"
fi

echo "=== 1. 전체 테이블 목록 ==="
$MYSQL_CMD $DB_NAME -e "SHOW TABLES;" 2>/dev/null || echo "테이블 목록 조회 실패"

echo ""
echo "=== 2. 테이블별 상세 정보 ==="
$MYSQL_CMD $DB_NAME -e "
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
    TABLE_SCHEMA = '$DB_NAME'
ORDER BY 
    TABLE_NAME, ORDINAL_POSITION;
" 2>/dev/null || echo "스키마 조회 실패"

echo ""
echo "=== 3. 각 테이블의 CREATE TABLE 문 ==="
TABLES=$($MYSQL_CMD $DB_NAME -e "SHOW TABLES;" -s -N 2>/dev/null)

if [ -n "$TABLES" ]; then
    for TABLE in $TABLES; do
        echo ""
        echo "--- Table: $TABLE ---"
        $MYSQL_CMD $DB_NAME -e "SHOW CREATE TABLE \`$TABLE\`\G" 2>/dev/null || echo "테이블 $TABLE 조회 실패"
    done
fi

