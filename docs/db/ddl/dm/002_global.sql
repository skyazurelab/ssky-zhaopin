-- 全局表：菜单模板、行业、职位分类、套餐、行政区划
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

SET NAMES utf8mb4

CREATE TABLE "admin_menu" (
  "id" bigint NOT NULL  ,
  "parent_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(100) NOT NULL ,
  "route_name" varchar(100) NOT NULL DEFAULT '' ,
  "route_path" varchar(255) NOT NULL DEFAULT '' ,
  "permission_code" varchar(100) NOT NULL DEFAULT '' ,
  "icon" varchar(100) NOT NULL DEFAULT '' ,
  "actions_json" clob DEFAULT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_permission_code" ("permission_code"),
  KEY "idx_parent_id_sort" ("parent_id", "sort"),
  KEY "idx_status" ("status"),
  KEY "idx_status_created_at" ("status", "created_at"),
  KEY "idx_created_at" ("created_at")
)    COMMENT='后台菜单模板（全局）'

CREATE TABLE "industry" (
  "id" bigint NOT NULL  ,
  "parent_id" bigint NOT NULL DEFAULT 0 ,
  "name" varchar(100) NOT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  KEY "idx_parent_id_sort" ("parent_id", "sort"),
  KEY "idx_status" ("status"),
  KEY "idx_status_created_at" ("status", "created_at"),
  KEY "idx_created_at" ("created_at")
)    COMMENT='行业字典（全局）'

CREATE TABLE "job_category" (
  "id" bigint NOT NULL  ,
  "parent_id" bigint NOT NULL DEFAULT 0 ,
  "name" varchar(100) NOT NULL ,
  "icon" varchar(500) NOT NULL DEFAULT '' ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  KEY "idx_parent_id_sort" ("parent_id", "sort"),
  KEY "idx_status" ("status"),
  KEY "idx_status_created_at" ("status", "created_at"),
  KEY "idx_created_at" ("created_at")
)    COMMENT='职位分类（全局）'

CREATE TABLE "package" (
  "id" bigint NOT NULL  ,
  "name" varchar(100) NOT NULL ,
  "code" varchar(50) NOT NULL ,
  "price_cent" bigint NOT NULL DEFAULT 0 ,
  "duration_days" int NOT NULL DEFAULT 30 ,
  "job_post_limit" int NOT NULL DEFAULT 0 ,
  "job_refresh_limit" int NOT NULL DEFAULT 0 ,
  "resume_view_limit" int NOT NULL DEFAULT 0 ,
  "description" text NULL ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "sort" int NOT NULL DEFAULT 0 ,
  "original_price_cent" bigint NOT NULL DEFAULT 0 ,
  "features" clob DEFAULT NULL ,
  "is_recommended" smallint NOT NULL DEFAULT 0 ,
  "boost_count" int NOT NULL DEFAULT 0 ,
  "member_limit" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_code" ("code"),
  KEY "idx_status_sort" ("status", "sort"),
  KEY "idx_status_created_at" ("status", "created_at"),
  KEY "idx_created_at" ("created_at")
)    COMMENT='套餐模板（全局）'

CREATE TABLE "region" (
  "id" bigint NOT NULL  ,
  "code" varchar(12) NOT NULL ,
  "name" varchar(64) NOT NULL ,
  "level" smallint NOT NULL DEFAULT 1 ,
  "parent_code" varchar(12) NOT NULL DEFAULT '' ,
  "province_code" varchar(12) NOT NULL DEFAULT '' ,
  "city_code" varchar(12) NOT NULL DEFAULT '' ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id"),
  UNIQUE KEY "uk_code" ("code"),
  KEY "idx_level_parent_code" ("level", "parent_code"),
  KEY "idx_province_code" ("province_code"),
  KEY "idx_city_code" ("city_code")
)    COMMENT='行政区划（全局）'
