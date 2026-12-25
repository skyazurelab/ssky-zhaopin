-- 租户表：全部带 tenant_id
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

CREATE TABLE "user" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "mobile" varchar(20) NOT NULL ,
  "password_hash" varchar(255) NOT NULL DEFAULT '' ,
  "nickname" varchar(100) NOT NULL DEFAULT '' ,
  "avatar" varchar(500) NOT NULL DEFAULT '' ,
  "gender" varchar(20) NOT NULL DEFAULT 'undisclosed' ,
  "wechat_openid" varchar(100) NOT NULL DEFAULT '' ,
  "wechat_unionid" varchar(100) NOT NULL DEFAULT '' ,
  "status" varchar(20) NOT NULL DEFAULT 'active' ,
  "last_login_at" timestamp DEFAULT NULL ,
  "email" varchar(120) DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "user" IS 'C 端求职者账号';

CREATE TABLE "admin_user" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "username" varchar(50) NOT NULL ,
  "password_hash" varchar(255) NOT NULL ,
  "name" varchar(100) NOT NULL DEFAULT '' ,
  "avatar" varchar(500) NOT NULL DEFAULT '' ,
  "role_id" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'active' ,
  "last_login_at" timestamp DEFAULT NULL ,
  "last_login_ip" varchar(64) NOT NULL DEFAULT '' ,
  "phone" varchar(20) NOT NULL DEFAULT '' ,
  "email" varchar(100) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_user" IS '租户后台管理员账号';

CREATE TABLE "admin_user_role" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "admin_user_id" bigint NOT NULL ,
  "role_id" bigint NOT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_user_role" IS '管理员-角色关联';

CREATE TABLE "admin_role" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "name" varchar(100) NOT NULL ,
  "code" varchar(50) NOT NULL ,
  "description" varchar(255) DEFAULT NULL ,
  "is_system" smallint NOT NULL DEFAULT 0 ,
  "permission_json" jsonb DEFAULT NULL ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_role" IS '租户后台角色与权限';

CREATE TABLE "admin_operation_log" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "admin_id" bigint NOT NULL DEFAULT 0 ,
  "admin_name" varchar(50) NOT NULL DEFAULT '' ,
  "permission_code" varchar(100) NOT NULL DEFAULT '' ,
  "method" varchar(10) NOT NULL DEFAULT '' ,
  "path" varchar(255) NOT NULL DEFAULT '' ,
  "target_id" bigint NOT NULL DEFAULT 0 ,
  "summary" varchar(500) NOT NULL DEFAULT '' ,
  "result" varchar(20) NOT NULL DEFAULT 'success' ,
  "http_code" int NOT NULL DEFAULT 0 ,
  "ip" varchar(64) NOT NULL DEFAULT '' ,
  "duration_ms" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_operation_log" IS '租户后台操作审计';

CREATE TABLE "company" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'pending_review' ,
  "owner_user_id" bigint NOT NULL DEFAULT 0 ,
  "name" varchar(200) NOT NULL ,
  "short_name" varchar(100) NOT NULL DEFAULT '' ,
  "logo" varchar(500) NOT NULL DEFAULT '' ,
  "industry_id" bigint NOT NULL DEFAULT 0 ,
  "scale" varchar(50) NOT NULL DEFAULT '' ,
  "financing_stage" varchar(50) NOT NULL DEFAULT '' ,
  "province_code" varchar(20) NOT NULL DEFAULT '' ,
  "city_code" varchar(20) NOT NULL DEFAULT '' ,
  "district_code" varchar(20) NOT NULL DEFAULT '' ,
  "address" varchar(255) NOT NULL DEFAULT '' ,
  "longitude" decimal(10,6) NOT NULL DEFAULT 0 ,
  "latitude" decimal(10,6) NOT NULL DEFAULT 0 ,
  "description" text NULL ,
  "benefit_tags" jsonb DEFAULT NULL ,
  "admin_remark" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "company" IS '企业主体';

CREATE TABLE "company_user" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL ,
  "username" varchar(50) NOT NULL ,
  "mobile" varchar(20) NOT NULL DEFAULT '' ,
  "password_hash" varchar(255) NOT NULL ,
  "realname" varchar(100) NOT NULL DEFAULT '' ,
  "is_owner" smallint NOT NULL DEFAULT 1 ,
  "status" varchar(20) NOT NULL DEFAULT 'active' ,
  "last_login_at" timestamp DEFAULT NULL ,
  "token_version" integer NOT NULL DEFAULT 0 ,
  "last_password_change_at" timestamp DEFAULT NULL ,
  "settings" jsonb DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_user" IS '企业子账号';

CREATE TABLE "company_auth" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL ,
  "license_no" varchar(100) NOT NULL DEFAULT '' ,
  "license_image" varchar(500) NOT NULL DEFAULT '' ,
  "legal_person" varchar(100) NOT NULL DEFAULT '' ,
  "company_type" varchar(32) NOT NULL DEFAULT '' ,
  "registered_capital_cent" bigint NOT NULL DEFAULT 0 ,
  "established_on" date DEFAULT NULL ,
  "contact_name" varchar(100) NOT NULL DEFAULT '' ,
  "contact_mobile" varchar(20) NOT NULL DEFAULT '' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending_review' ,
  "audit_remark" varchar(255) NOT NULL DEFAULT '' ,
  "audited_by" bigint NOT NULL DEFAULT 0 ,
  "audited_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_auth" IS '企业资质认证';

CREATE TABLE "company_image" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL ,
  "url" varchar(500) NOT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "file_id" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_image" IS '企业相册';

CREATE TABLE "job" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'draft' ,
  "company_id" bigint NOT NULL ,
  "publisher_company_user_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(200) NOT NULL ,
  "category_id" bigint NOT NULL DEFAULT 0 ,
  "employment_type" varchar(20) NOT NULL DEFAULT 'full_time' ,
  "experience_level" varchar(20) NOT NULL DEFAULT 'none' ,
  "education_level" varchar(20) NOT NULL DEFAULT 'none' ,
  "salary_min_cent" bigint NOT NULL DEFAULT 0 ,
  "salary_max_cent" bigint NOT NULL DEFAULT 0 ,
  "salary_months" smallint NOT NULL DEFAULT 12 ,
  "headcount" int NOT NULL DEFAULT 1 ,
  "city_code" varchar(20) NOT NULL DEFAULT '' ,
  "district_code" varchar(20) NOT NULL DEFAULT '' ,
  "address" varchar(255) NOT NULL DEFAULT '' ,
  "longitude" decimal(10,6) NOT NULL DEFAULT 0 ,
  "latitude" decimal(10,6) NOT NULL DEFAULT 0 ,
  "description" text NULL ,
  "requirement" text NULL ,
  "benefit_tags" jsonb DEFAULT NULL ,
  "is_top" smallint NOT NULL DEFAULT 0 ,
  "refreshed_at" timestamp DEFAULT NULL ,
  "view_count" int NOT NULL DEFAULT 0 ,
  "apply_count" int NOT NULL DEFAULT 0 ,
  "topped_until" timestamp DEFAULT NULL ,
  "deleted_at" timestamp DEFAULT NULL ,
  "published_at" timestamp DEFAULT NULL ,
  "expires_at" timestamp DEFAULT NULL ,
  "offline_reason" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "job" IS '职位';

CREATE TABLE "job_audit_log" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "job_id" bigint NOT NULL ,
  "status" varchar(20) NOT NULL DEFAULT 'rejected' ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "operator_admin_id" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_audit_log" IS '职位审核记录';

CREATE TABLE "resume" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "user_id" bigint NOT NULL ,
  "title" varchar(200) NOT NULL DEFAULT '' ,
  "name" varchar(100) NOT NULL DEFAULT '' ,
  "gender" varchar(20) NOT NULL DEFAULT 'undisclosed' ,
  "birth_date" date DEFAULT NULL ,
  "mobile" varchar(20) NOT NULL DEFAULT '' ,
  "email" varchar(100) NOT NULL DEFAULT '' ,
  "education_level" varchar(20) NOT NULL DEFAULT 'none' ,
  "work_years" smallint NOT NULL DEFAULT 0 ,
  "current_city_code" varchar(20) NOT NULL DEFAULT '' ,
  "job_status" varchar(20) NOT NULL DEFAULT 'looking' ,
  "self_intro" text NULL ,
  "expect_city_code" varchar(20) NOT NULL DEFAULT '' ,
  "expect_category_id" bigint NOT NULL DEFAULT 0 ,
  "expect_salary_min_cent" bigint NOT NULL DEFAULT 0 ,
  "expect_salary_max_cent" bigint NOT NULL DEFAULT 0 ,
  "is_default" smallint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'active' ,
  "is_public" smallint NOT NULL DEFAULT 1 ,
  "top_expire_at" timestamp NULL ,
  "top_updated_at" timestamp NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume" IS '简历主体';

CREATE TABLE "resume_education" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "resume_id" bigint NOT NULL ,
  "school" varchar(200) NOT NULL DEFAULT '' ,
  "major" varchar(200) NOT NULL DEFAULT '' ,
  "degree" varchar(20) NOT NULL DEFAULT 'none' ,
  "start_on" date DEFAULT NULL ,
  "end_on" date DEFAULT NULL ,
  "experience" text NULL ,
  "is_full_time" smallint NOT NULL DEFAULT 1 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_education" IS '教育经历';

CREATE TABLE "resume_work" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "resume_id" bigint NOT NULL ,
  "company_name" varchar(200) NOT NULL DEFAULT '' ,
  "position" varchar(200) NOT NULL DEFAULT '' ,
  "start_on" date DEFAULT NULL ,
  "end_on" date DEFAULT NULL ,
  "description" text NULL ,
  "is_current" smallint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_work" IS '工作经历';

CREATE TABLE "resume_project" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "resume_id" bigint NOT NULL ,
  "name" varchar(200) NOT NULL DEFAULT '' ,
  "role" varchar(100) NOT NULL DEFAULT '' ,
  "start_on" date DEFAULT NULL ,
  "end_on" date DEFAULT NULL ,
  "description" text NULL ,
  "link_url" varchar(500) DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_project" IS '项目经历';

CREATE TABLE "resume_attachment" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "resume_id" bigint NOT NULL ,
  "url" varchar(500) NOT NULL ,
  "name" varchar(255) NOT NULL DEFAULT '' ,
  "size" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "file_id" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "resume_attachment" IS '简历附件';

CREATE TABLE "job_apply" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "job_id" bigint NOT NULL ,
  "company_id" bigint NOT NULL ,
  "user_id" bigint NOT NULL ,
  "resume_id" bigint NOT NULL ,
  "source" varchar(50) NOT NULL DEFAULT 'miniapp' ,
  "status" varchar(20) NOT NULL DEFAULT 'submitted' ,
  "last_action_at" timestamp DEFAULT NULL ,
  "company_remark" varchar(255) NOT NULL DEFAULT '' ,
  "user_remark" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_apply" IS '投递记录';

CREATE TABLE "job_apply_log" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "job_apply_id" bigint NOT NULL ,
  "from_status" varchar(20) NOT NULL DEFAULT '' ,
  "to_status" varchar(20) NOT NULL DEFAULT '' ,
  "operator_type" varchar(20) NOT NULL DEFAULT '' ,
  "operator_id" bigint NOT NULL DEFAULT 0 ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_apply_log" IS '投递状态流转日志';

CREATE TABLE "interview" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "job_apply_id" bigint NOT NULL ,
  "job_id" bigint NOT NULL ,
  "company_id" bigint NOT NULL ,
  "user_id" bigint NOT NULL ,
  "round" smallint NOT NULL DEFAULT 1 ,
  "type" varchar(20) NOT NULL DEFAULT 'onsite' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "scheduled_at" timestamp DEFAULT NULL ,
  "location" varchar(255) NOT NULL DEFAULT '' ,
  "meeting_url" varchar(500) NOT NULL DEFAULT '' ,
  "contact_name" varchar(100) NOT NULL DEFAULT '' ,
  "contact_mobile" varchar(20) NOT NULL DEFAULT '' ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "feedback" text NULL ,
  "duration_minutes" int NOT NULL DEFAULT 0 ,
  "confirmed_at" timestamp DEFAULT NULL ,
  "canceled_reason" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "interview" IS '面试邀约';

CREATE TABLE "company_resume_view" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL DEFAULT 0 ,
  "company_user_id" bigint NOT NULL DEFAULT 0 ,
  "resume_id" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_resume_view" IS '企业查看简历记录';

CREATE TABLE "favorite" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "user_id" bigint NOT NULL ,
  "favorite_type" varchar(20) NOT NULL ,
  "target_id" bigint NOT NULL ,
  "target_title" varchar(200) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "favorite" IS '收藏';

CREATE TABLE "chat_conversation" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "user_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL DEFAULT 0 ,
  "company_user_id" bigint NOT NULL DEFAULT 0 ,
  "job_id" bigint NOT NULL DEFAULT 0 ,
  "last_message" varchar(200) NOT NULL DEFAULT '' ,
  "last_message_at" timestamp DEFAULT NULL ,
  "last_sender_type" varchar(10) NOT NULL DEFAULT '' ,
  "user_unread" int NOT NULL DEFAULT 0 ,
  "company_unread" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'active' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "chat_conversation" IS '沟通会话';

CREATE TABLE "chat_message" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "conversation_id" bigint NOT NULL ,
  "sender_type" varchar(10) NOT NULL DEFAULT 'user' ,
  "sender_id" bigint NOT NULL DEFAULT 0 ,
  "content" varchar(500) NOT NULL DEFAULT '' ,
  "read_at" timestamp DEFAULT NULL ,
  "type" varchar(16) NOT NULL DEFAULT 'text' ,
  "file_id" bigint NOT NULL DEFAULT 0 ,
  "client_msg_id" varchar(64) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "chat_message" IS '会话消息';

CREATE TABLE "user_notice" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "receiver_type" varchar(20) NOT NULL ,
  "receiver_id" bigint NOT NULL ,
  "biz_type" varchar(50) NOT NULL DEFAULT '' ,
  "title" varchar(200) NOT NULL DEFAULT '' ,
  "content" text NULL ,
  "is_read" smallint NOT NULL DEFAULT 0 ,
  "read_at" timestamp DEFAULT NULL ,
  "link_type" varchar(20) NOT NULL DEFAULT '' ,
  "link_value" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "user_notice" IS '站内通知收件箱';

CREATE TABLE "notification_template" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "code" varchar(64) NOT NULL ,
  "name" varchar(100) NOT NULL DEFAULT '' ,
  "channel" varchar(16) NOT NULL DEFAULT 'inapp' ,
  "scene" varchar(32) NOT NULL DEFAULT 'system' ,
  "title" varchar(200) NOT NULL DEFAULT '' ,
  "body" text NULL ,
  "variables" jsonb DEFAULT NULL ,
  "wechat_template_id" varchar(128) NOT NULL DEFAULT '' ,
  "is_enabled" smallint NOT NULL DEFAULT 1 ,
  "updated_by" bigint NOT NULL DEFAULT 0 ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "notification_template" IS '通知模板（新增）';

CREATE TABLE "notice" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(200) NOT NULL ,
  "content" text NULL ,
  "target_type" smallint NOT NULL DEFAULT 1 ,
  "status" varchar(20) NOT NULL DEFAULT 'draft' ,
  "published_at" timestamp DEFAULT NULL ,
  "is_pinned" smallint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "notice" IS '公告群发';

CREATE TABLE "payment_order" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "order_no" varchar(64) NOT NULL ,
  "buyer_type" varchar(20) NOT NULL ,
  "buyer_id" bigint NOT NULL ,
  "biz_type" varchar(50) NOT NULL DEFAULT '' ,
  "biz_id" bigint NOT NULL DEFAULT 0 ,
  "amount_cent" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'pending_payment' ,
  "paid_at" timestamp DEFAULT NULL ,
  "pay_channel" varchar(30) NOT NULL DEFAULT '' ,
  "pay_method" varchar(30) NOT NULL DEFAULT '' ,
  "transaction_no" varchar(64) NOT NULL DEFAULT '' ,
  "out_trade_no" varchar(64) NOT NULL DEFAULT '' ,
  "notify_status" smallint NOT NULL DEFAULT 10 ,
  "notify_payload" text NULL ,
  "notify_at" timestamp DEFAULT NULL ,
  "biz_synced_at" timestamp NULL ,
  "discount_cent" bigint NOT NULL DEFAULT 0 ,
  "payable_cent" bigint NOT NULL DEFAULT 0 ,
  "paid_cent" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "payment_order" IS '支付订单';

CREATE TABLE "payment_refund" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "refund_no" varchar(32) NOT NULL ,
  "payment_order_id" bigint NOT NULL ,
  "amount_cent" bigint NOT NULL DEFAULT 0 ,
  "reason" varchar(255) NOT NULL DEFAULT '' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "channel_refund_no" varchar(64) NOT NULL DEFAULT '' ,
  "refunded_at" timestamp DEFAULT NULL ,
  "operator_admin_id" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "payment_refund" IS '退款单（新增）';

CREATE TABLE "company_package_order" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL ,
  "company_user_id" bigint NOT NULL DEFAULT 0 ,
  "package_id" bigint NOT NULL ,
  "payment_order_id" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'pending_payment' ,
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
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "company_package_order" IS '企业套餐订阅';

CREATE TABLE "job_top_order" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL ,
  "company_user_id" bigint NOT NULL DEFAULT 0 ,
  "job_id" bigint NOT NULL ,
  "payment_order_id" bigint NOT NULL DEFAULT 0 ,
  "top_days" int NOT NULL DEFAULT 1 ,
  "unit_price_cent" bigint NOT NULL DEFAULT 0 ,
  "amount_cent" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'pending_payment' ,
  "start_at" timestamp DEFAULT NULL ,
  "end_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_top_order" IS '职位置顶订单';

CREATE TABLE "invoice_request" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "company_id" bigint NOT NULL DEFAULT 0 ,
  "company_user_id" bigint NOT NULL DEFAULT 0 ,
  "payment_order_id" bigint NOT NULL DEFAULT 0 ,
  "order_no" varchar(64) NOT NULL DEFAULT '' ,
  "biz_type" varchar(50) NOT NULL DEFAULT '' ,
  "amount_cent" bigint NOT NULL DEFAULT 0 ,
  "type" varchar(20) NOT NULL DEFAULT 'company' ,
  "title" varchar(200) NOT NULL DEFAULT '' ,
  "tax_no" varchar(50) NOT NULL DEFAULT '' ,
  "email" varchar(100) NOT NULL DEFAULT '' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "invoice_no" varchar(64) NOT NULL DEFAULT '' ,
  "invoice_url" varchar(255) NOT NULL DEFAULT '' ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "reject_reason" varchar(255) NOT NULL DEFAULT '' ,
  "handled_at" timestamp DEFAULT NULL ,
  "handled_by" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "invoice_request" IS '开票申请';

CREATE TABLE "job_fair" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(200) NOT NULL ,
  "cover_image" varchar(500) NOT NULL DEFAULT '' ,
  "summary" varchar(500) NOT NULL DEFAULT '' ,
  "content" text NULL ,
  "city_code" varchar(20) NOT NULL DEFAULT '' ,
  "venue" varchar(255) NOT NULL DEFAULT '' ,
  "start_at" timestamp DEFAULT NULL ,
  "end_at" timestamp DEFAULT NULL ,
  "organizer_name" varchar(100) NOT NULL DEFAULT '' ,
  "contact_name" varchar(100) NOT NULL DEFAULT '' ,
  "contact_mobile" varchar(20) NOT NULL DEFAULT '' ,
  "signup_url" varchar(500) NOT NULL DEFAULT '' ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'draft' ,
  "view_count" int NOT NULL DEFAULT 0 ,
  "signup_enabled" smallint NOT NULL DEFAULT 1 ,
  "capacity" int NOT NULL DEFAULT 0 ,
  "type" varchar(20) NOT NULL DEFAULT 'offline' ,
  "signup_deadline" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_fair" IS '招聘会场次';

CREATE TABLE "event_signup" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "target_type" varchar(20) NOT NULL ,
  "target_id" bigint NOT NULL ,
  "user_id" bigint NOT NULL ,
  "resume_id" bigint NOT NULL DEFAULT 0 ,
  "name" varchar(50) NOT NULL ,
  "phone" varchar(20) NOT NULL ,
  "identity" smallint NOT NULL DEFAULT 10 ,
  "company_name" varchar(100) NOT NULL DEFAULT '' ,
  "position_intent" varchar(100) NOT NULL DEFAULT '' ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "audit_remark" varchar(255) NOT NULL DEFAULT '' ,
  "audited_at" timestamp DEFAULT NULL ,
  "audited_by" bigint NOT NULL DEFAULT 0 ,
  "source" varchar(20) NOT NULL DEFAULT 'app' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "event_signup" IS '招聘会/直播报名';

CREATE TABLE "live_room" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(200) NOT NULL ,
  "cover_url" varchar(500) NOT NULL DEFAULT '' ,
  "summary" varchar(500) NOT NULL DEFAULT '' ,
  "content" text NULL ,
  "playback_url" varchar(500) NOT NULL DEFAULT '' ,
  "host_user_id" bigint NOT NULL ,
  "host_name" varchar(40) NOT NULL DEFAULT '' ,
  "stream_name" varchar(120) NOT NULL ,
  "push_domain" varchar(255) NOT NULL DEFAULT '' ,
  "play_domain" varchar(255) NOT NULL DEFAULT '' ,
  "push_key" varchar(120) NOT NULL DEFAULT '' ,
  "play_key" varchar(120) NOT NULL DEFAULT '' ,
  "push_expire_minutes" int NOT NULL DEFAULT 60 ,
  "start_at" timestamp DEFAULT NULL ,
  "end_at" timestamp DEFAULT NULL ,
  "started_at" timestamp DEFAULT NULL ,
  "ended_at" timestamp DEFAULT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "live_status" varchar(20) NOT NULL DEFAULT 'scheduled' ,
  "view_count" int NOT NULL DEFAULT 0 ,
  "signup_enabled" smallint NOT NULL DEFAULT 1 ,
  "capacity" int NOT NULL DEFAULT 0 ,
  "reserve_count" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "live_room" IS '直播场次';

CREATE TABLE "live_room_job" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "live_room_id" bigint NOT NULL ,
  "job_id" bigint NOT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "live_room_job" IS '直播间关联职位';

CREATE TABLE "red_packet" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(200) NOT NULL ,
  "cover_image" varchar(500) NOT NULL DEFAULT '' ,
  "summary" varchar(500) NOT NULL DEFAULT '' ,
  "content" text NULL ,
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
  "status" varchar(20) NOT NULL DEFAULT 'disabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "red_packet" IS '红包活动';

CREATE TABLE "red_packet_claim" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "red_packet_id" bigint NOT NULL ,
  "user_id" bigint NOT NULL ,
  "claim_amount_cent" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "claimed_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "red_packet_claim" IS '红包领取记录';

CREATE TABLE "distribution_relation" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "promoter_user_id" bigint NOT NULL ,
  "invitee_user_id" bigint NOT NULL ,
  "level" smallint NOT NULL DEFAULT 1 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "bound_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "distribution_relation" IS '分销关系';

CREATE TABLE "distribution_record" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "promoter_user_id" bigint NOT NULL ,
  "invitee_user_id" bigint NOT NULL ,
  "level" smallint NOT NULL DEFAULT 1 ,
  "biz_type" varchar(50) NOT NULL DEFAULT '' ,
  "biz_id" bigint NOT NULL DEFAULT 0 ,
  "order_amount_cent" bigint NOT NULL DEFAULT 0 ,
  "commission_rate" decimal(5,2) NOT NULL DEFAULT 0.00 ,
  "commission_amount_cent" bigint NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "settled_at" timestamp DEFAULT NULL ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "distribution_record" IS '分销佣金记录';

CREATE TABLE "article" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "category" varchar(30) NOT NULL DEFAULT 'news' ,
  "title" varchar(120) NOT NULL DEFAULT '' ,
  "summary" varchar(255) NOT NULL DEFAULT '' ,
  "cover_url" varchar(255) NOT NULL DEFAULT '' ,
  "content" text NOT NULL ,
  "author" varchar(50) NOT NULL DEFAULT '运营' ,
  "status" varchar(20) NOT NULL DEFAULT 'draft' ,
  "is_top" smallint NOT NULL DEFAULT 0 ,
  "view_count" integer NOT NULL DEFAULT 0 ,
  "published_at" timestamp DEFAULT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "article" IS '资讯文章';

CREATE TABLE "banner" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(200) NOT NULL DEFAULT '' ,
  "image_url" varchar(500) NOT NULL ,
  "link_type" varchar(50) NOT NULL DEFAULT '' ,
  "link_value" varchar(500) NOT NULL DEFAULT '' ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "position" varchar(50) NOT NULL DEFAULT 'home_banner' ,
  "client" varchar(20) NOT NULL DEFAULT 'all' ,
  "start_at" timestamp DEFAULT NULL ,
  "end_at" timestamp DEFAULT NULL ,
  "view_count" integer NOT NULL DEFAULT 0 ,
  "click_count" integer NOT NULL DEFAULT 0 ,
  "subtitle" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "banner" IS '广告位';

CREATE TABLE "agreement" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "code" varchar(50) NOT NULL ,
  "title" varchar(200) NOT NULL DEFAULT '' ,
  "summary" varchar(255) DEFAULT NULL ,
  "content" text NULL ,
  "status" varchar(20) NOT NULL DEFAULT 'draft' ,
  "version" integer NOT NULL DEFAULT 1 ,
  "requires_consent" smallint NOT NULL DEFAULT 0 ,
  "change_note" varchar(255) DEFAULT NULL ,
  "effective_at" timestamp DEFAULT NULL ,
  "published_at" timestamp DEFAULT NULL ,
  "published_by" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "agreement" IS '协议版本';

CREATE TABLE "report" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "reporter_user_id" bigint NOT NULL ,
  "target_type" varchar(20) NOT NULL ,
  "target_id" bigint NOT NULL ,
  "target_title" varchar(200) NOT NULL DEFAULT '' ,
  "reason" varchar(100) NOT NULL DEFAULT '' ,
  "description" text NULL ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "handle_remark" varchar(255) NOT NULL DEFAULT '' ,
  "internal_note" varchar(1000) NOT NULL DEFAULT '' ,
  "handled_by" bigint NOT NULL DEFAULT 0 ,
  "handled_at" timestamp DEFAULT NULL ,
  "evidence_urls" jsonb DEFAULT NULL ,
  "contact" varchar(100) NOT NULL DEFAULT '' ,
  "anonymous" smallint NOT NULL DEFAULT 0 ,
  "result" varchar(255) NOT NULL DEFAULT '' ,
  "penalty" varchar(100) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "report" IS '投诉与举报';

CREATE TABLE "feedback" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "user_id" bigint NOT NULL DEFAULT 0 ,
  "content" varchar(1000) NOT NULL DEFAULT '' ,
  "contact" varchar(100) NOT NULL DEFAULT '' ,
  "source" varchar(30) NOT NULL DEFAULT 'miniapp' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "reply" varchar(1000) NOT NULL DEFAULT '' ,
  "replied_at" timestamp DEFAULT NULL ,
  "replied_by" bigint NOT NULL DEFAULT 0 ,
  "internal_note" varchar(1000) NOT NULL DEFAULT '' ,
  "type" varchar(20) NOT NULL DEFAULT 'other' ,
  "images" jsonb DEFAULT NULL ,
  "page_url" varchar(500) DEFAULT NULL ,
  "app_version" varchar(50) DEFAULT NULL ,
  "device" varchar(100) DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "feedback" IS 'feedback';

CREATE TABLE "moderation_log" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "biz_type" varchar(30) NOT NULL ,
  "biz_id" bigint NOT NULL DEFAULT 0 ,
  "field" varchar(50) NOT NULL DEFAULT '' ,
  "action" varchar(20) NOT NULL ,
  "level" smallint NOT NULL DEFAULT 1 ,
  "hit_words" varchar(500) NOT NULL DEFAULT '' ,
  "excerpt" varchar(500) NOT NULL DEFAULT '' ,
  "operator_type" varchar(20) NOT NULL DEFAULT 'system' ,
  "operator_id" bigint NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "moderation_log" IS '内容审核记录';

CREATE TABLE "sensitive_word" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "keyword" varchar(100) NOT NULL ,
  "category" varchar(50) NOT NULL DEFAULT '' ,
  "level" varchar(20) NOT NULL DEFAULT 'review' ,
  "enabled" smallint NOT NULL DEFAULT 1 ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "hit_count" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "sensitive_word" IS '敏感词';

CREATE TABLE "setting" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "group_key" varchar(50) NOT NULL DEFAULT 'site' ,
  "item_key" varchar(100) NOT NULL ,
  "item_value" text NULL ,
  "value_type" varchar(20) NOT NULL DEFAULT 'string' ,
  "title" varchar(100) NOT NULL DEFAULT '' ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "is_public" smallint NOT NULL DEFAULT 0 ,
  "sort" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "setting" IS '租户配置项';

CREATE TABLE "dict_item" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "dict_key" varchar(50) NOT NULL ,
  "code" varchar(50) NOT NULL ,
  "label" varchar(100) NOT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "value_type" varchar(20) NOT NULL DEFAULT 'int' ,
  "extra_json" jsonb DEFAULT NULL ,
  "is_system" smallint NOT NULL DEFAULT 1 ,
  "remark" varchar(255) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "dict_item" IS '数据字典';

CREATE TABLE "file" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "purpose" varchar(32) NOT NULL DEFAULT 'resume' ,
  "storage" varchar(16) NOT NULL DEFAULT 'oss' ,
  "object_key" varchar(255) NOT NULL ,
  "url" varchar(500) NOT NULL DEFAULT '' ,
  "name" varchar(200) NOT NULL DEFAULT '' ,
  "mime" varchar(100) NOT NULL DEFAULT '' ,
  "size_bytes" bigint NOT NULL DEFAULT 0 ,
  "checksum" varchar(64) NOT NULL DEFAULT '' ,
  "scan_status" varchar(16) NOT NULL DEFAULT 'pending' ,
  "owner_type" varchar(16) NOT NULL DEFAULT 'user' ,
  "owner_id" bigint NOT NULL DEFAULT 0 ,
  "expires_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "file" IS '上传文件元数据（新增）';

CREATE TABLE "browse_history" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "user_id" bigint NOT NULL ,
  "target_type" varchar(20) NOT NULL ,
  "target_id" bigint NOT NULL ,
  "target_title" varchar(200) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "browse_history" IS '浏览历史';

CREATE TABLE "signup_export_log" (
  "id" bigserial NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "admin_id" bigint NOT NULL DEFAULT 0 ,
  "admin_name" varchar(50) NOT NULL DEFAULT '' ,
  "filters" varchar(500) NOT NULL DEFAULT '' ,
  "row_count" int NOT NULL DEFAULT 0 ,
  "ip" varchar(64) NOT NULL DEFAULT '' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "signup_export_log" IS '报名导出审计';

CREATE TABLE "async_task" (
  "id" char(26) NOT NULL ,
  "tenant_id" bigint NOT NULL DEFAULT 0 ,
  "type" varchar(50) NOT NULL DEFAULT '' ,
  "status" varchar(20) NOT NULL DEFAULT 'pending' ,
  "progress" int NOT NULL DEFAULT 0 ,
  "result_url" varchar(500) NOT NULL DEFAULT '' ,
  "error" varchar(500) NOT NULL DEFAULT '' ,
  "retryable" smallint NOT NULL DEFAULT 0 ,
  "created_by" bigint NOT NULL DEFAULT 0 ,
  "started_at" timestamp DEFAULT NULL ,
  "finished_at" timestamp DEFAULT NULL ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "async_task" IS '异步任务';

-- 索引（PG 不支持表内 KEY，统一拆为独立 CREATE INDEX）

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
