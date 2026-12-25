-- M7 增量：平台域（租户备注/停用原因、域名校验、订阅快照、微信校验、代登录状态、平台审计）
-- 说明：
--   1. 平台表没有 tenant_id 作用域，平台模块统一经 repository/platform 访问；
--   2. 审计表 append-only，不记录密码与密钥明文；
--   3. 代登录 id 保持 ULID，契约中的 Impersonation.id 已同步为字符串。

ALTER TABLE "tenant"
  ADD COLUMN "remark" varchar(255 CHAR) NOT NULL DEFAULT '';
ALTER TABLE "tenant"
  ADD COLUMN "disabled_reason" varchar(255 CHAR) NOT NULL DEFAULT '';
COMMENT ON COLUMN "tenant"."remark" IS '平台备注';
COMMENT ON COLUMN "tenant"."disabled_reason" IS '平台停用原因';

ALTER TABLE "tenant_domain"
  ADD COLUMN "last_error" varchar(255 CHAR) NOT NULL DEFAULT '';
ALTER TABLE "tenant_domain"
  ADD COLUMN "last_checked_at" timestamp DEFAULT NULL;
COMMENT ON COLUMN "tenant_domain"."last_error" IS '最近一次校验失败原因';
COMMENT ON COLUMN "tenant_domain"."last_checked_at" IS '最近一次校验时间';

ALTER TABLE "tenant_subscription"
  ADD COLUMN "source" varchar(16 CHAR) NOT NULL DEFAULT 'system';
ALTER TABLE "tenant_subscription"
  ADD COLUMN "duration_days" int NOT NULL DEFAULT 0;
ALTER TABLE "tenant_subscription"
  ADD COLUMN "amount_cent" bigint NOT NULL DEFAULT 0;
ALTER TABLE "tenant_subscription"
  ADD COLUMN "remark" varchar(255 CHAR) NOT NULL DEFAULT '';
COMMENT ON COLUMN "tenant_subscription"."source" IS 'purchase/grant/system';
COMMENT ON COLUMN "tenant_subscription"."duration_days" IS '周期天数快照';
COMMENT ON COLUMN "tenant_subscription"."amount_cent" IS '金额快照（分）';
COMMENT ON COLUMN "tenant_subscription"."remark" IS '平台备注';

ALTER TABLE "tenant_wechat"
  ADD COLUMN "verified_at" timestamp DEFAULT NULL;
ALTER TABLE "tenant_wechat"
  ADD COLUMN "last_error" varchar(255 CHAR) NOT NULL DEFAULT '';
COMMENT ON COLUMN "tenant_wechat"."verified_at" IS '最近一次校验通过时间';
COMMENT ON COLUMN "tenant_wechat"."last_error" IS '最近一次校验失败原因';

ALTER TABLE "platform_impersonation_log"
  ADD COLUMN "target" varchar(16 CHAR) NOT NULL DEFAULT 'admin';
ALTER TABLE "platform_impersonation_log"
  ADD COLUMN "status" varchar(16 CHAR) NOT NULL DEFAULT 'issued';
ALTER TABLE "platform_impersonation_log"
  ADD COLUMN "expires_at" timestamp DEFAULT NULL;
COMMENT ON COLUMN "platform_impersonation_log"."target" IS 'admin/company';
COMMENT ON COLUMN "platform_impersonation_log"."status" IS 'issued/used/revoked/expired';
COMMENT ON COLUMN "platform_impersonation_log"."expires_at" IS '票据过期时间';
CREATE INDEX "platform_impersonation_log_idx_status_created_at" ON "platform_impersonation_log" ("status", "created_at");

CREATE SEQUENCE "seq_platform_audit_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "platform_audit_log"(
"id" bigint DEFAULT "seq_platform_audit_log".NEXTVAL NOT NULL ,
"operator_id" bigint NOT NULL DEFAULT 0 ,
"operator_name" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"action" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"target_type" varchar(32 CHAR) NOT NULL DEFAULT '' ,
"target_id" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"detail_json" clob DEFAULT NULL ,
"ip" varchar(45 CHAR) NOT NULL DEFAULT '' ,
"user_agent" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "platform_audit_log" IS '平台审计日志（append-only）';
COMMENT ON COLUMN "platform_audit_log"."id" IS '主键';
COMMENT ON COLUMN "platform_audit_log"."operator_id" IS '平台操作者 ID';
COMMENT ON COLUMN "platform_audit_log"."operator_name" IS '操作者名（冗余）';
COMMENT ON COLUMN "platform_audit_log"."action" IS '动作，如 tenant.disable';
COMMENT ON COLUMN "platform_audit_log"."target_type" IS '对象类型';
COMMENT ON COLUMN "platform_audit_log"."target_id" IS '对象 ID';
COMMENT ON COLUMN "platform_audit_log"."detail_json" IS '变更前后差异，敏感字段已脱敏';
COMMENT ON COLUMN "platform_audit_log"."ip" IS '来源 IP';
COMMENT ON COLUMN "platform_audit_log"."user_agent" IS 'UA';
COMMENT ON COLUMN "platform_audit_log"."created_at" IS '创建时间';
COMMENT ON COLUMN "platform_audit_log"."updated_at" IS '更新时间';

-- indexes

CREATE INDEX "platform_audit_log_idx_action_created_at" ON "platform_audit_log" ("action", "created_at");

CREATE INDEX "platform_audit_log_idx_target_type_target_id" ON "platform_audit_log" ("target_type", "target_id");

CREATE INDEX "platform_audit_log_idx_operator_id_created_at" ON "platform_audit_log" ("operator_id", "created_at");

CREATE INDEX "platform_audit_log_idx_created_at" ON "platform_audit_log" ("created_at");
