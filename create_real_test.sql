-- 실제 온체인 테스트를 위한 간단한 작업 생성
INSERT INTO syncer_task (
    tx_uuid, 
    tx_type, 
    tx_message, 
    task_status, 
    tx_variables, 
    task_payload, 
    tx_currency, 
    tx_from, 
    tx_network, 
    to_address, 
    amount, 
    max_retries, 
    created_at, 
    updated_at
) VALUES (
    'real-onchain-test-1761792880',
    0, -- user_pool_deposit
    '실제 온체인 테스트 작업',
    0, -- pending
    '{"test": true, "real_onchain": true}',
    '{"type": "user_pool_deposit", "network": "ETH"}',
    'ETH',
    '0x1234567890123456789012345678901234567890',
    'ETH',
    '0x9876543210987654321098765432109876543210',
    '1000000000000000000', -- 1 ETH in wei
    3,
    NOW(),
    NOW()
);
