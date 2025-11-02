-- FIL (Filecoin) 지원 추가
INSERT INTO supported_assets (network, currency, token_address, decimals, is_enabled)
VALUES ('filecoin', 'FIL', '', 18, true)
ON DUPLICATE KEY UPDATE is_enabled = true;

-- 확인
SELECT * FROM supported_assets WHERE currency = 'FIL';
