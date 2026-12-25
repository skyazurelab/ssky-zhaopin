-- 平台表：租户、域名、配置、配额、订阅、微信、审计
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

CREATE TABLE "tenant" (
  "id" bigserial NOT NULL ,
  "code" varchar(32) NOT NULL ,
  "name" varchar(100) NOT NULL ,
  "short_name" varchar(50) NOT NULL DEFAULT '' ,
  "status" varchar(16) NOT NULL DEFAULT 'provisioning' ,
  "package_id" int NOT NULL DEFAULT 0 ,
  "contact_name" varchar(50) NOT NULL DEFAULT '' ,
  "contact_mobile" varchar(20) NOT NULL DEFAULT '' ,
  "contact_email" varchar(100) NOT NULL DEFAULT '' ,
  "timezone" varchar(32) NOT NULL DEFAULT 'Asia/Shanghai' ,
  "locale" varchar(16) NOT NULL DEFAULT 'zh-CN' ,
  "logo_url" varchar(500) NOT NULL DEFAULT '' ,
  "theme_color" varchar(16) NOT NULL DEFAULT '#1677ff' ,
  "primary_domain" varchar(128) NOT NULL DEFAULT '' ,
  "trial_ends_at" timestamp DEFAULT NULL ,
  "expires_at" timestamp DEFAULT NULL ,
  "grace_until" timestamp DEFAULT NULL ,
  "deleted_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant" IS '租户主表';

CREATE TABLE "tenant_domain" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL ,
  "host" varchar(128) NOT NULL ,
  "type" varchar(16) NOT NULL DEFAULT 'sub' ,
  "is_primary" smallint NOT NULL DEFAULT 0 ,
  "verify_token" varchar(64) NOT NULL DEFAULT '' ,
  "verified_at" timestamp DEFAULT NULL ,
  "ssl_status" varchar(16) NOT NULL DEFAULT 'pending' ,
  "status" varchar(16) NOT NULL DEFAULT 'pending' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_domain" IS '租户域名';

CREATE TABLE "tenant_config" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL ,
  "config_key" varchar(64) NOT NULL ,
  "value_json" jsonb DEFAULT NULL ,
  "is_secret" smallint NOT NULL DEFAULT 0 ,
  "version" int NOT NULL DEFAULT 1 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_config" IS '租户配置（键值）';

CREATE TABLE "tenant_quota" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL ,
  "resource" varchar(32) NOT NULL ,
  "limit_value" bigint NOT NULL DEFAULT 0 ,
  "used_value" bigint NOT NULL DEFAULT 0 ,
  "period" varchar(16) NOT NULL DEFAULT 'total' ,
  "reset_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_quota" IS '租户资源配额';

CREATE TABLE "tenant_subscription" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL ,
  "package_id" int NOT NULL DEFAULT 0 ,
  "status" varchar(16) NOT NULL DEFAULT 'trial' ,
  "start_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "end_at" timestamp DEFAULT NULL ,
  "grace_until" timestamp DEFAULT NULL ,
  "auto_renew" smallint NOT NULL DEFAULT 0 ,
  "source_order_id" varchar(32) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_subscription" IS '租户订阅周期';

CREATE TABLE "tenant_wechat" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL ,
  "channel" varchar(16) NOT NULL ,
  "appid" varchar(64) NOT NULL ,
  "appsecret_enc" varchar(255) NOT NULL DEFAULT '' ,
  "token" varchar(64) NOT NULL DEFAULT '' ,
  "aes_key_enc" varchar(255) NOT NULL DEFAULT '' ,
  "mch_id" varchar(64) NOT NULL DEFAULT '' ,
  "mch_key_enc" varchar(255) NOT NULL DEFAULT '' ,
  "cert_path" varchar(255) NOT NULL DEFAULT '' ,
  "template_ids_json" jsonb DEFAULT NULL ,
  "status" varchar(16) NOT NULL DEFAULT 'pending' ,
  "open_platform_appid" varchar(64) NOT NULL DEFAULT '' ,
  "unionid_ready" smallint NOT NULL DEFAULT 0 ,
  "key_version" int NOT NULL DEFAULT 1 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_wechat" IS '租户微信配置';

CREATE TABLE "tenant_operation_log" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL ,
  "actor_type" varchar(16) NOT NULL DEFAULT 'tenant_admin' ,
  "actor_id" bigint NOT NULL DEFAULT 0 ,
  "actor_name" varchar(64) NOT NULL DEFAULT '' ,
  "impersonation_id" char(26) NOT NULL DEFAULT '' ,
  "module" varchar(32) NOT NULL DEFAULT '' ,
  "action" varchar(64) NOT NULL DEFAULT '' ,
  "target_type" varchar(32) NOT NULL DEFAULT '' ,
  "target_id" bigint NOT NULL DEFAULT 0 ,
  "detail_json" jsonb DEFAULT NULL ,
  "ip" varchar(45) NOT NULL DEFAULT '' ,
  "result" varchar(16) NOT NULL DEFAULT 'success' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_operation_log" IS '租户侧操作审计（含平台代操作标记）';

CREATE TABLE "platform_impersonation_log" (
  "id" char(26) NOT NULL ,
  "tenant_id" bigint NOT NULL ,
  "tenant_name" varchar(100) NOT NULL DEFAULT '' ,
  "platform_admin_id" bigint NOT NULL ,
  "platform_admin_name" varchar(64) NOT NULL DEFAULT '' ,
  "ticket_id" varchar(64) NOT NULL ,
  "scope" varchar(16) NOT NULL DEFAULT 'readonly' ,
  "reason" varchar(255) NOT NULL ,
  "started_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "ended_at" timestamp DEFAULT NULL ,
  "duration_sec" int NOT NULL DEFAULT 0 ,
  "ip" varchar(45) NOT NULL DEFAULT '' ,
  "user_agent" varchar(255) NOT NULL DEFAULT '' ,
  "modules" jsonb DEFAULT NULL ,
  "write_actions" jsonb DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "platform_impersonation_log" IS '平台代操作审计（append-only）';

-- 索引（PG 不支持表内 KEY，统一拆为独立 CREATE INDEX）

CREATE UNIQUE INDEX "tenant_uk_code" ON "tenant" ("code");

CREATE INDEX "tenant_idx_status" ON "tenant" ("status");

CREATE INDEX "tenant_idx_expires_at" ON "tenant" ("expires_at");

CREATE UNIQUE INDEX "tenant_domain_uk_host" ON "tenant_domain" ("host");

CREATE INDEX "tenant_domain_idx_tenant_id_is_primary" ON "tenant_domain" ("tenant_id", "is_primary");

CREATE UNIQUE INDEX "tenant_config_uk_tenant_id_config_key" ON "tenant_config" ("tenant_id", "config_key");

CREATE UNIQUE INDEX "tenant_quota_uk_tenant_id_resource" ON "tenant_quota" ("tenant_id", "resource");

CREATE INDEX "tenant_quota_idx_reset_at" ON "tenant_quota" ("reset_at");

CREATE INDEX "tenant_subscription_idx_tenant_id_status" ON "tenant_subscription" ("tenant_id", "status");

CREATE INDEX "tenant_subscription_idx_end_at" ON "tenant_subscription" ("end_at");

CREATE UNIQUE INDEX "tenant_wechat_uk_appid" ON "tenant_wechat" ("appid");

CREATE UNIQUE INDEX "tenant_wechat_uk_tenant_id_channel" ON "tenant_wechat" ("tenant_id", "channel");

CREATE INDEX "tenant_wechat_idx_status" ON "tenant_wechat" ("status");

CREATE INDEX "tenant_operation_log_idx_tenant_id_created_at" ON "tenant_operation_log" ("tenant_id", "created_at");

CREATE INDEX "tenant_operation_log_idx_tenant_id_actor_type_created_at" ON "tenant_operation_log" ("tenant_id", "actor_type", "created_at");

CREATE INDEX "tenant_operation_log_idx_impersonation_id" ON "tenant_operation_log" ("impersonation_id");

CREATE UNIQUE INDEX "platform_impersonation_log_uk_ticket_id" ON "platform_impersonation_log" ("ticket_id");

CREATE INDEX "platform_impersonation_log_idx_tenant_id_started_at" ON "platform_impersonation_log" ("tenant_id", "started_at");

CREATE INDEX "platform_impersonation_log_idx_platform_admin_id_started_at" ON "platform_impersonation_log" ("platform_admin_id", "started_at");
