-- M7 增量：交易域（订单幂等、支付参数缓存、合并开票）
-- 说明：
--   1. payment_order 只存支付事实，权益发放记录在 company_package_order / job_top_order；
--   2. idempotency_key 可空，MySQL 与 SQLite 的唯一索引都允许多个 NULL；
--   3. invoice_request 改为“一张申请可合并多笔订单”，订单与申请的关联落到 invoice_order。

ALTER TABLE "payment_order"
  ADD COLUMN "title" varchar(200 CHAR) NOT NULL DEFAULT '';
ALTER TABLE "payment_order"
  ADD COLUMN "company_user_id" bigint NOT NULL DEFAULT 0;
ALTER TABLE "payment_order"
  ADD COLUMN "expires_at" timestamp DEFAULT NULL;
ALTER TABLE "payment_order"
  ADD COLUMN "idempotency_key" varchar(64 CHAR) DEFAULT NULL;
ALTER TABLE "payment_order"
  ADD COLUMN "pay_payload" text NULL;
ALTER TABLE "payment_order"
  ADD COLUMN "pay_payload_expires_at" timestamp DEFAULT NULL;
ALTER TABLE "payment_order"
  ADD COLUMN "refund_amount_cent" bigint NOT NULL DEFAULT 0;
ALTER TABLE "payment_order"
  ADD COLUMN "refunded_at" timestamp DEFAULT NULL;
COMMENT ON COLUMN "payment_order"."title" IS '订单标题（套餐名或职位名快照）';
COMMENT ON COLUMN "payment_order"."company_user_id" IS '下单企业账号 ID';
COMMENT ON COLUMN "payment_order"."expires_at" IS '支付截止时间';
COMMENT ON COLUMN "payment_order"."idempotency_key" IS '下单幂等键';
COMMENT ON COLUMN "payment_order"."pay_payload" IS '预支付参数缓存（JSON）';
COMMENT ON COLUMN "payment_order"."pay_payload_expires_at" IS '预支付参数过期时间';
COMMENT ON COLUMN "payment_order"."refund_amount_cent" IS '累计退款金额（分）';
COMMENT ON COLUMN "payment_order"."refunded_at" IS '退款完成时间';
CREATE UNIQUE INDEX "payment_order_uk_tenant_id_idempotency_key" ON "payment_order" ("tenant_id", "idempotency_key");
CREATE INDEX "payment_order_idx_tenant_id_expires_at" ON "payment_order" ("tenant_id", "expires_at");

ALTER TABLE "payment_refund"
  ADD COLUMN "idempotency_key" varchar(64 CHAR) DEFAULT NULL;
COMMENT ON COLUMN "payment_refund"."idempotency_key" IS '退款幂等键';
CREATE UNIQUE INDEX "payment_refund_uk_tenant_id_idempotency_key" ON "payment_refund" ("tenant_id", "idempotency_key");

ALTER TABLE "invoice_request"
  ADD COLUMN "email_sent_at" timestamp DEFAULT NULL;
COMMENT ON COLUMN "invoice_request"."email_sent_at" IS '发票下载链接发送时间';
DROP INDEX "invoice_request_uk_tenant_id_payment_order_id";
CREATE INDEX "invoice_request_idx_tenant_id_payment_order_id" ON "invoice_request" ("tenant_id", "payment_order_id");

CREATE SEQUENCE "seq_invoice_order" START WITH 1 INCREMENT BY 1;
CREATE TABLE "invoice_order"(
"id" bigint DEFAULT "seq_invoice_order".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"invoice_request_id" bigint NOT NULL ,
"payment_order_id" bigint NOT NULL ,
"order_no" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"amount_cent" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "invoice_order" IS '开票申请与订单关联';
COMMENT ON COLUMN "invoice_order"."id" IS '主键';
COMMENT ON COLUMN "invoice_order"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "invoice_order"."invoice_request_id" IS '开票申请 ID';
COMMENT ON COLUMN "invoice_order"."payment_order_id" IS '支付订单 ID';
COMMENT ON COLUMN "invoice_order"."order_no" IS '支付订单号快照';
COMMENT ON COLUMN "invoice_order"."amount_cent" IS '该订单开票金额（分）';
COMMENT ON COLUMN "invoice_order"."created_at" IS '创建时间';
COMMENT ON COLUMN "invoice_order"."updated_at" IS '更新时间';

ALTER TABLE "invoice_request"
  ADD COLUMN "idempotency_key" varchar(64 CHAR) DEFAULT NULL;
COMMENT ON COLUMN "invoice_request"."idempotency_key" IS '申请幂等键';
CREATE UNIQUE INDEX "invoice_request_uk_tenant_id_idempotency_key" ON "invoice_request" ("tenant_id", "idempotency_key");

-- indexes

CREATE UNIQUE INDEX "invoice_order_uk_tenant_id_payment_order_id" ON "invoice_order" ("tenant_id", "payment_order_id");

CREATE INDEX "invoice_order_idx_tenant_id_invoice_request_id" ON "invoice_order" ("tenant_id", "invoice_request_id");
