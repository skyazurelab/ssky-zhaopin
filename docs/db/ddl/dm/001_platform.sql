-- 平台表：租户、域名、配置、配额、订阅、微信、审计
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

CREATE SEQUENCE "seq_tenant" START WITH 1 INCREMENT BY 1;
CREATE TABLE "tenant"(
"id" bigint DEFAULT "seq_tenant".NEXTVAL NOT NULL ,
"code" varchar(32 CHAR) NOT NULL ,
"name" varchar(100 CHAR) NOT NULL ,
"short_name" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"status" varchar(16 CHAR) NOT NULL DEFAULT 'provisioning' ,
"package_id" int NOT NULL DEFAULT 0 ,
"contact_name" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"contact_mobile" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"contact_email" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"timezone" varchar(32 CHAR) NOT NULL DEFAULT 'Asia/Shanghai' ,
"locale" varchar(16 CHAR) NOT NULL DEFAULT 'zh-CN' ,
"logo_url" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"theme_color" varchar(16 CHAR) NOT NULL DEFAULT '#1677ff' ,
"primary_domain" varchar(128 CHAR) NOT NULL DEFAULT '' ,
"trial_ends_at" timestamp DEFAULT NULL ,
"expires_at" timestamp DEFAULT NULL ,
"grace_until" timestamp DEFAULT NULL ,
"deleted_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant" IS '租户主表';
COMMENT ON COLUMN "tenant"."id" IS '租户 ID，默认租户固定为 1';
COMMENT ON COLUMN "tenant"."code" IS '租户码 ^[a-z][a-z0-9-]{2,31}$';
COMMENT ON COLUMN "tenant"."name" IS '租户全称';
COMMENT ON COLUMN "tenant"."short_name" IS '简称，短信与页面标题用';
COMMENT ON COLUMN "tenant"."status" IS 'provisioning/active/grace/frozen/disabled/archived';
COMMENT ON COLUMN "tenant"."package_id" IS '当前套餐模板';
COMMENT ON COLUMN "tenant"."contact_name" IS '商务联系人';
COMMENT ON COLUMN "tenant"."contact_mobile" IS '商务联系电话';
COMMENT ON COLUMN "tenant"."contact_email" IS '商务邮箱';
COMMENT ON COLUMN "tenant"."timezone" IS '时区';
COMMENT ON COLUMN "tenant"."locale" IS '语言';
COMMENT ON COLUMN "tenant"."logo_url" IS '品牌 Logo';
COMMENT ON COLUMN "tenant"."theme_color" IS '主题色';
COMMENT ON COLUMN "tenant"."primary_domain" IS '冗余主域名';
COMMENT ON COLUMN "tenant"."trial_ends_at" IS '试用结束';
COMMENT ON COLUMN "tenant"."expires_at" IS '到期时间';
COMMENT ON COLUMN "tenant"."grace_until" IS '宽限截止';
COMMENT ON COLUMN "tenant"."deleted_at" IS '软删时间';
COMMENT ON COLUMN "tenant"."created_at" IS '创建时间';
COMMENT ON COLUMN "tenant"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_tenant_domain" START WITH 1 INCREMENT BY 1;
CREATE TABLE "tenant_domain"(
"id" bigint DEFAULT "seq_tenant_domain".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL ,
"host" varchar(128 CHAR) NOT NULL ,
"type" varchar(16 CHAR) NOT NULL DEFAULT 'sub' ,
"is_primary" smallint NOT NULL DEFAULT 0 ,
"verify_token" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"verified_at" timestamp DEFAULT NULL ,
"ssl_status" varchar(16 CHAR) NOT NULL DEFAULT 'pending' ,
"status" varchar(16 CHAR) NOT NULL DEFAULT 'pending' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_domain" IS '租户域名';
COMMENT ON COLUMN "tenant_domain"."id" IS '主键';
COMMENT ON COLUMN "tenant_domain"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "tenant_domain"."host" IS '域名，统一小写去端口';
COMMENT ON COLUMN "tenant_domain"."type" IS 'primary/sub/custom';
COMMENT ON COLUMN "tenant_domain"."is_primary" IS '每租户仅一条';
COMMENT ON COLUMN "tenant_domain"."verify_token" IS '自定义域名 TXT 校验值';
COMMENT ON COLUMN "tenant_domain"."verified_at" IS '校验通过时间';
COMMENT ON COLUMN "tenant_domain"."ssl_status" IS 'pending/issued/failed';
COMMENT ON COLUMN "tenant_domain"."status" IS 'pending/verified/failed';
COMMENT ON COLUMN "tenant_domain"."created_at" IS '创建时间';
COMMENT ON COLUMN "tenant_domain"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_tenant_config" START WITH 1 INCREMENT BY 1;
CREATE TABLE "tenant_config"(
"id" bigint DEFAULT "seq_tenant_config".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL ,
"config_key" varchar(64 CHAR) NOT NULL ,
"value_json" clob DEFAULT NULL ,
"is_secret" smallint NOT NULL DEFAULT 0 ,
"version" int NOT NULL DEFAULT 1 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_config" IS '租户配置（键值）';
COMMENT ON COLUMN "tenant_config"."id" IS '主键';
COMMENT ON COLUMN "tenant_config"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "tenant_config"."config_key" IS '配置键';
COMMENT ON COLUMN "tenant_config"."value_json" IS '结构化配置值';
COMMENT ON COLUMN "tenant_config"."is_secret" IS '密钥类只存密文，接口不回显';
COMMENT ON COLUMN "tenant_config"."version" IS '乐观锁版本';
COMMENT ON COLUMN "tenant_config"."created_at" IS '创建时间';
COMMENT ON COLUMN "tenant_config"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_tenant_quota" START WITH 1 INCREMENT BY 1;
CREATE TABLE "tenant_quota"(
"id" bigint DEFAULT "seq_tenant_quota".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL ,
"resource" varchar(32 CHAR) NOT NULL ,
"limit_value" bigint NOT NULL DEFAULT 0 ,
"used_value" bigint NOT NULL DEFAULT 0 ,
"period" varchar(16 CHAR) NOT NULL DEFAULT 'total' ,
"reset_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_quota" IS '租户资源配额';
COMMENT ON COLUMN "tenant_quota"."id" IS '主键';
COMMENT ON COLUMN "tenant_quota"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "tenant_quota"."resource" IS 'job_active/resume_view/storage_mb/admin_seat/sms_daily/api_qps/export_rows';
COMMENT ON COLUMN "tenant_quota"."limit_value" IS '上限，0 表示不限';
COMMENT ON COLUMN "tenant_quota"."used_value" IS '已用';
COMMENT ON COLUMN "tenant_quota"."period" IS 'none/day/month/total';
COMMENT ON COLUMN "tenant_quota"."reset_at" IS '下次重置时间';
COMMENT ON COLUMN "tenant_quota"."created_at" IS '创建时间';
COMMENT ON COLUMN "tenant_quota"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_tenant_subscription" START WITH 1 INCREMENT BY 1;
CREATE TABLE "tenant_subscription"(
"id" bigint DEFAULT "seq_tenant_subscription".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL ,
"package_id" int NOT NULL DEFAULT 0 ,
"status" varchar(16 CHAR) NOT NULL DEFAULT 'trial' ,
"start_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"end_at" timestamp DEFAULT NULL ,
"grace_until" timestamp DEFAULT NULL ,
"auto_renew" smallint NOT NULL DEFAULT 0 ,
"source_order_id" varchar(32 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_subscription" IS '租户订阅周期';
COMMENT ON COLUMN "tenant_subscription"."id" IS '主键';
COMMENT ON COLUMN "tenant_subscription"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "tenant_subscription"."package_id" IS '套餐模板';
COMMENT ON COLUMN "tenant_subscription"."status" IS 'trial/active/grace/frozen/expired';
COMMENT ON COLUMN "tenant_subscription"."start_at" IS '开始';
COMMENT ON COLUMN "tenant_subscription"."end_at" IS '结束';
COMMENT ON COLUMN "tenant_subscription"."grace_until" IS '宽限截止';
COMMENT ON COLUMN "tenant_subscription"."auto_renew" IS '自动续费';
COMMENT ON COLUMN "tenant_subscription"."source_order_id" IS '来源支付订单';
COMMENT ON COLUMN "tenant_subscription"."created_at" IS '创建时间';
COMMENT ON COLUMN "tenant_subscription"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_tenant_wechat" START WITH 1 INCREMENT BY 1;
CREATE TABLE "tenant_wechat"(
"id" bigint DEFAULT "seq_tenant_wechat".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL ,
"channel" varchar(16 CHAR) NOT NULL ,
"appid" varchar(64 CHAR) NOT NULL ,
"appsecret_enc" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"token" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"aes_key_enc" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"mch_id" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"mch_key_enc" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"cert_path" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"template_ids_json" clob DEFAULT NULL ,
"status" varchar(16 CHAR) NOT NULL DEFAULT 'pending' ,
"open_platform_appid" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"unionid_ready" smallint NOT NULL DEFAULT 0 ,
"key_version" int NOT NULL DEFAULT 1 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_wechat" IS '租户微信配置';
COMMENT ON COLUMN "tenant_wechat"."id" IS '主键';
COMMENT ON COLUMN "tenant_wechat"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "tenant_wechat"."channel" IS 'mp/mini';
COMMENT ON COLUMN "tenant_wechat"."appid" IS '应用 appid，全局唯一';
COMMENT ON COLUMN "tenant_wechat"."appsecret_enc" IS 'appsecret 密文';
COMMENT ON COLUMN "tenant_wechat"."token" IS '服务器校验 token';
COMMENT ON COLUMN "tenant_wechat"."aes_key_enc" IS '消息加解密 key 密文';
COMMENT ON COLUMN "tenant_wechat"."mch_id" IS '商户号';
COMMENT ON COLUMN "tenant_wechat"."mch_key_enc" IS '商户密钥密文';
COMMENT ON COLUMN "tenant_wechat"."cert_path" IS '证书路径';
COMMENT ON COLUMN "tenant_wechat"."template_ids_json" IS '模板消息 ID 映射';
COMMENT ON COLUMN "tenant_wechat"."status" IS 'pending/active/disabled';
COMMENT ON COLUMN "tenant_wechat"."open_platform_appid" IS '所属开放平台主体';
COMMENT ON COLUMN "tenant_wechat"."unionid_ready" IS '公众号与小程序是否同一开放平台';
COMMENT ON COLUMN "tenant_wechat"."key_version" IS '密文密钥版本';
COMMENT ON COLUMN "tenant_wechat"."created_at" IS '创建时间';
COMMENT ON COLUMN "tenant_wechat"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_tenant_operation_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "tenant_operation_log"(
"id" bigint DEFAULT "seq_tenant_operation_log".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL ,
"actor_type" varchar(16 CHAR) NOT NULL DEFAULT 'tenant_admin' ,
"actor_id" bigint NOT NULL DEFAULT 0 ,
"actor_name" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"impersonation_id" char(26) NOT NULL DEFAULT '' ,
"module" varchar(32 CHAR) NOT NULL DEFAULT '' ,
"action" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"target_type" varchar(32 CHAR) NOT NULL DEFAULT '' ,
"target_id" bigint NOT NULL DEFAULT 0 ,
"detail_json" clob DEFAULT NULL ,
"ip" varchar(45 CHAR) NOT NULL DEFAULT '' ,
"result" varchar(16 CHAR) NOT NULL DEFAULT 'success' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "tenant_operation_log" IS '租户侧操作审计（含平台代操作标记）';
COMMENT ON COLUMN "tenant_operation_log"."id" IS '主键';
COMMENT ON COLUMN "tenant_operation_log"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "tenant_operation_log"."actor_type" IS 'tenant_admin/platform';
COMMENT ON COLUMN "tenant_operation_log"."actor_id" IS '真实操作者 ID';
COMMENT ON COLUMN "tenant_operation_log"."actor_name" IS '操作者名（冗余）';
COMMENT ON COLUMN "tenant_operation_log"."impersonation_id" IS '平台进入时关联 ticket 日志 id';
COMMENT ON COLUMN "tenant_operation_log"."module" IS '模块';
COMMENT ON COLUMN "tenant_operation_log"."action" IS '操作';
COMMENT ON COLUMN "tenant_operation_log"."target_type" IS '对象类型';
COMMENT ON COLUMN "tenant_operation_log"."target_id" IS '对象 ID';
COMMENT ON COLUMN "tenant_operation_log"."detail_json" IS '变更前后摘要';
COMMENT ON COLUMN "tenant_operation_log"."ip" IS '来源 IP';
COMMENT ON COLUMN "tenant_operation_log"."result" IS 'success/failed';
COMMENT ON COLUMN "tenant_operation_log"."created_at" IS '时间';
COMMENT ON COLUMN "tenant_operation_log"."updated_at" IS '更新时间';

CREATE TABLE "platform_impersonation_log"(
"id" char(26) NOT NULL ,
"tenant_id" bigint NOT NULL ,
"tenant_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"platform_admin_id" bigint NOT NULL ,
"platform_admin_name" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"ticket_id" varchar(64 CHAR) NOT NULL ,
"scope" varchar(16 CHAR) NOT NULL DEFAULT 'readonly' ,
"reason" varchar(255 CHAR) NOT NULL ,
"started_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"ended_at" timestamp DEFAULT NULL ,
"duration_sec" int NOT NULL DEFAULT 0 ,
"ip" varchar(45 CHAR) NOT NULL DEFAULT '' ,
"user_agent" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"modules" clob DEFAULT NULL ,
"write_actions" clob DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "platform_impersonation_log" IS '平台代操作审计（append-only）';
COMMENT ON COLUMN "platform_impersonation_log"."id" IS 'ULID';
COMMENT ON COLUMN "platform_impersonation_log"."tenant_id" IS '目标租户';
COMMENT ON COLUMN "platform_impersonation_log"."tenant_name" IS '目标租户名（冗余）';
COMMENT ON COLUMN "platform_impersonation_log"."platform_admin_id" IS '平台操作者';
COMMENT ON COLUMN "platform_impersonation_log"."platform_admin_name" IS '平台操作者名（冗余）';
COMMENT ON COLUMN "platform_impersonation_log"."ticket_id" IS '票据编号，与 token imp 对应';
COMMENT ON COLUMN "platform_impersonation_log"."scope" IS 'readonly/full';
COMMENT ON COLUMN "platform_impersonation_log"."reason" IS '进入原因';
COMMENT ON COLUMN "platform_impersonation_log"."started_at" IS '开始';
COMMENT ON COLUMN "platform_impersonation_log"."ended_at" IS '结束';
COMMENT ON COLUMN "platform_impersonation_log"."duration_sec" IS '时长（秒）';
COMMENT ON COLUMN "platform_impersonation_log"."ip" IS '来源 IP';
COMMENT ON COLUMN "platform_impersonation_log"."user_agent" IS 'UA';
COMMENT ON COLUMN "platform_impersonation_log"."modules" IS '访问过的模块摘要';
COMMENT ON COLUMN "platform_impersonation_log"."write_actions" IS '写操作计数与首条摘要';
COMMENT ON COLUMN "platform_impersonation_log"."created_at" IS '创建时间';
COMMENT ON COLUMN "platform_impersonation_log"."updated_at" IS '更新时间';

-- indexes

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
