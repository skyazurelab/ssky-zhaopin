# 数据库 Schema

> 由 `tools/db/gen_schema_from_ddl.py` 从 `docs/db/ddl/*.sql` 生成，**不要手改**。改完重跑：`python tools/db/gen_schema_from_ddl.py`。
> 可执行 DDL 见 `docs/db/ddl/`，旧表映射见 `docs/db/legacy-mapping.md`。
> 生成器按文件名顺序合并 `CREATE TABLE` 与 `ALTER TABLE` 增量；DDL 共 68 条 CREATE TABLE，文档按表名去重。

共 **68** 张表：平台 **9**、全局 **5**、租户 **54**；合并增量后 **980** 列 / **312** 键。

## 约定

| 项 | 约定 |
| --- | --- |
| 引擎/字符集 | `InnoDB` + `utf8mb4` + `utf8mb4_0900_ai_ci`（MySQL 8.0） |
| 主键 | `id bigint unsigned AUTO_INCREMENT`；平台审计表用 `char(26)` ULID |
| 租户列 | 所有租户表第二列固定 `tenant_id bigint unsigned NOT NULL DEFAULT 0` |
| 唯一键 | 一律以 `tenant_id` 打头，如 `UNIQUE(tenant_id, mobile)`；全局表除外 |
| 索引 | 列表查询走 `(tenant_id, status, created_at)`；每张租户表都建 `(tenant_id, created_at)` |
| 金额 | 一律 `bigint` 存分，列名以 `_cent` 结尾，禁止浮点与 decimal；仅比例类（如 `commission_rate`、经纬度）允许 `decimal` |
| 枚举 | 状态与类型用 `varchar(20)`，取值与 OpenAPI 契约一致，不用 `tinyint` 编码 |
| 布尔 | `tinyint(1)`；优先 `is_`/`has_`/`can_` 前缀，契约已定名的（如 `enabled`）保持契约名 |
| 时间 | `datetime`，应用侧统一按 `Asia/Shanghai` 写入，不存 epoch |
| 外键 | **不建数据库外键**，关联关系由应用层与索引保证 |
| 软删 | `tenant` 注销、`job` 删除用 `deleted_at`（job 保留 90 天后物理清理）；其余业务表硬删 + 审计日志 |

## 与契约的命名差异

列名已尽量与 OpenAPI 契约对齐（见 `docs/db/legacy-mapping.md` 的列级变化）。以下差异是故意的：

| 情形 | 例子 | 如何处理 |
| --- | --- | --- |
| 聚合 DTO | `Order`、`ApplicationSummary`、`Tenant`、`HomeFeed` | 多表 join 或子查询组装，不要求一对一建列 |
| 统计字段 | `tenant.user_count`、`company.job_count`、`is_unread` | SQL 聚合计算，不落库 |
| 嵌套对象 | `city`、`salary`、`company`、`expect` | 由常规列组装成嵌套结构 |
| 契约定名布尔 | `enabled`、`recommended` | 列名保持 `enabled` / `is_recommended`，DTO 层映射一次 |

## 平台表（9）

平台库区域，不含 `tenant_id` 语义之外的业务数据；`platform_impersonation_log` 只授 `INSERT`。

### tenant

租户主表　来源：`001_platform.sql`、`006_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 租户 ID，默认租户固定为 1 |
| `code` | varchar(32) | 非空 | 租户码 ^[a-z][a-z0-9-]{2,31}$ |
| `name` | varchar(100) | 非空 | 租户全称 |
| `short_name` | varchar(50) | 非空 默认 '' | 简称，短信与页面标题用 |
| `status` | varchar(16) | 非空 默认 'provisioning' | provisioning/active/grace/frozen/disabled/archived |
| `package_id` | int | 非空 默认 0 | 当前套餐模板 |
| `contact_name` | varchar(50) | 非空 默认 '' | 商务联系人 |
| `contact_mobile` | varchar(20) | 非空 默认 '' | 商务联系电话 |
| `contact_email` | varchar(100) | 非空 默认 '' | 商务邮箱 |
| `timezone` | varchar(32) | 非空 默认 'Asia/Shanghai' | 时区 |
| `locale` | varchar(16) | 非空 默认 'zh-CN' | 语言 |
| `logo_url` | varchar(500) | 非空 默认 '' | 品牌 Logo |
| `theme_color` | varchar(16) | 非空 默认 '#1677ff' | 主题色 |
| `primary_domain` | varchar(128) | 非空 默认 '' | 冗余主域名 |
| `trial_ends_at` | datetime DEFAULT NULL | 可空 | 试用结束 |
| `expires_at` | datetime DEFAULT NULL | 可空 | 到期时间 |
| `grace_until` | datetime DEFAULT NULL | 可空 | 宽限截止 |
| `deleted_at` | datetime DEFAULT NULL | 可空 | 软删时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `remark` | varchar(255) | 非空 默认 '' | 平台备注 |
| `disabled_reason` | varchar(255) | 非空 默认 '' | 平台停用原因 |

唯一键：`(code)`
索引：`(status)`；`(expires_at)`

### tenant_domain

租户域名　来源：`001_platform.sql`、`006_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 | 租户 ID |
| `host` | varchar(128) | 非空 | 域名，统一小写去端口 |
| `type` | varchar(16) | 非空 默认 'sub' | primary/sub/custom |
| `is_primary` | tinyint(1) | 非空 默认 0 | 每租户仅一条 |
| `verify_token` | varchar(64) | 非空 默认 '' | 自定义域名 TXT 校验值 |
| `verified_at` | datetime DEFAULT NULL | 可空 | 校验通过时间 |
| `ssl_status` | varchar(16) | 非空 默认 'pending' | pending/issued/failed |
| `status` | varchar(16) | 非空 默认 'pending' | pending/verified/failed |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `last_error` | varchar(255) | 非空 默认 '' | 最近一次校验失败原因 |
| `last_checked_at` | datetime DEFAULT NULL | 可空 | 最近一次校验时间 |

唯一键：`(host)`
索引：`(tenant_id, is_primary)`

### tenant_config

租户配置（键值）　来源：`001_platform.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 | 租户 ID |
| `config_key` | varchar(64) | 非空 | 配置键 |
| `value_json` | json DEFAULT NULL | 可空 | 结构化配置值 |
| `is_secret` | tinyint(1) | 非空 默认 0 | 密钥类只存密文，接口不回显 |
| `version` | int | 非空 默认 1 | 乐观锁版本 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, config_key)`

### tenant_quota

租户资源配额　来源：`001_platform.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 | 租户 ID |
| `resource` | varchar(32) | 非空 | job_active/resume_view/storage_mb/admin_seat/sms_daily/api_qps/export_rows |
| `limit_value` | bigint | 非空 默认 0 | 上限，0 表示不限 |
| `used_value` | bigint | 非空 默认 0 | 已用 |
| `period` | varchar(16) | 非空 默认 'total' | none/day/month/total |
| `reset_at` | datetime DEFAULT NULL | 可空 | 下次重置时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, resource)`
索引：`(reset_at)`

### tenant_subscription

租户订阅周期　来源：`001_platform.sql`、`006_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 | 租户 ID |
| `package_id` | int | 非空 默认 0 | 套餐模板 |
| `status` | varchar(16) | 非空 默认 'trial' | trial/active/grace/frozen/expired |
| `start_at` | datetime | 非空 默认 当前时间 | 开始 |
| `end_at` | datetime DEFAULT NULL | 可空 | 结束 |
| `grace_until` | datetime DEFAULT NULL | 可空 | 宽限截止 |
| `auto_renew` | tinyint(1) | 非空 默认 0 | 自动续费 |
| `source_order_id` | varchar(32) | 非空 默认 '' | 来源支付订单 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `source` | varchar(16) | 非空 默认 'system' | purchase/grant/system |
| `duration_days` | int | 非空 默认 0 | 周期天数快照 |
| `amount_cent` | bigint | 非空 默认 0 | 金额快照（分） |
| `remark` | varchar(255) | 非空 默认 '' | 平台备注 |

索引：`(tenant_id, status)`；`(end_at)`

### tenant_wechat

租户微信配置　来源：`001_platform.sql`、`006_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 | 租户 ID |
| `channel` | varchar(16) | 非空 | mp/mini |
| `appid` | varchar(64) | 非空 | 应用 appid，全局唯一 |
| `appsecret_enc` | varchar(255) | 非空 默认 '' | appsecret 密文 |
| `token` | varchar(64) | 非空 默认 '' | 服务器校验 token |
| `aes_key_enc` | varchar(255) | 非空 默认 '' | 消息加解密 key 密文 |
| `mch_id` | varchar(64) | 非空 默认 '' | 商户号 |
| `mch_key_enc` | varchar(255) | 非空 默认 '' | 商户密钥密文 |
| `cert_path` | varchar(255) | 非空 默认 '' | 证书路径 |
| `template_ids_json` | json DEFAULT NULL | 可空 | 模板消息 ID 映射 |
| `status` | varchar(16) | 非空 默认 'pending' | pending/active/disabled |
| `open_platform_appid` | varchar(64) | 非空 默认 '' | 所属开放平台主体 |
| `unionid_ready` | tinyint(1) | 非空 默认 0 | 公众号与小程序是否同一开放平台 |
| `key_version` | int | 非空 默认 1 | 密文密钥版本 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `verified_at` | datetime DEFAULT NULL | 可空 | 最近一次校验通过时间 |
| `last_error` | varchar(255) | 非空 默认 '' | 最近一次校验失败原因 |

唯一键：`(appid)`；`(tenant_id, channel)`
索引：`(status)`

### tenant_operation_log

租户侧操作审计（含平台代操作标记）　来源：`001_platform.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 | 租户 ID |
| `actor_type` | varchar(16) | 非空 默认 'tenant_admin' | tenant_admin/platform |
| `actor_id` | bigint unsigned | 非空 默认 0 | 真实操作者 ID |
| `actor_name` | varchar(64) | 非空 默认 '' | 操作者名（冗余） |
| `impersonation_id` | char(26) | 非空 默认 '' | 平台进入时关联 ticket 日志 id |
| `module` | varchar(32) | 非空 默认 '' | 模块 |
| `action` | varchar(64) | 非空 默认 '' | 操作 |
| `target_type` | varchar(32) | 非空 默认 '' | 对象类型 |
| `target_id` | bigint unsigned | 非空 默认 0 | 对象 ID |
| `detail_json` | json DEFAULT NULL | 可空 | 变更前后摘要 |
| `ip` | varchar(45) | 非空 默认 '' | 来源 IP |
| `result` | varchar(16) | 非空 默认 'success' | success/failed |
| `created_at` | datetime | 非空 默认 当前时间 | 时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, created_at)`；`(tenant_id, actor_type, created_at)`；`(impersonation_id)`

### platform_impersonation_log

平台代操作审计（append-only）　来源：`001_platform.sql`、`006_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | char(26) | 非空 | ULID |
| `tenant_id` | bigint unsigned | 非空 | 目标租户 |
| `tenant_name` | varchar(100) | 非空 默认 '' | 目标租户名（冗余） |
| `platform_admin_id` | bigint unsigned | 非空 | 平台操作者 |
| `platform_admin_name` | varchar(64) | 非空 默认 '' | 平台操作者名（冗余） |
| `ticket_id` | varchar(64) | 非空 | 票据编号，与 token imp 对应 |
| `scope` | varchar(16) | 非空 默认 'readonly' | readonly/full |
| `reason` | varchar(255) | 非空 | 进入原因 |
| `started_at` | datetime | 非空 默认 当前时间 | 开始 |
| `ended_at` | datetime DEFAULT NULL | 可空 | 结束 |
| `duration_sec` | int | 非空 默认 0 | 时长（秒） |
| `ip` | varchar(45) | 非空 默认 '' | 来源 IP |
| `user_agent` | varchar(255) | 非空 默认 '' | UA |
| `modules` | json DEFAULT NULL | 可空 | 访问过的模块摘要 |
| `write_actions` | json DEFAULT NULL | 可空 | 写操作计数与首条摘要 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `target` | varchar(16) | 非空 默认 'admin' | admin/company |
| `status` | varchar(16) | 非空 默认 'issued' | issued/used/revoked/expired |
| `expires_at` | datetime DEFAULT NULL | 可空 | 票据过期时间 |

唯一键：`(ticket_id)`
索引：`(tenant_id, started_at)`；`(platform_admin_id, started_at)`；`(status, created_at)`

### platform_audit_log

平台审计日志（append-only）　来源：`006_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `operator_id` | bigint unsigned | 非空 默认 0 | 平台操作者 ID |
| `operator_name` | varchar(64) | 非空 默认 '' | 操作者名（冗余） |
| `action` | varchar(64) | 非空 默认 '' | 动作，如 tenant.disable |
| `target_type` | varchar(32) | 非空 默认 '' | 对象类型 |
| `target_id` | varchar(64) | 非空 默认 '' | 对象 ID |
| `detail_json` | json DEFAULT NULL | 可空 | 变更前后差异，敏感字段已脱敏 |
| `ip` | varchar(45) | 非空 默认 '' | 来源 IP |
| `user_agent` | varchar(255) | 非空 默认 '' | UA |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(action, created_at)`；`(target_type, target_id)`；`(operator_id, created_at)`；`(created_at)`

## 全局表（5）

跨租户共享的字典与模板，不加 `tenant_id`。

### admin_menu

后台菜单模板（全局）　来源：`002_global.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `parent_id` | bigint unsigned | 非空 默认 0 | 上级菜单ID |
| `title` | varchar(100) | 非空 | 菜单名称 |
| `route_name` | varchar(100) | 非空 默认 '' | 前端路由名称 |
| `route_path` | varchar(255) | 非空 默认 '' | 前端路由路径 |
| `permission_code` | varchar(100) | 非空 默认 '' | 权限标识前缀 |
| `icon` | varchar(100) | 非空 默认 '' | 图标 |
| `actions_json` | json DEFAULT NULL | 可空 | 权限动作JSON |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | 状态 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(permission_code)`
索引：`(parent_id, sort)`；`(status)`；`(status, created_at)`；`(created_at)`

### industry

行业字典（全局）　来源：`002_global.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `parent_id` | bigint unsigned | 非空 默认 0 | 父级ID |
| `name` | varchar(100) | 非空 | 行业名称 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | 状态 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(parent_id, sort)`；`(status)`；`(status, created_at)`；`(created_at)`

### job_category

职位分类（全局）　来源：`002_global.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `parent_id` | bigint unsigned | 非空 默认 0 | 父级ID |
| `name` | varchar(100) | 非空 | 分类名称 |
| `icon` | varchar(500) | 非空 默认 '' | 图标 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | 状态 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(parent_id, sort)`；`(status)`；`(status, created_at)`；`(created_at)`

### package

套餐模板（全局）　来源：`002_global.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `name` | varchar(100) | 非空 | 套餐名称 |
| `code` | varchar(50) | 非空 | 套餐编码 |
| `price_cent` | bigint | 非空 默认 0 | 价格（分） |
| `duration_days` | int | 非空 默认 30 | 有效天数 |
| `job_post_limit` | int | 非空 默认 0 | 职位发布次数 0=不限 |
| `job_refresh_limit` | int | 非空 默认 0 | 职位刷新次数 0=不限 |
| `resume_view_limit` | int | 非空 默认 0 | 简历查看次数 0=不限 |
| `description` | text | 可空 | 套餐说明 |
| `status` | varchar(20) | 非空 默认 'enabled' | 状态 |
| `sort` | int | 非空 默认 0 | 排序 |
| `original_price_cent` | bigint | 非空 默认 0 | 划线价（分） |
| `features` | json DEFAULT NULL | 可空 | 功能点列表 |
| `is_recommended` | tinyint(1) | 非空 默认 0 | 是否推荐 |
| `boost_count` | int | 非空 默认 0 | 简历刷新/加权次数 |
| `member_limit` | int | 非空 默认 0 | 子账号上限 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(code)`
索引：`(status, sort)`；`(status, created_at)`；`(created_at)`

### region

行政区划（全局）　来源：`002_global.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `code` | varchar(12) | 非空 | 6 位行政区划代码（GB/T 2260） |
| `name` | varchar(64) | 非空 | 名称 |
| `level` | tinyint | 非空 默认 1 | 1省 2市 3区县 |
| `parent_code` | varchar(12) | 非空 默认 '' | 上级区划代码，省级为空串 |
| `province_code` | varchar(12) | 非空 默认 '' | 所属省代码 |
| `city_code` | varchar(12) | 非空 默认 '' | 所属市代码（省级存自身） |
| `sort` | int | 非空 默认 0 | 同级排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | enabled/disabled |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(code)`
索引：`(level, parent_code)`；`(province_code)`；`(city_code)`

## 租户表（54）

### 基础表（003_tenant.sql）

#### user

C 端求职者账号　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `mobile` | varchar(20) | 非空 | 手机号 |
| `password_hash` | varchar(255) | 非空 默认 '' | 密码哈希 |
| `nickname` | varchar(100) | 非空 默认 '' | 昵称 |
| `avatar` | varchar(500) | 非空 默认 '' | 头像 |
| `gender` | varchar(20) | 非空 默认 'undisclosed' | 性别 |
| `wechat_openid` | varchar(100) | 非空 默认 '' | 微信openid |
| `wechat_unionid` | varchar(100) | 非空 默认 '' | 微信unionid |
| `status` | varchar(20) | 非空 默认 'active' | 账号状态 |
| `last_login_at` | datetime DEFAULT NULL | 可空 | 最后登录时间 |
| `email` | varchar(120) DEFAULT NULL | 可空 | 绑定邮箱 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, mobile)`
索引：`(tenant_id, wechat_openid)`；`(tenant_id, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### admin_user

租户后台管理员账号　来源：`003_tenant.sql`、`007_m16.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `username` | varchar(50) | 非空 | 登录账号 |
| `password_hash` | varchar(255) | 非空 | 密码哈希 |
| `name` | varchar(100) | 非空 默认 '' | 昵称 |
| `avatar` | varchar(500) | 非空 默认 '' | 头像 |
| `role_id` | bigint unsigned | 非空 默认 0 | 角色ID |
| `status` | varchar(20) | 非空 默认 'active' | 账号状态 |
| `last_login_at` | datetime DEFAULT NULL | 可空 | 最后登录时间 |
| `last_login_ip` | varchar(64) | 非空 默认 '' | 最后登录IP |
| `phone` | varchar(20) | 非空 默认 '' | 手机号 |
| `email` | varchar(100) | 非空 默认 '' | 邮箱 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `totp_secret` | varchar(64) | 非空 默认 '' | TOTP 密钥（Base32） |
| `totp_enabled` | tinyint(1) | 非空 默认 0 | 是否启用二次验证 |
| `totp_last_step` | bigint | 非空 默认 0 | 最近一次通过的 TOTP 时间步 |

唯一键：`(tenant_id, username)`
索引：`(tenant_id, role_id)`；`(tenant_id, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### admin_user_role

管理员-角色关联　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `admin_user_id` | bigint unsigned | 非空 | 管理员ID |
| `role_id` | bigint unsigned | 非空 | 角色ID |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, admin_user_id, role_id)`
索引：`(tenant_id, role_id)`

#### admin_role

租户后台角色与权限　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `name` | varchar(100) | 非空 | 角色名称 |
| `code` | varchar(50) | 非空 | 角色编码 |
| `description` | varchar(255) DEFAULT NULL | 可空 | 角色说明 |
| `is_system` | tinyint(1) | 非空 默认 0 | 是否系统内置角色 |
| `permission_json` | json DEFAULT NULL | 可空 | 权限JSON |
| `status` | varchar(20) | 非空 默认 'enabled' | 状态 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, code)`
索引：`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### admin_operation_log

租户后台操作审计　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `admin_id` | bigint unsigned | 非空 默认 0 | 操作管理员ID |
| `admin_name` | varchar(50) | 非空 默认 '' | 操作管理员账号 |
| `permission_code` | varchar(100) | 非空 默认 '' | 命中的权限码（资源.动作） |
| `method` | varchar(10) | 非空 默认 '' | HTTP 方法 |
| `path` | varchar(255) | 非空 默认 '' | 请求路径 |
| `target_id` | bigint unsigned | 非空 默认 0 | 请求里的 id 参数 |
| `summary` | varchar(500) | 非空 默认 '' | 参数摘要（敏感字段已脱敏） |
| `result` | varchar(20) | 非空 默认 'success' | success/failed |
| `http_code` | int | 非空 默认 0 | HTTP 状态码 |
| `ip` | varchar(64) | 非空 默认 '' | 来源IP |
| `duration_ms` | int | 非空 默认 0 | 耗时（毫秒） |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, created_at)`；`(tenant_id, admin_id)`；`(tenant_id, permission_code)`

#### company

企业主体　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `status` | varchar(20) | 非空 默认 'pending_review' | pending_review/active/rejected/disabled/closed |
| `owner_user_id` | bigint unsigned | 非空 默认 0 | 绑定用户ID |
| `name` | varchar(200) | 非空 | 企业名称 |
| `short_name` | varchar(100) | 非空 默认 '' | 企业简称 |
| `logo` | varchar(500) | 非空 默认 '' | 企业Logo |
| `industry_id` | bigint unsigned | 非空 默认 0 | 行业ID |
| `scale` | varchar(50) | 非空 默认 '' | 公司规模 |
| `financing_stage` | varchar(50) | 非空 默认 '' | 融资阶段 |
| `province_code` | varchar(20) | 非空 默认 '' | 省编码 |
| `city_code` | varchar(20) | 非空 默认 '' | 市编码 |
| `district_code` | varchar(20) | 非空 默认 '' | 区编码 |
| `address` | varchar(255) | 非空 默认 '' | 地址 |
| `longitude` | decimal(10,6) | 非空 默认 0 | 经度 |
| `latitude` | decimal(10,6) | 非空 默认 0 | 纬度 |
| `description` | text | 可空 | 企业介绍 |
| `benefit_tags` | json DEFAULT NULL | 可空 | 福利标签JSON |
| `admin_remark` | varchar(255) | 非空 默认 '' | 平台审核备注 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, owner_user_id)`；`(tenant_id, industry_id)`；`(tenant_id, city_code)`；`(tenant_id, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### company_user

企业子账号　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `username` | varchar(50) | 非空 | 登录账号 |
| `mobile` | varchar(20) | 非空 默认 '' | 手机号 |
| `password_hash` | varchar(255) | 非空 | 密码哈希 |
| `realname` | varchar(100) | 非空 默认 '' | 真实姓名 |
| `is_owner` | tinyint(1) | 非空 默认 1 | 是否主账号 0=否 1=是 |
| `status` | varchar(20) | 非空 默认 'active' | 账号状态 |
| `last_login_at` | datetime DEFAULT NULL | 可空 | 最后登录时间 |
| `token_version` | int unsigned | 非空 默认 0 | 登录态版本：改密/重置/停用时 +1，使旧 Token 失效 |
| `last_password_change_at` | datetime DEFAULT NULL | 可空 | 最近一次修改密码时间 |
| `settings` | json DEFAULT NULL | 可空 | 个人偏好设置（通知等） |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, username)`；`(tenant_id, mobile)`
索引：`(tenant_id, company_id)`；`(tenant_id, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### company_auth

企业资质认证　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `license_no` | varchar(100) | 非空 默认 '' | 营业执照号 |
| `license_image` | varchar(500) | 非空 默认 '' | 营业执照图片 |
| `legal_person` | varchar(100) | 非空 默认 '' | 法人姓名 |
| `company_type` | varchar(32) | 非空 默认 '' | 企业类型 |
| `registered_capital_cent` | bigint | 非空 默认 0 | 注册资本（分） |
| `established_on` | date DEFAULT NULL | 可空 | 成立日期 |
| `contact_name` | varchar(100) | 非空 默认 '' | 联系人 |
| `contact_mobile` | varchar(20) | 非空 默认 '' | 联系电话 |
| `status` | varchar(20) | 非空 默认 'pending_review' | pending_review/approved/rejected |
| `audit_remark` | varchar(255) | 非空 默认 '' | 审核备注 |
| `audited_by` | bigint unsigned | 非空 默认 0 | 审核管理员ID |
| `audited_at` | datetime DEFAULT NULL | 可空 | 审核时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, company_id)`
索引：`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### company_image

企业相册　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `url` | varchar(500) | 非空 | 图片地址 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | 状态 |
| `file_id` | bigint unsigned | 非空 默认 0 | 文件 ID |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, company_id, sort)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### job

职位　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `status` | varchar(20) | 非空 默认 'draft' | draft/pending_review/published/rejected/offline/closed/expired |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `publisher_company_user_id` | bigint unsigned | 非空 默认 0 | 发布人企业账号ID |
| `title` | varchar(200) | 非空 | 职位名称 |
| `category_id` | bigint unsigned | 非空 默认 0 | 职位分类ID |
| `employment_type` | varchar(20) | 非空 默认 'full_time' | full_time/part_time/internship |
| `experience_level` | varchar(20) | 非空 默认 'none' | 经验档位 |
| `education_level` | varchar(20) | 非空 默认 'none' | 学历档位 |
| `salary_min_cent` | bigint | 非空 默认 0 | 最低薪资（分） |
| `salary_max_cent` | bigint | 非空 默认 0 | 最高薪资（分） |
| `salary_months` | tinyint | 非空 默认 12 | 薪资月数 |
| `headcount` | int | 非空 默认 1 | 招聘人数 |
| `city_code` | varchar(20) | 非空 默认 '' | 城市编码 |
| `district_code` | varchar(20) | 非空 默认 '' | 区域编码 |
| `address` | varchar(255) | 非空 默认 '' | 详细地址 |
| `longitude` | decimal(10,6) | 非空 默认 0 | 经度 |
| `latitude` | decimal(10,6) | 非空 默认 0 | 纬度 |
| `description` | text | 可空 | 职位描述 |
| `requirement` | text | 可空 | 任职要求 |
| `benefit_tags` | json DEFAULT NULL | 可空 | 福利标签JSON |
| `is_top` | tinyint(1) | 非空 默认 0 | 是否置顶 |
| `refreshed_at` | datetime DEFAULT NULL | 可空 | 刷新时间 |
| `view_count` | int | 非空 默认 0 | 浏览量 |
| `apply_count` | int | 非空 默认 0 | 投递量 |
| `topped_until` | datetime DEFAULT NULL | 可空 | 置顶到期时间 |
| `deleted_at` | datetime DEFAULT NULL | 可空 | 软删时间，90 天后物理清理 |
| `published_at` | datetime DEFAULT NULL | 可空 | 首次发布（审核通过）时间 |
| `expires_at` | datetime DEFAULT NULL | 可空 | 到期时间，定时任务推进 expired |
| `offline_reason` | varchar(255) | 非空 默认 '' | 下线原因 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, company_id)`；`(tenant_id, category_id)`；`(tenant_id, city_code)`；`(tenant_id, refreshed_at)`；`(tenant_id, is_top)`；`(tenant_id, status, created_at)`；`(tenant_id, deleted_at)`；`(tenant_id, created_at)`

#### job_audit_log

职位审核记录　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `job_id` | bigint unsigned | 非空 | 职位ID |
| `status` | varchar(20) | 非空 默认 'rejected' | approved/rejected |
| `remark` | varchar(255) | 非空 默认 '' | 审核备注 |
| `operator_admin_id` | bigint unsigned | 非空 默认 0 | 审核管理员ID |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, job_id)`；`(tenant_id, operator_admin_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### resume

简历主体　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `user_id` | bigint unsigned | 非空 | 用户ID |
| `title` | varchar(200) | 非空 默认 '' | 简历名称 |
| `name` | varchar(100) | 非空 默认 '' | 真实姓名 |
| `gender` | varchar(20) | 非空 默认 'undisclosed' | 性别 |
| `birth_date` | date DEFAULT NULL | 可空 | 出生日期 |
| `mobile` | varchar(20) | 非空 默认 '' | 手机号 |
| `email` | varchar(100) | 非空 默认 '' | 邮箱 |
| `education_level` | varchar(20) | 非空 默认 'none' | 最高学历 |
| `work_years` | tinyint | 非空 默认 0 | 工作年限 |
| `current_city_code` | varchar(20) | 非空 默认 '' | 当前城市编码 |
| `job_status` | varchar(20) | 非空 默认 'looking' | looking/open/not_looking |
| `self_intro` | text | 可空 | 自我介绍 |
| `expect_city_code` | varchar(20) | 非空 默认 '' | 期望城市编码 |
| `expect_category_id` | bigint unsigned | 非空 默认 0 | 期望职位分类ID |
| `expect_salary_min_cent` | bigint | 非空 默认 0 | 期望最低薪资（分） |
| `expect_salary_max_cent` | bigint | 非空 默认 0 | 期望最高薪资（分） |
| `is_default` | tinyint(1) | 非空 默认 0 | 是否默认简历 |
| `status` | varchar(20) | 非空 默认 'active' | active/blocked |
| `is_public` | tinyint(1) | 非空 默认 1 | 1=允许企业搜索 0=不公开 |
| `top_expire_at` | datetime | 可空 | 置顶到期时间（NULL 表示从未置顶） |
| `top_updated_at` | datetime | 可空 | 最近一次置顶购买时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, user_id)`；`(tenant_id, expect_category_id)`；`(tenant_id, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### resume_education

教育经历　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `resume_id` | bigint unsigned | 非空 | 简历ID |
| `school` | varchar(200) | 非空 默认 '' | 学校名称 |
| `major` | varchar(200) | 非空 默认 '' | 专业 |
| `degree` | varchar(20) | 非空 默认 'none' | 学历 |
| `start_on` | date DEFAULT NULL | 可空 | 开始日期 |
| `end_on` | date DEFAULT NULL | 可空 | 结束日期 |
| `experience` | text | 可空 | 教育经历描述 |
| `is_full_time` | tinyint(1) | 非空 默认 1 | 是否全日制 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, resume_id)`；`(tenant_id, created_at)`

#### resume_work

工作经历　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `resume_id` | bigint unsigned | 非空 | 简历ID |
| `company_name` | varchar(200) | 非空 默认 '' | 公司名称 |
| `position` | varchar(200) | 非空 默认 '' | 职位名称 |
| `start_on` | date DEFAULT NULL | 可空 | 开始日期 |
| `end_on` | date DEFAULT NULL | 可空 | 结束日期 |
| `description` | text | 可空 | 工作描述 |
| `is_current` | tinyint(1) | 非空 默认 0 | 是否在职 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, resume_id)`；`(tenant_id, created_at)`

#### resume_project

项目经历　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `resume_id` | bigint unsigned | 非空 | 简历ID |
| `name` | varchar(200) | 非空 默认 '' | 项目名称 |
| `role` | varchar(100) | 非空 默认 '' | 担任角色 |
| `start_on` | date DEFAULT NULL | 可空 | 开始日期 |
| `end_on` | date DEFAULT NULL | 可空 | 结束日期 |
| `description` | text | 可空 | 项目描述 |
| `link_url` | varchar(500) DEFAULT NULL | 可空 | 项目链接 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, resume_id)`；`(tenant_id, created_at)`

#### resume_attachment

简历附件　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `resume_id` | bigint unsigned | 非空 | 简历ID |
| `url` | varchar(500) | 非空 | 文件地址 |
| `name` | varchar(255) | 非空 默认 '' | 文件名 |
| `size` | int | 非空 默认 0 | 文件大小 |
| `status` | varchar(20) | 非空 默认 'enabled' | enabled/disabled |
| `file_id` | bigint unsigned | 非空 默认 0 | 附件文件 ID |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, resume_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### job_apply

投递记录　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `job_id` | bigint unsigned | 非空 | 职位ID |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `user_id` | bigint unsigned | 非空 | 用户ID |
| `resume_id` | bigint unsigned | 非空 | 简历ID |
| `source` | varchar(50) | 非空 默认 'miniapp' | 投递来源 |
| `status` | varchar(20) | 非空 默认 'submitted' | submitted/viewed/communicating/interviewing/offered/rejected/withdrawn |
| `last_action_at` | datetime DEFAULT NULL | 可空 | 最后操作时间 |
| `company_remark` | varchar(255) | 非空 默认 '' | 企业备注 |
| `user_remark` | varchar(255) | 非空 默认 '' | 用户备注 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, job_id, user_id, resume_id)`
索引：`(tenant_id, job_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### job_apply_log

投递状态流转日志　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `job_apply_id` | bigint unsigned | 非空 | 投递ID |
| `from_status` | varchar(20) | 非空 默认 '' | 原状态 |
| `to_status` | varchar(20) | 非空 默认 '' | 目标状态 |
| `operator_type` | varchar(20) | 非空 默认 '' | 操作人类型 user/company/admin/system |
| `operator_id` | bigint unsigned | 非空 默认 0 | 操作人ID |
| `remark` | varchar(255) | 非空 默认 '' | 备注 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, job_apply_id)`；`(tenant_id, operator_type, operator_id)`；`(tenant_id, created_at)`

#### interview

面试邀约　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `job_apply_id` | bigint unsigned | 非空 | 投递ID |
| `job_id` | bigint unsigned | 非空 | 职位ID |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `user_id` | bigint unsigned | 非空 | 用户ID |
| `round` | tinyint | 非空 默认 1 | 轮次 |
| `type` | varchar(20) | 非空 默认 'onsite' | onsite/video/phone |
| `status` | varchar(20) | 非空 默认 'pending' | pending/confirmed/completed/cancelled/no_show |
| `scheduled_at` | datetime DEFAULT NULL | 可空 | 面试时间 |
| `location` | varchar(255) | 非空 默认 '' | 面试地址 |
| `meeting_url` | varchar(500) | 非空 默认 '' | 会议链接 |
| `contact_name` | varchar(100) | 非空 默认 '' | 联系人 |
| `contact_mobile` | varchar(20) | 非空 默认 '' | 联系电话 |
| `remark` | varchar(255) | 非空 默认 '' | 备注 |
| `feedback` | text | 可空 | 面试反馈 |
| `duration_minutes` | int | 非空 默认 0 | 面试时长（分钟） |
| `confirmed_at` | datetime DEFAULT NULL | 可空 | 求职者确认时间 |
| `canceled_reason` | varchar(255) | 非空 默认 '' | 取消原因 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, job_apply_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### company_resume_view

企业查看简历记录　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `company_id` | bigint unsigned | 非空 默认 0 | 企业 ID |
| `company_user_id` | bigint unsigned | 非空 默认 0 | 操作人（企业子账号） |
| `resume_id` | bigint unsigned | 非空 默认 0 | 简历 ID |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, company_id, resume_id)`
索引：`(tenant_id, resume_id)`；`(tenant_id, created_at)`

#### favorite

收藏　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `user_id` | bigint unsigned | 非空 | 用户ID |
| `favorite_type` | varchar(20) | 非空 | 收藏类型 job/company |
| `target_id` | bigint unsigned | 非空 | 目标ID |
| `target_title` | varchar(200) | 非空 默认 '' | 目标标题快照 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, user_id, favorite_type, target_id)`
索引：`(tenant_id, favorite_type, target_id)`；`(tenant_id, created_at)`

#### chat_conversation

沟通会话　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `user_id` | bigint unsigned | 非空 默认 0 | 求职者 |
| `company_id` | bigint unsigned | 非空 默认 0 | 企业 |
| `company_user_id` | bigint unsigned | 非空 默认 0 | 首个接单的企业账号（可后续被同企业其他人接手） |
| `job_id` | bigint unsigned | 非空 默认 0 | 来源岗位 |
| `last_message` | varchar(200) | 非空 默认 '' | 最后一条消息摘要 |
| `last_message_at` | datetime DEFAULT NULL | 可空 | 最后一条消息时间 |
| `last_sender_type` | varchar(10) | 非空 默认 '' | user/company |
| `user_unread` | int | 非空 默认 0 | 求职者未读数 |
| `company_unread` | int | 非空 默认 0 | 企业未读数 |
| `status` | varchar(20) | 非空 默认 'active' | active/closed |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, user_id, company_id, job_id)`
索引：`(tenant_id, company_id, last_message_at)`；`(tenant_id, user_id, last_message_at)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### chat_message

会话消息　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `conversation_id` | bigint unsigned | 非空 | 会话 ID |
| `sender_type` | varchar(10) | 非空 默认 'user' | user/company |
| `sender_id` | bigint unsigned | 非空 默认 0 | 发送者 ID（user_id 或 company_user_id） |
| `content` | varchar(500) | 非空 默认 '' | 消息内容 |
| `read_at` | datetime DEFAULT NULL | 可空 | 对方读取时间 |
| `type` | varchar(16) | 非空 默认 'text' | text/image/file/system |
| `file_id` | bigint unsigned | 非空 默认 0 | 附件文件 ID |
| `client_msg_id` | varchar(64) | 非空 默认 '' | 客户端消息 ID，用于去重 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, conversation_id, id)`；`(tenant_id, created_at)`

#### user_notice

站内通知收件箱　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `receiver_type` | varchar(20) | 非空 | 接收人类型 user/company_user |
| `receiver_id` | bigint unsigned | 非空 | 接收人ID |
| `biz_type` | varchar(50) | 非空 默认 '' | 业务类型 |
| `title` | varchar(200) | 非空 默认 '' | 标题 |
| `content` | text | 可空 | 内容 |
| `is_read` | tinyint(1) | 非空 默认 0 | 是否已读 0=否 1=是 |
| `read_at` | datetime DEFAULT NULL | 可空 | 读取时间 |
| `link_type` | varchar(20) | 非空 默认 '' | 跳转类型 |
| `link_value` | varchar(255) | 非空 默认 '' | 跳转值 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, receiver_type, receiver_id)`；`(tenant_id, is_read)`；`(tenant_id, created_at)`

#### notification_template

通知模板（新增）　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `code` | varchar(64) | 非空 | 模板码，如 application_received |
| `name` | varchar(100) | 非空 默认 '' | 模板名称 |
| `channel` | varchar(16) | 非空 默认 'inapp' | inapp/sms/email/wechat_subscribe |
| `scene` | varchar(32) | 非空 默认 'system' | application/interview/audit/order/quota/announcement/system |
| `title` | varchar(200) | 非空 默认 '' | 标题模板，{{var}} 占位 |
| `body` | text | 可空 | 正文模板 |
| `variables` | json DEFAULT NULL | 可空 | 可用变量说明 |
| `wechat_template_id` | varchar(128) | 非空 默认 '' | 公众号模板消息 ID |
| `is_enabled` | tinyint(1) | 非空 默认 1 | 是否启用 |
| `updated_by` | bigint unsigned | 非空 默认 0 | 最后修改人（后台管理员） |
| `remark` | varchar(255) | 非空 默认 '' | 说明 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, code, channel)`
索引：`(tenant_id, scene)`

#### notice

公告群发　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `title` | varchar(200) | 非空 | 标题 |
| `content` | text | 可空 | 内容 |
| `target_type` | tinyint | 非空 默认 1 | 目标端 1=全站 2=求职者 3=企业 |
| `status` | varchar(20) | 非空 默认 'draft' | draft/published |
| `published_at` | datetime DEFAULT NULL | 可空 | 发布时间 |
| `is_pinned` | tinyint(1) | 非空 默认 0 | 是否置顶 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, target_type, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### payment_order

支付订单　来源：`003_tenant.sql`、`005_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `order_no` | varchar(64) | 非空 | 订单号 |
| `buyer_type` | varchar(20) | 非空 | 购买方类型 user/company |
| `buyer_id` | bigint unsigned | 非空 | 购买方ID |
| `biz_type` | varchar(50) | 非空 默认 '' | 业务类型 package/top/resume_download |
| `biz_id` | bigint unsigned | 非空 默认 0 | 业务ID |
| `amount_cent` | bigint | 非空 默认 0 | 订单金额（分） |
| `status` | varchar(20) | 非空 默认 'pending_payment' | pending_payment/paid/cancelled/expired/refunding/refunded |
| `paid_at` | datetime DEFAULT NULL | 可空 | 支付时间 |
| `pay_channel` | varchar(30) | 非空 默认 '' | 支付渠道 wechat/alipay |
| `pay_method` | varchar(30) | 非空 默认 '' | 支付方式 native/jsapi/h5 |
| `transaction_no` | varchar(64) | 非空 默认 '' | 渠道交易号 |
| `out_trade_no` | varchar(64) | 非空 默认 '' | 商户侧支付单号 |
| `notify_status` | tinyint | 非空 默认 10 | 回调状态 10=未回调 20=成功 30=失败 |
| `notify_payload` | longtext | 可空 | 回调原始报文 |
| `notify_at` | datetime DEFAULT NULL | 可空 | 回调时间 |
| `biz_synced_at` | datetime | 可空 | 业务状态已同步时间（防重复回调重复延长） |
| `discount_cent` | bigint | 非空 默认 0 | 优惠金额（分） |
| `payable_cent` | bigint | 非空 默认 0 | 应付金额（分） |
| `paid_cent` | bigint | 非空 默认 0 | 实付金额（分） |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `title` | varchar(200) | 非空 默认 '' | 订单标题（套餐名或职位名快照） |
| `company_user_id` | bigint unsigned | 非空 默认 0 | 下单企业账号 ID |
| `expires_at` | datetime DEFAULT NULL | 可空 | 支付截止时间 |
| `idempotency_key` | varchar(64) DEFAULT NULL | 可空 | 下单幂等键 |
| `pay_payload` | text | 可空 | 预支付参数缓存（JSON） |
| `pay_payload_expires_at` | datetime DEFAULT NULL | 可空 | 预支付参数过期时间 |
| `refund_amount_cent` | bigint | 非空 默认 0 | 累计退款金额（分） |
| `refunded_at` | datetime DEFAULT NULL | 可空 | 退款完成时间 |

唯一键：`(tenant_id, order_no)`；`(tenant_id, idempotency_key)`
索引：`(tenant_id, buyer_type, buyer_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`；`(tenant_id, expires_at)`

#### payment_refund

退款单（新增）　来源：`003_tenant.sql`、`005_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `refund_no` | varchar(32) | 非空 | 退款单号（ULID） |
| `payment_order_id` | bigint unsigned | 非空 | 原订单 |
| `amount_cent` | bigint | 非空 默认 0 | 退款金额（分） |
| `reason` | varchar(255) | 非空 默认 '' | 退款原因 |
| `status` | varchar(20) | 非空 默认 'pending' | pending/succeeded/failed |
| `channel_refund_no` | varchar(64) | 非空 默认 '' | 渠道退款单号 |
| `refunded_at` | datetime DEFAULT NULL | 可空 | 退款成功时间 |
| `operator_admin_id` | bigint unsigned | 非空 默认 0 | 操作管理员 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `idempotency_key` | varchar(64) DEFAULT NULL | 可空 | 退款幂等键 |

唯一键：`(tenant_id, refund_no)`；`(tenant_id, idempotency_key)`
索引：`(tenant_id, payment_order_id)`

#### company_package_order

企业套餐订阅　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `company_user_id` | bigint unsigned | 非空 默认 0 | 下单企业账号ID |
| `package_id` | bigint unsigned | 非空 | 套餐ID |
| `payment_order_id` | bigint unsigned | 非空 默认 0 | 支付订单ID |
| `status` | varchar(20) | 非空 默认 'pending_payment' | pending_payment/active/expired/closed |
| `start_at` | datetime DEFAULT NULL | 可空 | 生效时间 |
| `end_at` | datetime DEFAULT NULL | 可空 | 失效时间 |
| `job_post_limit` | int | 非空 默认 0 | 职位发布次数 0=不限 |
| `job_post_used` | int | 非空 默认 0 | 已用发布次数 |
| `job_refresh_limit` | int | 非空 默认 0 | 职位刷新次数 0=不限 |
| `job_refresh_used` | int | 非空 默认 0 | 已用刷新次数 |
| `resume_view_limit` | int | 非空 默认 0 | 简历查看次数 0=不限 |
| `resume_view_used` | int | 非空 默认 0 | 已用查看次数 |
| `boost_limit` | int | 非空 默认 0 | 赠送置顶次数 0=无赠送 |
| `boost_used` | int | 非空 默认 0 | 已用赠送置顶次数 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, package_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### job_top_order

职位置顶订单　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `company_id` | bigint unsigned | 非空 | 企业ID |
| `company_user_id` | bigint unsigned | 非空 默认 0 | 下单企业账号ID |
| `job_id` | bigint unsigned | 非空 | 职位ID |
| `payment_order_id` | bigint unsigned | 非空 默认 0 | 支付订单ID |
| `top_days` | int | 非空 默认 1 | 置顶天数 |
| `unit_price_cent` | bigint | 非空 默认 0 | 单价（分） |
| `amount_cent` | bigint | 非空 默认 0 | 订单金额（分） |
| `status` | varchar(20) | 非空 默认 'pending_payment' | pending_payment/active/expired/closed |
| `start_at` | datetime DEFAULT NULL | 可空 | 开始时间 |
| `end_at` | datetime DEFAULT NULL | 可空 | 结束时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, payment_order_id)`；`(tenant_id, end_at)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### invoice_request

开票申请　来源：`003_tenant.sql`、`005_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `company_id` | bigint unsigned | 非空 默认 0 | 企业 ID |
| `company_user_id` | bigint unsigned | 非空 默认 0 | 申请人 |
| `payment_order_id` | bigint unsigned | 非空 默认 0 | 支付订单 ID |
| `order_no` | varchar(64) | 非空 默认 '' | 支付订单号 |
| `biz_type` | varchar(50) | 非空 默认 '' | package / topping / resume_top |
| `amount_cent` | bigint | 非空 默认 0 | 开票金额（分） |
| `type` | varchar(20) | 非空 默认 'company' | personal/company |
| `title` | varchar(200) | 非空 默认 '' | 发票抬头 |
| `tax_no` | varchar(50) | 非空 默认 '' | 税号（企业必填） |
| `email` | varchar(100) | 非空 默认 '' | 接收邮箱 |
| `status` | varchar(20) | 非空 默认 'pending' | pending/issuing/issued/rejected/cancelled |
| `invoice_no` | varchar(64) | 非空 默认 '' | 发票号/流水号 |
| `invoice_url` | varchar(255) | 非空 默认 '' | 电子发票文件地址 |
| `remark` | varchar(255) | 非空 默认 '' | 申请备注 |
| `reject_reason` | varchar(255) | 非空 默认 '' | 驳回原因 |
| `handled_at` | datetime DEFAULT NULL | 可空 | 处理时间 |
| `handled_by` | bigint unsigned | 非空 默认 0 | 处理人（后台管理员） |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |
| `email_sent_at` | datetime DEFAULT NULL | 可空 | 发票下载链接发送时间 |
| `idempotency_key` | varchar(64) DEFAULT NULL | 可空 | 申请幂等键 |

唯一键：`(tenant_id, idempotency_key)`
索引：`(tenant_id, company_id, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`；`(tenant_id, payment_order_id)`

#### job_fair

招聘会场次　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `title` | varchar(200) | 非空 | 招聘会标题 |
| `cover_image` | varchar(500) | 非空 默认 '' | 封面图 |
| `summary` | varchar(500) | 非空 默认 '' | 摘要 |
| `content` | longtext | 可空 | 详情内容 |
| `city_code` | varchar(20) | 非空 默认 '' | 城市编码 |
| `venue` | varchar(255) | 非空 默认 '' | 详细地址 |
| `start_at` | datetime DEFAULT NULL | 可空 | 开始时间 |
| `end_at` | datetime DEFAULT NULL | 可空 | 结束时间 |
| `organizer_name` | varchar(100) | 非空 默认 '' | 主办方名称 |
| `contact_name` | varchar(100) | 非空 默认 '' | 联系人 |
| `contact_mobile` | varchar(20) | 非空 默认 '' | 联系电话 |
| `signup_url` | varchar(500) | 非空 默认 '' | 报名链接 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'draft' | draft/published/ended/cancelled |
| `view_count` | int | 非空 默认 0 | 浏览量 |
| `signup_enabled` | tinyint | 非空 默认 1 | 站内报名 0=关闭 1=开启 |
| `capacity` | int | 非空 默认 0 | 报名名额 0=不限 |
| `type` | varchar(20) | 非空 默认 'offline' | offline/online |
| `signup_deadline` | datetime DEFAULT NULL | 可空 | 报名截止时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, status, sort)`；`(tenant_id, city_code)`；`(tenant_id, start_at)`；`(tenant_id, end_at)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### event_signup

招聘会/直播报名　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `target_type` | varchar(20) | 非空 | 报名对象类型 live=直播 jobfair=招聘会 |
| `target_id` | bigint unsigned | 非空 | 报名对象ID（直播间ID或招聘会ID） |
| `user_id` | bigint unsigned | 非空 | 报名用户ID |
| `resume_id` | bigint unsigned | 非空 默认 0 | 关联简历ID 0=未关联 |
| `name` | varchar(50) | 非空 | 报名人姓名 |
| `phone` | varchar(20) | 非空 | 联系手机号 |
| `identity` | tinyint | 非空 默认 10 | 身份 10=求职者 20=企业HR |
| `company_name` | varchar(100) | 非空 默认 '' | 企业名称（企业HR必填） |
| `position_intent` | varchar(100) | 非空 默认 '' | 意向岗位/方向 |
| `remark` | varchar(255) | 非空 默认 '' | 备注 |
| `status` | varchar(20) | 非空 默认 'pending' | pending/confirmed/cancelled/rejected |
| `audit_remark` | varchar(255) | 非空 默认 '' | 审核说明 |
| `audited_at` | datetime DEFAULT NULL | 可空 | 审核时间 |
| `audited_by` | bigint unsigned | 非空 默认 0 | 审核管理员ID |
| `source` | varchar(20) | 非空 默认 'app' | app/miniapp/admin |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, target_type, target_id, user_id)`
索引：`(tenant_id, target_type, target_id, status)`；`(tenant_id, user_id, status)`；`(tenant_id, created_at)`；`(tenant_id, status, created_at)`

#### live_room

直播场次　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `title` | varchar(200) | 非空 | 直播间标题 |
| `cover_url` | varchar(500) | 非空 默认 '' | 封面图 |
| `summary` | varchar(500) | 非空 默认 '' | 摘要 |
| `content` | longtext | 可空 | 详情内容 |
| `playback_url` | varchar(500) | 非空 默认 '' | 回放地址 |
| `host_user_id` | bigint unsigned | 非空 | 主播用户ID |
| `host_name` | varchar(40) | 非空 默认 '' | 主播展示名 |
| `stream_name` | varchar(120) | 非空 | 腾讯云 StreamName |
| `push_domain` | varchar(255) | 非空 默认 '' | 推流域名 |
| `play_domain` | varchar(255) | 非空 默认 '' | 播放域名 |
| `push_key` | varchar(120) | 非空 默认 '' | 推流鉴权 Key |
| `play_key` | varchar(120) | 非空 默认 '' | 播放鉴权 Key |
| `push_expire_minutes` | int | 非空 默认 60 | 签名有效期（分钟） |
| `start_at` | datetime DEFAULT NULL | 可空 | 计划开始时间 |
| `end_at` | datetime DEFAULT NULL | 可空 | 计划结束时间 |
| `started_at` | datetime DEFAULT NULL | 可空 | 实际开播时间 |
| `ended_at` | datetime DEFAULT NULL | 可空 | 实际结束时间 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | 启停 |
| `live_status` | varchar(20) | 非空 默认 'scheduled' | scheduled/live/ended/cancelled |
| `view_count` | int | 非空 默认 0 | 浏览量 |
| `signup_enabled` | tinyint | 非空 默认 1 | 站内报名 0=关闭 1=开启 |
| `capacity` | int | 非空 默认 0 | 报名名额 0=不限 |
| `reserve_count` | int | 非空 默认 0 | 预约人数 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, stream_name)`
索引：`(tenant_id, host_user_id)`；`(tenant_id, status, live_status)`；`(tenant_id, start_at)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### live_room_job

直播间关联职位　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `live_room_id` | bigint unsigned | 非空 | 直播ID |
| `job_id` | bigint unsigned | 非空 | 职位ID |
| `sort` | int | 非空 默认 0 | 排序 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, live_room_id, job_id)`
索引：`(tenant_id, job_id)`

#### red_packet

红包活动　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `title` | varchar(200) | 非空 | 红包标题 |
| `cover_image` | varchar(500) | 非空 默认 '' | 封面图 |
| `summary` | varchar(500) | 非空 默认 '' | 摘要 |
| `content` | longtext | 可空 | 详情内容 |
| `packet_type` | tinyint | 非空 默认 1 | 红包类型 1=现金红包 2=活动福利 |
| `amount_total_cent` | bigint | 非空 默认 0 | 总金额（分） |
| `total_quantity` | int | 非空 默认 1 | 总份数 |
| `claimed_amount_cent` | bigint | 非空 默认 0 | 已领取金额（分） |
| `claim_count` | int | 非空 默认 0 | 已领取份数 |
| `claim_limit_per_user` | int | 非空 默认 1 | 每人领取上限 |
| `per_user_min_cent` | bigint | 非空 默认 0 | 单份最小金额（分） |
| `per_user_max_cent` | bigint | 非空 默认 0 | 单份最大金额（分） |
| `start_at` | datetime DEFAULT NULL | 可空 | 开始时间 |
| `end_at` | datetime DEFAULT NULL | 可空 | 结束时间 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'disabled' | scheduled/active/ended/disabled |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, status, sort)`；`(tenant_id, packet_type)`；`(tenant_id, start_at)`；`(tenant_id, end_at)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### red_packet_claim

红包领取记录　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `red_packet_id` | bigint unsigned | 非空 | 红包ID |
| `user_id` | bigint unsigned | 非空 | 领取用户ID |
| `claim_amount_cent` | bigint | 非空 默认 0 | 领取金额（分） |
| `status` | varchar(20) | 非空 默认 'pending' | pending/claimed/closed |
| `claimed_at` | datetime DEFAULT NULL | 可空 | 领取时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, red_packet_id, user_id)`
索引：`(tenant_id, red_packet_id)`；`(tenant_id, user_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### distribution_relation

分销关系　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `promoter_user_id` | bigint unsigned | 非空 | 推广人用户ID |
| `invitee_user_id` | bigint unsigned | 非空 | 被邀请用户ID |
| `level` | tinyint | 非空 默认 1 | 关系层级 |
| `status` | varchar(20) | 非空 默认 'enabled' | enabled/disabled |
| `bound_at` | datetime DEFAULT NULL | 可空 | 绑定时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, invitee_user_id)`
索引：`(tenant_id, promoter_user_id)`；`(tenant_id, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### distribution_record

分销佣金记录　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `promoter_user_id` | bigint unsigned | 非空 | 推广人用户ID |
| `invitee_user_id` | bigint unsigned | 非空 | 被邀请用户ID |
| `level` | tinyint | 非空 默认 1 | 佣金层级 |
| `biz_type` | varchar(50) | 非空 默认 '' | 业务类型 |
| `biz_id` | bigint unsigned | 非空 默认 0 | 业务ID |
| `order_amount_cent` | bigint | 非空 默认 0 | 订单金额（分） |
| `commission_rate` | decimal(5,2) | 非空 默认 0.00 | 佣金比例 |
| `commission_amount_cent` | bigint | 非空 默认 0 | 佣金金额（分） |
| `status` | varchar(20) | 非空 默认 'pending' | pending/settled/cancelled |
| `settled_at` | datetime DEFAULT NULL | 可空 | 结算时间 |
| `remark` | varchar(255) | 非空 默认 '' | 备注 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, invitee_user_id)`；`(tenant_id, biz_type, biz_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### article

资讯文章　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `category` | varchar(30) | 非空 默认 'news' | 分类：news 资讯 / guide 求职指南 / policy 政策 |
| `title` | varchar(120) | 非空 默认 '' | 标题 |
| `summary` | varchar(255) | 非空 默认 '' | 摘要（列表页展示） |
| `cover_url` | varchar(255) | 非空 默认 '' | 封面图地址 |
| `content` | longtext | 非空 | 正文（纯文本，按空行分段渲染） |
| `author` | varchar(50) | 非空 默认 '运营' | 作者/来源 |
| `status` | varchar(20) | 非空 默认 'draft' | draft/published/offline |
| `is_top` | tinyint(1) | 非空 默认 0 | 是否置顶 |
| `view_count` | int unsigned | 非空 默认 0 | 浏览量 |
| `published_at` | datetime DEFAULT NULL | 可空 | 发布时间（发布时写入） |
| `sort` | int | 非空 默认 0 | 同置顶内的排序，越小越前 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, status, published_at)`；`(tenant_id, category, status)`；`(tenant_id, is_top, sort)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### banner

广告位　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `title` | varchar(200) | 非空 默认 '' | 标题 |
| `image_url` | varchar(500) | 非空 | 图片地址 |
| `link_type` | varchar(50) | 非空 默认 '' | 链接类型 |
| `link_value` | varchar(500) | 非空 默认 '' | 链接值 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | 状态 |
| `position` | varchar(50) | 非空 默认 'home_banner' | 广告位编码 |
| `client` | varchar(20) | 非空 默认 'all' | 投放端：all/user/company |
| `start_at` | datetime DEFAULT NULL | 可空 | 投放开始时间，NULL 表示立即 |
| `end_at` | datetime DEFAULT NULL | 可空 | 投放结束时间，NULL 表示长期 |
| `view_count` | int unsigned | 非空 默认 0 | 曝光数（暂未接入真实曝光回调） |
| `click_count` | int unsigned | 非空 默认 0 | 点击数 |
| `subtitle` | varchar(255) | 非空 默认 '' | 副标题 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, sort, status)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### agreement

协议版本　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `code` | varchar(50) | 非空 | 协议编码，如 user_agreement |
| `title` | varchar(200) | 非空 默认 '' | 标题 |
| `summary` | varchar(255) DEFAULT NULL | 可空 | 版本摘要 |
| `content` | longtext | 可空 | Markdown 正文 |
| `status` | varchar(20) | 非空 默认 'draft' | draft/published/archived |
| `version` | int unsigned | 非空 默认 1 | 版本号（同 code 内递增） |
| `requires_consent` | tinyint(1) | 非空 默认 0 | 是否需要用户显式同意（1=需要） |
| `change_note` | varchar(255) DEFAULT NULL | 可空 | 变更说明 |
| `effective_at` | datetime DEFAULT NULL | 可空 | 生效时间 |
| `published_at` | datetime DEFAULT NULL | 可空 | 发布时间 |
| `published_by` | bigint unsigned | 非空 默认 0 | 发布管理员ID |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, code, version)`
索引：`(tenant_id, code, status, effective_at)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### report

投诉与举报　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `reporter_user_id` | bigint unsigned | 非空 | 举报用户ID |
| `target_type` | varchar(20) | 非空 | 目标类型 job/company |
| `target_id` | bigint unsigned | 非空 | 目标ID |
| `target_title` | varchar(200) | 非空 默认 '' | 目标标题快照 |
| `reason` | varchar(100) | 非空 默认 '' | 举报原因 |
| `description` | text | 可空 | 举报内容 |
| `status` | varchar(20) | 非空 默认 'pending' | pending/processing/upheld/rejected/closed |
| `handle_remark` | varchar(255) | 非空 默认 '' | 处理备注 |
| `internal_note` | varchar(1000) | 非空 默认 '' | 内部备注（不对外） |
| `handled_by` | bigint unsigned | 非空 默认 0 | 处理管理员ID |
| `handled_at` | datetime DEFAULT NULL | 可空 | 处理时间 |
| `evidence_urls` | json DEFAULT NULL | 可空 | 证据图片文件 ID 列表 |
| `contact` | varchar(100) | 非空 默认 '' | 联系方式 |
| `anonymous` | tinyint(1) | 非空 默认 0 | 是否匿名 |
| `result` | varchar(255) | 非空 默认 '' | 处理结果说明 |
| `penalty` | varchar(100) | 非空 默认 '' | 处置措施 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, target_type, target_id)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### feedback

feedback　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `user_id` | bigint unsigned | 非空 默认 0 | 提交人（求职者） |
| `content` | varchar(1000) | 非空 默认 '' | 反馈内容 |
| `contact` | varchar(100) | 非空 默认 '' | 联系方式（选填） |
| `source` | varchar(30) | 非空 默认 'miniapp' | 来源：miniapp/h5/other |
| `status` | varchar(20) | 非空 默认 'pending' | pending/processing/resolved/closed |
| `reply` | varchar(1000) | 非空 默认 '' | 处理说明 |
| `replied_at` | datetime DEFAULT NULL | 可空 | 回复时间 |
| `replied_by` | bigint unsigned | 非空 默认 0 | 回复人（后台管理员） |
| `internal_note` | varchar(1000) | 非空 默认 '' | 内部备注（不对外） |
| `type` | varchar(20) | 非空 默认 'other' | suggestion/bug/experience/other |
| `images` | json DEFAULT NULL | 可空 | 图片文件 ID 列表 |
| `page_url` | varchar(500) DEFAULT NULL | 可空 | 反馈页面地址 |
| `app_version` | varchar(50) DEFAULT NULL | 可空 | 客户端版本 |
| `device` | varchar(100) DEFAULT NULL | 可空 | 设备与系统信息 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, user_id)`；`(tenant_id, status)`；`(tenant_id, created_at)`；`(tenant_id, status, created_at)`

#### moderation_log

内容审核记录　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `biz_type` | varchar(30) | 非空 | job/company/resume/chat/feedback/complaint/article |
| `biz_id` | bigint unsigned | 非空 默认 0 | 业务对象 ID |
| `field` | varchar(50) | 非空 默认 '' | 命中的字段 |
| `action` | varchar(20) | 非空 | block/mask/log |
| `level` | tinyint | 非空 默认 1 | 1=提醒 2=拦截 |
| `hit_words` | varchar(500) | 非空 默认 '' | 命中词，逗号分隔 |
| `excerpt` | varchar(500) | 非空 默认 '' | 命中片段 |
| `operator_type` | varchar(20) | 非空 默认 'system' | system/user/company/admin |
| `operator_id` | bigint unsigned | 非空 默认 0 | 操作人 ID |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, biz_type, biz_id)`；`(tenant_id, created_at)`

#### sensitive_word

敏感词　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `keyword` | varchar(100) | 非空 | 敏感词 |
| `category` | varchar(50) | 非空 默认 '' | 政治/广告/辱骂/违法等 |
| `level` | varchar(20) | 非空 默认 'review' | block/review |
| `enabled` | tinyint(1) | 非空 默认 1 | 是否启用 |
| `remark` | varchar(255) | 非空 默认 '' | 备注 |
| `hit_count` | int | 非空 默认 0 | 命中次数 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, keyword)`
索引：`(tenant_id, enabled, level)`；`(tenant_id, created_at)`

#### setting

租户配置项　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `group_key` | varchar(50) | 非空 默认 'site' | 分组 site/business/wechat |
| `item_key` | varchar(100) | 非空 | 配置键 |
| `item_value` | text | 可空 | 配置值（NULL/空串表示回退默认值） |
| `value_type` | varchar(20) | 非空 默认 'string' | 类型 string/text/number/bool/image |
| `title` | varchar(100) | 非空 默认 '' | 后台显示名称 |
| `remark` | varchar(255) | 非空 默认 '' | 说明 |
| `is_public` | tinyint(1) | 非空 默认 0 | 是否可通过公开接口下发 |
| `sort` | int | 非空 默认 0 | 排序 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, group_key, item_key)`
索引：`(tenant_id, created_at)`

#### dict_item

数据字典　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `dict_key` | varchar(50) | 非空 | 字典键，如 education_levels |
| `code` | varchar(50) | 非空 | 落库码值，零引用时才允许修改 |
| `label` | varchar(100) | 非空 | 展示文案 |
| `sort` | int | 非空 默认 0 | 排序 |
| `status` | varchar(20) | 非空 默认 'enabled' | 可选性 |
| `value_type` | varchar(20) | 非空 默认 'int' | int/string/salary |
| `extra_json` | json DEFAULT NULL | 可空 | salary 的 min/max 等附加字段 |
| `is_system` | tinyint(1) | 非空 默认 1 | 系统内置字典 |
| `remark` | varchar(255) | 非空 默认 '' | 备注 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, dict_key, code)`
索引：`(tenant_id, dict_key, status, sort)`；`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

#### file

上传文件元数据（新增）　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `purpose` | varchar(32) | 非空 默认 'resume' | 用途：avatar/logo/license/resume/article/job_image/other |
| `storage` | varchar(16) | 非空 默认 'oss' | oss/local |
| `object_key` | varchar(255) | 非空 | 对象存储 key，含租户前缀 |
| `url` | varchar(500) | 非空 默认 '' | 访问地址（私有桶为签名地址） |
| `name` | varchar(200) | 非空 默认 '' | 原始文件名 |
| `mime` | varchar(100) | 非空 默认 '' | MIME |
| `size_bytes` | bigint | 非空 默认 0 | 字节数 |
| `checksum` | varchar(64) | 非空 默认 '' | sha256，用于秒传与去重 |
| `scan_status` | varchar(16) | 非空 默认 'pending' | pending/clean/infected/failed |
| `owner_type` | varchar(16) | 非空 默认 'user' | user/company/admin |
| `owner_id` | bigint unsigned | 非空 默认 0 | 上传者 ID |
| `expires_at` | datetime DEFAULT NULL | 可空 | 临时文件过期清理时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, object_key)`
索引：`(tenant_id, owner_type, owner_id)`；`(tenant_id, checksum)`

#### browse_history

浏览历史　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `user_id` | bigint unsigned | 非空 | 用户ID |
| `target_type` | varchar(20) | 非空 | 浏览类型 job/company |
| `target_id` | bigint unsigned | 非空 | 目标ID |
| `target_title` | varchar(200) | 非空 默认 '' | 目标标题快照 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, user_id, target_type)`；`(tenant_id, target_type, target_id)`；`(tenant_id, created_at)`

#### signup_export_log

报名导出审计　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `admin_id` | bigint unsigned | 非空 默认 0 | 操作管理员ID |
| `admin_name` | varchar(50) | 非空 默认 '' | 操作管理员账号 |
| `filters` | varchar(500) | 非空 默认 '' | 导出时的筛选条件（JSON） |
| `row_count` | int | 非空 默认 0 | 导出条数 |
| `ip` | varchar(64) | 非空 默认 '' | 来源IP |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, created_at)`；`(tenant_id, admin_id)`

#### async_task

异步任务　来源：`003_tenant.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | char(26) | 非空 | 任务ID（ULID） |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `type` | varchar(50) | 非空 默认 '' | 任务类型，如 export_job_posts |
| `status` | varchar(20) | 非空 默认 'pending' | pending/running/succeeded/failed |
| `progress` | int | 非空 默认 0 | 进度 0-100 |
| `result_url` | varchar(500) | 非空 默认 '' | 结果文件地址，30 分钟有效 |
| `error` | varchar(500) | 非空 默认 '' | 失败原因 |
| `retryable` | tinyint(1) | 非空 默认 0 | 是否可重试 |
| `created_by` | bigint unsigned | 非空 默认 0 | 创建人管理员ID |
| `started_at` | datetime DEFAULT NULL | 可空 | 开始时间 |
| `finished_at` | datetime DEFAULT NULL | 可空 | 结束时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, status, created_at)`；`(tenant_id, created_at)`

### M6 增量（004_m6.sql）

#### moderation_task

人工审核队列　来源：`004_m6.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `target_type` | varchar(20) | 非空 | job_post/company/article/resume/message/comment |
| `target_id` | varchar(40) | 非空 默认 '' | 业务对象ID（字符串，兼容非数字主键） |
| `target_title` | varchar(200) | 非空 默认 '' | 对象标题（提交时快照） |
| `priority` | varchar(10) | 非空 默认 'normal' | low/normal/high |
| `status` | varchar(20) | 非空 默认 'pending' | pending/approved/rejected |
| `submitter_type` | varchar(20) | 非空 默认 'user' | user/company |
| `submitter_id` | bigint unsigned | 非空 默认 0 | 提交人ID |
| `submitter_name` | varchar(100) | 非空 默认 '' | 提交人名称（快照） |
| `snapshot_json` | json DEFAULT NULL | 可空 | 提交时内容快照 |
| `reason` | varchar(500) | 非空 默认 '' | 驳回原因 |
| `note` | varchar(1000) | 非空 默认 '' | 内部备注 |
| `penalty` | varchar(30) | 非空 默认 'none' | none/warning/offline_job/disable_company/ban_user |
| `reviewer_id` | bigint unsigned | 非空 默认 0 | 审核人ID |
| `reviewed_at` | datetime DEFAULT NULL | 可空 | 审核时间 |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

索引：`(tenant_id, status, priority, created_at)`；`(tenant_id, target_type, target_id)`；`(tenant_id, reviewer_id, reviewed_at)`；`(tenant_id, created_at)`

### M7 增量（005_m7.sql、006_m7.sql）

#### invoice_order

开票申请与订单关联　来源：`005_m7.sql`

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | bigint unsigned | 非空 自增 | 主键 |
| `tenant_id` | bigint unsigned | 非空 默认 0 | 租户 ID |
| `invoice_request_id` | bigint unsigned | 非空 | 开票申请 ID |
| `payment_order_id` | bigint unsigned | 非空 | 支付订单 ID |
| `order_no` | varchar(64) | 非空 默认 '' | 支付订单号快照 |
| `amount_cent` | bigint | 非空 默认 0 | 该订单开票金额（分） |
| `created_at` | datetime | 非空 默认 当前时间 | 创建时间 |
| `updated_at` | datetime | 非空 默认 当前时间 更新时刷新 | 更新时间 |

唯一键：`(tenant_id, payment_order_id)`
索引：`(tenant_id, invoice_request_id)`
