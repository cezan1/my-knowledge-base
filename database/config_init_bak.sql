-- ============================================ 
--          配置初始化文件模板
-- ============================================ 
-- 使用说明：
-- 1. 将此文件复制并重命名为 config_init.sql
-- 2. 填写以下变量的值（替换占位符）
-- 3. 重启数据库容器或手动执行此SQL
-- 4. 配置会自动更新（只有值变化时才更新）
-- ============================================ 

-- ============================================ 
-- 配置项说明：
-- ai_models        - AI模型列表，JSON数组格式
-- api_key          - 阿里云百炼API密钥（格式：sk-xxx）
-- access_key_id    - 阿里云AccessKey ID
-- access_key_secret- 阿里云AccessKey Secret
-- ============================================ 

-- ============================================ 
-- 使用前请填写以下变量 （填入以下变量值即可）
-- ============================================ 
SET @ai_models = '["xxx模型英文名1", "xxx模型英文名2", "xxx模型英文名3", "xxx模型英文名4", "xxx模型英文名5"]'; 
SET @api_key = 'sk-请替换为你的百炼API密钥'; 
SET @access_key_id = '请替换为你的阿里云AccessKeyID'; 
SET @access_key_secret = '请替换为你的阿里云AccessKeySecret'; 

-- ============================================ 
-- 执行插入/更新操作 （仅需修改上方变量，下面无需修改）
-- ============================================ 
USE knowledge_base; 

INSERT INTO configurations (config_key, config_value, description) VALUES 
    ('ai_models', @ai_models, 'AI模型列表配置'), 
    ('api_key', @api_key, '百炼API密钥'), 
    ('access_key_id', @access_key_id, '阿里云AccessKeyID'), 
    ('access_key_secret', @access_key_secret, '阿里云AccessKeySecret') 
ON DUPLICATE KEY UPDATE 
    config_value = IF(config_value <> VALUES(config_value), VALUES(config_value), config_value), 
    description = IF(description <> VALUES(description), VALUES(description), description);

-- ============================================ 
-- 执行成功后会输出更新的行数
-- 如果值没有变化，不会触发更新
-- ============================================