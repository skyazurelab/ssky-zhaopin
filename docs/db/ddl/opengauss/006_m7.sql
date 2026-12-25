-- M7 增量：平台域（租户备注/停用原因、域名校验、订阅快照、微信校验、代登录状态、平台审计）
-- 说明：
--   1. 平台表没有 tenant_id 作用域，平台模块统一经 repository/platform 访问；
--   2. 审计表 append-only，不记录密码与密钥明文；
--   3. 代登录 id 保持 ULID，契约中的 Impersonation.id 已同步为字符串。

ALTER TABLE "tenant"
  ADD COLUMN remark varchar(255) NOT NULL DEFAULT '' ,
  ADD COLUMN disabled_reason varchar(255) NOT NULL DEFAULT '' ;

ALTER TABLE "tenant_domain"
  ADD COLUMN last_error varchar(255) NOT NULL DEFAULT '' ,
  ADD COLUMN last_checked_at timestamp DEFAULT NULL ;

ALTER TABLE "tenant_subscription"
  ADD COLUMN source varchar(16) NOT NULL DEFAULT 'system' ,
  ADD COLUMN duration_days int NOT NULL DEFAULT 0 ,
  ADD COLUMN amount_cent bigint NOT NULL DEFAULT 0 ,
  ADD COLUMN remark varchar(255) NOT NULL DEFAULT '' ;

ALTER TABLE "tenant_wechat"
  ADD COLUMN verified_at timestamp DEFAULT NULL ,
  ADD COLUMN last_error varchar(255) NOT NULL DEFAULT '' ;

ALTER TABLE "platform_impersonation_log"
  ADD COLUMN target varchar(16) NOT NULL DEFAULT 'admin' ,
  ADD COLUMN status varchar(16) NOT NULL DEFAULT 'issued' ,
  ADD COLUMN expires_at timestamp DEFAULT NULL ;

CREATE INDEX "platform_impersonation_log_idx_status_created_at" ON "platform_impersonation_log" ("status", "created_at");

CREATE TABLE "platform_audit_log" (
  "id" bigserial NOT NULL ,
  "operator_id" bigint NOT NULL DEFAULT 0 ,
  "operator_name" varchar(64) NOT NULL DEFAULT '' ,
  "action" varchar(64) NOT NULL DEFAULT '' ,
  "target_type" varchar(32) NOT NULL DEFAULT '' ,
  "target_id" varchar(64) NOT NULL DEFAULT '' ,
  "detail_json" jsonb DEFAULT NULL ,
  "ip" varchar(45) NOT NULL DEFAULT '' ,
  "user_agent" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "platform_audit_log" IS '平台审计日志（append-only）';

-- 索引（PG 不支持表内 KEY，统一拆为独立 CREATE INDEX）

CREATE INDEX "platform_audit_log_idx_action_created_at" ON "platform_audit_log" ("action", "created_at");

CREATE INDEX "platform_audit_log_idx_target_type_target_id" ON "platform_audit_log" ("target_type", "target_id");

CREATE INDEX "platform_audit_log_idx_operator_id_created_at" ON "platform_audit_log" ("operator_id", "created_at");

CREATE INDEX "platform_audit_log_idx_created_at" ON "platform_audit_log" ("created_at");
