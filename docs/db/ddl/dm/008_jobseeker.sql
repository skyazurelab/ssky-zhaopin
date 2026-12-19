-- 求职者管理（后台）：账号状态变更日志。
-- 新增表放进独立增量文件，避免修改已登记的文件触发 schema_migration checksum 漂移。

CREATE TABLE "user_status_log" (
  "id" bigint NOT NULL  ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "user_id" bigint NOT NULL ,
  "operator_admin_id" bigint NOT NULL ,
  "old_status" varchar(20) NOT NULL DEFAULT '' ,
  "new_status" varchar(20) NOT NULL ,
  "reason" varchar(500) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  PRIMARY KEY ("id"),
  KEY "idx_tenant_id_user_id" ("tenant_id", "user_id"),
  KEY "idx_tenant_id_created_at" ("tenant_id", "created_at")
)    COMMENT='求职者账号状态变更日志'
