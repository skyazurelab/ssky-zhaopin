-- 全局表：菜单模板、行业、职位分类、套餐、行政区划
-- 由 tools/db/gen_schema.py 生成，不要手改。
-- MySQL 8.0 / utf8mb4；不建外键。

SET NAMES utf8mb4;

CREATE TABLE `admin_menu` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `parent_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '上级菜单ID',
  `title` varchar(100) NOT NULL COMMENT '菜单名称',
  `route_name` varchar(100) NOT NULL DEFAULT '' COMMENT '前端路由名称',
  `route_path` varchar(255) NOT NULL DEFAULT '' COMMENT '前端路由路径',
  `permission_code` varchar(100) NOT NULL DEFAULT '' COMMENT '权限标识前缀',
  `icon` varchar(100) NOT NULL DEFAULT '' COMMENT '图标',
  `actions_json` json DEFAULT NULL COMMENT '权限动作JSON',
  `sort` int NOT NULL DEFAULT 0 COMMENT '排序',
  `status` varchar(20) NOT NULL DEFAULT 'enabled' COMMENT '状态',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_permission_code` (`permission_code`),
  KEY `idx_parent_id_sort` (`parent_id`, `sort`),
  KEY `idx_status` (`status`),
  KEY `idx_status_created_at` (`status`, `created_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台菜单模板（全局）';

CREATE TABLE `industry` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `parent_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '父级ID',
  `name` varchar(100) NOT NULL COMMENT '行业名称',
  `sort` int NOT NULL DEFAULT 0 COMMENT '排序',
  `status` varchar(20) NOT NULL DEFAULT 'enabled' COMMENT '状态',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_parent_id_sort` (`parent_id`, `sort`),
  KEY `idx_status` (`status`),
  KEY `idx_status_created_at` (`status`, `created_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='行业字典（全局）';

CREATE TABLE `job_category` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `parent_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '父级ID',
  `name` varchar(100) NOT NULL COMMENT '分类名称',
  `icon` varchar(500) NOT NULL DEFAULT '' COMMENT '图标',
  `sort` int NOT NULL DEFAULT 0 COMMENT '排序',
  `status` varchar(20) NOT NULL DEFAULT 'enabled' COMMENT '状态',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_parent_id_sort` (`parent_id`, `sort`),
  KEY `idx_status` (`status`),
  KEY `idx_status_created_at` (`status`, `created_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='职位分类（全局）';

CREATE TABLE `package` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `name` varchar(100) NOT NULL COMMENT '套餐名称',
  `code` varchar(50) NOT NULL COMMENT '套餐编码',
  `price_cent` bigint NOT NULL DEFAULT 0 COMMENT '价格（分）',
  `duration_days` int NOT NULL DEFAULT 30 COMMENT '有效天数',
  `job_post_limit` int NOT NULL DEFAULT 0 COMMENT '职位发布次数 0=不限',
  `job_refresh_limit` int NOT NULL DEFAULT 0 COMMENT '职位刷新次数 0=不限',
  `resume_view_limit` int NOT NULL DEFAULT 0 COMMENT '简历查看次数 0=不限',
  `description` text NULL COMMENT '套餐说明',
  `status` varchar(20) NOT NULL DEFAULT 'enabled' COMMENT '状态',
  `sort` int NOT NULL DEFAULT 0 COMMENT '排序',
  `original_price_cent` bigint NOT NULL DEFAULT 0 COMMENT '划线价（分）',
  `features` json DEFAULT NULL COMMENT '功能点列表',
  `is_recommended` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否推荐',
  `boost_count` int NOT NULL DEFAULT 0 COMMENT '简历刷新/加权次数',
  `member_limit` int NOT NULL DEFAULT 0 COMMENT '子账号上限',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_status_sort` (`status`, `sort`),
  KEY `idx_status_created_at` (`status`, `created_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='套餐模板（全局）';

CREATE TABLE `region` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `code` varchar(12) NOT NULL COMMENT '6 位行政区划代码（GB/T 2260）',
  `name` varchar(64) NOT NULL COMMENT '名称',
  `level` tinyint NOT NULL DEFAULT 1 COMMENT '1省 2市 3区县',
  `parent_code` varchar(12) NOT NULL DEFAULT '' COMMENT '上级区划代码，省级为空串',
  `province_code` varchar(12) NOT NULL DEFAULT '' COMMENT '所属省代码',
  `city_code` varchar(12) NOT NULL DEFAULT '' COMMENT '所属市代码（省级存自身）',
  `sort` int NOT NULL DEFAULT 0 COMMENT '同级排序',
  `status` varchar(20) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_level_parent_code` (`level`, `parent_code`),
  KEY `idx_province_code` (`province_code`),
  KEY `idx_city_code` (`city_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='行政区划（全局）';
