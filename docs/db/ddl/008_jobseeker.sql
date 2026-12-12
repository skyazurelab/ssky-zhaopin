-- 求职者管理（后台）：账号状态变更日志。
-- 新增表放进独立增量文件，避免修改已登记的文件触发 schema_migration checksum 漂移。
CREATE TABLE `user_status_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '租户 ID',
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `operator_admin_id` bigint unsigned NOT NULL COMMENT '操作管理员ID',
  `old_status` varchar(20) NOT NULL DEFAULT '' COMMENT '变更前状态',
  `new_status` varchar(20) NOT NULL COMMENT '变更后状态',
  `reason` varchar(500) NOT NULL DEFAULT '' COMMENT '变更原因',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_id_user_id` (`tenant_id`, `user_id`),
  KEY `idx_tenant_id_created_at` (`tenant_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='求职者账号状态变更日志';
