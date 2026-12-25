-- M6 增量：人工审核队列 + 协议版本规整
-- 说明：003_tenant.sql 已合并 M6 的表与列（admin_user_role / live_room_job 及
-- agreement / admin_role / live_room 的 M6 字段），本文件不再重复建表或加列，
-- 避免全新库按 001→006 顺序执行时冲突。
-- moderation_task 是 003 之后新增的表，仍由本文件创建；协议 version 规整保留给存量库。
-- 注意：已有库若已执行旧版 004（含重复定义），本文件 checksum 会变化，需先审查再用
--       go run ./hack/migrate --baseline 重新登记台账。

UPDATE agreement SET version = CAST(split_part(CAST(version AS text), '.', 1) AS integer);

CREATE TABLE "moderation_task" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "target_type" varchar(20) NOT NULL ,
  "target_id" varchar(40) NOT NULL DEFAULT '' ,
  "target_title" varchar(200) NOT NULL DEFAULT '' ,
  "priority" varchar(10) NOT NULL DEFAULT 'normal' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "submitter_type" varchar(20) NOT NULL DEFAULT 'user' ,
  "submitter_id" bigint NOT NULL DEFAULT 0 ,
  "submitter_name" varchar(100) NOT NULL DEFAULT '' ,
  "snapshot_json" jsonb DEFAULT NULL ,
  "reason" varchar(500) NOT NULL DEFAULT '' ,
  "note" varchar(1000) NOT NULL DEFAULT '' ,
  "penalty" varchar(30) NOT NULL DEFAULT 'none' ,
  "reviewer_id" bigint NOT NULL DEFAULT 0 ,
  "reviewed_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "moderation_task" IS '人工审核队列';

-- 索引（PG 不支持表内 KEY，统一拆为独立 CREATE INDEX）

CREATE INDEX "moderation_task_idx_tenant_id_status_priority" ON "moderation_task" ("tenant_id", "status", "priority", "created_at");

CREATE INDEX "moderation_task_idx_tenant_id_target" ON "moderation_task" ("tenant_id", "target_type", "target_id");

CREATE INDEX "moderation_task_idx_tenant_id_reviewer" ON "moderation_task" ("tenant_id", "reviewer_id", "reviewed_at");

CREATE INDEX "moderation_task_idx_tenant_id_created_at" ON "moderation_task" ("tenant_id", "created_at");
