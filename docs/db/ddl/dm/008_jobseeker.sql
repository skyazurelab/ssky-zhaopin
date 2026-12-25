-- 求职者管理（后台）：账号状态变更日志。
-- 新增表放进独立增量文件，避免修改已登记的文件触发 schema_migration checksum 漂移。

CREATE SEQUENCE "seq_user_status_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "user_status_log"(
"id" bigint DEFAULT "seq_user_status_log".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"user_id" bigint NOT NULL ,
"operator_admin_id" bigint NOT NULL ,
"old_status" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"new_status" varchar(20 CHAR) NOT NULL ,
"reason" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "user_status_log" IS '求职者账号状态变更日志';
COMMENT ON COLUMN "user_status_log"."id" IS '主键';
COMMENT ON COLUMN "user_status_log"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "user_status_log"."user_id" IS '用户ID';
COMMENT ON COLUMN "user_status_log"."operator_admin_id" IS '操作管理员ID';
COMMENT ON COLUMN "user_status_log"."old_status" IS '变更前状态';
COMMENT ON COLUMN "user_status_log"."new_status" IS '变更后状态';
COMMENT ON COLUMN "user_status_log"."reason" IS '变更原因';
COMMENT ON COLUMN "user_status_log"."created_at" IS '创建时间';

-- indexes

CREATE INDEX "user_status_log_idx_tenant_id_user_id" ON "user_status_log" ("tenant_id", "user_id");

CREATE INDEX "user_status_log_idx_tenant_id_created_at" ON "user_status_log" ("tenant_id", "created_at");
