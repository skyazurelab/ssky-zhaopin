-- M7 增量：平台域（租户备注/停用原因、域名校验、订阅快照、微信校验、代登录状态、平台审计）
-- 说明：
--   1. 平台表没有 tenant_id 作用域，平台模块统一经 repository/platform 访问；
--   2. 审计表 append-only，不记录密码与密钥明文；
--   3. 代登录 id 保持 ULID，契约中的 Impersonation.id 已同步为字符串。

ALTER TABLE `tenant`
  ADD COLUMN `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '平台备注',
  ADD COLUMN `disabled_reason` varchar(255) NOT NULL DEFAULT '' COMMENT '平台停用原因';

ALTER TABLE `tenant_domain`
  ADD COLUMN `last_error` varchar(255) NOT NULL DEFAULT '' COMMENT '最近一次校验失败原因',
  ADD COLUMN `last_checked_at` datetime DEFAULT NULL COMMENT '最近一次校验时间';

ALTER TABLE `tenant_subscription`
  ADD COLUMN `source` varchar(16) NOT NULL DEFAULT 'system' COMMENT 'purchase/grant/system',
  ADD COLUMN `duration_days` int NOT NULL DEFAULT 0 COMMENT '周期天数快照',
  ADD COLUMN `amount_cent` bigint NOT NULL DEFAULT 0 COMMENT '金额快照（分）',
  ADD COLUMN `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '平台备注';

ALTER TABLE `tenant_wechat`
  ADD COLUMN `verified_at` datetime DEFAULT NULL COMMENT '最近一次校验通过时间',
  ADD COLUMN `last_error` varchar(255) NOT NULL DEFAULT '' COMMENT '最近一次校验失败原因';

ALTER TABLE `platform_impersonation_log`
  ADD COLUMN `target` varchar(16) NOT NULL DEFAULT 'admin' COMMENT 'admin/company',
  ADD COLUMN `status` varchar(16) NOT NULL DEFAULT 'issued' COMMENT 'issued/used/revoked/expired',
  ADD COLUMN `expires_at` datetime DEFAULT NULL COMMENT '票据过期时间',
  ADD KEY `idx_status_created_at` (`status`, `created_at`);

CREATE TABLE `platform_audit_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `operator_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '平台操作者 ID',
  `operator_name` varchar(64) NOT NULL DEFAULT '' COMMENT '操作者名（冗余）',
  `action` varchar(64) NOT NULL DEFAULT '' COMMENT '动作，如 tenant.disable',
  `target_type` varchar(32) NOT NULL DEFAULT '' COMMENT '对象类型',
  `target_id` varchar(64) NOT NULL DEFAULT '' COMMENT '对象 ID',
  `detail_json` json DEFAULT NULL COMMENT '变更前后差异，敏感字段已脱敏',
  `ip` varchar(45) NOT NULL DEFAULT '' COMMENT '来源 IP',
  `user_agent` varchar(255) NOT NULL DEFAULT '' COMMENT 'UA',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_action_created_at` (`action`, `created_at`),
  KEY `idx_target_type_target_id` (`target_type`, `target_id`),
  KEY `idx_operator_id_created_at` (`operator_id`, `created_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='平台审计日志（append-only）';