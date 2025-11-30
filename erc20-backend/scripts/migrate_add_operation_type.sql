-- 数据库迁移脚本：为 balance_history 表添加 operation_type 字段
-- 执行方法：mysql -u root -p erc20_tracker < scripts/migrate_add_operation_type.sql

-- 检查字段是否存在，如果不存在则添加
SET @dbname = DATABASE();
SET @tablename = 'balance_history';
SET @columnname = 'operation_type';
SET @preparedStatement = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS
    WHERE
      (TABLE_SCHEMA = @dbname)
      AND (TABLE_NAME = @tablename)
      AND (COLUMN_NAME = @columnname)
  ) > 0,
  'SELECT 1', -- 字段已存在，不执行任何操作
  CONCAT('ALTER TABLE ', @tablename, ' ADD COLUMN ', @columnname, ' VARCHAR(20) NOT NULL DEFAULT ''transfer'' COMMENT ''操作类型: mint/burn/transfer'' AFTER amount')
));
PREPARE alterIfNotExists FROM @preparedStatement;
EXECUTE alterIfNotExists;
DEALLOCATE PREPARE alterIfNotExists;

-- 根据 from_address 和 to_address 更新现有记录的操作类型
-- Mint: from_address 为零地址
UPDATE balance_history 
SET operation_type = 'mint' 
WHERE from_address = '0x0000000000000000000000000000000000000000' 
  AND to_address != '0x0000000000000000000000000000000000000000';

-- Burn: to_address 为零地址
UPDATE balance_history 
SET operation_type = 'burn' 
WHERE to_address = '0x0000000000000000000000000000000000000000' 
  AND from_address != '0x0000000000000000000000000000000000000000';

-- Transfer: from_address 和 to_address 都不是零地址
UPDATE balance_history 
SET operation_type = 'transfer' 
WHERE from_address != '0x0000000000000000000000000000000000000000' 
  AND to_address != '0x0000000000000000000000000000000000000000';

-- 添加索引以提高查询性能
CREATE INDEX IF NOT EXISTS idx_operation_type ON balance_history(operation_type);

SELECT 'Migration completed: operation_type column added and existing data updated' AS result;

