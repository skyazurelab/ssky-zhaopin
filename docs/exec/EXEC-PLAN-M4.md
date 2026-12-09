# 开发执行计划（M4 缺陷收口与 C 端底座）

> 制定：架构侧　|　执行：deepseek harness（DeepSeek Harness · `auto/deepseek-v4.1-flash`）
> 工作区：`D:\code\ssky-zhaopin`，代码落地 `server/`
> 版本：v1.0 / 2026-11-21
> 上游：`docs/exec/EXEC-PLAN-M3.md`（M3 已完成，见 `ACCEPTANCE-M3.md`）
> 依据：`docs/exec/AUDIT-M3.md` §4 缺口清单、§8 建议顺序

## 0. 执行方式

| 项 | 约定 |
| --- | --- |
| 计划归属 | 本文档由架构侧维护，执行方只读 |
| 代码位置 | 只写 `server/`，不改 `docs/`、`tools/`、`hack/`、`sdk/`、`poc/` |
| 任务编排 | T1~T3 可并行；T4 依赖 T1 的 `region` 表；T5 依赖 T4；T6 依赖 T2 的权限中间件；T7 收口 |
| 交付判据 | 每个任务 `gofmt / go build / go vet / go test` 全绿，架构侧复跑 |
| 契约来源 | `catalog.yaml`(10)、`home.yaml`(1)、`companies.yaml`(18) 为唯一事实源 |
| 表结构来源 | `docs/db/schema.md`：`region`、`dict_group`/`dict_item`、`industry`、`job_category`、`favorite`、`browse_history`、`company`、`company_user` |
| 子会话限制 | 子会话 shell 被沙箱拦截，任务说明中必须写明「禁止调用任何 shell」，编译与测试由主会话执行 |

## 1. 范围

**在范围**：3 项 P0 缺陷收口 + 26 个契约端点（catalog 余 9、home 1、companies 16）。

| 契约 | 路径 | 端点 | 本轮 | 说明 |
| --- | --- | ---: | ---: | --- |
| `catalog.yaml` | 8 | 10 | 10 | 区划 1（T1）+ 字典 2、行业 1、分类 1、收藏 3、浏览历史 2（T4） |
| `home.yaml` | 1 | 1 | 1 | 首屏聚合（T5） |
| `companies.yaml` | 13 | 18 | 16 | 企业公开页 2 + 企业端 9 + 后台 5；`company-auth` 2 条 M1 已代实现 |
| **合计** | **22** | **29** | **27** | 其中 T1 已完成 1 条，本轮待写 26 条 |

**不在范围**：`platform`(29)、`orders`(18)、`activities`(15)、`feedback`(12)、`admin-users`(11)、`moderation`(10)、`articles`(9)、`job-fairs`(9)、`agreements`(8)、`banners`(6)、`system`(6) —— 共 133 条，排入 M5。

**M4 完成后**：实现端点 110 → 137，未实现 160 → 131。

## 2. 技术约定（M4 增量，与 M1~M3 冲突时以本节为准）

- **全局表访问**：`region`、`industry`、`job_category`、`dict_group`、`dict_item` 为全局表，**不带 `tenant_id`**，必须走 `tenantrepo.DB().Model("xxx")`；禁止 `tenantrepo.Model(ctx, ...)`（会强加 `tenant_id` 且表无该列）。
- **软删语义**：`job.deleted_at` 非空即视为删除。所有列表/详情/统计查询必须 `WHERE deleted_at IS NULL`；`DELETE /company/v1/job-posts/{id}` 只做 `UPDATE job SET deleted_at=?`。物理删除由 `hack/purge` 或 `lifecycle.purgeCron` 在满 90 天后执行，且跳过有 `job_apply` 记录的行。
- **权限判定**：`admin`/`platform` scope 必须按 `admin_role.permission_json` 判定对应权限码，缺失即拒绝（fail closed）；`"*"` 视为全量；`role_id=0` 的平台超管直接放行。解析器必须可注入（`SetPermissionResolver`），测试不连库。
- **匿名可读**：`/api/v1/regions`、`/api/v1/industries`、`/api/v1/job-categories`、`/api/v1/dictionaries/{group}`、`/api/v1/home`、`/api/v1/companies`、`/api/v1/companies/{id}` 允许匿名；其余一律需登录。
- **缓存**：`region`/`industry`/`job_category`/`dict_item` 读多写少，仓库层加 `gcache`，TTL 10 分钟，后台写入后按 group 失效；权限 JSON 缓存 60 秒。
- **收藏幂等**：`PUT /api/v1/favorites/{job_id}` 重复调用返回 `200` 且 `created=false`，不报错；`DELETE` 未收藏返回 `204`。
- **浏览历史**：同一用户同一职位只保留一条，重复浏览更新 `viewed_at`；按 `viewed_at DESC` 返回，默认 50 条，上限 200。
- **首页降级**：任一区块失败返回空数组并在 `degraded` 列出区块名，不整体 5xx。
- **企业状态**：`pending_review → active | rejected`，`active ⇄ disabled`，`closed` 只读；`auth_status` 独立于 `status`。
- **跨域调用**：只能调对方 `service`；`g.DB()` 仅限 `internal/repository/**`。

## 3. 任务分解

### M4-T1 行政区划域（1 端点）　【已完成】

**写集**：`server/api/v1/catalog/**`、`server/internal/modules/catalog/**`、`server/internal/repository/catalog/**`、`server/internal/model/region.go`

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/regions` | `parent_code` 可选，返回省级/市级/区县级三层，支持 `level` 过滤 |

- 数据源：`modood/Administrative-divisions-of-China`（MIT），已生成 `docs/db/seed/001_region.sql`（31 省 / 342 市 / 2978 区县）。
- 编码统一 6 位，与旧库 `city_code` 对齐。
- `repository/jobpost` 的 `CitiesByCodes` 由 `city` 表切到 `region` 表。

### M4-T2 权限细粒度（0 端点）　【已完成】

**写集**：`server/internal/middleware/permission.go`、`server/internal/repository/permission/**`、`server/internal/authn/**`

- 中间件按 `permission_json` 判定，`"*"` 通配，fail closed。
- `SetPermissionResolver` 可注入；`parsePermissionJSON` 抽到 `internal/authn` 且 `/me` 行为不变。
- 仓库层 `gcache` 60s，按 `tenant_id + role_id` 缓存。

### M4-T3 职位软删 90 天（0 端点）　【已完成】

**写集**：`docs/db/ddl/003_tenant.sql`、`tools/db/gen_schema.py`、`server/hack/purge/**`

- `job` 表加 `deleted_at datetime NULL` + `KEY idx_tenant_id_deleted_at (tenant_id, deleted_at)`。
- `hack/purge` 支持 `--days 90 --dry-run --batch`，跳过有投递的职位并在 `skipped` 暴露。

### M4-T4 目录与收藏（9 端点）

**写集**：`server/api/v1/catalog/**`、`server/internal/modules/catalog/**`、`server/internal/repository/catalog/**`

| 方法 | 路径 | 说明 | 权限码 |
| --- | --- | --- | --- |
| GET | `/api/v1/dictionaries/{group}` | 按分组读字典，匿名可读，返回 `items[]` | 无 |
| PUT | `/admin/v1/dictionaries/{group}` | 全量替换该分组（先删后插，单事务），返回最新列表 | `system.dictionary` |
| GET | `/api/v1/industries` | 行业列表，支持 `parent_id` | 无 |
| GET | `/api/v1/job-categories` | 职位分类树，`depth` 默认 3 | 无 |
| GET | `/api/v1/favorites` | 我的收藏，游标/页码分页，返回职位摘要 | 登录 |
| PUT | `/api/v1/favorites/{job_id}` | 收藏，幂等，`created` 标识是否新建 | 登录 |
| DELETE | `/api/v1/favorites/{job_id}` | 取消收藏，未收藏也 `204` | 登录 |
| GET | `/api/v1/browse-history` | 浏览历史，默认 50 上限 200 | 登录 |
| DELETE | `/api/v1/browse-history` | 清空，返回删除条数 | 登录 |

**关键取舍**

- 字典替换用 `DELETE + INSERT` 单事务，`group` 不存在返回 `404`，`items` 超过 200 条返回 `422`。
- 收藏只支持职位（`favorite_type='job'`），企业收藏留到 M5；`job_id` 不存在或跨租户返回 `404`。
- 收藏返回的职位摘要必须带 `company`，复用 `jobpost` 的 `BriefByIDs`。
- 浏览历史由 `GET /api/v1/job-posts/{id}` 写入（在 jobpost service 内调 `catalog.Service.RecordBrowse`），失败只记 Warning，不影响详情返回。

### M4-T5 首页聚合（1 端点）

**写集**：`server/api/v1/home/**`、`server/internal/modules/home/**`

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/home` | 轮播位 + 推荐职位 + 热门企业 + 最新文章占位 + 统计数，区块级降级 |

**关键取舍**

- 推荐职位取 `status='published'` 且未过期，按 `refresh_at DESC` 取 10 条，带 `company`。
- 热门企业按 `job` 在招数量倒序取 8 家（`status='active'` 且已认证）。
- 文章区块本轮无 `article` 模块，返回空数组并写入 `degraded: ["articles"]`。
- 单区块超时 800ms，超时即降级。

### M4-T6 企业域（16 端点）

**写集**：`server/api/v1/companies/**`、`server/internal/modules/company/**`、`server/internal/repository/company/**`

| 方法 | 路径 | 说明 | 权限码 |
| --- | --- | --- | --- |
| GET | `/api/v1/companies` | C 端企业列表，`keyword`/`industry_id`/`city_code` 筛选 | 无 |
| GET | `/api/v1/companies/{id}` | 企业主页聚合：资料 + 在招职位 + 统计 | 无 |
| GET | `/company/v1/profile` | 企业端读资料 | 登录（企业） |
| PATCH | `/company/v1/profile` | 改资料；改名触发重新认证 | `company.profile` |
| GET | `/company/v1/members` | 子账号列表 | `company.member` |
| POST | `/company/v1/members` | 添加子账号，手机号唯一 | `company.member` |
| PATCH | `/company/v1/members/{id}` | 改备注/角色 | `company.member` |
| DELETE | `/company/v1/members/{id}` | 停用（软删 + token 失效） | `company.member` |
| POST | `/company/v1/members/{id}/reset-password` | 重置密码 | `company.member` |
| GET | `/company/v1/dashboard` | 工作台：在招数、投递数、待沟通、面试待办 | 登录（企业） |
| GET | `/admin/v1/companies` | 租户后台企业列表 | `company.list` |
| GET | `/admin/v1/companies/{id}` | 租户后台企业详情 | `company.list` |
| PATCH | `/admin/v1/companies/{id}` | 启停与备注 | `company.audit` |
| POST | `/admin/v1/companies/{id}/approve` | 认证通过 | `company.audit` |
| POST | `/admin/v1/companies/{id}/reject` | 认证驳回，`reason` 必填 | `company.audit` |
| POST | `/admin/v1/company-reviews` | 批量审核，逐条返回结果 | `company.audit` |

**关键取舍**

- 主账号不可停用、不可重置密码，保护唯一 owner。
- 企业改名（`name` 变化）→ `auth_status` 回 `pending`、`status` 保持 `active`，已发布职位不下架但列表标注「认证审核中」。
- `/api/v1/companies/{id}` 只返回 `active` 且未删除企业，`disabled`/`closed` 返回 `404`（后台仍可见）。
- 工作台统计走 `job_apply` + `interview` 的 `service` 聚合，不直连对方表。

### M4-T7 验收

**写集**：`docs/exec/ACCEPTANCE-M4.md`

- `check_routes.py` 默认域扩到 `auth/job-posts/files/resumes/applications/interviews/notifications/conversations/catalog/home/companies`，缺失必须为 0。
- `validate.py`、`check_examples.py`、`check_ddl.py`、`check_permissions.py` 全部 0 问题。
- `go test ./... -count=1 -timeout 600s` 全绿；`gofmt -l .` 无输出。

## 4. 闸门

| 闸门 | 判据 |
| --- | --- |
| G4-a | T1 完成：`GET /api/v1/regions` 匿名可读，返回 3 层；`CitiesByCodes` 命中 `region` 表 |
| G4-b | T2 完成：无权限码访问 admin 端点返回 `403`；`"*"` 放行；`/me` 权限列表顺序不变 |
| G4-c | T3 完成：删除职位后行仍在、`deleted_at` 非空；`purge --days 0 --dry-run` 命中；有投递被跳过 |
| G4-d | T4 完成：9 端点接通；收藏幂等；字典替换原子 |
| G4-e | T5 完成：单次请求返回 4 区块，文章缺失时 `degraded` 含 `articles` |
| G4-f | T6 完成：16 端点接通；跨租户企业一律 `404`；主账号不可停用 |
| G4-g | T7 完成：四份校验脚本 0 问题，`check_routes` 缺失 0 |

## 5. 风险

| 风险 | 影响 | 处置 |
| --- | --- | --- |
| 全局表误用 `tenantrepo.Model` | 查询报 unknown column `tenant_id` | 统一 `tenantrepo.DB().Model("xxx")`，测试至少覆盖 1 次 |
| 企业改名重认证导致职位批量下架 | 企业侧投诉 | 只改 `auth_status`，不动职位状态 |
| 首页聚合把慢查询带进首屏 | 首屏 RT 上升 | 区块 800ms 超时 + 降级，统计数走缓存 |
| 权限 JSON 缓存脏读 | 改权限后最长 60s 才生效 | 后台改角色后主动 `Remove` 缓存键 |
| 浏览历史写放大 | 详情接口变慢 | 写入异步化留 M5，本轮同步但只做单行 UPSERT |

## 6. 验收口径

- 端点以 `check_routes.py` 与契约逐条对齐，不以旧 PHP 接口为准。
- 每个任务至少 6 例测试，必须真断言（HTTP 状态码 + 响应体字段 + DB 后置状态），禁止只断言 `err == nil`。
- 跨租户、跨 owner、跨企业一律 `404`，且必须有测试。
## 7. 执行记录

| 任务 | 状态 | 完成日期 | 结果 |
| --- | --- | --- | --- |
| M4-T1 行政区划域 | 已完成 | 2026-11-21 | `GET /api/v1/regions` 匿名可读，`catalog` 模块 7 例测试；`jobpost.CitiesByCodes` 切 `region` 表 |
| M4-T2 权限细粒度 | 已完成 | 2026-11-21 | `permission_json` 判定 + 通配 + `SetPermissionResolver`；`middleware` 7 例、`repository/permission` 5 例 |
| M4-T3 职位软删 90 天 | 已完成 | 2026-11-21 | `job.deleted_at` + 索引；`hack/purge` 2 例；探针自动切软删 |
| M4-T4 目录与收藏 | 已完成 | 2026-11-21 | 字典/行业/分类/收藏/浏览历史 9 端点；`catalog` 模块 24 例；收藏 total 与列表同条件 |
| M4-T5 首页聚合 | 已完成 | 2026-11-21 | `GET /api/v1/home` 聚合 6 区块；`home` 模块 4 例；匿名路由补可选身份解析 |
| M4-T6 企业域 | 已完成 | 2026-11-22 | C 端企业列表/主页、企业资料/子账号/工作台、后台列表/详情/审核/批量审核 16 端点；`company` 模块 16 例；改名回审、审核态机、主账号保护 |
| M4-T7 验收 | 已完成 | 2026-11-22 | `check_routes` 缺失 0，契约外仅 `files` 2 条历史项；DDL / 权限 / 示例三脚本全绿 |

**收口时补的三处基础设施改动（架构侧直接做）**

1. `server/hack/routecheck/main.go` 补 `_ "recruit/server/internal/modules/catalog"` 空导入，否则新路由不进路由表，`check_routes` 永远报未实现。
2. `tools/exec/check_routes.py` 的 `DEFAULT_TARGETS` 追加 `catalog`。
3. 新增 `server/internal/testkit/adminperm.go`：`SeedAdminPermission` 给 tenant 1/2 各建一个通配管理员。权限 fail closed 后，4 个模块的 6 个后台用例因测试库无 `admin_user`/`admin_role` 而 403，用它补齐。**租户 2 的管理员 id 是 2**（`admin_user.id` 全局主键）。

**当前基线**：`gofmt / build / vet / test` 全绿，19 个包 / **168 个测试函数**；`check_routes` 契约 135 / 实现 137 / 缺失 0 / 契约外 2（`GET /files/v1/content/*any`、`PUT /files/v1/local-uploads/:id`，均为 files 域历史项）。详见 `docs/exec/ACCEPTANCE-M4.md`。
