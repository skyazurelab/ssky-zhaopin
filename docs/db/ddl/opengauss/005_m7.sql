-- M7 增量：交易域（订单幂等、支付参数缓存、合并开票）
-- 说明：
--   1. payment_order 只存支付事实，权益发放记录在 company_package_order / job_top_order；
--   2. idempotency_key 可空，MySQL 与 SQLite 的唯一索引都允许多个 NULL；
--   3. invoice_request 改为“一张申请可合并多笔订单”，订单与申请的关联落到 invoice_order。

ALTER TABLE "payment_order"
  ADD COLUMN title varchar(200) NOT NULL DEFAULT '' ,
  ADD COLUMN company_user_id bigint NOT NULL DEFAULT 0 ,
  ADD COLUMN expires_at timestamp DEFAULT NULL ,
  ADD COLUMN idempotency_key varchar(64) DEFAULT NULL ,
  ADD COLUMN pay_payload text NULL ,
  ADD COLUMN pay_payload_expires_at timestamp DEFAULT NULL ,
  ADD COLUMN refund_amount_cent bigint NOT NULL DEFAULT 0 ,
  ADD COLUMN refunded_at timestamp DEFAULT NULL ;

CREATE UNIQUE INDEX "payment_order_uk_tenant_id_idempotency_key" ON "payment_order" ("tenant_id", "idempotency_key");

CREATE INDEX "payment_order_idx_tenant_id_expires_at" ON "payment_order" ("tenant_id", "expires_at");

ALTER TABLE "payment_refund"
  ADD COLUMN idempotency_key varchar(64) DEFAULT NULL ;

CREATE UNIQUE INDEX "payment_refund_uk_tenant_id_idempotency_key" ON "payment_refund" ("tenant_id", "idempotency_key");

ALTER TABLE "invoice_request"
  ADD COLUMN email_sent_at timestamp DEFAULT NULL ;

DROP INDEX IF EXISTS "invoice_request_uk_tenant_id_payment_order_id";

CREATE INDEX "invoice_request_idx_tenant_id_payment_order_id" ON "invoice_request" ("tenant_id", "payment_order_id");

CREATE TABLE "invoice_order" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "invoice_request_id" bigint NOT NULL ,
  "payment_order_id" bigint NOT NULL ,
  "order_no" varchar(64) NOT NULL DEFAULT '' ,
  "amount_cent" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "invoice_order" IS '开票申请与订单关联';

ALTER TABLE "invoice_request"
  ADD COLUMN idempotency_key varchar(64) DEFAULT NULL ;

CREATE UNIQUE INDEX "invoice_request_uk_tenant_id_idempotency_key" ON "invoice_request" ("tenant_id", "idempotency_key");

-- 索引（PG 不支持表内 KEY，统一拆为独立 CREATE INDEX）

CREATE UNIQUE INDEX "invoice_order_uk_tenant_id_payment_order_id" ON "invoice_order" ("tenant_id", "payment_order_id");

CREATE INDEX "invoice_order_idx_tenant_id_invoice_request_id" ON "invoice_order" ("tenant_id", "invoice_request_id");
