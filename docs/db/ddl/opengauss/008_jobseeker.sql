-- 求职者管理（后台）：账号状态变更日志。
-- 新增表放进独立增量文件，避免修改已登记的文件触发 schema_migration checksum 漂移。

CREATE TABLE "user_status_log" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "user_id" bigint NOT NULL ,
  "operator_admin_id" bigint NOT NULL ,
  "old_status" varchar(20) NOT NULL DEFAULT '' ,
  "new_status" varchar(20) NOT NULL ,
  "reason" varchar(500) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "user_status_log" IS '求职者账号状态变更日志';

-- 索引（PG 不支持表内 KEY，统一拆为独立 CREATE INDEX）

CREATE INDEX "user_status_log_idx_tenant_id_user_id" ON "user_status_log" ("tenant_id", "user_id");

CREATE INDEX "user_status_log_idx_tenant_id_created_at" ON "user_status_log" ("tenant_id", "created_at");
