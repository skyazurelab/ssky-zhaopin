-- 平台表：租户、域名、配置、配额、订阅、微信、审计
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

SET NAMES utf8mb4

CREATE TABLE "tenant" (
  "id" bigint NOT NULL  ,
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
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_code" ("code"),
  KEY "idx_status" ("status"),
  KEY "idx_expires_at" ("expires_at")
)    COMMENT='租户主表'

CREATE TABLE "tenant_domain" (
  "id" bigint NOT NULL  ,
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
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_host" ("host"),
  KEY "idx_tenant_id_is_primary" ("tenant_id", "is_primary")
)    COMMENT='租户域名'

CREATE TABLE "tenant_config" (
  "id" bigint NOT NULL  ,
  "tenant_id" bigint NOT NULL ,
  "config_key" varchar(64) NOT NULL ,
  "value_json" clob DEFAULT NULL ,
  "is_secret" smallint NOT NULL DEFAULT 0 ,
  "version" int NOT NULL DEFAULT 1 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_tenant_id_config_key" ("tenant_id", "config_key")
)    COMMENT='租户配置（键值）'

CREATE TABLE "tenant_quota" (
  "id" bigint NOT NULL  ,
  "tenant_id" bigint NOT NULL ,
  "resource" varchar(32) NOT NULL ,
  "limit_value" bigint NOT NULL DEFAULT 0 ,
  "used_value" bigint NOT NULL DEFAULT 0 ,
  "period" varchar(16) NOT NULL DEFAULT 'total' ,
  "reset_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_tenant_id_resource" ("tenant_id", "resource"),
  KEY "idx_reset_at" ("reset_at")
)    COMMENT='租户资源配额'

CREATE TABLE "tenant_subscription" (
  "id" bigint NOT NULL  ,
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
  PRIMARY KEY ("id"),
  KEY "idx_tenant_id_status" ("tenant_id", "status"),
  KEY "idx_end_at" ("end_at")
)    COMMENT='租户订阅周期'

CREATE TABLE "tenant_wechat" (
  "id" bigint NOT NULL  ,
  "tenant_id" bigint NOT NULL ,
  "channel" varchar(16) NOT NULL ,
  "appid" varchar(64) NOT NULL ,
  "appsecret_enc" varchar(255) NOT NULL DEFAULT '' ,
  "token" varchar(64) NOT NULL DEFAULT '' ,
  "aes_key_enc" varchar(255) NOT NULL DEFAULT '' ,
  "mch_id" varchar(64) NOT NULL DEFAULT '' ,
  "mch_key_enc" varchar(255) NOT NULL DEFAULT '' ,
  "cert_path" varchar(255) NOT NULL DEFAULT '' ,
  "template_ids_json" clob DEFAULT NULL ,
  "status" varchar(16) NOT NULL DEFAULT 'pending' ,
  "open_platform_appid" varchar(64) NOT NULL DEFAULT '' ,
  "unionid_ready" smallint NOT NULL DEFAULT 0 ,
  "key_version" int NOT NULL DEFAULT 1 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_appid" ("appid"),
  UNIQUE KEY "uk_tenant_id_channel" ("tenant_id", "channel"),
  KEY "idx_status" ("status")
)    COMMENT='租户微信配置'

CREATE TABLE "tenant_operation_log" (
  "id" bigint NOT NULL  ,
  "tenant_id" bigint NOT NULL ,
  "actor_type" varchar(16) NOT NULL DEFAULT 'tenant_admin' ,
  "actor_id" bigint NOT NULL DEFAULT 0 ,
  "actor_name" varchar(64) NOT NULL DEFAULT '' ,
  "impersonation_id" char(26) NOT NULL DEFAULT '' ,
  "module" varchar(32) NOT NULL DEFAULT '' ,
  "action" varchar(64) NOT NULL DEFAULT '' ,
  "target_type" varchar(32) NOT NULL DEFAULT '' ,
  "target_id" bigint NOT NULL DEFAULT 0 ,
  "detail_json" clob DEFAULT NULL ,
  "ip" varchar(45) NOT NULL DEFAULT '' ,
  "result" varchar(16) NOT NULL DEFAULT 'success' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  KEY "idx_tenant_id_created_at" ("tenant_id", "created_at"),
  KEY "idx_tenant_id_actor_type_created_at" ("tenant_id", "actor_type", "created_at"),
  KEY "idx_impersonation_id" ("impersonation_id")
)    COMMENT='租户侧操作审计（含平台代操作标记）'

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
  "modules" clob DEFAULT NULL ,
  "write_actions" clob DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_ticket_id" ("ticket_id"),
  KEY "idx_tenant_id_started_at" ("tenant_id", "started_at"),
  KEY "idx_platform_admin_id_started_at" ("platform_admin_id", "started_at")
)    COMMENT='平台代操作审计（append-only）'
