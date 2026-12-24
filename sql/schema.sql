-- 基于区块链的信阳毛尖茶叶全生命周期溯源系统 —— MySQL 8.0 建表脚本
-- 对应论文 5.2 数据结构设计（7 张核心表）+ 用户/消费者审核记录表 tea_audit
CREATE DATABASE IF NOT EXISTS teatrace DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE teatrace;

CREATE TABLE IF NOT EXISTS `user` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(64) NOT NULL COMMENT '账号',
  `password` VARCHAR(128) NOT NULL COMMENT '密码哈希',
  `role` VARCHAR(20) NOT NULL COMMENT 'farmer/processor/logistics/consumer/admin',
  `region` VARCHAR(128) DEFAULT NULL COMMENT '所属产区',
  `contact` VARCHAR(64) DEFAULT NULL COMMENT '联系方式',
  `audit_status` TINYINT NOT NULL DEFAULT 1 COMMENT '0待审核 1通过 2驳回',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户信息表';

CREATE TABLE IF NOT EXISTS `tea_land` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `land_code` VARCHAR(64) NOT NULL COMMENT '唯一地块编码',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '关联茶农',
  `origin_village` VARCHAR(128) NOT NULL COMMENT '产地村镇',
  `altitude` DECIMAL(10,2) DEFAULT 0 COMMENT '海拔高度',
  `land_area` DECIMAL(10,2) DEFAULT 0 COMMENT '种植面积(亩)',
  `tea_variety` VARCHAR(64) DEFAULT NULL COMMENT '茶树品种',
  `cert_file` VARCHAR(255) DEFAULT NULL COMMENT '资质证明附件',
  `audit_status` TINYINT NOT NULL DEFAULT 0 COMMENT '0待审核 1通过 2驳回',
  `is_lock` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '审核通过后锁定产地',
  `reject_reason` VARCHAR(255) DEFAULT NULL,
  `auditor` VARCHAR(64) DEFAULT NULL COMMENT '审核人（任意用户/消费者）',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_land_code` (`land_code`),
  KEY `idx_land_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='茶园地块信息表';

CREATE TABLE IF NOT EXISTS `tea_batch` (
  `batch_id` VARCHAR(64) NOT NULL COMMENT '批次ID(主键)',
  `land_id` BIGINT UNSIGNED NOT NULL COMMENT '关联茶园',
  `pick_time` VARCHAR(32) DEFAULT NULL COMMENT '采摘时间',
  `tea_category` VARCHAR(64) DEFAULT NULL COMMENT '茶叶品类',
  `est_yield` DECIMAL(10,2) DEFAULT 0 COMMENT '预估产量',
  `batch_status` VARCHAR(20) NOT NULL DEFAULT 'created' COMMENT 'created/uploaded',
  `qr_token` VARCHAR(64) NOT NULL COMMENT '二维码令牌',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`batch_id`),
  UNIQUE KEY `uk_qr_token` (`qr_token`),
  KEY `idx_batch_land` (`land_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='茶叶批次表';

CREATE TABLE IF NOT EXISTS `tea_plant` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `batch_id` VARCHAR(64) NOT NULL,
  `fertilize_record` TEXT COMMENT '施肥记录',
  `weed_record` TEXT COMMENT '除草记录',
  `pest_record` TEXT COMMENT '病虫害防治记录',
  `pick_person` VARCHAR(64) DEFAULT NULL COMMENT '采摘人员',
  `entry_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_plant_batch` (`batch_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='种植溯源表';

CREATE TABLE IF NOT EXISTS `tea_process` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `batch_id` VARCHAR(64) NOT NULL,
  `process_time` VARCHAR(32) DEFAULT NULL,
  `fry_craft` VARCHAR(128) DEFAULT NULL COMMENT '炒制工艺',
  `equipment` VARCHAR(128) DEFAULT NULL COMMENT '加工设备',
  `process_person` VARCHAR(64) DEFAULT NULL,
  `remark` TEXT,
  `entry_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_process_batch` (`batch_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='加工溯源表';

CREATE TABLE IF NOT EXISTS `tea_logistics` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `batch_id` VARCHAR(64) NOT NULL,
  `in_time` VARCHAR(32) DEFAULT NULL COMMENT '入库时间',
  `storage_temp` VARCHAR(32) DEFAULT NULL COMMENT '仓储温度',
  `storage_humidity` VARCHAR(32) DEFAULT NULL COMMENT '仓储湿度',
  `vehicle` VARCHAR(64) DEFAULT NULL COMMENT '运输车辆',
  `transfer_node` VARCHAR(128) DEFAULT NULL COMMENT '中转节点',
  `circulate_time` VARCHAR(32) DEFAULT NULL COMMENT '流通时间',
  `dealer_info` VARCHAR(128) DEFAULT NULL COMMENT '经销商信息',
  `store_name` VARCHAR(128) DEFAULT NULL COMMENT '终端门店',
  `sale_time` VARCHAR(32) DEFAULT NULL COMMENT '销售时间',
  `entry_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_logistics_batch` (`batch_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='仓储物流与销售表';

CREATE TABLE IF NOT EXISTS `tea_chain` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `batch_id` VARCHAR(64) NOT NULL,
  `data_hash` VARCHAR(64) NOT NULL COMMENT 'SHA-256数据指纹',
  `block_time` BIGINT NOT NULL COMMENT '上链时间戳',
  `contract_address` VARCHAR(64) DEFAULT NULL,
  `tx_hash` VARCHAR(64) DEFAULT NULL,
  `chain_status` VARCHAR(20) NOT NULL DEFAULT 'success',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_chain_batch` (`batch_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='区块链存证记录表';

CREATE TABLE IF NOT EXISTS `tea_audit` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `batch_id` VARCHAR(64) NOT NULL COMMENT '审核批次',
  `reviewer` VARCHAR(64) NOT NULL COMMENT '审核人（用户或消费者）',
  `role` VARCHAR(20) DEFAULT NULL COMMENT '审核人角色',
  `result` VARCHAR(20) NOT NULL COMMENT 'pass通过 / doubt存疑',
  `opinion` VARCHAR(255) DEFAULT NULL COMMENT '审核意见',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_audit_batch` (`batch_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户与消费者溯源审核记录表';
