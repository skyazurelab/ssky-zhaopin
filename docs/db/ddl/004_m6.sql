-- M6 增量：人工审核队列 + 协议版本规整
-- 说明：003_tenant.sql 已合并 M6 的表与列（admin_user_role / live_room_job 及
-- agreement / admin_role / live_room 的 M6 字段），本文件不再重复建表或加列，
-- 避免全新库按 001→006 顺序执行时冲突。
-- moderation_task 是 003 之后新增的表，仍由本文件创建；协议 version 规整保留给存量库。
-- 注意：已有库若已执行旧版 004（含重复定义），本文件 checksum 会变化，需先审查再用
--       go run ./hack/migrate --baseline 重新登记台账。

UPDATE `agreement` SET `version` = CAST(SUBSTRING_INDEX(`version`, '.', 1) AS UNSIGNED);

CREATE TABLE `moderation_task` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '租户 ID',
  `target_type` varchar(20) NOT NULL COMMENT 'job_post/company/article/resume/message/comment',
  `target_id` varchar(40) NOT NULL DEFAULT '' COMMENT '业务对象ID（字符串，兼容非数字主键）',
  `target_title` varchar(200) NOT NULL DEFAULT '' COMMENT '对象标题（提交时快照）',
  `priority` varchar(10) NOT NULL DEFAULT 'normal' COMMENT 'low/normal/high',
  `status` varchar(20) NOT NULL DEFAULT 'pending' COMMENT 'pending/approved/rejected',
  `submitter_type` varchar(20) NOT NULL DEFAULT 'user' COMMENT 'user/company',
  `submitter_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '提交人ID',
  `submitter_name` varchar(100) NOT NULL DEFAULT '' COMMENT '提交人名称（快照）',
  `snapshot_json` json DEFAULT NULL COMMENT '提交时内容快照',
  `reason` varchar(500) NOT NULL DEFAULT '' COMMENT '驳回原因',
  `note` varchar(1000) NOT NULL DEFAULT '' COMMENT '内部备注',
  `penalty` varchar(30) NOT NULL DEFAULT 'none' COMMENT 'none/warning/offline_job/disable_company/ban_user',
  `reviewer_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '审核人ID',
  `reviewed_at` datetime DEFAULT NULL COMMENT '审核时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_id_status_priority` (`tenant_id`, `status`, `priority`, `created_at`),
  KEY `idx_tenant_id_target` (`tenant_id`, `target_type`, `target_id`),
  KEY `idx_tenant_id_reviewer` (`tenant_id`, `reviewer_id`, `reviewed_at`),
  KEY `idx_tenant_id_created_at` (`tenant_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='人工审核队列';
