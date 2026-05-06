USE knowledge_base;
INSERT INTO configurations (config_key, config_value, description) 
VALUES ('ai_models', '["deepseek-v3.2", "qwen3.5-122b-a10b", "qwen3-72b-chat", "qwen3-14b-chat", "qwen3-7b-chat"]', 'AI模型列表配置') 
ON DUPLICATE KEY UPDATE config_value = VALUES(config_value);