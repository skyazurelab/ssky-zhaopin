-- 平台表：租户、域名、配置、配额、订阅、微信、审计
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

SET NAMES utf8mb4;

CREATE TABLE `tenant` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '租户 ID，默认租户固定为 1',
  `code` varchar(32) NOT NULL COMMENT '租户码 ^[a-z][a-z0-9-]{2,31}$',
  `name` varchar(100) NOT NULL COMMENT '租户全称',
  `short_name` varchar(50) NOT NULL DEFAULT '' COMMENT '简称，短信与页面标题用',
  `status` varchar(16) NOT NULL DEFAULT 'provisioning' COMMENT 'provisioning/active/grace/frozen/disabled/archived',
  `package_id` int NOT NULL DEFAULT 0 COMMENT '当前套餐模板',
  `contact_name` varchar(50) NOT NULL DEFAULT '' COMMENT '商务联系人',
  `contact_mobile` varchar(20) NOT NULL DEFAULT '' COMMENT '商务联系电话',
  `contact_email` varchar(100) NOT NULL DEFAULT '' COMMENT '商务邮箱',
  `timezone` varchar(32) NOT NULL DEFAULT 'Asia/Shanghai' COMMENT '时区',
  `locale` varchar(16) NOT NULL DEFAULT 'zh-CN' COMMENT '语言',
  `logo_url` varchar(500) NOT NULL DEFAULT '' COMMENT '品牌 Logo',
  `theme_color` varchar(16) NOT NULL DEFAULT '#1677ff' COMMENT '主题色',
  `primary_domain` varchar(128) NOT NULL DEFAULT '' COMMENT '冗余主域名',
  `trial_ends_at` datetime DEFAULT NULL COMMENT '试用结束',
  `expires_at` datetime DEFAULT NULL COMMENT '到期时间',
  `grace_until` datetime DEFAULT NULL COMMENT '宽限截止',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_status` (`status`),
  KEY `idx_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户主表';

CREATE TABLE `tenant_domain` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL COMMENT '租户 ID',
  `host` varchar(128) NOT NULL COMMENT '域名，统一小写去端口',
  `type` varchar(16) NOT NULL DEFAULT 'sub' COMMENT 'primary/sub/custom',
  `is_primary` tinyint(1) NOT NULL DEFAULT 0 COMMENT '每租户仅一条',
  `verify_token` varchar(64) NOT NULL DEFAULT '' COMMENT '自定义域名 TXT 校验值',
  `verified_at` datetime DEFAULT NULL COMMENT '校验通过时间',
  `ssl_status` varchar(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/issued/failed',
  `status` varchar(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/verified/failed',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_host` (`host`),
  KEY `idx_tenant_id_is_primary` (`tenant_id`, `is_primary`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户域名';

CREATE TABLE `tenant_config` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL COMMENT '租户 ID',
  `config_key` varchar(64) NOT NULL COMMENT '配置键',
  `value_json` json DEFAULT NULL COMMENT '结构化配置值',
  `is_secret` tinyint(1) NOT NULL DEFAULT 0 COMMENT '密钥类只存密文，接口不回显',
  `version` int NOT NULL DEFAULT 1 COMMENT '乐观锁版本',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_id_config_key` (`tenant_id`, `config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户配置（键值）';

CREATE TABLE `tenant_quota` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL COMMENT '租户 ID',
  `resource` varchar(32) NOT NULL COMMENT 'job_active/resume_view/storage_mb/admin_seat/sms_daily/api_qps/export_rows',
  `limit_value` bigint NOT NULL DEFAULT 0 COMMENT '上限，0 表示不限',
  `used_value` bigint NOT NULL DEFAULT 0 COMMENT '已用',
  `period` varchar(16) NOT NULL DEFAULT 'total' COMMENT 'none/day/month/total',
  `reset_at` datetime DEFAULT NULL COMMENT '下次重置时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_id_resource` (`tenant_id`, `resource`),
  KEY `idx_reset_at` (`reset_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户资源配额';

CREATE TABLE `tenant_subscription` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL COMMENT '租户 ID',
  `package_id` int NOT NULL DEFAULT 0 COMMENT '套餐模板',
  `status` varchar(16) NOT NULL DEFAULT 'trial' COMMENT 'trial/active/grace/frozen/expired',
  `start_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始',
  `end_at` datetime DEFAULT NULL COMMENT '结束',
  `grace_until` datetime DEFAULT NULL COMMENT '宽限截止',
  `auto_renew` tinyint(1) NOT NULL DEFAULT 0 COMMENT '自动续费',
  `source_order_id` varchar(32) NOT NULL DEFAULT '' COMMENT '来源支付订单',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_id_status` (`tenant_id`, `status`),
  KEY `idx_end_at` (`end_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户订阅周期';

CREATE TABLE `tenant_wechat` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL COMMENT '租户 ID',
  `channel` varchar(16) NOT NULL COMMENT 'mp/mini',
  `appid` varchar(64) NOT NULL COMMENT '应用 appid，全局唯一',
  `appsecret_enc` varchar(255) NOT NULL DEFAULT '' COMMENT 'appsecret 密文',
  `token` varchar(64) NOT NULL DEFAULT '' COMMENT '服务器校验 token',
  `aes_key_enc` varchar(255) NOT NULL DEFAULT '' COMMENT '消息加解密 key 密文',
  `mch_id` varchar(64) NOT NULL DEFAULT '' COMMENT '商户号',
  `mch_key_enc` varchar(255) NOT NULL DEFAULT '' COMMENT '商户密钥密文',
  `cert_path` varchar(255) NOT NULL DEFAULT '' COMMENT '证书路径',
  `template_ids_json` json DEFAULT NULL COMMENT '模板消息 ID 映射',
  `status` varchar(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/active/disabled',
  `open_platform_appid` varchar(64) NOT NULL DEFAULT '' COMMENT '所属开放平台主体',
  `unionid_ready` tinyint(1) NOT NULL DEFAULT 0 COMMENT '公众号与小程序是否同一开放平台',
  `key_version` int NOT NULL DEFAULT 1 COMMENT '密文密钥版本',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_appid` (`appid`),
  UNIQUE KEY `uk_tenant_id_channel` (`tenant_id`, `channel`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户微信配置';

CREATE TABLE `tenant_operation_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL COMMENT '租户 ID',
  `actor_type` varchar(16) NOT NULL DEFAULT 'tenant_admin' COMMENT 'tenant_admin/platform',
  `actor_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '真实操作者 ID',
  `actor_name` varchar(64) NOT NULL DEFAULT '' COMMENT '操作者名（冗余）',
  `impersonation_id` char(26) NOT NULL DEFAULT '' COMMENT '平台进入时关联 ticket 日志 id',
  `module` varchar(32) NOT NULL DEFAULT '' COMMENT '模块',
  `action` varchar(64) NOT NULL DEFAULT '' COMMENT '操作',
  `target_type` varchar(32) NOT NULL DEFAULT '' COMMENT '对象类型',
  `target_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '对象 ID',
  `detail_json` json DEFAULT NULL COMMENT '变更前后摘要',
  `ip` varchar(45) NOT NULL DEFAULT '' COMMENT '来源 IP',
  `result` varchar(16) NOT NULL DEFAULT 'success' COMMENT 'success/failed',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_id_created_at` (`tenant_id`, `created_at`),
  KEY `idx_tenant_id_actor_type_created_at` (`tenant_id`, `actor_type`, `created_at`),
  KEY `idx_impersonation_id` (`impersonation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='租户侧操作审计（含平台代操作标记）';

CREATE TABLE `platform_impersonation_log` (
  `id` char(26) NOT NULL COMMENT 'ULID',
  `tenant_id` bigint unsigned NOT NULL COMMENT '目标租户',
  `tenant_name` varchar(100) NOT NULL DEFAULT '' COMMENT '目标租户名（冗余）',
  `platform_admin_id` bigint unsigned NOT NULL COMMENT '平台操作者',
  `platform_admin_name` varchar(64) NOT NULL DEFAULT '' COMMENT '平台操作者名（冗余）',
  `ticket_id` varchar(64) NOT NULL COMMENT '票据编号，与 token imp 对应',
  `scope` varchar(16) NOT NULL DEFAULT 'readonly' COMMENT 'readonly/full',
  `reason` varchar(255) NOT NULL COMMENT '进入原因',
  `started_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始',
  `ended_at` datetime DEFAULT NULL COMMENT '结束',
  `duration_sec` int NOT NULL DEFAULT 0 COMMENT '时长（秒）',
  `ip` varchar(45) NOT NULL DEFAULT '' COMMENT '来源 IP',
  `user_agent` varchar(255) NOT NULL DEFAULT '' COMMENT 'UA',
  `modules` json DEFAULT NULL COMMENT '访问过的模块摘要',
  `write_actions` json DEFAULT NULL COMMENT '写操作计数与首条摘要',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_ticket_id` (`ticket_id`),
  KEY `idx_tenant_id_started_at` (`tenant_id`, `started_at`),
  KEY `idx_platform_admin_id_started_at` (`platform_admin_id`, `started_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='平台代操作审计（append-only）';
