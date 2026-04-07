-- 1. Modify asp_device_models to hold benefit expiration
ALTER TABLE `asp_device_models` ADD COLUMN `benefit_expire_at` DATETIME NULL COMMENT '权益过期时间';

-- 2. Create asp_recharge_records table
CREATE TABLE IF NOT EXISTS `asp_recharge_records` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `created_at` DATETIME(3) NULL,
  `updated_at` DATETIME(3) NULL,
  `deleted_at` DATETIME(3) INDEX,
  `device_model_id` BIGINT UNSIGNED NOT NULL COMMENT '充值对象：设备类型ID',
  `client_benefit_id` BIGINT UNSIGNED NOT NULL COMMENT '充值时的权益快照ID',
  `amount` BIGINT NOT NULL COMMENT '充值金额(分)',
  `duration_days` INT NOT NULL COMMENT '增加的天数',
  `transaction_id` VARCHAR(100) NULL COMMENT '外部支付流水号',
  `operator_id` VARCHAR(100) NULL COMMENT '操作人ID',
  `remark` VARCHAR(255) NULL COMMENT '备注',
  INDEX `idx_recharge_device_model` (`device_model_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='权益充值记录表';

-- 3. Create asp_agent_template_extras table
CREATE TABLE IF NOT EXISTS `asp_agent_template_extras` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `created_at` DATETIME(3) NULL,
  `updated_at` DATETIME(3) NULL,
  `deleted_at` DATETIME(3) INDEX,
  `template_id` VARCHAR(32) NOT NULL COMMENT '模版ID',
  `description` TEXT COMMENT '描述',
  INDEX `idx_template_extras_template_id` (`template_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='模版扩展表';

-- Optional: Migrate existing data (This logic depends on how you want to distribute Client expiration to DeviceModels)
-- UPDATE `asp_device_models` dm
-- JOIN `asp_client_device_models` cdm ON dm.id = cdm.device_model_id -- This join path might be wrong, need to check relationships
-- JOIN `asp_clients` c ON ... 
-- SET dm.benefit_expire_at = c.benefit_expire_at;
