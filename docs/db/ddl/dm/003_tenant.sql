-- 租户表：全部带 tenant_id
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

CREATE SEQUENCE "seq_user" START WITH 1 INCREMENT BY 1;
CREATE TABLE "user"(
"id" bigint DEFAULT "seq_user".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"mobile" varchar(20 CHAR) NOT NULL ,
"password_hash" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"nickname" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"avatar" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"gender" varchar(20 CHAR) NOT NULL DEFAULT 'undisclosed' ,
"wechat_openid" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"wechat_unionid" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'active' ,
"last_login_at" timestamp DEFAULT NULL ,
"email" varchar(120 CHAR) DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "user" IS 'C 端求职者账号';
COMMENT ON COLUMN "user"."id" IS '主键';
COMMENT ON COLUMN "user"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "user"."mobile" IS '手机号';
COMMENT ON COLUMN "user"."password_hash" IS '密码哈希';
COMMENT ON COLUMN "user"."nickname" IS '昵称';
COMMENT ON COLUMN "user"."avatar" IS '头像';
COMMENT ON COLUMN "user"."gender" IS '性别';
COMMENT ON COLUMN "user"."wechat_openid" IS '微信openid';
COMMENT ON COLUMN "user"."wechat_unionid" IS '微信unionid';
COMMENT ON COLUMN "user"."status" IS '账号状态';
COMMENT ON COLUMN "user"."last_login_at" IS '最后登录时间';
COMMENT ON COLUMN "user"."email" IS '绑定邮箱';
COMMENT ON COLUMN "user"."created_at" IS '创建时间';
COMMENT ON COLUMN "user"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_admin_user" START WITH 1 INCREMENT BY 1;
CREATE TABLE "admin_user"(
"id" bigint DEFAULT "seq_admin_user".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"username" varchar(50 CHAR) NOT NULL ,
"password_hash" varchar(255 CHAR) NOT NULL ,
"name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"avatar" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"role_id" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'active' ,
"last_login_at" timestamp DEFAULT NULL ,
"last_login_ip" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"phone" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"email" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_user" IS '租户后台管理员账号';
COMMENT ON COLUMN "admin_user"."id" IS '主键';
COMMENT ON COLUMN "admin_user"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "admin_user"."username" IS '登录账号';
COMMENT ON COLUMN "admin_user"."password_hash" IS '密码哈希';
COMMENT ON COLUMN "admin_user"."name" IS '昵称';
COMMENT ON COLUMN "admin_user"."avatar" IS '头像';
COMMENT ON COLUMN "admin_user"."role_id" IS '角色ID';
COMMENT ON COLUMN "admin_user"."status" IS '账号状态';
COMMENT ON COLUMN "admin_user"."last_login_at" IS '最后登录时间';
COMMENT ON COLUMN "admin_user"."last_login_ip" IS '最后登录IP';
COMMENT ON COLUMN "admin_user"."phone" IS '手机号';
COMMENT ON COLUMN "admin_user"."email" IS '邮箱';
COMMENT ON COLUMN "admin_user"."created_at" IS '创建时间';
COMMENT ON COLUMN "admin_user"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_admin_user_role" START WITH 1 INCREMENT BY 1;
CREATE TABLE "admin_user_role"(
"id" bigint DEFAULT "seq_admin_user_role".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"admin_user_id" bigint NOT NULL ,
"role_id" bigint NOT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_user_role" IS '管理员-角色关联';
COMMENT ON COLUMN "admin_user_role"."id" IS '主键';
COMMENT ON COLUMN "admin_user_role"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "admin_user_role"."admin_user_id" IS '管理员ID';
COMMENT ON COLUMN "admin_user_role"."role_id" IS '角色ID';
COMMENT ON COLUMN "admin_user_role"."created_at" IS '创建时间';
COMMENT ON COLUMN "admin_user_role"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_admin_role" START WITH 1 INCREMENT BY 1;
CREATE TABLE "admin_role"(
"id" bigint DEFAULT "seq_admin_role".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"name" varchar(100 CHAR) NOT NULL ,
"code" varchar(50 CHAR) NOT NULL ,
"description" varchar(255 CHAR) DEFAULT NULL ,
"is_system" smallint NOT NULL DEFAULT 0 ,
"permission_json" clob DEFAULT NULL ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_role" IS '租户后台角色与权限';
COMMENT ON COLUMN "admin_role"."id" IS '主键';
COMMENT ON COLUMN "admin_role"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "admin_role"."name" IS '角色名称';
COMMENT ON COLUMN "admin_role"."code" IS '角色编码';
COMMENT ON COLUMN "admin_role"."description" IS '角色说明';
COMMENT ON COLUMN "admin_role"."is_system" IS '是否系统内置角色';
COMMENT ON COLUMN "admin_role"."permission_json" IS '权限JSON';
COMMENT ON COLUMN "admin_role"."status" IS '状态';
COMMENT ON COLUMN "admin_role"."created_at" IS '创建时间';
COMMENT ON COLUMN "admin_role"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_admin_operation_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "admin_operation_log"(
"id" bigint DEFAULT "seq_admin_operation_log".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"admin_id" bigint NOT NULL DEFAULT 0 ,
"admin_name" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"permission_code" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"method" varchar(10 CHAR) NOT NULL DEFAULT '' ,
"path" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"target_id" bigint NOT NULL DEFAULT 0 ,
"summary" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"result" varchar(20 CHAR) NOT NULL DEFAULT 'success' ,
"http_code" int NOT NULL DEFAULT 0 ,
"ip" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"duration_ms" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_operation_log" IS '租户后台操作审计';
COMMENT ON COLUMN "admin_operation_log"."id" IS '主键';
COMMENT ON COLUMN "admin_operation_log"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "admin_operation_log"."admin_id" IS '操作管理员ID';
COMMENT ON COLUMN "admin_operation_log"."admin_name" IS '操作管理员账号';
COMMENT ON COLUMN "admin_operation_log"."permission_code" IS '命中的权限码（资源.动作）';
COMMENT ON COLUMN "admin_operation_log"."method" IS 'HTTP 方法';
COMMENT ON COLUMN "admin_operation_log"."path" IS '请求路径';
COMMENT ON COLUMN "admin_operation_log"."target_id" IS '请求里的 id 参数';
COMMENT ON COLUMN "admin_operation_log"."summary" IS '参数摘要（敏感字段已脱敏）';
COMMENT ON COLUMN "admin_operation_log"."result" IS 'success/failed';
COMMENT ON COLUMN "admin_operation_log"."http_code" IS 'HTTP 状态码';
COMMENT ON COLUMN "admin_operation_log"."ip" IS '来源IP';
COMMENT ON COLUMN "admin_operation_log"."duration_ms" IS '耗时（毫秒）';
COMMENT ON COLUMN "admin_operation_log"."created_at" IS '创建时间';
COMMENT ON COLUMN "admin_operation_log"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_company" START WITH 1 INCREMENT BY 1;
CREATE TABLE "company"(
"id" bigint DEFAULT "seq_company".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending_review' ,
"owner_user_id" bigint NOT NULL DEFAULT 0 ,
"name" varchar(200 CHAR) NOT NULL ,
"short_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"logo" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"industry_id" bigint NOT NULL DEFAULT 0 ,
"scale" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"financing_stage" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"province_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"city_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"district_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"address" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"longitude" decimal(10,6) NOT NULL DEFAULT 0 ,
"latitude" decimal(10,6) NOT NULL DEFAULT 0 ,
"description" text NULL ,
"benefit_tags" clob DEFAULT NULL ,
"admin_remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "company" IS '企业主体';
COMMENT ON COLUMN "company"."id" IS '主键';
COMMENT ON COLUMN "company"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "company"."status" IS 'pending_review/active/rejected/disabled/closed';
COMMENT ON COLUMN "company"."owner_user_id" IS '绑定用户ID';
COMMENT ON COLUMN "company"."name" IS '企业名称';
COMMENT ON COLUMN "company"."short_name" IS '企业简称';
COMMENT ON COLUMN "company"."logo" IS '企业Logo';
COMMENT ON COLUMN "company"."industry_id" IS '行业ID';
COMMENT ON COLUMN "company"."scale" IS '公司规模';
COMMENT ON COLUMN "company"."financing_stage" IS '融资阶段';
COMMENT ON COLUMN "company"."province_code" IS '省编码';
COMMENT ON COLUMN "company"."city_code" IS '市编码';
COMMENT ON COLUMN "company"."district_code" IS '区编码';
COMMENT ON COLUMN "company"."address" IS '地址';
COMMENT ON COLUMN "company"."longitude" IS '经度';
COMMENT ON COLUMN "company"."latitude" IS '纬度';
COMMENT ON COLUMN "company"."description" IS '企业介绍';
COMMENT ON COLUMN "company"."benefit_tags" IS '福利标签JSON';
COMMENT ON COLUMN "company"."admin_remark" IS '平台审核备注';
COMMENT ON COLUMN "company"."created_at" IS '创建时间';
COMMENT ON COLUMN "company"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_company_user" START WITH 1 INCREMENT BY 1;
CREATE TABLE "company_user"(
"id" bigint DEFAULT "seq_company_user".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL ,
"username" varchar(50 CHAR) NOT NULL ,
"mobile" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"password_hash" varchar(255 CHAR) NOT NULL ,
"realname" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"is_owner" smallint NOT NULL DEFAULT 1 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'active' ,
"last_login_at" timestamp DEFAULT NULL ,
"token_version" integer NOT NULL DEFAULT 0 ,
"last_password_change_at" timestamp DEFAULT NULL ,
"settings" clob DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_user" IS '企业子账号';
COMMENT ON COLUMN "company_user"."id" IS '主键';
COMMENT ON COLUMN "company_user"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "company_user"."company_id" IS '企业ID';
COMMENT ON COLUMN "company_user"."username" IS '登录账号';
COMMENT ON COLUMN "company_user"."mobile" IS '手机号';
COMMENT ON COLUMN "company_user"."password_hash" IS '密码哈希';
COMMENT ON COLUMN "company_user"."realname" IS '真实姓名';
COMMENT ON COLUMN "company_user"."is_owner" IS '是否主账号 0=否 1=是';
COMMENT ON COLUMN "company_user"."status" IS '账号状态';
COMMENT ON COLUMN "company_user"."last_login_at" IS '最后登录时间';
COMMENT ON COLUMN "company_user"."token_version" IS '登录态版本：改密/重置/停用时 +1，使旧 Token 失效';
COMMENT ON COLUMN "company_user"."last_password_change_at" IS '最近一次修改密码时间';
COMMENT ON COLUMN "company_user"."settings" IS '个人偏好设置（通知等）';
COMMENT ON COLUMN "company_user"."created_at" IS '创建时间';
COMMENT ON COLUMN "company_user"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_company_auth" START WITH 1 INCREMENT BY 1;
CREATE TABLE "company_auth"(
"id" bigint DEFAULT "seq_company_auth".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL ,
"license_no" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"license_image" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"legal_person" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"company_type" varchar(32 CHAR) NOT NULL DEFAULT '' ,
"registered_capital_cent" bigint NOT NULL DEFAULT 0 ,
"established_on" date DEFAULT NULL ,
"contact_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"contact_mobile" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending_review' ,
"audit_remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"audited_by" bigint NOT NULL DEFAULT 0 ,
"audited_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_auth" IS '企业资质认证';
COMMENT ON COLUMN "company_auth"."id" IS '主键';
COMMENT ON COLUMN "company_auth"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "company_auth"."company_id" IS '企业ID';
COMMENT ON COLUMN "company_auth"."license_no" IS '营业执照号';
COMMENT ON COLUMN "company_auth"."license_image" IS '营业执照图片';
COMMENT ON COLUMN "company_auth"."legal_person" IS '法人姓名';
COMMENT ON COLUMN "company_auth"."company_type" IS '企业类型';
COMMENT ON COLUMN "company_auth"."registered_capital_cent" IS '注册资本（分）';
COMMENT ON COLUMN "company_auth"."established_on" IS '成立日期';
COMMENT ON COLUMN "company_auth"."contact_name" IS '联系人';
COMMENT ON COLUMN "company_auth"."contact_mobile" IS '联系电话';
COMMENT ON COLUMN "company_auth"."status" IS 'pending_review/approved/rejected';
COMMENT ON COLUMN "company_auth"."audit_remark" IS '审核备注';
COMMENT ON COLUMN "company_auth"."audited_by" IS '审核管理员ID';
COMMENT ON COLUMN "company_auth"."audited_at" IS '审核时间';
COMMENT ON COLUMN "company_auth"."created_at" IS '创建时间';
COMMENT ON COLUMN "company_auth"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_company_image" START WITH 1 INCREMENT BY 1;
CREATE TABLE "company_image"(
"id" bigint DEFAULT "seq_company_image".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL ,
"url" varchar(500 CHAR) NOT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"file_id" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_image" IS '企业相册';
COMMENT ON COLUMN "company_image"."id" IS '主键';
COMMENT ON COLUMN "company_image"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "company_image"."company_id" IS '企业ID';
COMMENT ON COLUMN "company_image"."url" IS '图片地址';
COMMENT ON COLUMN "company_image"."sort" IS '排序';
COMMENT ON COLUMN "company_image"."status" IS '状态';
COMMENT ON COLUMN "company_image"."file_id" IS '文件 ID';
COMMENT ON COLUMN "company_image"."created_at" IS '创建时间';
COMMENT ON COLUMN "company_image"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_job" START WITH 1 INCREMENT BY 1;
CREATE TABLE "job"(
"id" bigint DEFAULT "seq_job".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'draft' ,
"company_id" bigint NOT NULL ,
"publisher_company_user_id" bigint NOT NULL DEFAULT 0 ,
"title" varchar(200 CHAR) NOT NULL ,
"category_id" bigint NOT NULL DEFAULT 0 ,
"employment_type" varchar(20 CHAR) NOT NULL DEFAULT 'full_time' ,
"experience_level" varchar(20 CHAR) NOT NULL DEFAULT 'none' ,
"education_level" varchar(20 CHAR) NOT NULL DEFAULT 'none' ,
"salary_min_cent" bigint NOT NULL DEFAULT 0 ,
"salary_max_cent" bigint NOT NULL DEFAULT 0 ,
"salary_months" smallint NOT NULL DEFAULT 12 ,
"headcount" int NOT NULL DEFAULT 1 ,
"city_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"district_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"address" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"longitude" decimal(10,6) NOT NULL DEFAULT 0 ,
"latitude" decimal(10,6) NOT NULL DEFAULT 0 ,
"description" text NULL ,
"requirement" text NULL ,
"benefit_tags" clob DEFAULT NULL ,
"is_top" smallint NOT NULL DEFAULT 0 ,
"refreshed_at" timestamp DEFAULT NULL ,
"view_count" int NOT NULL DEFAULT 0 ,
"apply_count" int NOT NULL DEFAULT 0 ,
"topped_until" timestamp DEFAULT NULL ,
"deleted_at" timestamp DEFAULT NULL ,
"published_at" timestamp DEFAULT NULL ,
"expires_at" timestamp DEFAULT NULL ,
"offline_reason" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "job" IS '职位';
COMMENT ON COLUMN "job"."id" IS '主键';
COMMENT ON COLUMN "job"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "job"."status" IS 'draft/pending_review/published/rejected/offline/closed/expired';
COMMENT ON COLUMN "job"."company_id" IS '企业ID';
COMMENT ON COLUMN "job"."publisher_company_user_id" IS '发布人企业账号ID';
COMMENT ON COLUMN "job"."title" IS '职位名称';
COMMENT ON COLUMN "job"."category_id" IS '职位分类ID';
COMMENT ON COLUMN "job"."employment_type" IS 'full_time/part_time/internship';
COMMENT ON COLUMN "job"."experience_level" IS '经验档位';
COMMENT ON COLUMN "job"."education_level" IS '学历档位';
COMMENT ON COLUMN "job"."salary_min_cent" IS '最低薪资（分）';
COMMENT ON COLUMN "job"."salary_max_cent" IS '最高薪资（分）';
COMMENT ON COLUMN "job"."salary_months" IS '薪资月数';
COMMENT ON COLUMN "job"."headcount" IS '招聘人数';
COMMENT ON COLUMN "job"."city_code" IS '城市编码';
COMMENT ON COLUMN "job"."district_code" IS '区域编码';
COMMENT ON COLUMN "job"."address" IS '详细地址';
COMMENT ON COLUMN "job"."longitude" IS '经度';
COMMENT ON COLUMN "job"."latitude" IS '纬度';
COMMENT ON COLUMN "job"."description" IS '职位描述';
COMMENT ON COLUMN "job"."requirement" IS '任职要求';
COMMENT ON COLUMN "job"."benefit_tags" IS '福利标签JSON';
COMMENT ON COLUMN "job"."is_top" IS '是否置顶';
COMMENT ON COLUMN "job"."refreshed_at" IS '刷新时间';
COMMENT ON COLUMN "job"."view_count" IS '浏览量';
COMMENT ON COLUMN "job"."apply_count" IS '投递量';
COMMENT ON COLUMN "job"."topped_until" IS '置顶到期时间';
COMMENT ON COLUMN "job"."deleted_at" IS '软删时间，90 天后物理清理';
COMMENT ON COLUMN "job"."published_at" IS '首次发布（审核通过）时间';
COMMENT ON COLUMN "job"."expires_at" IS '到期时间，定时任务推进 expired';
COMMENT ON COLUMN "job"."offline_reason" IS '下线原因';
COMMENT ON COLUMN "job"."created_at" IS '创建时间';
COMMENT ON COLUMN "job"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_job_audit_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "job_audit_log"(
"id" bigint DEFAULT "seq_job_audit_log".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"job_id" bigint NOT NULL ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'rejected' ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"operator_admin_id" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_audit_log" IS '职位审核记录';
COMMENT ON COLUMN "job_audit_log"."id" IS '主键';
COMMENT ON COLUMN "job_audit_log"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "job_audit_log"."job_id" IS '职位ID';
COMMENT ON COLUMN "job_audit_log"."status" IS 'approved/rejected';
COMMENT ON COLUMN "job_audit_log"."remark" IS '审核备注';
COMMENT ON COLUMN "job_audit_log"."operator_admin_id" IS '审核管理员ID';
COMMENT ON COLUMN "job_audit_log"."created_at" IS '创建时间';
COMMENT ON COLUMN "job_audit_log"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_resume" START WITH 1 INCREMENT BY 1;
CREATE TABLE "resume"(
"id" bigint DEFAULT "seq_resume".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"user_id" bigint NOT NULL ,
"title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"gender" varchar(20 CHAR) NOT NULL DEFAULT 'undisclosed' ,
"birth_date" date DEFAULT NULL ,
"mobile" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"email" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"education_level" varchar(20 CHAR) NOT NULL DEFAULT 'none' ,
"work_years" smallint NOT NULL DEFAULT 0 ,
"current_city_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"job_status" varchar(20 CHAR) NOT NULL DEFAULT 'looking' ,
"self_intro" text NULL ,
"expect_city_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"expect_category_id" bigint NOT NULL DEFAULT 0 ,
"expect_salary_min_cent" bigint NOT NULL DEFAULT 0 ,
"expect_salary_max_cent" bigint NOT NULL DEFAULT 0 ,
"is_default" smallint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'active' ,
"is_public" smallint NOT NULL DEFAULT 1 ,
"top_expire_at" timestamp NULL ,
"top_updated_at" timestamp NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume" IS '简历主体';
COMMENT ON COLUMN "resume"."id" IS '主键';
COMMENT ON COLUMN "resume"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "resume"."user_id" IS '用户ID';
COMMENT ON COLUMN "resume"."title" IS '简历名称';
COMMENT ON COLUMN "resume"."name" IS '真实姓名';
COMMENT ON COLUMN "resume"."gender" IS '性别';
COMMENT ON COLUMN "resume"."birth_date" IS '出生日期';
COMMENT ON COLUMN "resume"."mobile" IS '手机号';
COMMENT ON COLUMN "resume"."email" IS '邮箱';
COMMENT ON COLUMN "resume"."education_level" IS '最高学历';
COMMENT ON COLUMN "resume"."work_years" IS '工作年限';
COMMENT ON COLUMN "resume"."current_city_code" IS '当前城市编码';
COMMENT ON COLUMN "resume"."job_status" IS 'looking/open/not_looking';
COMMENT ON COLUMN "resume"."self_intro" IS '自我介绍';
COMMENT ON COLUMN "resume"."expect_city_code" IS '期望城市编码';
COMMENT ON COLUMN "resume"."expect_category_id" IS '期望职位分类ID';
COMMENT ON COLUMN "resume"."expect_salary_min_cent" IS '期望最低薪资（分）';
COMMENT ON COLUMN "resume"."expect_salary_max_cent" IS '期望最高薪资（分）';
COMMENT ON COLUMN "resume"."is_default" IS '是否默认简历';
COMMENT ON COLUMN "resume"."status" IS 'active/blocked';
COMMENT ON COLUMN "resume"."is_public" IS '1=允许企业搜索 0=不公开';
COMMENT ON COLUMN "resume"."top_expire_at" IS '置顶到期时间（NULL 表示从未置顶）';
COMMENT ON COLUMN "resume"."top_updated_at" IS '最近一次置顶购买时间';
COMMENT ON COLUMN "resume"."created_at" IS '创建时间';
COMMENT ON COLUMN "resume"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_resume_education" START WITH 1 INCREMENT BY 1;
CREATE TABLE "resume_education"(
"id" bigint DEFAULT "seq_resume_education".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"resume_id" bigint NOT NULL ,
"school" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"major" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"degree" varchar(20 CHAR) NOT NULL DEFAULT 'none' ,
"start_on" date DEFAULT NULL ,
"end_on" date DEFAULT NULL ,
"experience" text NULL ,
"is_full_time" smallint NOT NULL DEFAULT 1 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_education" IS '教育经历';
COMMENT ON COLUMN "resume_education"."id" IS '主键';
COMMENT ON COLUMN "resume_education"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "resume_education"."resume_id" IS '简历ID';
COMMENT ON COLUMN "resume_education"."school" IS '学校名称';
COMMENT ON COLUMN "resume_education"."major" IS '专业';
COMMENT ON COLUMN "resume_education"."degree" IS '学历';
COMMENT ON COLUMN "resume_education"."start_on" IS '开始日期';
COMMENT ON COLUMN "resume_education"."end_on" IS '结束日期';
COMMENT ON COLUMN "resume_education"."experience" IS '教育经历描述';
COMMENT ON COLUMN "resume_education"."is_full_time" IS '是否全日制';
COMMENT ON COLUMN "resume_education"."created_at" IS '创建时间';
COMMENT ON COLUMN "resume_education"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_resume_work" START WITH 1 INCREMENT BY 1;
CREATE TABLE "resume_work"(
"id" bigint DEFAULT "seq_resume_work".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"resume_id" bigint NOT NULL ,
"company_name" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"position" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"start_on" date DEFAULT NULL ,
"end_on" date DEFAULT NULL ,
"description" text NULL ,
"is_current" smallint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_work" IS '工作经历';
COMMENT ON COLUMN "resume_work"."id" IS '主键';
COMMENT ON COLUMN "resume_work"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "resume_work"."resume_id" IS '简历ID';
COMMENT ON COLUMN "resume_work"."company_name" IS '公司名称';
COMMENT ON COLUMN "resume_work"."position" IS '职位名称';
COMMENT ON COLUMN "resume_work"."start_on" IS '开始日期';
COMMENT ON COLUMN "resume_work"."end_on" IS '结束日期';
COMMENT ON COLUMN "resume_work"."description" IS '工作描述';
COMMENT ON COLUMN "resume_work"."is_current" IS '是否在职';
COMMENT ON COLUMN "resume_work"."created_at" IS '创建时间';
COMMENT ON COLUMN "resume_work"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_resume_project" START WITH 1 INCREMENT BY 1;
CREATE TABLE "resume_project"(
"id" bigint DEFAULT "seq_resume_project".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"resume_id" bigint NOT NULL ,
"name" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"role" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"start_on" date DEFAULT NULL ,
"end_on" date DEFAULT NULL ,
"description" text NULL ,
"link_url" varchar(500 CHAR) DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_project" IS '项目经历';
COMMENT ON COLUMN "resume_project"."id" IS '主键';
COMMENT ON COLUMN "resume_project"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "resume_project"."resume_id" IS '简历ID';
COMMENT ON COLUMN "resume_project"."name" IS '项目名称';
COMMENT ON COLUMN "resume_project"."role" IS '担任角色';
COMMENT ON COLUMN "resume_project"."start_on" IS '开始日期';
COMMENT ON COLUMN "resume_project"."end_on" IS '结束日期';
COMMENT ON COLUMN "resume_project"."description" IS '项目描述';
COMMENT ON COLUMN "resume_project"."link_url" IS '项目链接';
COMMENT ON COLUMN "resume_project"."created_at" IS '创建时间';
COMMENT ON COLUMN "resume_project"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_resume_attachment" START WITH 1 INCREMENT BY 1;
CREATE TABLE "resume_attachment"(
"id" bigint DEFAULT "seq_resume_attachment".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"resume_id" bigint NOT NULL ,
"url" varchar(500 CHAR) NOT NULL ,
"name" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"size" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"file_id" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_attachment" IS '简历附件';
COMMENT ON COLUMN "resume_attachment"."id" IS '主键';
COMMENT ON COLUMN "resume_attachment"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "resume_attachment"."resume_id" IS '简历ID';
COMMENT ON COLUMN "resume_attachment"."url" IS '文件地址';
COMMENT ON COLUMN "resume_attachment"."name" IS '文件名';
COMMENT ON COLUMN "resume_attachment"."size" IS '文件大小';
COMMENT ON COLUMN "resume_attachment"."status" IS 'enabled/disabled';
COMMENT ON COLUMN "resume_attachment"."file_id" IS '附件文件 ID';
COMMENT ON COLUMN "resume_attachment"."created_at" IS '创建时间';
COMMENT ON COLUMN "resume_attachment"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_job_apply" START WITH 1 INCREMENT BY 1;
CREATE TABLE "job_apply"(
"id" bigint DEFAULT "seq_job_apply".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"job_id" bigint NOT NULL ,
"company_id" bigint NOT NULL ,
"user_id" bigint NOT NULL ,
"resume_id" bigint NOT NULL ,
"source" varchar(50 CHAR) NOT NULL DEFAULT 'miniapp' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'submitted' ,
"last_action_at" timestamp DEFAULT NULL ,
"company_remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"user_remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_apply" IS '投递记录';
COMMENT ON COLUMN "job_apply"."id" IS '主键';
COMMENT ON COLUMN "job_apply"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "job_apply"."job_id" IS '职位ID';
COMMENT ON COLUMN "job_apply"."company_id" IS '企业ID';
COMMENT ON COLUMN "job_apply"."user_id" IS '用户ID';
COMMENT ON COLUMN "job_apply"."resume_id" IS '简历ID';
COMMENT ON COLUMN "job_apply"."source" IS '投递来源';
COMMENT ON COLUMN "job_apply"."status" IS 'submitted/viewed/communicating/interviewing/offered/rejected/withdrawn';
COMMENT ON COLUMN "job_apply"."last_action_at" IS '最后操作时间';
COMMENT ON COLUMN "job_apply"."company_remark" IS '企业备注';
COMMENT ON COLUMN "job_apply"."user_remark" IS '用户备注';
COMMENT ON COLUMN "job_apply"."created_at" IS '创建时间';
COMMENT ON COLUMN "job_apply"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_job_apply_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "job_apply_log"(
"id" bigint DEFAULT "seq_job_apply_log".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"job_apply_id" bigint NOT NULL ,
"from_status" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"to_status" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"operator_type" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"operator_id" bigint NOT NULL DEFAULT 0 ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_apply_log" IS '投递状态流转日志';
COMMENT ON COLUMN "job_apply_log"."id" IS '主键';
COMMENT ON COLUMN "job_apply_log"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "job_apply_log"."job_apply_id" IS '投递ID';
COMMENT ON COLUMN "job_apply_log"."from_status" IS '原状态';
COMMENT ON COLUMN "job_apply_log"."to_status" IS '目标状态';
COMMENT ON COLUMN "job_apply_log"."operator_type" IS '操作人类型 user/company/admin/system';
COMMENT ON COLUMN "job_apply_log"."operator_id" IS '操作人ID';
COMMENT ON COLUMN "job_apply_log"."remark" IS '备注';
COMMENT ON COLUMN "job_apply_log"."created_at" IS '创建时间';
COMMENT ON COLUMN "job_apply_log"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_interview" START WITH 1 INCREMENT BY 1;
CREATE TABLE "interview"(
"id" bigint DEFAULT "seq_interview".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"job_apply_id" bigint NOT NULL ,
"job_id" bigint NOT NULL ,
"company_id" bigint NOT NULL ,
"user_id" bigint NOT NULL ,
"round" smallint NOT NULL DEFAULT 1 ,
"type" varchar(20 CHAR) NOT NULL DEFAULT 'onsite' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"scheduled_at" timestamp DEFAULT NULL ,
"location" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"meeting_url" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"contact_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"contact_mobile" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"feedback" text NULL ,
"duration_minutes" int NOT NULL DEFAULT 0 ,
"confirmed_at" timestamp DEFAULT NULL ,
"canceled_reason" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "interview" IS '面试邀约';
COMMENT ON COLUMN "interview"."id" IS '主键';
COMMENT ON COLUMN "interview"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "interview"."job_apply_id" IS '投递ID';
COMMENT ON COLUMN "interview"."job_id" IS '职位ID';
COMMENT ON COLUMN "interview"."company_id" IS '企业ID';
COMMENT ON COLUMN "interview"."user_id" IS '用户ID';
COMMENT ON COLUMN "interview"."round" IS '轮次';
COMMENT ON COLUMN "interview"."type" IS 'onsite/video/phone';
COMMENT ON COLUMN "interview"."status" IS 'pending/confirmed/completed/cancelled/no_show';
COMMENT ON COLUMN "interview"."scheduled_at" IS '面试时间';
COMMENT ON COLUMN "interview"."location" IS '面试地址';
COMMENT ON COLUMN "interview"."meeting_url" IS '会议链接';
COMMENT ON COLUMN "interview"."contact_name" IS '联系人';
COMMENT ON COLUMN "interview"."contact_mobile" IS '联系电话';
COMMENT ON COLUMN "interview"."remark" IS '备注';
COMMENT ON COLUMN "interview"."feedback" IS '面试反馈';
COMMENT ON COLUMN "interview"."duration_minutes" IS '面试时长（分钟）';
COMMENT ON COLUMN "interview"."confirmed_at" IS '求职者确认时间';
COMMENT ON COLUMN "interview"."canceled_reason" IS '取消原因';
COMMENT ON COLUMN "interview"."created_at" IS '创建时间';
COMMENT ON COLUMN "interview"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_company_resume_view" START WITH 1 INCREMENT BY 1;
CREATE TABLE "company_resume_view"(
"id" bigint DEFAULT "seq_company_resume_view".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL DEFAULT 0 ,
"company_user_id" bigint NOT NULL DEFAULT 0 ,
"resume_id" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_resume_view" IS '企业查看简历记录';
COMMENT ON COLUMN "company_resume_view"."id" IS '主键';
COMMENT ON COLUMN "company_resume_view"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "company_resume_view"."company_id" IS '企业 ID';
COMMENT ON COLUMN "company_resume_view"."company_user_id" IS '操作人（企业子账号）';
COMMENT ON COLUMN "company_resume_view"."resume_id" IS '简历 ID';
COMMENT ON COLUMN "company_resume_view"."created_at" IS '创建时间';
COMMENT ON COLUMN "company_resume_view"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_favorite" START WITH 1 INCREMENT BY 1;
CREATE TABLE "favorite"(
"id" bigint DEFAULT "seq_favorite".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"user_id" bigint NOT NULL ,
"favorite_type" varchar(20 CHAR) NOT NULL ,
"target_id" bigint NOT NULL ,
"target_title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "favorite" IS '收藏';
COMMENT ON COLUMN "favorite"."id" IS '主键';
COMMENT ON COLUMN "favorite"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "favorite"."user_id" IS '用户ID';
COMMENT ON COLUMN "favorite"."favorite_type" IS '收藏类型 job/company';
COMMENT ON COLUMN "favorite"."target_id" IS '目标ID';
COMMENT ON COLUMN "favorite"."target_title" IS '目标标题快照';
COMMENT ON COLUMN "favorite"."created_at" IS '创建时间';
COMMENT ON COLUMN "favorite"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_chat_conversation" START WITH 1 INCREMENT BY 1;
CREATE TABLE "chat_conversation"(
"id" bigint DEFAULT "seq_chat_conversation".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"user_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL DEFAULT 0 ,
"company_user_id" bigint NOT NULL DEFAULT 0 ,
"job_id" bigint NOT NULL DEFAULT 0 ,
"last_message" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"last_message_at" timestamp DEFAULT NULL ,
"last_sender_type" varchar(10 CHAR) NOT NULL DEFAULT '' ,
"user_unread" int NOT NULL DEFAULT 0 ,
"company_unread" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'active' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "chat_conversation" IS '沟通会话';
COMMENT ON COLUMN "chat_conversation"."id" IS '主键';
COMMENT ON COLUMN "chat_conversation"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "chat_conversation"."user_id" IS '求职者';
COMMENT ON COLUMN "chat_conversation"."company_id" IS '企业';
COMMENT ON COLUMN "chat_conversation"."company_user_id" IS '首个接单的企业账号（可后续被同企业其他人接手）';
COMMENT ON COLUMN "chat_conversation"."job_id" IS '来源岗位';
COMMENT ON COLUMN "chat_conversation"."last_message" IS '最后一条消息摘要';
COMMENT ON COLUMN "chat_conversation"."last_message_at" IS '最后一条消息时间';
COMMENT ON COLUMN "chat_conversation"."last_sender_type" IS 'user/company';
COMMENT ON COLUMN "chat_conversation"."user_unread" IS '求职者未读数';
COMMENT ON COLUMN "chat_conversation"."company_unread" IS '企业未读数';
COMMENT ON COLUMN "chat_conversation"."status" IS 'active/closed';
COMMENT ON COLUMN "chat_conversation"."created_at" IS '创建时间';
COMMENT ON COLUMN "chat_conversation"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_chat_message" START WITH 1 INCREMENT BY 1;
CREATE TABLE "chat_message"(
"id" bigint DEFAULT "seq_chat_message".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"conversation_id" bigint NOT NULL ,
"sender_type" varchar(10 CHAR) NOT NULL DEFAULT 'user' ,
"sender_id" bigint NOT NULL DEFAULT 0 ,
"content" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"read_at" timestamp DEFAULT NULL ,
"type" varchar(16 CHAR) NOT NULL DEFAULT 'text' ,
"file_id" bigint NOT NULL DEFAULT 0 ,
"client_msg_id" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "chat_message" IS '会话消息';
COMMENT ON COLUMN "chat_message"."id" IS '主键';
COMMENT ON COLUMN "chat_message"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "chat_message"."conversation_id" IS '会话 ID';
COMMENT ON COLUMN "chat_message"."sender_type" IS 'user/company';
COMMENT ON COLUMN "chat_message"."sender_id" IS '发送者 ID（user_id 或 company_user_id）';
COMMENT ON COLUMN "chat_message"."content" IS '消息内容';
COMMENT ON COLUMN "chat_message"."read_at" IS '对方读取时间';
COMMENT ON COLUMN "chat_message"."type" IS 'text/image/file/system';
COMMENT ON COLUMN "chat_message"."file_id" IS '附件文件 ID';
COMMENT ON COLUMN "chat_message"."client_msg_id" IS '客户端消息 ID，用于去重';
COMMENT ON COLUMN "chat_message"."created_at" IS '创建时间';
COMMENT ON COLUMN "chat_message"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_user_notice" START WITH 1 INCREMENT BY 1;
CREATE TABLE "user_notice"(
"id" bigint DEFAULT "seq_user_notice".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"receiver_type" varchar(20 CHAR) NOT NULL ,
"receiver_id" bigint NOT NULL ,
"biz_type" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"content" text NULL ,
"is_read" smallint NOT NULL DEFAULT 0 ,
"read_at" timestamp DEFAULT NULL ,
"link_type" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"link_value" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "user_notice" IS '站内通知收件箱';
COMMENT ON COLUMN "user_notice"."id" IS '主键';
COMMENT ON COLUMN "user_notice"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "user_notice"."receiver_type" IS '接收人类型 user/company_user';
COMMENT ON COLUMN "user_notice"."receiver_id" IS '接收人ID';
COMMENT ON COLUMN "user_notice"."biz_type" IS '业务类型';
COMMENT ON COLUMN "user_notice"."title" IS '标题';
COMMENT ON COLUMN "user_notice"."content" IS '内容';
COMMENT ON COLUMN "user_notice"."is_read" IS '是否已读 0=否 1=是';
COMMENT ON COLUMN "user_notice"."read_at" IS '读取时间';
COMMENT ON COLUMN "user_notice"."link_type" IS '跳转类型';
COMMENT ON COLUMN "user_notice"."link_value" IS '跳转值';
COMMENT ON COLUMN "user_notice"."created_at" IS '创建时间';
COMMENT ON COLUMN "user_notice"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_notification_template" START WITH 1 INCREMENT BY 1;
CREATE TABLE "notification_template"(
"id" bigint DEFAULT "seq_notification_template".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"code" varchar(64 CHAR) NOT NULL ,
"name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"channel" varchar(16 CHAR) NOT NULL DEFAULT 'inapp' ,
"scene" varchar(32 CHAR) NOT NULL DEFAULT 'system' ,
"title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"body" text NULL ,
"variables" clob DEFAULT NULL ,
"wechat_template_id" varchar(128 CHAR) NOT NULL DEFAULT '' ,
"is_enabled" smallint NOT NULL DEFAULT 1 ,
"updated_by" bigint NOT NULL DEFAULT 0 ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "notification_template" IS '通知模板（新增）';
COMMENT ON COLUMN "notification_template"."id" IS '主键';
COMMENT ON COLUMN "notification_template"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "notification_template"."code" IS '模板码，如 application_received';
COMMENT ON COLUMN "notification_template"."name" IS '模板名称';
COMMENT ON COLUMN "notification_template"."channel" IS 'inapp/sms/email/wechat_subscribe';
COMMENT ON COLUMN "notification_template"."scene" IS 'application/interview/audit/order/quota/announcement/system';
COMMENT ON COLUMN "notification_template"."title" IS '标题模板，{{var}} 占位';
COMMENT ON COLUMN "notification_template"."body" IS '正文模板';
COMMENT ON COLUMN "notification_template"."variables" IS '可用变量说明';
COMMENT ON COLUMN "notification_template"."wechat_template_id" IS '公众号模板消息 ID';
COMMENT ON COLUMN "notification_template"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "notification_template"."updated_by" IS '最后修改人（后台管理员）';
COMMENT ON COLUMN "notification_template"."remark" IS '说明';
COMMENT ON COLUMN "notification_template"."created_at" IS '创建时间';
COMMENT ON COLUMN "notification_template"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_notice" START WITH 1 INCREMENT BY 1;
CREATE TABLE "notice"(
"id" bigint DEFAULT "seq_notice".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"title" varchar(200 CHAR) NOT NULL ,
"content" text NULL ,
"target_type" smallint NOT NULL DEFAULT 1 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'draft' ,
"published_at" timestamp DEFAULT NULL ,
"is_pinned" smallint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "notice" IS '公告群发';
COMMENT ON COLUMN "notice"."id" IS '主键';
COMMENT ON COLUMN "notice"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "notice"."title" IS '标题';
COMMENT ON COLUMN "notice"."content" IS '内容';
COMMENT ON COLUMN "notice"."target_type" IS '目标端 1=全站 2=求职者 3=企业';
COMMENT ON COLUMN "notice"."status" IS 'draft/published';
COMMENT ON COLUMN "notice"."published_at" IS '发布时间';
COMMENT ON COLUMN "notice"."is_pinned" IS '是否置顶';
COMMENT ON COLUMN "notice"."created_at" IS '创建时间';
COMMENT ON COLUMN "notice"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_payment_order" START WITH 1 INCREMENT BY 1;
CREATE TABLE "payment_order"(
"id" bigint DEFAULT "seq_payment_order".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"order_no" varchar(64 CHAR) NOT NULL ,
"buyer_type" varchar(20 CHAR) NOT NULL ,
"buyer_id" bigint NOT NULL ,
"biz_type" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"biz_id" bigint NOT NULL DEFAULT 0 ,
"amount_cent" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending_payment' ,
"paid_at" timestamp DEFAULT NULL ,
"pay_channel" varchar(30 CHAR) NOT NULL DEFAULT '' ,
"pay_method" varchar(30 CHAR) NOT NULL DEFAULT '' ,
"transaction_no" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"out_trade_no" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"notify_status" smallint NOT NULL DEFAULT 10 ,
"notify_payload" clob NULL ,
"notify_at" timestamp DEFAULT NULL ,
"biz_synced_at" timestamp NULL ,
"discount_cent" bigint NOT NULL DEFAULT 0 ,
"payable_cent" bigint NOT NULL DEFAULT 0 ,
"paid_cent" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "payment_order" IS '支付订单';
COMMENT ON COLUMN "payment_order"."id" IS '主键';
COMMENT ON COLUMN "payment_order"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "payment_order"."order_no" IS '订单号';
COMMENT ON COLUMN "payment_order"."buyer_type" IS '购买方类型 user/company';
COMMENT ON COLUMN "payment_order"."buyer_id" IS '购买方ID';
COMMENT ON COLUMN "payment_order"."biz_type" IS '业务类型 package/top/resume_download';
COMMENT ON COLUMN "payment_order"."biz_id" IS '业务ID';
COMMENT ON COLUMN "payment_order"."amount_cent" IS '订单金额（分）';
COMMENT ON COLUMN "payment_order"."status" IS 'pending_payment/paid/cancelled/expired/refunding/refunded';
COMMENT ON COLUMN "payment_order"."paid_at" IS '支付时间';
COMMENT ON COLUMN "payment_order"."pay_channel" IS '支付渠道 wechat/alipay';
COMMENT ON COLUMN "payment_order"."pay_method" IS '支付方式 native/jsapi/h5';
COMMENT ON COLUMN "payment_order"."transaction_no" IS '渠道交易号';
COMMENT ON COLUMN "payment_order"."out_trade_no" IS '商户侧支付单号';
COMMENT ON COLUMN "payment_order"."notify_status" IS '回调状态 10=未回调 20=成功 30=失败';
COMMENT ON COLUMN "payment_order"."notify_payload" IS '回调原始报文';
COMMENT ON COLUMN "payment_order"."notify_at" IS '回调时间';
COMMENT ON COLUMN "payment_order"."biz_synced_at" IS '业务状态已同步时间（防重复回调重复延长）';
COMMENT ON COLUMN "payment_order"."discount_cent" IS '优惠金额（分）';
COMMENT ON COLUMN "payment_order"."payable_cent" IS '应付金额（分）';
COMMENT ON COLUMN "payment_order"."paid_cent" IS '实付金额（分）';
COMMENT ON COLUMN "payment_order"."created_at" IS '创建时间';
COMMENT ON COLUMN "payment_order"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_payment_refund" START WITH 1 INCREMENT BY 1;
CREATE TABLE "payment_refund"(
"id" bigint DEFAULT "seq_payment_refund".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"refund_no" varchar(32 CHAR) NOT NULL ,
"payment_order_id" bigint NOT NULL ,
"amount_cent" bigint NOT NULL DEFAULT 0 ,
"reason" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"channel_refund_no" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"refunded_at" timestamp DEFAULT NULL ,
"operator_admin_id" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "payment_refund" IS '退款单（新增）';
COMMENT ON COLUMN "payment_refund"."id" IS '主键';
COMMENT ON COLUMN "payment_refund"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "payment_refund"."refund_no" IS '退款单号（ULID）';
COMMENT ON COLUMN "payment_refund"."payment_order_id" IS '原订单';
COMMENT ON COLUMN "payment_refund"."amount_cent" IS '退款金额（分）';
COMMENT ON COLUMN "payment_refund"."reason" IS '退款原因';
COMMENT ON COLUMN "payment_refund"."status" IS 'pending/succeeded/failed';
COMMENT ON COLUMN "payment_refund"."channel_refund_no" IS '渠道退款单号';
COMMENT ON COLUMN "payment_refund"."refunded_at" IS '退款成功时间';
COMMENT ON COLUMN "payment_refund"."operator_admin_id" IS '操作管理员';
COMMENT ON COLUMN "payment_refund"."created_at" IS '创建时间';
COMMENT ON COLUMN "payment_refund"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_company_package_order" START WITH 1 INCREMENT BY 1;
CREATE TABLE "company_package_order"(
"id" bigint DEFAULT "seq_company_package_order".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL ,
"company_user_id" bigint NOT NULL DEFAULT 0 ,
"package_id" bigint NOT NULL ,
"payment_order_id" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending_payment' ,
"start_at" timestamp DEFAULT NULL ,
"end_at" timestamp DEFAULT NULL ,
"job_post_limit" int NOT NULL DEFAULT 0 ,
"job_post_used" int NOT NULL DEFAULT 0 ,
"job_refresh_limit" int NOT NULL DEFAULT 0 ,
"job_refresh_used" int NOT NULL DEFAULT 0 ,
"resume_view_limit" int NOT NULL DEFAULT 0 ,
"resume_view_used" int NOT NULL DEFAULT 0 ,
"boost_limit" int NOT NULL DEFAULT 0 ,
"boost_used" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_package_order" IS '企业套餐订阅';
COMMENT ON COLUMN "company_package_order"."id" IS '主键';
COMMENT ON COLUMN "company_package_order"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "company_package_order"."company_id" IS '企业ID';
COMMENT ON COLUMN "company_package_order"."company_user_id" IS '下单企业账号ID';
COMMENT ON COLUMN "company_package_order"."package_id" IS '套餐ID';
COMMENT ON COLUMN "company_package_order"."payment_order_id" IS '支付订单ID';
COMMENT ON COLUMN "company_package_order"."status" IS 'pending_payment/active/expired/closed';
COMMENT ON COLUMN "company_package_order"."start_at" IS '生效时间';
COMMENT ON COLUMN "company_package_order"."end_at" IS '失效时间';
COMMENT ON COLUMN "company_package_order"."job_post_limit" IS '职位发布次数 0=不限';
COMMENT ON COLUMN "company_package_order"."job_post_used" IS '已用发布次数';
COMMENT ON COLUMN "company_package_order"."job_refresh_limit" IS '职位刷新次数 0=不限';
COMMENT ON COLUMN "company_package_order"."job_refresh_used" IS '已用刷新次数';
COMMENT ON COLUMN "company_package_order"."resume_view_limit" IS '简历查看次数 0=不限';
COMMENT ON COLUMN "company_package_order"."resume_view_used" IS '已用查看次数';
COMMENT ON COLUMN "company_package_order"."boost_limit" IS '赠送置顶次数 0=无赠送';
COMMENT ON COLUMN "company_package_order"."boost_used" IS '已用赠送置顶次数';
COMMENT ON COLUMN "company_package_order"."created_at" IS '创建时间';
COMMENT ON COLUMN "company_package_order"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_job_top_order" START WITH 1 INCREMENT BY 1;
CREATE TABLE "job_top_order"(
"id" bigint DEFAULT "seq_job_top_order".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL ,
"company_user_id" bigint NOT NULL DEFAULT 0 ,
"job_id" bigint NOT NULL ,
"payment_order_id" bigint NOT NULL DEFAULT 0 ,
"top_days" int NOT NULL DEFAULT 1 ,
"unit_price_cent" bigint NOT NULL DEFAULT 0 ,
"amount_cent" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending_payment' ,
"start_at" timestamp DEFAULT NULL ,
"end_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_top_order" IS '职位置顶订单';
COMMENT ON COLUMN "job_top_order"."id" IS '主键';
COMMENT ON COLUMN "job_top_order"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "job_top_order"."company_id" IS '企业ID';
COMMENT ON COLUMN "job_top_order"."company_user_id" IS '下单企业账号ID';
COMMENT ON COLUMN "job_top_order"."job_id" IS '职位ID';
COMMENT ON COLUMN "job_top_order"."payment_order_id" IS '支付订单ID';
COMMENT ON COLUMN "job_top_order"."top_days" IS '置顶天数';
COMMENT ON COLUMN "job_top_order"."unit_price_cent" IS '单价（分）';
COMMENT ON COLUMN "job_top_order"."amount_cent" IS '订单金额（分）';
COMMENT ON COLUMN "job_top_order"."status" IS 'pending_payment/active/expired/closed';
COMMENT ON COLUMN "job_top_order"."start_at" IS '开始时间';
COMMENT ON COLUMN "job_top_order"."end_at" IS '结束时间';
COMMENT ON COLUMN "job_top_order"."created_at" IS '创建时间';
COMMENT ON COLUMN "job_top_order"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_invoice_request" START WITH 1 INCREMENT BY 1;
CREATE TABLE "invoice_request"(
"id" bigint DEFAULT "seq_invoice_request".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"company_id" bigint NOT NULL DEFAULT 0 ,
"company_user_id" bigint NOT NULL DEFAULT 0 ,
"payment_order_id" bigint NOT NULL DEFAULT 0 ,
"order_no" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"biz_type" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"amount_cent" bigint NOT NULL DEFAULT 0 ,
"type" varchar(20 CHAR) NOT NULL DEFAULT 'company' ,
"title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"tax_no" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"email" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"invoice_no" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"invoice_url" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"reject_reason" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"handled_at" timestamp DEFAULT NULL ,
"handled_by" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "invoice_request" IS '开票申请';
COMMENT ON COLUMN "invoice_request"."id" IS '主键';
COMMENT ON COLUMN "invoice_request"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "invoice_request"."company_id" IS '企业 ID';
COMMENT ON COLUMN "invoice_request"."company_user_id" IS '申请人';
COMMENT ON COLUMN "invoice_request"."payment_order_id" IS '支付订单 ID';
COMMENT ON COLUMN "invoice_request"."order_no" IS '支付订单号';
COMMENT ON COLUMN "invoice_request"."biz_type" IS 'package / topping / resume_top';
COMMENT ON COLUMN "invoice_request"."amount_cent" IS '开票金额（分）';
COMMENT ON COLUMN "invoice_request"."type" IS 'personal/company';
COMMENT ON COLUMN "invoice_request"."title" IS '发票抬头';
COMMENT ON COLUMN "invoice_request"."tax_no" IS '税号（企业必填）';
COMMENT ON COLUMN "invoice_request"."email" IS '接收邮箱';
COMMENT ON COLUMN "invoice_request"."status" IS 'pending/issuing/issued/rejected/cancelled';
COMMENT ON COLUMN "invoice_request"."invoice_no" IS '发票号/流水号';
COMMENT ON COLUMN "invoice_request"."invoice_url" IS '电子发票文件地址';
COMMENT ON COLUMN "invoice_request"."remark" IS '申请备注';
COMMENT ON COLUMN "invoice_request"."reject_reason" IS '驳回原因';
COMMENT ON COLUMN "invoice_request"."handled_at" IS '处理时间';
COMMENT ON COLUMN "invoice_request"."handled_by" IS '处理人（后台管理员）';
COMMENT ON COLUMN "invoice_request"."created_at" IS '创建时间';
COMMENT ON COLUMN "invoice_request"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_job_fair" START WITH 1 INCREMENT BY 1;
CREATE TABLE "job_fair"(
"id" bigint DEFAULT "seq_job_fair".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"title" varchar(200 CHAR) NOT NULL ,
"cover_image" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"summary" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"content" clob NULL ,
"city_code" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"venue" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"start_at" timestamp DEFAULT NULL ,
"end_at" timestamp DEFAULT NULL ,
"organizer_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"contact_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"contact_mobile" varchar(20 CHAR) NOT NULL DEFAULT '' ,
"signup_url" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'draft' ,
"view_count" int NOT NULL DEFAULT 0 ,
"signup_enabled" smallint NOT NULL DEFAULT 1 ,
"capacity" int NOT NULL DEFAULT 0 ,
"type" varchar(20 CHAR) NOT NULL DEFAULT 'offline' ,
"signup_deadline" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_fair" IS '招聘会场次';
COMMENT ON COLUMN "job_fair"."id" IS '主键';
COMMENT ON COLUMN "job_fair"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "job_fair"."title" IS '招聘会标题';
COMMENT ON COLUMN "job_fair"."cover_image" IS '封面图';
COMMENT ON COLUMN "job_fair"."summary" IS '摘要';
COMMENT ON COLUMN "job_fair"."content" IS '详情内容';
COMMENT ON COLUMN "job_fair"."city_code" IS '城市编码';
COMMENT ON COLUMN "job_fair"."venue" IS '详细地址';
COMMENT ON COLUMN "job_fair"."start_at" IS '开始时间';
COMMENT ON COLUMN "job_fair"."end_at" IS '结束时间';
COMMENT ON COLUMN "job_fair"."organizer_name" IS '主办方名称';
COMMENT ON COLUMN "job_fair"."contact_name" IS '联系人';
COMMENT ON COLUMN "job_fair"."contact_mobile" IS '联系电话';
COMMENT ON COLUMN "job_fair"."signup_url" IS '报名链接';
COMMENT ON COLUMN "job_fair"."sort" IS '排序';
COMMENT ON COLUMN "job_fair"."status" IS 'draft/published/ended/cancelled';
COMMENT ON COLUMN "job_fair"."view_count" IS '浏览量';
COMMENT ON COLUMN "job_fair"."signup_enabled" IS '站内报名 0=关闭 1=开启';
COMMENT ON COLUMN "job_fair"."capacity" IS '报名名额 0=不限';
COMMENT ON COLUMN "job_fair"."type" IS 'offline/online';
COMMENT ON COLUMN "job_fair"."signup_deadline" IS '报名截止时间';
COMMENT ON COLUMN "job_fair"."created_at" IS '创建时间';
COMMENT ON COLUMN "job_fair"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_event_signup" START WITH 1 INCREMENT BY 1;
CREATE TABLE "event_signup"(
"id" bigint DEFAULT "seq_event_signup".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"target_type" varchar(20 CHAR) NOT NULL ,
"target_id" bigint NOT NULL ,
"user_id" bigint NOT NULL ,
"resume_id" bigint NOT NULL DEFAULT 0 ,
"name" varchar(50 CHAR) NOT NULL ,
"phone" varchar(20 CHAR) NOT NULL ,
"identity" smallint NOT NULL DEFAULT 10 ,
"company_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"position_intent" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"audit_remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"audited_at" timestamp DEFAULT NULL ,
"audited_by" bigint NOT NULL DEFAULT 0 ,
"source" varchar(20 CHAR) NOT NULL DEFAULT 'app' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "event_signup" IS '招聘会/直播报名';
COMMENT ON COLUMN "event_signup"."id" IS '主键';
COMMENT ON COLUMN "event_signup"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "event_signup"."target_type" IS '报名对象类型 live=直播 jobfair=招聘会';
COMMENT ON COLUMN "event_signup"."target_id" IS '报名对象ID（直播间ID或招聘会ID）';
COMMENT ON COLUMN "event_signup"."user_id" IS '报名用户ID';
COMMENT ON COLUMN "event_signup"."resume_id" IS '关联简历ID 0=未关联';
COMMENT ON COLUMN "event_signup"."name" IS '报名人姓名';
COMMENT ON COLUMN "event_signup"."phone" IS '联系手机号';
COMMENT ON COLUMN "event_signup"."identity" IS '身份 10=求职者 20=企业HR';
COMMENT ON COLUMN "event_signup"."company_name" IS '企业名称（企业HR必填）';
COMMENT ON COLUMN "event_signup"."position_intent" IS '意向岗位/方向';
COMMENT ON COLUMN "event_signup"."remark" IS '备注';
COMMENT ON COLUMN "event_signup"."status" IS 'pending/confirmed/cancelled/rejected';
COMMENT ON COLUMN "event_signup"."audit_remark" IS '审核说明';
COMMENT ON COLUMN "event_signup"."audited_at" IS '审核时间';
COMMENT ON COLUMN "event_signup"."audited_by" IS '审核管理员ID';
COMMENT ON COLUMN "event_signup"."source" IS 'app/miniapp/admin';
COMMENT ON COLUMN "event_signup"."created_at" IS '创建时间';
COMMENT ON COLUMN "event_signup"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_live_room" START WITH 1 INCREMENT BY 1;
CREATE TABLE "live_room"(
"id" bigint DEFAULT "seq_live_room".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"title" varchar(200 CHAR) NOT NULL ,
"cover_url" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"summary" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"content" clob NULL ,
"playback_url" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"host_user_id" bigint NOT NULL ,
"host_name" varchar(40 CHAR) NOT NULL DEFAULT '' ,
"stream_name" varchar(120 CHAR) NOT NULL ,
"push_domain" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"play_domain" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"push_key" varchar(120 CHAR) NOT NULL DEFAULT '' ,
"play_key" varchar(120 CHAR) NOT NULL DEFAULT '' ,
"push_expire_minutes" int NOT NULL DEFAULT 60 ,
"start_at" timestamp DEFAULT NULL ,
"end_at" timestamp DEFAULT NULL ,
"started_at" timestamp DEFAULT NULL ,
"ended_at" timestamp DEFAULT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"live_status" varchar(20 CHAR) NOT NULL DEFAULT 'scheduled' ,
"view_count" int NOT NULL DEFAULT 0 ,
"signup_enabled" smallint NOT NULL DEFAULT 1 ,
"capacity" int NOT NULL DEFAULT 0 ,
"reserve_count" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "live_room" IS '直播场次';
COMMENT ON COLUMN "live_room"."id" IS '主键';
COMMENT ON COLUMN "live_room"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "live_room"."title" IS '直播间标题';
COMMENT ON COLUMN "live_room"."cover_url" IS '封面图';
COMMENT ON COLUMN "live_room"."summary" IS '摘要';
COMMENT ON COLUMN "live_room"."content" IS '详情内容';
COMMENT ON COLUMN "live_room"."playback_url" IS '回放地址';
COMMENT ON COLUMN "live_room"."host_user_id" IS '主播用户ID';
COMMENT ON COLUMN "live_room"."host_name" IS '主播展示名';
COMMENT ON COLUMN "live_room"."stream_name" IS '腾讯云 StreamName';
COMMENT ON COLUMN "live_room"."push_domain" IS '推流域名';
COMMENT ON COLUMN "live_room"."play_domain" IS '播放域名';
COMMENT ON COLUMN "live_room"."push_key" IS '推流鉴权 Key';
COMMENT ON COLUMN "live_room"."play_key" IS '播放鉴权 Key';
COMMENT ON COLUMN "live_room"."push_expire_minutes" IS '签名有效期（分钟）';
COMMENT ON COLUMN "live_room"."start_at" IS '计划开始时间';
COMMENT ON COLUMN "live_room"."end_at" IS '计划结束时间';
COMMENT ON COLUMN "live_room"."started_at" IS '实际开播时间';
COMMENT ON COLUMN "live_room"."ended_at" IS '实际结束时间';
COMMENT ON COLUMN "live_room"."sort" IS '排序';
COMMENT ON COLUMN "live_room"."status" IS '启停';
COMMENT ON COLUMN "live_room"."live_status" IS 'scheduled/live/ended/cancelled';
COMMENT ON COLUMN "live_room"."view_count" IS '浏览量';
COMMENT ON COLUMN "live_room"."signup_enabled" IS '站内报名 0=关闭 1=开启';
COMMENT ON COLUMN "live_room"."capacity" IS '报名名额 0=不限';
COMMENT ON COLUMN "live_room"."reserve_count" IS '预约人数';
COMMENT ON COLUMN "live_room"."created_at" IS '创建时间';
COMMENT ON COLUMN "live_room"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_live_room_job" START WITH 1 INCREMENT BY 1;
CREATE TABLE "live_room_job"(
"id" bigint DEFAULT "seq_live_room_job".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"live_room_id" bigint NOT NULL ,
"job_id" bigint NOT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "live_room_job" IS '直播间关联职位';
COMMENT ON COLUMN "live_room_job"."id" IS '主键';
COMMENT ON COLUMN "live_room_job"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "live_room_job"."live_room_id" IS '直播ID';
COMMENT ON COLUMN "live_room_job"."job_id" IS '职位ID';
COMMENT ON COLUMN "live_room_job"."sort" IS '排序';
COMMENT ON COLUMN "live_room_job"."created_at" IS '创建时间';
COMMENT ON COLUMN "live_room_job"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_red_packet" START WITH 1 INCREMENT BY 1;
CREATE TABLE "red_packet"(
"id" bigint DEFAULT "seq_red_packet".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"title" varchar(200 CHAR) NOT NULL ,
"cover_image" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"summary" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"content" clob NULL ,
"packet_type" smallint NOT NULL DEFAULT 1 ,
"amount_total_cent" bigint NOT NULL DEFAULT 0 ,
"total_quantity" int NOT NULL DEFAULT 1 ,
"claimed_amount_cent" bigint NOT NULL DEFAULT 0 ,
"claim_count" int NOT NULL DEFAULT 0 ,
"claim_limit_per_user" int NOT NULL DEFAULT 1 ,
"per_user_min_cent" bigint NOT NULL DEFAULT 0 ,
"per_user_max_cent" bigint NOT NULL DEFAULT 0 ,
"start_at" timestamp DEFAULT NULL ,
"end_at" timestamp DEFAULT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'disabled' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "red_packet" IS '红包活动';
COMMENT ON COLUMN "red_packet"."id" IS '主键';
COMMENT ON COLUMN "red_packet"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "red_packet"."title" IS '红包标题';
COMMENT ON COLUMN "red_packet"."cover_image" IS '封面图';
COMMENT ON COLUMN "red_packet"."summary" IS '摘要';
COMMENT ON COLUMN "red_packet"."content" IS '详情内容';
COMMENT ON COLUMN "red_packet"."packet_type" IS '红包类型 1=现金红包 2=活动福利';
COMMENT ON COLUMN "red_packet"."amount_total_cent" IS '总金额（分）';
COMMENT ON COLUMN "red_packet"."total_quantity" IS '总份数';
COMMENT ON COLUMN "red_packet"."claimed_amount_cent" IS '已领取金额（分）';
COMMENT ON COLUMN "red_packet"."claim_count" IS '已领取份数';
COMMENT ON COLUMN "red_packet"."claim_limit_per_user" IS '每人领取上限';
COMMENT ON COLUMN "red_packet"."per_user_min_cent" IS '单份最小金额（分）';
COMMENT ON COLUMN "red_packet"."per_user_max_cent" IS '单份最大金额（分）';
COMMENT ON COLUMN "red_packet"."start_at" IS '开始时间';
COMMENT ON COLUMN "red_packet"."end_at" IS '结束时间';
COMMENT ON COLUMN "red_packet"."sort" IS '排序';
COMMENT ON COLUMN "red_packet"."status" IS 'scheduled/active/ended/disabled';
COMMENT ON COLUMN "red_packet"."created_at" IS '创建时间';
COMMENT ON COLUMN "red_packet"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_red_packet_claim" START WITH 1 INCREMENT BY 1;
CREATE TABLE "red_packet_claim"(
"id" bigint DEFAULT "seq_red_packet_claim".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"red_packet_id" bigint NOT NULL ,
"user_id" bigint NOT NULL ,
"claim_amount_cent" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"claimed_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "red_packet_claim" IS '红包领取记录';
COMMENT ON COLUMN "red_packet_claim"."id" IS '主键';
COMMENT ON COLUMN "red_packet_claim"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "red_packet_claim"."red_packet_id" IS '红包ID';
COMMENT ON COLUMN "red_packet_claim"."user_id" IS '领取用户ID';
COMMENT ON COLUMN "red_packet_claim"."claim_amount_cent" IS '领取金额（分）';
COMMENT ON COLUMN "red_packet_claim"."status" IS 'pending/claimed/closed';
COMMENT ON COLUMN "red_packet_claim"."claimed_at" IS '领取时间';
COMMENT ON COLUMN "red_packet_claim"."created_at" IS '创建时间';
COMMENT ON COLUMN "red_packet_claim"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_distribution_relation" START WITH 1 INCREMENT BY 1;
CREATE TABLE "distribution_relation"(
"id" bigint DEFAULT "seq_distribution_relation".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"promoter_user_id" bigint NOT NULL ,
"invitee_user_id" bigint NOT NULL ,
"level" smallint NOT NULL DEFAULT 1 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"bound_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "distribution_relation" IS '分销关系';
COMMENT ON COLUMN "distribution_relation"."id" IS '主键';
COMMENT ON COLUMN "distribution_relation"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "distribution_relation"."promoter_user_id" IS '推广人用户ID';
COMMENT ON COLUMN "distribution_relation"."invitee_user_id" IS '被邀请用户ID';
COMMENT ON COLUMN "distribution_relation"."level" IS '关系层级';
COMMENT ON COLUMN "distribution_relation"."status" IS 'enabled/disabled';
COMMENT ON COLUMN "distribution_relation"."bound_at" IS '绑定时间';
COMMENT ON COLUMN "distribution_relation"."created_at" IS '创建时间';
COMMENT ON COLUMN "distribution_relation"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_distribution_record" START WITH 1 INCREMENT BY 1;
CREATE TABLE "distribution_record"(
"id" bigint DEFAULT "seq_distribution_record".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"promoter_user_id" bigint NOT NULL ,
"invitee_user_id" bigint NOT NULL ,
"level" smallint NOT NULL DEFAULT 1 ,
"biz_type" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"biz_id" bigint NOT NULL DEFAULT 0 ,
"order_amount_cent" bigint NOT NULL DEFAULT 0 ,
"commission_rate" decimal(5,2) NOT NULL DEFAULT 0.00 ,
"commission_amount_cent" bigint NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"settled_at" timestamp DEFAULT NULL ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "distribution_record" IS '分销佣金记录';
COMMENT ON COLUMN "distribution_record"."id" IS '主键';
COMMENT ON COLUMN "distribution_record"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "distribution_record"."promoter_user_id" IS '推广人用户ID';
COMMENT ON COLUMN "distribution_record"."invitee_user_id" IS '被邀请用户ID';
COMMENT ON COLUMN "distribution_record"."level" IS '佣金层级';
COMMENT ON COLUMN "distribution_record"."biz_type" IS '业务类型';
COMMENT ON COLUMN "distribution_record"."biz_id" IS '业务ID';
COMMENT ON COLUMN "distribution_record"."order_amount_cent" IS '订单金额（分）';
COMMENT ON COLUMN "distribution_record"."commission_rate" IS '佣金比例';
COMMENT ON COLUMN "distribution_record"."commission_amount_cent" IS '佣金金额（分）';
COMMENT ON COLUMN "distribution_record"."status" IS 'pending/settled/cancelled';
COMMENT ON COLUMN "distribution_record"."settled_at" IS '结算时间';
COMMENT ON COLUMN "distribution_record"."remark" IS '备注';
COMMENT ON COLUMN "distribution_record"."created_at" IS '创建时间';
COMMENT ON COLUMN "distribution_record"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_article" START WITH 1 INCREMENT BY 1;
CREATE TABLE "article"(
"id" bigint DEFAULT "seq_article".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"category" varchar(30 CHAR) NOT NULL DEFAULT 'news' ,
"title" varchar(120 CHAR) NOT NULL DEFAULT '' ,
"summary" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"cover_url" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"content" clob NOT NULL ,
"author" varchar(50 CHAR) NOT NULL DEFAULT '运营' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'draft' ,
"is_top" smallint NOT NULL DEFAULT 0 ,
"view_count" integer NOT NULL DEFAULT 0 ,
"published_at" timestamp DEFAULT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "article" IS '资讯文章';
COMMENT ON COLUMN "article"."id" IS '主键';
COMMENT ON COLUMN "article"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "article"."category" IS '分类：news 资讯 / guide 求职指南 / policy 政策';
COMMENT ON COLUMN "article"."title" IS '标题';
COMMENT ON COLUMN "article"."summary" IS '摘要（列表页展示）';
COMMENT ON COLUMN "article"."cover_url" IS '封面图地址';
COMMENT ON COLUMN "article"."content" IS '正文（纯文本，按空行分段渲染）';
COMMENT ON COLUMN "article"."author" IS '作者/来源';
COMMENT ON COLUMN "article"."status" IS 'draft/published/offline';
COMMENT ON COLUMN "article"."is_top" IS '是否置顶';
COMMENT ON COLUMN "article"."view_count" IS '浏览量';
COMMENT ON COLUMN "article"."published_at" IS '发布时间（发布时写入）';
COMMENT ON COLUMN "article"."sort" IS '同置顶内的排序，越小越前';
COMMENT ON COLUMN "article"."created_at" IS '创建时间';
COMMENT ON COLUMN "article"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_banner" START WITH 1 INCREMENT BY 1;
CREATE TABLE "banner"(
"id" bigint DEFAULT "seq_banner".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"image_url" varchar(500 CHAR) NOT NULL ,
"link_type" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"link_value" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"position" varchar(50 CHAR) NOT NULL DEFAULT 'home_banner' ,
"client" varchar(20 CHAR) NOT NULL DEFAULT 'all' ,
"start_at" timestamp DEFAULT NULL ,
"end_at" timestamp DEFAULT NULL ,
"view_count" integer NOT NULL DEFAULT 0 ,
"click_count" integer NOT NULL DEFAULT 0 ,
"subtitle" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "banner" IS '广告位';
COMMENT ON COLUMN "banner"."id" IS '主键';
COMMENT ON COLUMN "banner"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "banner"."title" IS '标题';
COMMENT ON COLUMN "banner"."image_url" IS '图片地址';
COMMENT ON COLUMN "banner"."link_type" IS '链接类型';
COMMENT ON COLUMN "banner"."link_value" IS '链接值';
COMMENT ON COLUMN "banner"."sort" IS '排序';
COMMENT ON COLUMN "banner"."status" IS '状态';
COMMENT ON COLUMN "banner"."position" IS '广告位编码';
COMMENT ON COLUMN "banner"."client" IS '投放端：all/user/company';
COMMENT ON COLUMN "banner"."start_at" IS '投放开始时间，NULL 表示立即';
COMMENT ON COLUMN "banner"."end_at" IS '投放结束时间，NULL 表示长期';
COMMENT ON COLUMN "banner"."view_count" IS '曝光数（暂未接入真实曝光回调）';
COMMENT ON COLUMN "banner"."click_count" IS '点击数';
COMMENT ON COLUMN "banner"."subtitle" IS '副标题';
COMMENT ON COLUMN "banner"."created_at" IS '创建时间';
COMMENT ON COLUMN "banner"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_agreement" START WITH 1 INCREMENT BY 1;
CREATE TABLE "agreement"(
"id" bigint DEFAULT "seq_agreement".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"code" varchar(50 CHAR) NOT NULL ,
"title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"summary" varchar(255 CHAR) DEFAULT NULL ,
"content" clob NULL ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'draft' ,
"version" integer NOT NULL DEFAULT 1 ,
"requires_consent" smallint NOT NULL DEFAULT 0 ,
"change_note" varchar(255 CHAR) DEFAULT NULL ,
"effective_at" timestamp DEFAULT NULL ,
"published_at" timestamp DEFAULT NULL ,
"published_by" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "agreement" IS '协议版本';
COMMENT ON COLUMN "agreement"."id" IS '主键';
COMMENT ON COLUMN "agreement"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "agreement"."code" IS '协议编码，如 user_agreement';
COMMENT ON COLUMN "agreement"."title" IS '标题';
COMMENT ON COLUMN "agreement"."summary" IS '版本摘要';
COMMENT ON COLUMN "agreement"."content" IS 'Markdown 正文';
COMMENT ON COLUMN "agreement"."status" IS 'draft/published/archived';
COMMENT ON COLUMN "agreement"."version" IS '版本号（同 code 内递增）';
COMMENT ON COLUMN "agreement"."requires_consent" IS '是否需要用户显式同意（1=需要）';
COMMENT ON COLUMN "agreement"."change_note" IS '变更说明';
COMMENT ON COLUMN "agreement"."effective_at" IS '生效时间';
COMMENT ON COLUMN "agreement"."published_at" IS '发布时间';
COMMENT ON COLUMN "agreement"."published_by" IS '发布管理员ID';
COMMENT ON COLUMN "agreement"."created_at" IS '创建时间';
COMMENT ON COLUMN "agreement"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_report" START WITH 1 INCREMENT BY 1;
CREATE TABLE "report"(
"id" bigint DEFAULT "seq_report".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"reporter_user_id" bigint NOT NULL ,
"target_type" varchar(20 CHAR) NOT NULL ,
"target_id" bigint NOT NULL ,
"target_title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"reason" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"description" text NULL ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"handle_remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"internal_note" varchar(1000 CHAR) NOT NULL DEFAULT '' ,
"handled_by" bigint NOT NULL DEFAULT 0 ,
"handled_at" timestamp DEFAULT NULL ,
"evidence_urls" clob DEFAULT NULL ,
"contact" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"anonymous" smallint NOT NULL DEFAULT 0 ,
"result" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"penalty" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "report" IS '投诉与举报';
COMMENT ON COLUMN "report"."id" IS '主键';
COMMENT ON COLUMN "report"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "report"."reporter_user_id" IS '举报用户ID';
COMMENT ON COLUMN "report"."target_type" IS '目标类型 job/company';
COMMENT ON COLUMN "report"."target_id" IS '目标ID';
COMMENT ON COLUMN "report"."target_title" IS '目标标题快照';
COMMENT ON COLUMN "report"."reason" IS '举报原因';
COMMENT ON COLUMN "report"."description" IS '举报内容';
COMMENT ON COLUMN "report"."status" IS 'pending/processing/upheld/rejected/closed';
COMMENT ON COLUMN "report"."handle_remark" IS '处理备注';
COMMENT ON COLUMN "report"."internal_note" IS '内部备注（不对外）';
COMMENT ON COLUMN "report"."handled_by" IS '处理管理员ID';
COMMENT ON COLUMN "report"."handled_at" IS '处理时间';
COMMENT ON COLUMN "report"."evidence_urls" IS '证据图片文件 ID 列表';
COMMENT ON COLUMN "report"."contact" IS '联系方式';
COMMENT ON COLUMN "report"."anonymous" IS '是否匿名';
COMMENT ON COLUMN "report"."result" IS '处理结果说明';
COMMENT ON COLUMN "report"."penalty" IS '处置措施';
COMMENT ON COLUMN "report"."created_at" IS '创建时间';
COMMENT ON COLUMN "report"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_feedback" START WITH 1 INCREMENT BY 1;
CREATE TABLE "feedback"(
"id" bigint DEFAULT "seq_feedback".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"user_id" bigint NOT NULL DEFAULT 0 ,
"content" varchar(1000 CHAR) NOT NULL DEFAULT '' ,
"contact" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"source" varchar(30 CHAR) NOT NULL DEFAULT 'miniapp' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"reply" varchar(1000 CHAR) NOT NULL DEFAULT '' ,
"replied_at" timestamp DEFAULT NULL ,
"replied_by" bigint NOT NULL DEFAULT 0 ,
"internal_note" varchar(1000 CHAR) NOT NULL DEFAULT '' ,
"type" varchar(20 CHAR) NOT NULL DEFAULT 'other' ,
"images" clob DEFAULT NULL ,
"page_url" varchar(500 CHAR) DEFAULT NULL ,
"app_version" varchar(50 CHAR) DEFAULT NULL ,
"device" varchar(100 CHAR) DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "feedback" IS 'feedback';
COMMENT ON COLUMN "feedback"."id" IS '主键';
COMMENT ON COLUMN "feedback"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "feedback"."user_id" IS '提交人（求职者）';
COMMENT ON COLUMN "feedback"."content" IS '反馈内容';
COMMENT ON COLUMN "feedback"."contact" IS '联系方式（选填）';
COMMENT ON COLUMN "feedback"."source" IS '来源：miniapp/h5/other';
COMMENT ON COLUMN "feedback"."status" IS 'pending/processing/resolved/closed';
COMMENT ON COLUMN "feedback"."reply" IS '处理说明';
COMMENT ON COLUMN "feedback"."replied_at" IS '回复时间';
COMMENT ON COLUMN "feedback"."replied_by" IS '回复人（后台管理员）';
COMMENT ON COLUMN "feedback"."internal_note" IS '内部备注（不对外）';
COMMENT ON COLUMN "feedback"."type" IS 'suggestion/bug/experience/other';
COMMENT ON COLUMN "feedback"."images" IS '图片文件 ID 列表';
COMMENT ON COLUMN "feedback"."page_url" IS '反馈页面地址';
COMMENT ON COLUMN "feedback"."app_version" IS '客户端版本';
COMMENT ON COLUMN "feedback"."device" IS '设备与系统信息';
COMMENT ON COLUMN "feedback"."created_at" IS '创建时间';
COMMENT ON COLUMN "feedback"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_moderation_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "moderation_log"(
"id" bigint DEFAULT "seq_moderation_log".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"biz_type" varchar(30 CHAR) NOT NULL ,
"biz_id" bigint NOT NULL DEFAULT 0 ,
"field" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"action" varchar(20 CHAR) NOT NULL ,
"level" smallint NOT NULL DEFAULT 1 ,
"hit_words" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"excerpt" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"operator_type" varchar(20 CHAR) NOT NULL DEFAULT 'system' ,
"operator_id" bigint NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "moderation_log" IS '内容审核记录';
COMMENT ON COLUMN "moderation_log"."id" IS '主键';
COMMENT ON COLUMN "moderation_log"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "moderation_log"."biz_type" IS 'job/company/resume/chat/feedback/complaint/article';
COMMENT ON COLUMN "moderation_log"."biz_id" IS '业务对象 ID';
COMMENT ON COLUMN "moderation_log"."field" IS '命中的字段';
COMMENT ON COLUMN "moderation_log"."action" IS 'block/mask/log';
COMMENT ON COLUMN "moderation_log"."level" IS '1=提醒 2=拦截';
COMMENT ON COLUMN "moderation_log"."hit_words" IS '命中词，逗号分隔';
COMMENT ON COLUMN "moderation_log"."excerpt" IS '命中片段';
COMMENT ON COLUMN "moderation_log"."operator_type" IS 'system/user/company/admin';
COMMENT ON COLUMN "moderation_log"."operator_id" IS '操作人 ID';
COMMENT ON COLUMN "moderation_log"."created_at" IS '创建时间';
COMMENT ON COLUMN "moderation_log"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_sensitive_word" START WITH 1 INCREMENT BY 1;
CREATE TABLE "sensitive_word"(
"id" bigint DEFAULT "seq_sensitive_word".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"keyword" varchar(100 CHAR) NOT NULL ,
"category" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"level" varchar(20 CHAR) NOT NULL DEFAULT 'review' ,
"enabled" smallint NOT NULL DEFAULT 1 ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"hit_count" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "sensitive_word" IS '敏感词';
COMMENT ON COLUMN "sensitive_word"."id" IS '主键';
COMMENT ON COLUMN "sensitive_word"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "sensitive_word"."keyword" IS '敏感词';
COMMENT ON COLUMN "sensitive_word"."category" IS '政治/广告/辱骂/违法等';
COMMENT ON COLUMN "sensitive_word"."level" IS 'block/review';
COMMENT ON COLUMN "sensitive_word"."enabled" IS '是否启用';
COMMENT ON COLUMN "sensitive_word"."remark" IS '备注';
COMMENT ON COLUMN "sensitive_word"."hit_count" IS '命中次数';
COMMENT ON COLUMN "sensitive_word"."created_at" IS '创建时间';
COMMENT ON COLUMN "sensitive_word"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_setting" START WITH 1 INCREMENT BY 1;
CREATE TABLE "setting"(
"id" bigint DEFAULT "seq_setting".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"group_key" varchar(50 CHAR) NOT NULL DEFAULT 'site' ,
"item_key" varchar(100 CHAR) NOT NULL ,
"item_value" text NULL ,
"value_type" varchar(20 CHAR) NOT NULL DEFAULT 'string' ,
"title" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"is_public" smallint NOT NULL DEFAULT 0 ,
"sort" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "setting" IS '租户配置项';
COMMENT ON COLUMN "setting"."id" IS '主键';
COMMENT ON COLUMN "setting"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "setting"."group_key" IS '分组 site/business/wechat';
COMMENT ON COLUMN "setting"."item_key" IS '配置键';
COMMENT ON COLUMN "setting"."item_value" IS '配置值（NULL/空串表示回退默认值）';
COMMENT ON COLUMN "setting"."value_type" IS '类型 string/text/number/bool/image';
COMMENT ON COLUMN "setting"."title" IS '后台显示名称';
COMMENT ON COLUMN "setting"."remark" IS '说明';
COMMENT ON COLUMN "setting"."is_public" IS '是否可通过公开接口下发';
COMMENT ON COLUMN "setting"."sort" IS '排序';
COMMENT ON COLUMN "setting"."created_at" IS '创建时间';
COMMENT ON COLUMN "setting"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_dict_item" START WITH 1 INCREMENT BY 1;
CREATE TABLE "dict_item"(
"id" bigint DEFAULT "seq_dict_item".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"dict_key" varchar(50 CHAR) NOT NULL ,
"code" varchar(50 CHAR) NOT NULL ,
"label" varchar(100 CHAR) NOT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"value_type" varchar(20 CHAR) NOT NULL DEFAULT 'int' ,
"extra_json" clob DEFAULT NULL ,
"is_system" smallint NOT NULL DEFAULT 1 ,
"remark" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "dict_item" IS '数据字典';
COMMENT ON COLUMN "dict_item"."id" IS '主键';
COMMENT ON COLUMN "dict_item"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "dict_item"."dict_key" IS '字典键，如 education_levels';
COMMENT ON COLUMN "dict_item"."code" IS '落库码值，零引用时才允许修改';
COMMENT ON COLUMN "dict_item"."label" IS '展示文案';
COMMENT ON COLUMN "dict_item"."sort" IS '排序';
COMMENT ON COLUMN "dict_item"."status" IS '可选性';
COMMENT ON COLUMN "dict_item"."value_type" IS 'int/string/salary';
COMMENT ON COLUMN "dict_item"."extra_json" IS 'salary 的 min/max 等附加字段';
COMMENT ON COLUMN "dict_item"."is_system" IS '系统内置字典';
COMMENT ON COLUMN "dict_item"."remark" IS '备注';
COMMENT ON COLUMN "dict_item"."created_at" IS '创建时间';
COMMENT ON COLUMN "dict_item"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_file" START WITH 1 INCREMENT BY 1;
CREATE TABLE "file"(
"id" bigint DEFAULT "seq_file".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"purpose" varchar(32 CHAR) NOT NULL DEFAULT 'resume' ,
"storage" varchar(16 CHAR) NOT NULL DEFAULT 'oss' ,
"object_key" varchar(255 CHAR) NOT NULL ,
"url" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"name" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"mime" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"size_bytes" bigint NOT NULL DEFAULT 0 ,
"checksum" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"scan_status" varchar(16 CHAR) NOT NULL DEFAULT 'pending' ,
"owner_type" varchar(16 CHAR) NOT NULL DEFAULT 'user' ,
"owner_id" bigint NOT NULL DEFAULT 0 ,
"expires_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "file" IS '上传文件元数据（新增）';
COMMENT ON COLUMN "file"."id" IS '主键';
COMMENT ON COLUMN "file"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "file"."purpose" IS '用途：avatar/logo/license/resume/article/job_image/other';
COMMENT ON COLUMN "file"."storage" IS 'oss/local';
COMMENT ON COLUMN "file"."object_key" IS '对象存储 key，含租户前缀';
COMMENT ON COLUMN "file"."url" IS '访问地址（私有桶为签名地址）';
COMMENT ON COLUMN "file"."name" IS '原始文件名';
COMMENT ON COLUMN "file"."mime" IS 'MIME';
COMMENT ON COLUMN "file"."size_bytes" IS '字节数';
COMMENT ON COLUMN "file"."checksum" IS 'sha256，用于秒传与去重';
COMMENT ON COLUMN "file"."scan_status" IS 'pending/clean/infected/failed';
COMMENT ON COLUMN "file"."owner_type" IS 'user/company/admin';
COMMENT ON COLUMN "file"."owner_id" IS '上传者 ID';
COMMENT ON COLUMN "file"."expires_at" IS '临时文件过期清理时间';
COMMENT ON COLUMN "file"."created_at" IS '创建时间';
COMMENT ON COLUMN "file"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_browse_history" START WITH 1 INCREMENT BY 1;
CREATE TABLE "browse_history"(
"id" bigint DEFAULT "seq_browse_history".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"user_id" bigint NOT NULL ,
"target_type" varchar(20 CHAR) NOT NULL ,
"target_id" bigint NOT NULL ,
"target_title" varchar(200 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "browse_history" IS '浏览历史';
COMMENT ON COLUMN "browse_history"."id" IS '主键';
COMMENT ON COLUMN "browse_history"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "browse_history"."user_id" IS '用户ID';
COMMENT ON COLUMN "browse_history"."target_type" IS '浏览类型 job/company';
COMMENT ON COLUMN "browse_history"."target_id" IS '目标ID';
COMMENT ON COLUMN "browse_history"."target_title" IS '目标标题快照';
COMMENT ON COLUMN "browse_history"."created_at" IS '创建时间';
COMMENT ON COLUMN "browse_history"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_signup_export_log" START WITH 1 INCREMENT BY 1;
CREATE TABLE "signup_export_log"(
"id" bigint DEFAULT "seq_signup_export_log".NEXTVAL NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"admin_id" bigint NOT NULL DEFAULT 0 ,
"admin_name" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"filters" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"row_count" int NOT NULL DEFAULT 0 ,
"ip" varchar(64 CHAR) NOT NULL DEFAULT '' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "signup_export_log" IS '报名导出审计';
COMMENT ON COLUMN "signup_export_log"."id" IS '主键';
COMMENT ON COLUMN "signup_export_log"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "signup_export_log"."admin_id" IS '操作管理员ID';
COMMENT ON COLUMN "signup_export_log"."admin_name" IS '操作管理员账号';
COMMENT ON COLUMN "signup_export_log"."filters" IS '导出时的筛选条件（JSON）';
COMMENT ON COLUMN "signup_export_log"."row_count" IS '导出条数';
COMMENT ON COLUMN "signup_export_log"."ip" IS '来源IP';
COMMENT ON COLUMN "signup_export_log"."created_at" IS '创建时间';
COMMENT ON COLUMN "signup_export_log"."updated_at" IS '更新时间';

CREATE TABLE "async_task"(
"id" char(26) NOT NULL ,
"tenant_id" bigint NOT NULL DEFAULT 0 ,
"type" varchar(50 CHAR) NOT NULL DEFAULT '' ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'pending' ,
"progress" int NOT NULL DEFAULT 0 ,
"result_url" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"error" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"retryable" smallint NOT NULL DEFAULT 0 ,
"created_by" bigint NOT NULL DEFAULT 0 ,
"started_at" timestamp DEFAULT NULL ,
"finished_at" timestamp DEFAULT NULL ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "async_task" IS '异步任务';
COMMENT ON COLUMN "async_task"."id" IS '任务ID（ULID）';
COMMENT ON COLUMN "async_task"."tenant_id" IS '租户 ID';
COMMENT ON COLUMN "async_task"."type" IS '任务类型，如 export_job_posts';
COMMENT ON COLUMN "async_task"."status" IS 'pending/running/succeeded/failed';
COMMENT ON COLUMN "async_task"."progress" IS '进度 0-100';
COMMENT ON COLUMN "async_task"."result_url" IS '结果文件地址，30 分钟有效';
COMMENT ON COLUMN "async_task"."error" IS '失败原因';
COMMENT ON COLUMN "async_task"."retryable" IS '是否可重试';
COMMENT ON COLUMN "async_task"."created_by" IS '创建人管理员ID';
COMMENT ON COLUMN "async_task"."started_at" IS '开始时间';
COMMENT ON COLUMN "async_task"."finished_at" IS '结束时间';
COMMENT ON COLUMN "async_task"."created_at" IS '创建时间';
COMMENT ON COLUMN "async_task"."updated_at" IS '更新时间';

-- indexes

CREATE UNIQUE INDEX "user_uk_tenant_id_mobile" ON "user" ("tenant_id", "mobile");

CREATE INDEX "user_idx_tenant_id_wechat_openid" ON "user" ("tenant_id", "wechat_openid");

CREATE INDEX "user_idx_tenant_id_status" ON "user" ("tenant_id", "status");

CREATE INDEX "user_idx_tenant_id_status_created_at" ON "user" ("tenant_id", "status", "created_at");

CREATE INDEX "user_idx_tenant_id_created_at" ON "user" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "admin_user_uk_tenant_id_username" ON "admin_user" ("tenant_id", "username");

CREATE INDEX "admin_user_idx_tenant_id_role_id" ON "admin_user" ("tenant_id", "role_id");

CREATE INDEX "admin_user_idx_tenant_id_status" ON "admin_user" ("tenant_id", "status");

CREATE INDEX "admin_user_idx_tenant_id_status_created_at" ON "admin_user" ("tenant_id", "status", "created_at");

CREATE INDEX "admin_user_idx_tenant_id_created_at" ON "admin_user" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "admin_user_role_uk_tenant_id_admin_user_id_role_id" ON "admin_user_role" ("tenant_id", "admin_user_id", "role_id");

CREATE INDEX "admin_user_role_idx_tenant_id_role_id" ON "admin_user_role" ("tenant_id", "role_id");

CREATE UNIQUE INDEX "admin_role_uk_tenant_id_code" ON "admin_role" ("tenant_id", "code");

CREATE INDEX "admin_role_idx_tenant_id_status_created_at" ON "admin_role" ("tenant_id", "status", "created_at");

CREATE INDEX "admin_role_idx_tenant_id_created_at" ON "admin_role" ("tenant_id", "created_at");

CREATE INDEX "admin_operation_log_idx_tenant_id_created_at" ON "admin_operation_log" ("tenant_id", "created_at");

CREATE INDEX "admin_operation_log_idx_tenant_id_admin_id" ON "admin_operation_log" ("tenant_id", "admin_id");

CREATE INDEX "admin_operation_log_idx_tenant_id_permission_code" ON "admin_operation_log" ("tenant_id", "permission_code");

CREATE INDEX "company_idx_tenant_id_owner_user_id" ON "company" ("tenant_id", "owner_user_id");

CREATE INDEX "company_idx_tenant_id_industry_id" ON "company" ("tenant_id", "industry_id");

CREATE INDEX "company_idx_tenant_id_city_code" ON "company" ("tenant_id", "city_code");

CREATE INDEX "company_idx_tenant_id_status" ON "company" ("tenant_id", "status");

CREATE INDEX "company_idx_tenant_id_status_created_at" ON "company" ("tenant_id", "status", "created_at");

CREATE INDEX "company_idx_tenant_id_created_at" ON "company" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "company_user_uk_tenant_id_username" ON "company_user" ("tenant_id", "username");

CREATE UNIQUE INDEX "company_user_uk_tenant_id_mobile" ON "company_user" ("tenant_id", "mobile");

CREATE INDEX "company_user_idx_tenant_id_company_id" ON "company_user" ("tenant_id", "company_id");

CREATE INDEX "company_user_idx_tenant_id_status" ON "company_user" ("tenant_id", "status");

CREATE INDEX "company_user_idx_tenant_id_status_created_at" ON "company_user" ("tenant_id", "status", "created_at");

CREATE INDEX "company_user_idx_tenant_id_created_at" ON "company_user" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "company_auth_uk_tenant_id_company_id" ON "company_auth" ("tenant_id", "company_id");

CREATE INDEX "company_auth_idx_tenant_id_status_created_at" ON "company_auth" ("tenant_id", "status", "created_at");

CREATE INDEX "company_auth_idx_tenant_id_created_at" ON "company_auth" ("tenant_id", "created_at");

CREATE INDEX "company_image_idx_tenant_id_company_id_sort" ON "company_image" ("tenant_id", "company_id", "sort");

CREATE INDEX "company_image_idx_tenant_id_status_created_at" ON "company_image" ("tenant_id", "status", "created_at");

CREATE INDEX "company_image_idx_tenant_id_created_at" ON "company_image" ("tenant_id", "created_at");

CREATE INDEX "job_idx_tenant_id_company_id" ON "job" ("tenant_id", "company_id");

CREATE INDEX "job_idx_tenant_id_category_id" ON "job" ("tenant_id", "category_id");

CREATE INDEX "job_idx_tenant_id_city_code" ON "job" ("tenant_id", "city_code");

CREATE INDEX "job_idx_tenant_id_refreshed_at" ON "job" ("tenant_id", "refreshed_at");

CREATE INDEX "job_idx_tenant_id_is_top" ON "job" ("tenant_id", "is_top");

CREATE INDEX "job_idx_tenant_id_status_created_at" ON "job" ("tenant_id", "status", "created_at");

CREATE INDEX "job_idx_tenant_id_deleted_at" ON "job" ("tenant_id", "deleted_at");

CREATE INDEX "job_idx_tenant_id_created_at" ON "job" ("tenant_id", "created_at");

CREATE INDEX "job_audit_log_idx_tenant_id_job_id" ON "job_audit_log" ("tenant_id", "job_id");

CREATE INDEX "job_audit_log_idx_tenant_id_operator_admin_id" ON "job_audit_log" ("tenant_id", "operator_admin_id");

CREATE INDEX "job_audit_log_idx_tenant_id_status_created_at" ON "job_audit_log" ("tenant_id", "status", "created_at");

CREATE INDEX "job_audit_log_idx_tenant_id_created_at" ON "job_audit_log" ("tenant_id", "created_at");

CREATE INDEX "resume_idx_tenant_id_user_id" ON "resume" ("tenant_id", "user_id");

CREATE INDEX "resume_idx_tenant_id_expect_category_id" ON "resume" ("tenant_id", "expect_category_id");

CREATE INDEX "resume_idx_tenant_id_status" ON "resume" ("tenant_id", "status");

CREATE INDEX "resume_idx_tenant_id_status_created_at" ON "resume" ("tenant_id", "status", "created_at");

CREATE INDEX "resume_idx_tenant_id_created_at" ON "resume" ("tenant_id", "created_at");

CREATE INDEX "resume_education_idx_tenant_id_resume_id" ON "resume_education" ("tenant_id", "resume_id");

CREATE INDEX "resume_education_idx_tenant_id_created_at" ON "resume_education" ("tenant_id", "created_at");

CREATE INDEX "resume_work_idx_tenant_id_resume_id" ON "resume_work" ("tenant_id", "resume_id");

CREATE INDEX "resume_work_idx_tenant_id_created_at" ON "resume_work" ("tenant_id", "created_at");

CREATE INDEX "resume_project_idx_tenant_id_resume_id" ON "resume_project" ("tenant_id", "resume_id");

CREATE INDEX "resume_project_idx_tenant_id_created_at" ON "resume_project" ("tenant_id", "created_at");

CREATE INDEX "resume_attachment_idx_tenant_id_resume_id" ON "resume_attachment" ("tenant_id", "resume_id");

CREATE INDEX "resume_attachment_idx_tenant_id_status_created_at" ON "resume_attachment" ("tenant_id", "status", "created_at");

CREATE INDEX "resume_attachment_idx_tenant_id_created_at" ON "resume_attachment" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "job_apply_uk_tenant_id_job_id_user_id_resume_id" ON "job_apply" ("tenant_id", "job_id", "user_id", "resume_id");

CREATE INDEX "job_apply_idx_tenant_id_job_id" ON "job_apply" ("tenant_id", "job_id");

CREATE INDEX "job_apply_idx_tenant_id_status_created_at" ON "job_apply" ("tenant_id", "status", "created_at");

CREATE INDEX "job_apply_idx_tenant_id_created_at" ON "job_apply" ("tenant_id", "created_at");

CREATE INDEX "job_apply_log_idx_tenant_id_job_apply_id" ON "job_apply_log" ("tenant_id", "job_apply_id");

CREATE INDEX "job_apply_log_idx_tenant_id_operator_type_operator_id" ON "job_apply_log" ("tenant_id", "operator_type", "operator_id");

CREATE INDEX "job_apply_log_idx_tenant_id_created_at" ON "job_apply_log" ("tenant_id", "created_at");

CREATE INDEX "interview_idx_tenant_id_job_apply_id" ON "interview" ("tenant_id", "job_apply_id");

CREATE INDEX "interview_idx_tenant_id_status_created_at" ON "interview" ("tenant_id", "status", "created_at");

CREATE INDEX "interview_idx_tenant_id_created_at" ON "interview" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "company_resume_view_uk_tenant_id_company_id_resume_id" ON "company_resume_view" ("tenant_id", "company_id", "resume_id");

CREATE INDEX "company_resume_view_idx_tenant_id_resume_id" ON "company_resume_view" ("tenant_id", "resume_id");

CREATE INDEX "company_resume_view_idx_tenant_id_created_at" ON "company_resume_view" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "favorite_uk_tenant_id_user_id_favorite_type_target_id" ON "favorite" ("tenant_id", "user_id", "favorite_type", "target_id");

CREATE INDEX "favorite_idx_tenant_id_favorite_type_target_id" ON "favorite" ("tenant_id", "favorite_type", "target_id");

CREATE INDEX "favorite_idx_tenant_id_created_at" ON "favorite" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "chat_conversation_uk_tenant_id_user_id_company_id_job_id" ON "chat_conversation" ("tenant_id", "user_id", "company_id", "job_id");

CREATE INDEX "chat_conversation_idx_tenant_id_company_id_last_message_at" ON "chat_conversation" ("tenant_id", "company_id", "last_message_at");

CREATE INDEX "chat_conversation_idx_tenant_id_user_id_last_message_at" ON "chat_conversation" ("tenant_id", "user_id", "last_message_at");

CREATE INDEX "chat_conversation_idx_tenant_id_status_created_at" ON "chat_conversation" ("tenant_id", "status", "created_at");

CREATE INDEX "chat_conversation_idx_tenant_id_created_at" ON "chat_conversation" ("tenant_id", "created_at");

CREATE INDEX "chat_message_idx_tenant_id_conversation_id_id" ON "chat_message" ("tenant_id", "conversation_id", "id");

CREATE INDEX "chat_message_idx_tenant_id_created_at" ON "chat_message" ("tenant_id", "created_at");

CREATE INDEX "user_notice_idx_tenant_id_receiver_type_receiver_id" ON "user_notice" ("tenant_id", "receiver_type", "receiver_id");

CREATE INDEX "user_notice_idx_tenant_id_is_read" ON "user_notice" ("tenant_id", "is_read");

CREATE INDEX "user_notice_idx_tenant_id_created_at" ON "user_notice" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "notification_template_uk_tenant_id_code_channel" ON "notification_template" ("tenant_id", "code", "channel");

CREATE INDEX "notification_template_idx_tenant_id_scene" ON "notification_template" ("tenant_id", "scene");

CREATE INDEX "notice_idx_tenant_id_target_type_status" ON "notice" ("tenant_id", "target_type", "status");

CREATE INDEX "notice_idx_tenant_id_status_created_at" ON "notice" ("tenant_id", "status", "created_at");

CREATE INDEX "notice_idx_tenant_id_created_at" ON "notice" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "payment_order_uk_tenant_id_order_no" ON "payment_order" ("tenant_id", "order_no");

CREATE INDEX "payment_order_idx_tenant_id_buyer_type_buyer_id" ON "payment_order" ("tenant_id", "buyer_type", "buyer_id");

CREATE INDEX "payment_order_idx_tenant_id_status_created_at" ON "payment_order" ("tenant_id", "status", "created_at");

CREATE INDEX "payment_order_idx_tenant_id_created_at" ON "payment_order" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "payment_refund_uk_tenant_id_refund_no" ON "payment_refund" ("tenant_id", "refund_no");

CREATE INDEX "payment_refund_idx_tenant_id_payment_order_id" ON "payment_refund" ("tenant_id", "payment_order_id");

CREATE INDEX "company_package_order_idx_tenant_id_package_id" ON "company_package_order" ("tenant_id", "package_id");

CREATE INDEX "company_package_order_idx_tenant_id_status_created_at" ON "company_package_order" ("tenant_id", "status", "created_at");

CREATE INDEX "company_package_order_idx_tenant_id_created_at" ON "company_package_order" ("tenant_id", "created_at");

CREATE INDEX "job_top_order_idx_tenant_id_payment_order_id" ON "job_top_order" ("tenant_id", "payment_order_id");

CREATE INDEX "job_top_order_idx_tenant_id_end_at" ON "job_top_order" ("tenant_id", "end_at");

CREATE INDEX "job_top_order_idx_tenant_id_status_created_at" ON "job_top_order" ("tenant_id", "status", "created_at");

CREATE INDEX "job_top_order_idx_tenant_id_created_at" ON "job_top_order" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "invoice_request_uk_tenant_id_payment_order_id" ON "invoice_request" ("tenant_id", "payment_order_id");

CREATE INDEX "invoice_request_idx_tenant_id_company_id_status" ON "invoice_request" ("tenant_id", "company_id", "status");

CREATE INDEX "invoice_request_idx_tenant_id_status_created_at" ON "invoice_request" ("tenant_id", "status", "created_at");

CREATE INDEX "invoice_request_idx_tenant_id_created_at" ON "invoice_request" ("tenant_id", "created_at");

CREATE INDEX "job_fair_idx_tenant_id_status_sort" ON "job_fair" ("tenant_id", "status", "sort");

CREATE INDEX "job_fair_idx_tenant_id_city_code" ON "job_fair" ("tenant_id", "city_code");

CREATE INDEX "job_fair_idx_tenant_id_start_at" ON "job_fair" ("tenant_id", "start_at");

CREATE INDEX "job_fair_idx_tenant_id_end_at" ON "job_fair" ("tenant_id", "end_at");

CREATE INDEX "job_fair_idx_tenant_id_status_created_at" ON "job_fair" ("tenant_id", "status", "created_at");

CREATE INDEX "job_fair_idx_tenant_id_created_at" ON "job_fair" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "event_signup_uk_tenant_id_target_type_target_id_user_id" ON "event_signup" ("tenant_id", "target_type", "target_id", "user_id");

CREATE INDEX "event_signup_idx_tenant_id_target_type_target_id_status" ON "event_signup" ("tenant_id", "target_type", "target_id", "status");

CREATE INDEX "event_signup_idx_tenant_id_user_id_status" ON "event_signup" ("tenant_id", "user_id", "status");

CREATE INDEX "event_signup_idx_tenant_id_created_at" ON "event_signup" ("tenant_id", "created_at");

CREATE INDEX "event_signup_idx_tenant_id_status_created_at" ON "event_signup" ("tenant_id", "status", "created_at");

CREATE UNIQUE INDEX "live_room_uk_tenant_id_stream_name" ON "live_room" ("tenant_id", "stream_name");

CREATE INDEX "live_room_idx_tenant_id_host_user_id" ON "live_room" ("tenant_id", "host_user_id");

CREATE INDEX "live_room_idx_tenant_id_status_live_status" ON "live_room" ("tenant_id", "status", "live_status");

CREATE INDEX "live_room_idx_tenant_id_start_at" ON "live_room" ("tenant_id", "start_at");

CREATE INDEX "live_room_idx_tenant_id_status_created_at" ON "live_room" ("tenant_id", "status", "created_at");

CREATE INDEX "live_room_idx_tenant_id_created_at" ON "live_room" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "live_room_job_uk_tenant_id_room_job" ON "live_room_job" ("tenant_id", "live_room_id", "job_id");

CREATE INDEX "live_room_job_idx_tenant_id_job_id" ON "live_room_job" ("tenant_id", "job_id");

CREATE INDEX "red_packet_idx_tenant_id_status_sort" ON "red_packet" ("tenant_id", "status", "sort");

CREATE INDEX "red_packet_idx_tenant_id_packet_type" ON "red_packet" ("tenant_id", "packet_type");

CREATE INDEX "red_packet_idx_tenant_id_start_at" ON "red_packet" ("tenant_id", "start_at");

CREATE INDEX "red_packet_idx_tenant_id_end_at" ON "red_packet" ("tenant_id", "end_at");

CREATE INDEX "red_packet_idx_tenant_id_status_created_at" ON "red_packet" ("tenant_id", "status", "created_at");

CREATE INDEX "red_packet_idx_tenant_id_created_at" ON "red_packet" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "red_packet_claim_uk_tenant_id_red_packet_id_user_id" ON "red_packet_claim" ("tenant_id", "red_packet_id", "user_id");

CREATE INDEX "red_packet_claim_idx_tenant_id_red_packet_id" ON "red_packet_claim" ("tenant_id", "red_packet_id");

CREATE INDEX "red_packet_claim_idx_tenant_id_user_id" ON "red_packet_claim" ("tenant_id", "user_id");

CREATE INDEX "red_packet_claim_idx_tenant_id_status_created_at" ON "red_packet_claim" ("tenant_id", "status", "created_at");

CREATE INDEX "red_packet_claim_idx_tenant_id_created_at" ON "red_packet_claim" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "distribution_relation_uk_tenant_id_invitee_user_id" ON "distribution_relation" ("tenant_id", "invitee_user_id");

CREATE INDEX "distribution_relation_idx_tenant_id_promoter_user_id" ON "distribution_relation" ("tenant_id", "promoter_user_id");

CREATE INDEX "distribution_relation_idx_tenant_id_status" ON "distribution_relation" ("tenant_id", "status");

CREATE INDEX "distribution_relation_idx_tenant_id_status_created_at" ON "distribution_relation" ("tenant_id", "status", "created_at");

CREATE INDEX "distribution_relation_idx_tenant_id_created_at" ON "distribution_relation" ("tenant_id", "created_at");

CREATE INDEX "distribution_record_idx_tenant_id_invitee_user_id" ON "distribution_record" ("tenant_id", "invitee_user_id");

CREATE INDEX "distribution_record_idx_tenant_id_biz_type_biz_id" ON "distribution_record" ("tenant_id", "biz_type", "biz_id");

CREATE INDEX "distribution_record_idx_tenant_id_status_created_at" ON "distribution_record" ("tenant_id", "status", "created_at");

CREATE INDEX "distribution_record_idx_tenant_id_created_at" ON "distribution_record" ("tenant_id", "created_at");

CREATE INDEX "article_idx_tenant_id_status_published_at" ON "article" ("tenant_id", "status", "published_at");

CREATE INDEX "article_idx_tenant_id_category_status" ON "article" ("tenant_id", "category", "status");

CREATE INDEX "article_idx_tenant_id_is_top_sort" ON "article" ("tenant_id", "is_top", "sort");

CREATE INDEX "article_idx_tenant_id_status_created_at" ON "article" ("tenant_id", "status", "created_at");

CREATE INDEX "article_idx_tenant_id_created_at" ON "article" ("tenant_id", "created_at");

CREATE INDEX "banner_idx_tenant_id_sort_status" ON "banner" ("tenant_id", "sort", "status");

CREATE INDEX "banner_idx_tenant_id_status_created_at" ON "banner" ("tenant_id", "status", "created_at");

CREATE INDEX "banner_idx_tenant_id_created_at" ON "banner" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "agreement_uk_tenant_id_code_version" ON "agreement" ("tenant_id", "code", "version");

CREATE INDEX "agreement_idx_tenant_id_code_status" ON "agreement" ("tenant_id", "code", "status", "effective_at");

CREATE INDEX "agreement_idx_tenant_id_status_created_at" ON "agreement" ("tenant_id", "status", "created_at");

CREATE INDEX "agreement_idx_tenant_id_created_at" ON "agreement" ("tenant_id", "created_at");

CREATE INDEX "report_idx_tenant_id_target_type_target_id" ON "report" ("tenant_id", "target_type", "target_id");

CREATE INDEX "report_idx_tenant_id_status_created_at" ON "report" ("tenant_id", "status", "created_at");

CREATE INDEX "report_idx_tenant_id_created_at" ON "report" ("tenant_id", "created_at");

CREATE INDEX "feedback_idx_tenant_id_user_id" ON "feedback" ("tenant_id", "user_id");

CREATE INDEX "feedback_idx_tenant_id_status" ON "feedback" ("tenant_id", "status");

CREATE INDEX "feedback_idx_tenant_id_created_at" ON "feedback" ("tenant_id", "created_at");

CREATE INDEX "feedback_idx_tenant_id_status_created_at" ON "feedback" ("tenant_id", "status", "created_at");

CREATE INDEX "moderation_log_idx_tenant_id_biz_type_biz_id" ON "moderation_log" ("tenant_id", "biz_type", "biz_id");

CREATE INDEX "moderation_log_idx_tenant_id_created_at" ON "moderation_log" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "sensitive_word_uk_tenant_id_keyword" ON "sensitive_word" ("tenant_id", "keyword");

CREATE INDEX "sensitive_word_idx_tenant_id_enabled_level" ON "sensitive_word" ("tenant_id", "enabled", "level");

CREATE INDEX "sensitive_word_idx_tenant_id_created_at" ON "sensitive_word" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "setting_uk_tenant_id_group_key_item_key" ON "setting" ("tenant_id", "group_key", "item_key");

CREATE INDEX "setting_idx_tenant_id_created_at" ON "setting" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "dict_item_uk_tenant_id_dict_key_code" ON "dict_item" ("tenant_id", "dict_key", "code");

CREATE INDEX "dict_item_idx_tenant_id_dict_key_status_sort" ON "dict_item" ("tenant_id", "dict_key", "status", "sort");

CREATE INDEX "dict_item_idx_tenant_id_status_created_at" ON "dict_item" ("tenant_id", "status", "created_at");

CREATE INDEX "dict_item_idx_tenant_id_created_at" ON "dict_item" ("tenant_id", "created_at");

CREATE UNIQUE INDEX "file_uk_tenant_id_object_key" ON "file" ("tenant_id", "object_key");

CREATE INDEX "file_idx_tenant_id_owner_type_owner_id" ON "file" ("tenant_id", "owner_type", "owner_id");

CREATE INDEX "file_idx_tenant_id_checksum" ON "file" ("tenant_id", "checksum");

CREATE INDEX "browse_history_idx_tenant_id_user_id_target_type" ON "browse_history" ("tenant_id", "user_id", "target_type");

CREATE INDEX "browse_history_idx_tenant_id_target_type_target_id" ON "browse_history" ("tenant_id", "target_type", "target_id");

CREATE INDEX "browse_history_idx_tenant_id_created_at" ON "browse_history" ("tenant_id", "created_at");

CREATE INDEX "signup_export_log_idx_tenant_id_created_at" ON "signup_export_log" ("tenant_id", "created_at");

CREATE INDEX "signup_export_log_idx_tenant_id_admin_id" ON "signup_export_log" ("tenant_id", "admin_id");

CREATE INDEX "async_task_idx_tenant_id_status_created_at" ON "async_task" ("tenant_id", "status", "created_at");

CREATE INDEX "async_task_idx_tenant_id_created_at" ON "async_task" ("tenant_id", "created_at");
