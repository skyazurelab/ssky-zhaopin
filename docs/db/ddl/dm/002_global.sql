-- 全局表：菜单模板、行业、职位分类、套餐、行政区划
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

CREATE SEQUENCE "seq_admin_menu" START WITH 1 INCREMENT BY 1;
CREATE TABLE "admin_menu"(
"id" bigint DEFAULT "seq_admin_menu".NEXTVAL NOT NULL ,
"parent_id" bigint NOT NULL DEFAULT 0 ,
"title" varchar(100 CHAR) NOT NULL ,
"route_name" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"route_path" varchar(255 CHAR) NOT NULL DEFAULT '' ,
"permission_code" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"icon" varchar(100 CHAR) NOT NULL DEFAULT '' ,
"actions_json" clob DEFAULT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_menu" IS '后台菜单模板（全局）';
COMMENT ON COLUMN "admin_menu"."id" IS '主键';
COMMENT ON COLUMN "admin_menu"."parent_id" IS '上级菜单ID';
COMMENT ON COLUMN "admin_menu"."title" IS '菜单名称';
COMMENT ON COLUMN "admin_menu"."route_name" IS '前端路由名称';
COMMENT ON COLUMN "admin_menu"."route_path" IS '前端路由路径';
COMMENT ON COLUMN "admin_menu"."permission_code" IS '权限标识前缀';
COMMENT ON COLUMN "admin_menu"."icon" IS '图标';
COMMENT ON COLUMN "admin_menu"."actions_json" IS '权限动作JSON';
COMMENT ON COLUMN "admin_menu"."sort" IS '排序';
COMMENT ON COLUMN "admin_menu"."status" IS '状态';
COMMENT ON COLUMN "admin_menu"."created_at" IS '创建时间';
COMMENT ON COLUMN "admin_menu"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_industry" START WITH 1 INCREMENT BY 1;
CREATE TABLE "industry"(
"id" bigint DEFAULT "seq_industry".NEXTVAL NOT NULL ,
"parent_id" bigint NOT NULL DEFAULT 0 ,
"name" varchar(100 CHAR) NOT NULL ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "industry" IS '行业字典（全局）';
COMMENT ON COLUMN "industry"."id" IS '主键';
COMMENT ON COLUMN "industry"."parent_id" IS '父级ID';
COMMENT ON COLUMN "industry"."name" IS '行业名称';
COMMENT ON COLUMN "industry"."sort" IS '排序';
COMMENT ON COLUMN "industry"."status" IS '状态';
COMMENT ON COLUMN "industry"."created_at" IS '创建时间';
COMMENT ON COLUMN "industry"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_job_category" START WITH 1 INCREMENT BY 1;
CREATE TABLE "job_category"(
"id" bigint DEFAULT "seq_job_category".NEXTVAL NOT NULL ,
"parent_id" bigint NOT NULL DEFAULT 0 ,
"name" varchar(100 CHAR) NOT NULL ,
"icon" varchar(500 CHAR) NOT NULL DEFAULT '' ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_category" IS '职位分类（全局）';
COMMENT ON COLUMN "job_category"."id" IS '主键';
COMMENT ON COLUMN "job_category"."parent_id" IS '父级ID';
COMMENT ON COLUMN "job_category"."name" IS '分类名称';
COMMENT ON COLUMN "job_category"."icon" IS '图标';
COMMENT ON COLUMN "job_category"."sort" IS '排序';
COMMENT ON COLUMN "job_category"."status" IS '状态';
COMMENT ON COLUMN "job_category"."created_at" IS '创建时间';
COMMENT ON COLUMN "job_category"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_package" START WITH 1 INCREMENT BY 1;
CREATE TABLE "package"(
"id" bigint DEFAULT "seq_package".NEXTVAL NOT NULL ,
"name" varchar(100 CHAR) NOT NULL ,
"code" varchar(50 CHAR) NOT NULL ,
"price_cent" bigint NOT NULL DEFAULT 0 ,
"duration_days" int NOT NULL DEFAULT 30 ,
"job_post_limit" int NOT NULL DEFAULT 0 ,
"job_refresh_limit" int NOT NULL DEFAULT 0 ,
"resume_view_limit" int NOT NULL DEFAULT 0 ,
"description" text NULL ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"sort" int NOT NULL DEFAULT 0 ,
"original_price_cent" bigint NOT NULL DEFAULT 0 ,
"features" clob DEFAULT NULL ,
"is_recommended" smallint NOT NULL DEFAULT 0 ,
"boost_count" int NOT NULL DEFAULT 0 ,
"member_limit" int NOT NULL DEFAULT 0 ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "package" IS '套餐模板（全局）';
COMMENT ON COLUMN "package"."id" IS '主键';
COMMENT ON COLUMN "package"."name" IS '套餐名称';
COMMENT ON COLUMN "package"."code" IS '套餐编码';
COMMENT ON COLUMN "package"."price_cent" IS '价格（分）';
COMMENT ON COLUMN "package"."duration_days" IS '有效天数';
COMMENT ON COLUMN "package"."job_post_limit" IS '职位发布次数 0=不限';
COMMENT ON COLUMN "package"."job_refresh_limit" IS '职位刷新次数 0=不限';
COMMENT ON COLUMN "package"."resume_view_limit" IS '简历查看次数 0=不限';
COMMENT ON COLUMN "package"."description" IS '套餐说明';
COMMENT ON COLUMN "package"."status" IS '状态';
COMMENT ON COLUMN "package"."sort" IS '排序';
COMMENT ON COLUMN "package"."original_price_cent" IS '划线价（分）';
COMMENT ON COLUMN "package"."features" IS '功能点列表';
COMMENT ON COLUMN "package"."is_recommended" IS '是否推荐';
COMMENT ON COLUMN "package"."boost_count" IS '简历刷新/加权次数';
COMMENT ON COLUMN "package"."member_limit" IS '子账号上限';
COMMENT ON COLUMN "package"."created_at" IS '创建时间';
COMMENT ON COLUMN "package"."updated_at" IS '更新时间';

CREATE SEQUENCE "seq_region" START WITH 1 INCREMENT BY 1;
CREATE TABLE "region"(
"id" bigint DEFAULT "seq_region".NEXTVAL NOT NULL ,
"code" varchar(12 CHAR) NOT NULL ,
"name" varchar(64 CHAR) NOT NULL ,
"level" smallint NOT NULL DEFAULT 1 ,
"parent_code" varchar(12 CHAR) NOT NULL DEFAULT '' ,
"province_code" varchar(12 CHAR) NOT NULL DEFAULT '' ,
"city_code" varchar(12 CHAR) NOT NULL DEFAULT '' ,
"sort" int NOT NULL DEFAULT 0 ,
"status" varchar(20 CHAR) NOT NULL DEFAULT 'enabled' ,
"created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
"updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
PRIMARY KEY ("id")
);
COMMENT ON TABLE "region" IS '行政区划（全局）';
COMMENT ON COLUMN "region"."id" IS '主键';
COMMENT ON COLUMN "region"."code" IS '6 位行政区划代码（GB/T 2260）';
COMMENT ON COLUMN "region"."name" IS '名称';
COMMENT ON COLUMN "region"."level" IS '1省 2市 3区县';
COMMENT ON COLUMN "region"."parent_code" IS '上级区划代码，省级为空串';
COMMENT ON COLUMN "region"."province_code" IS '所属省代码';
COMMENT ON COLUMN "region"."city_code" IS '所属市代码（省级存自身）';
COMMENT ON COLUMN "region"."sort" IS '同级排序';
COMMENT ON COLUMN "region"."status" IS 'enabled/disabled';
COMMENT ON COLUMN "region"."created_at" IS '创建时间';
COMMENT ON COLUMN "region"."updated_at" IS '更新时间';

-- indexes

CREATE UNIQUE INDEX "admin_menu_uk_permission_code" ON "admin_menu" ("permission_code");

CREATE INDEX "admin_menu_idx_parent_id_sort" ON "admin_menu" ("parent_id", "sort");

CREATE INDEX "admin_menu_idx_status" ON "admin_menu" ("status");

CREATE INDEX "admin_menu_idx_status_created_at" ON "admin_menu" ("status", "created_at");

CREATE INDEX "admin_menu_idx_created_at" ON "admin_menu" ("created_at");

CREATE INDEX "industry_idx_parent_id_sort" ON "industry" ("parent_id", "sort");

CREATE INDEX "industry_idx_status" ON "industry" ("status");

CREATE INDEX "industry_idx_status_created_at" ON "industry" ("status", "created_at");

CREATE INDEX "industry_idx_created_at" ON "industry" ("created_at");

CREATE INDEX "job_category_idx_parent_id_sort" ON "job_category" ("parent_id", "sort");

CREATE INDEX "job_category_idx_status" ON "job_category" ("status");

CREATE INDEX "job_category_idx_status_created_at" ON "job_category" ("status", "created_at");

CREATE INDEX "job_category_idx_created_at" ON "job_category" ("created_at");

CREATE UNIQUE INDEX "package_uk_code" ON "package" ("code");

CREATE INDEX "package_idx_status_sort" ON "package" ("status", "sort");

CREATE INDEX "package_idx_status_created_at" ON "package" ("status", "created_at");

CREATE INDEX "package_idx_created_at" ON "package" ("created_at");

CREATE UNIQUE INDEX "region_uk_code" ON "region" ("code");

CREATE INDEX "region_idx_level_parent_code" ON "region" ("level", "parent_code");

CREATE INDEX "region_idx_province_code" ON "region" ("province_code");

CREATE INDEX "region_idx_city_code" ON "region" ("city_code");
