-- 全局表：菜单模板、行业、职位分类、套餐、行政区划
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

CREATE TABLE "admin_menu" (
  "id" bigserial NOT NULL ,
  "parent_id" bigint NOT NULL DEFAULT 0 ,
  "title" varchar(100) NOT NULL ,
  "route_name" varchar(100) NOT NULL DEFAULT '' ,
  "route_path" varchar(255) NOT NULL DEFAULT '' ,
  "permission_code" varchar(100) NOT NULL DEFAULT '' ,
  "icon" varchar(100) NOT NULL DEFAULT '' ,
  "actions_json" jsonb DEFAULT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "admin_menu" IS '后台菜单模板（全局）';

CREATE TABLE "industry" (
  "id" bigserial NOT NULL ,
  "parent_id" bigint NOT NULL DEFAULT 0 ,
  "name" varchar(100) NOT NULL ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "industry" IS '行业字典（全局）';

CREATE TABLE "job_category" (
  "id" bigserial NOT NULL ,
  "parent_id" bigint NOT NULL DEFAULT 0 ,
  "name" varchar(100) NOT NULL ,
  "icon" varchar(500) NOT NULL DEFAULT '' ,
  "sort" int NOT NULL DEFAULT 0 ,
  "status" varchar(20) NOT NULL DEFAULT 'enabled' ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "job_category" IS '职位分类（全局）';

CREATE TABLE "package" (
  "id" bigserial NOT NULL ,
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
  "features" jsonb DEFAULT NULL ,
  "is_recommended" smallint NOT NULL DEFAULT 0 ,
  "boost_count" int NOT NULL DEFAULT 0 ,
  "member_limit" int NOT NULL DEFAULT 0 ,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP  ,
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "package" IS '套餐模板（全局）';

CREATE TABLE "region" (
  "id" bigserial NOT NULL ,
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
  PRIMARY KEY ("id")
);
COMMENT ON TABLE "region" IS '行政区划（全局）';

-- 索引（PG 不支持表内 KEY，统一拆为独立 CREATE INDEX）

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
