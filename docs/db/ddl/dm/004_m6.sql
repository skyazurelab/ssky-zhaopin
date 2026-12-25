-- M6 增量：人工审核队列 + 协议版本规整
-- 说明：003_tenant.sql 已合并 M6 的表与列（admin_user_role / live_room_job 及
-- agreement / admin_role / live_room 的 M6 字段），本文件不再重复建表或加列，
-- 避免全新库按 001→006 顺序执行时冲突。
-- moderation_task 是 003 之后新增的表，仍由本文件创建；协议 version 规整保留给存量库。
-- 注意：已有库若已执行旧版 004（含重复定义），本文件 checksum 会变化，需先审查再用
--       go run ./hack/migrate --baseline 重新登记台账。

UPDATE "agreement" SET "version" = CAST(CASE WHEN INSTR("version", '.') > 0 THEN SUBSTR("version", 1, INSTR("version", '.') - 1) ELSE "version" END AS BIGINT);

CREATE SEQUENCE "seq_moderation_task" START WITH 1 INCREMENT BY 1;
CREATE TABLE "moderation_task"(
"id" bigint DEFAULT "seq_moderation_task".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"target_type" varchar(20 CHAR) NOT NULL ,
"target_id" varchar(40 CHAR) NOT NULL DEFAULT '' ,
"target_title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"priority" varchar(10 CHAR) NOT NULL DEFAULT 'normal' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"submitter_type" varchar(20 CHAR) NOT NULL DEFAULT 'user' ,
"submitter_id" bigint NOT NULL DEFAULT 0 ,
"submitter_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"snapshot_json" clob DEFAULT NULL ,
"reason" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"note" varchar(1000 CHAR) NOT NULL DEFAULT '' ,
"penalty" varchar(30 CHAR) NOT NULL DEFAULT 'none' ,
"reviewer_id" bigint NOT NULL DEFAULT 0 ,
"reviewed_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "moderation_task" IS '人工审核队列';
COMMENT ON COLUMN "moderation_task"."id" IS '主键';
COMMENT ON COLUMN "moderation_task"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "moderation_task"."target_type" IS 'job_post/company/article/resume/message/comment';
COMMENT ON COLUMN "moderation_task"."target_id" IS '业务对象ID（字符串，兼容非数字主键）';
COMMENT ON COLUMN "moderation_task"."target_title" IS '对象标题（提交时快照）';
COMMENT ON COLUMN "moderation_task"."priority" IS 'low/normal/high';
COMMENT ON COLUMN "moderation_task"."status" IS 'pending/approved/rejected';
COMMENT ON COLUMN "moderation_task"."submitter_type" IS 'user/company';
COMMENT ON COLUMN "moderation_task"."submitter_id" IS '提交人ID';
COMMENT ON COLUMN "moderation_task"."submitter_name" IS '提交人名称（快照）';
COMMENT ON COLUMN "moderation_task"."snapshot_json" IS '提交时内容快照';
COMMENT ON COLUMN "moderation_task"."reason" IS '驳回原因';
COMMENT ON COLUMN "moderation_task"."note" IS '内部备注';
COMMENT ON COLUMN "moderation_task"."penalty" IS 'none/warning/offline_job/disable_company/ban_user';
COMMENT ON COLUMN "moderation_task"."reviewer_id" IS '审核人ID';
COMMENT ON COLUMN "moderation_task"."reviewed_at" IS '审核时间';
COMMENT ON COLUMN "moderation_task"."created_at" IS '创建时间';
COMMENT ON COLUMN "moderation_task"."updated_at" IS '更新时间';

-- indexes

CREATE INDEX "moderation_task_idx_tenant_id_status_priority" ON "moderation_task" ("tenant_id", "status", "priority", "created_at");

CREATE INDEX "moderation_task_idx_tenant_id_target" ON "moderation_task" ("tenant_id", "target_type", "target_id");

CREATE INDEX "moderation_task_idx_tenant_id_reviewer" ON "moderation_task" ("tenant_id", "reviewer_id", "reviewed_at");

CREATE INDEX "moderation_task_idx_tenant_id_created_at" ON "moderation_task" ("tenant_id", "created_at");
