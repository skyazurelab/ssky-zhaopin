-- M7 增量：交易域（订单幂等、支付参数缓存、合并开票）
-- 说明：
--   1. payment_order 只存支付事实，权益发放记录在 company_package_order / job_top_order；
--   2. idempotency_key 可空，MySQL 与 SQLite 的唯一索引都允许多个 NULL；
--   3. invoice_request 改为“一张申请可合并多笔订单”，订单与申请的关联落到 invoice_order。

ALTER TABLE `payment_order`
  ADD COLUMN `title` varchar(200) NOT NULL DEFAULT '' COMMENT '订单标题（套餐名或职位名快照）',
  ADD COLUMN `company_user_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '下单企业账号 ID',
  ADD COLUMN `expires_at` datetime DEFAULT NULL COMMENT '支付截止时间',
  ADD COLUMN `idempotency_key` varchar(64) DEFAULT NULL COMMENT '下单幂等键',
  ADD COLUMN `pay_payload` text NULL COMMENT '预支付参数缓存（JSON）',
  ADD COLUMN `pay_payload_expires_at` datetime DEFAULT NULL COMMENT '预支付参数过期时间',
  ADD COLUMN `refund_amount_cent` bigint NOT NULL DEFAULT 0 COMMENT '累计退款金额（分）',
  ADD COLUMN `refunded_at` datetime DEFAULT NULL COMMENT '退款完成时间',
  ADD UNIQUE KEY `uk_tenant_id_idempotency_key` (`tenant_id`, `idempotency_key`),
  ADD KEY `idx_tenant_id_expires_at` (`tenant_id`, `expires_at`);

ALTER TABLE `payment_refund`
  ADD COLUMN `idempotency_key` varchar(64) DEFAULT NULL COMMENT '退款幂等键',
  ADD UNIQUE KEY `uk_tenant_id_idempotency_key` (`tenant_id`, `idempotency_key`);

ALTER TABLE `invoice_request`
  DROP INDEX `uk_tenant_id_payment_order_id`,
  ADD KEY `idx_tenant_id_payment_order_id` (`tenant_id`, `payment_order_id`),
  ADD COLUMN `email_sent_at` datetime DEFAULT NULL COMMENT '发票下载链接发送时间';

CREATE TABLE `invoice_order` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '租户 ID',
  `invoice_request_id` bigint unsigned NOT NULL COMMENT '开票申请 ID',
  `payment_order_id` bigint unsigned NOT NULL COMMENT '支付订单 ID',
  `order_no` varchar(64) NOT NULL DEFAULT '' COMMENT '支付订单号快照',
  `amount_cent` bigint NOT NULL DEFAULT 0 COMMENT '该订单开票金额（分）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_id_payment_order_id` (`tenant_id`, `payment_order_id`),
  KEY `idx_tenant_id_invoice_request_id` (`tenant_id`, `invoice_request_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='开票申请与订单关联';
ALTER TABLE `invoice_request`
  ADD COLUMN `idempotency_key` varchar(64) DEFAULT NULL COMMENT '申请幂等键',
  ADD UNIQUE KEY `uk_tenant_id_idempotency_key` (`tenant_id`, `idempotency_key`);