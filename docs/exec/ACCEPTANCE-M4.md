# M4 验收报告（缺陷收口与 C 端底座）

> 验收方：架构侧　|　日期：2026-11-21　|　计划：`docs/exec/EXEC-PLAN-M4.md`
> 范围：M4-T1 行政区划、M4-T2 权限细粒度、M4-T3 职位软删 90 天、M4-T4 目录与收藏、M4-T5 首页聚合、M4-T6 企业域、M4-T7 验收
> 上游：`docs/exec/AUDIT-M3.md` §4 P0 缺口 4.1 / 4.2 / 4.3

## 0. 结论

- **M4 七个任务全部关闭**：T1~T3 三项缺陷收口，T4 目录与收藏、T5 首页聚合、T6 企业域、T7 验收。
- `gofmt / go build / go vet / go test` 全绿，19 个包 / **168 个测试函数**全部通过。
- 端点：M4 交付 **27 个契约端点**（T1 1 + T4 10 + T5 1 + T6 16），实现端点 111 → **137**；`check_routes` **缺失 0**。
- 契约外仅 2 条 `files` 域历史项（见 §1），非本轮引入。

## 1. 全量验证结果

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` | 通过 |
| `go vet ./...` | 通过 |
| `go test ./... -count=1 -timeout 900s` | 19 个包全绿，**168 个 `Test` 函数** |
| `python tools/exec/check_routes.py` | 契约 135 / 实现 137 / **缺失 0** / 契约外 2 |
| `python tools/exec/check_routes.py --only companies` | 契约 18 / 缺失 0 |
| `python tools/openapi/validate.py` | 268 端点，引用 / operationId / 路径参数全部有效 |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 62 表 / 874 列 / 283 键，OK |
| `python tools/domain/check_permissions.py` | 159 条（admin 103 / company 35 / platform 21） |

## 2. 缺陷 1：行政区划（AUDIT 4.1）

**问题**：`region` 表不存在，`GET /api/v1/regions` 无实现；`repository/jobpost` 的城市名查询静默降级，职位列表显示 `310100` 而不是「上海」。

**修复**

| 产物 | 说明 |
| --- | --- |
| `docs/db/seed/001_region.sql` | 3351 行（31 省 / 342 市 / 2978 区县），17 条批量 INSERT，幂等 |
| `docs/db/seed/README.md` | 数据来源、层级、规模与加载方式 |
| `tools/db/gen_region_seed.py` | 支持 `--input` 本地文件，否则依次尝试 3 个镜像 |
| `docs/db/ddl/002_global.sql` | 新增全局 `region` 表：`code` UNIQUE、`level`(1/2/3)、`parent_code`、`province_code`、`city_code`，3 个索引 |
| `server/hack/migrate` | 新增 `--seed`，建表后按序执行 `docs/db/seed/*.sql` |
| `server/internal/model/region.go` | `Region` 模型，orm tag 对齐全列 |
| `server/internal/repository/catalog/region.go` | `ListRegions` / `ChildrenOf`，走 `tenantrepo.DB()`，不加租户条件 |
| `server/api/v1/catalog/types.go` | `RegionItem` / `RegionListResult`，省级 `parent_code` 输出 `null` |
| `server/internal/modules/catalog` | 注册 `GET /api/v1/regions`，声明匿名可访问 |
| `server/internal/repository/jobpost` | `CitiesByCodes` 由 `city` 表切到 `region` 表 |

**数据源**：`modood/Administrative-divisions-of-China` 的 `dist/pcas-code.json`（MIT）。直连 raw.githubusercontent 不通，改用 `gcore.jsdelivr.net` 镜像。编码统一补足 6 位，与旧库 `city_code` 对齐。

**验证**：`catalog` 模块 7 例测试全绿；`jobpost` 城市名测试种子同步后 7 例全绿。

## 3. 缺陷 2：职位软删 90 天（AUDIT 4.2）

**问题**：`job` 表无 `deleted_at`，列探针判定走硬删，`DELETE /company/v1/job-posts/{id}` 物理删除，误删不可恢复。

**修复**

| 产物 | 说明 |
| --- | --- |
| `docs/db/ddl/003_tenant.sql` | `job` 加 `deleted_at datetime NULL` + `KEY idx_tenant_id_deleted_at (tenant_id, deleted_at)` |
| `tools/db/gen_schema.py` | `EXTRA_COLUMNS["job"]` / `EXTRA_KEYS["job"]` 同步，重跑后 `001_platform.sql` 零差异 |
| `server/internal/purge/purge.go` | 清理核心：只删「已软删、超期、无 `job_apply`」的职位，有投递的计入 `skipped`；支持 dry-run 与分批 |
| `server/internal/purge/purge_test.go` | 3 例：dry-run 只统计、分批删除并跳过有投递、旧表缺列不动 |
| `server/hack/purge/main.go` | 命令行入口：`--days 90 --dry-run --batch --dsn`，复用 `internal/purge` |

**验证**：探针自动切软删路径，业务代码零改动；sqlite 端到端造 5 条数据 → dry-run `deletable=2, skipped=1` → 实跑分批只删 id=1/5，有投递的 id=2 保留；`go test ./internal/purge ./hack/purge` 全绿。

**保留策略**：删除后 90 天内可恢复（`deleted_at` 置空即可）；90 天后由 `purge` 物理清理；有投递记录的职位**永不物理删除**，保证投递与面试历史可追溯。

## 4. 审计 P0 补项：权限只到 scope 级（AUDIT 4.3）

**问题**：`middleware/permission.go` 只比对 scope，任何 admin token 都能调所有后台接口。

**修复**

| 产物 | 说明 |
| --- | --- |
| `server/internal/authn/permjson.go` | `ParsePermissionJSON`：解析、去重、排序，逻辑与原 `parsePermissionJSON` 逐字一致 |
| `server/internal/modules/auth/helpers.go` | 改为调用 `authn.ParsePermissionJSON`，`/me` 输出语义与顺序不变 |
| `server/internal/repository/permission/repository.go` | `CodesForPrincipal` / `IsBootstrapRole`：租户走 `Model(ctx, ...)` 自动带 `tenant_id`，平台走 `ModelWithoutScope` + `tenant_id=0`；`gcache` 60s，负结果同样缓存 |
| `server/internal/repository/permission/repository_test.go` | 5 例 sqlite 测试：启用角色、`role_id=0`、停用角色、租户隔离、平台账号 |
| `server/internal/middleware/permission.go` | scope 校验后追加 admin/platform 权限码判定；支持 `"*"`；`SetPermissionResolver` 可注入；解析异常 fail closed 并记 Warning；平台 `role_id=0` 引导账号放行并记 Warning |
| `server/internal/middleware/middleware_test.go` | `TestPermissionChecksRoleCodes` 用假 resolver 覆盖 6 个场景，结束后复原 |

**判定顺序**：未绑定权限码 → 放行；未认证 → 401；权限码不在 `permissions.csv` → 403（配置错误）；scope 不符 → 403；admin/platform → 按 `permission_json` 命中 `code` 或 `"*"`，否则 403。`company` / `app` scope 仍只做 scope 比对。

**验证**：`middleware` 7 例、`repository/permission` 5 例、`modules/auth` 16 例（含 `TestAdminLoginAndMe`，断言 `/me` 权限列表顺序）全绿。

### 4.1 顺带修掉的回归：测试夹具缺口

权限改成 fail closed 后，**6 个用例**因测试库没有 `admin_user` / `admin_role` 而 403：

| 包 | 用例 |
| --- | --- |
| `modules/resume` | `TestAdminBlockResume` |
| `modules/jobpost` | `TestCrossTenantIsolation`、`TestStateMachineAndInvalidTransitions`、`TestBatchReviewPartialFailure` |
| `modules/application` | `TestCrossTenantApplyInvisible`、`TestImplicitViewedIdempotent` |
| `modules/interview` | `TestCrossTenantInterviewInvisible` |

**修复**：新增 `server/internal/testkit/adminperm.go` 的 `SeedAdminPermission(t, db)`，为 tenant 1、tenant 2 各建一个 `permission_json = ["*"]` 的管理员（`admin_user.id` 是全局主键，故 tenant 2 的管理员 id 为 2）；4 个模块的 `newEnv` 各加一行调用，`application` / `interview` 的跨租户后台用例改用 `token(2, "2", ScopeAdmin)`。

这是**测试夹具问题，不是生产代码缺陷**：真实租户开通时必须给管理员分配带 `permission_json` 的角色，否则后台确实应当 403（见 §7）。

## 5. M4-T4~T6 端点交付

### 5.1 T4 目录与收藏（10 端点）

| 产物 | 说明 |
| --- | --- |
| `docs/api/openapi/catalog.yaml` | 字典 2（按组读、整组替换）、行业 1、职位分类 1、收藏 3、浏览历史 2、区划 1（T1） |
| `server/internal/modules/catalog` | 33 例（含 T1 的区划 7 例与扩展用例） |
| `server/internal/repository/catalog` | 字典、行业、分类、区划、收藏、浏览历史 |

口径：

- 收藏 `PUT` 幂等，重复收藏返回同一条；取消不存在的收藏仍返回 `204`。
- 收藏列表的 `total` 与列表使用同一组过滤条件，避免“有总数无数据”。
- 浏览历史按 `(tenant_id, user_id, job_id)` 唯一，重复浏览只刷新 `viewed_at`。
- 字典整组替换在单事务内完成，失败回滚，不做“先删后插”的空窗。

### 5.2 T5 首页聚合（1 端点）

- `GET /api/v1/home` 一次返回 `banners / categories / hot_jobs / recommend_jobs / hot_companies / articles` 6 个区块。
- 区块独立降级：单区块查库失败返回空数组并写入 `degraded`，不阻塞首屏；单区块超时 800ms。
- 匿名可访问；带合法 token 时附加登录态字段（收藏、投递状态）。
- `home` 模块 4 例。

### 5.3 T6 企业域（16 端点）

| 分组 | 端点 |
| --- | --- |
| C 端 | `GET /api/v1/companies`、`GET /api/v1/companies/{id}` |
| 企业资料 | `GET/PATCH /company/v1/profile` |
| 子账号 | 列表、创建、修改、停用、重置密码 5 条 |
| 工作台 | `GET /company/v1/dashboard` |
| 后台 | 列表、详情、状态修改、通过、驳回、批量审核 6 条 |

关键决策：

- 企业状态单一链路：`pending_review → active | rejected`，`active ⇄ disabled`，`closed` 只读；认证状态独立走 `auth_status`。
- 企业改名自动回到 `pending_review`（`ResetAuthForRename`），防止“先过审再改名”绕过审核。
- 子账号仅 `is_owner=1` 可管理；主账号不可修改、停用、重置；`DELETE` 为软删除并 bump `token_version`，旧 token 立即失效。
- 后台审核只允许 `pending_review → active | rejected`，其余状态 `409`；`PATCH` 仅接受 `active | disabled`。
- 套餐 `limit=0` 视为不限，`*_remain` 返回 `null`。
- 企业端身份直接取 `principal.Subject` 作为 `company_user.id`，`scope != company` 返回 `403`。
- DDL 补列：`company.admin_remark`、`company_auth.company_type / registered_capital_cent / established_on`；`company_auth` 的 PUT/GET 已实际读写这三列。
- `company` 模块 16 例；期间修正了测试夹具的登录态版本：企业端版本号读库（夹具 `token_version=1`），C 端与后台读缓存（未设置默认 0），token 的 `ver` 必须与之一致。

## 6. 文档更新

- 主规划 `§20.1` 新增 ADR-008（职位软删 90 天）、ADR-009（行政区划内置表）、ADR-010（权限按 `permission_json`）；`§21` 索引补 M3/M4 计划与验收文件；表数改 62。
- `docs/exec/EXEC-PLAN-M4.md` / `TASKS-M4.csv` 新建，T1~T3 标记完成。
- `docs/exec/AUDIT-M3.md` 的三项 P0 缺口对应本节 §2~§4。

## 7. 部署注意（必须做）

1. **租户开通必须写 `admin_role.permission_json`**。`NULL` 或 `[]` 会让该租户全部后台接口 403（fail closed 是有意设计）。具体 SQL 与校验口径见主规划 **§17.1 权限初始化（开通必做）**；`owner` 角色默认写 `["*"]`，分角色时写 `permissions.csv` 中 `scope=admin` 的子集。
2. **权限变更需等缓存过期或主动失效**。仓库层缓存 60s，后台改角色后最长 60s 生效；后续 admin-users 域落地时应调用 `permission` 包的缓存失效接口（当前未导出，M5 补）。
3. **迁移顺序**：`hack/migrate` 先建表，再 `--seed` 灌行政区划；`job.deleted_at` 为可空列，存量库可在线加列，无需回填。
4. **`purge` 需独立定时任务**（建议每日 03:00），默认 `--days 90`，先跑 `--dry-run` 观察 `skipped` 数量。

## 8. 已知限制（挂账）

| # | 项 | 处置 |
| --- | --- | --- |
| 1 | `permission` 缓存无主动失效接口 | M5 随 admin-users 域补 |
| 2 | 行政区划种子 3351 行，随库发布 | 如需精简可只保留 level<=2，脚本支持裁剪 |
| 3 | `purge` 未接调度器 | 部署侧 cron / 定时任务 |
| 4 | 浏览历史写入依赖 jobpost 详情，尚未实现 | T4 |
| 5 | 企业资质仅做状态审核，未接 OCR / 人工材料核验 | 运营侧后续评估 |

## 9. 回归命令

```powershell
cd server
gofmt -l .
go build ./...
go vet ./...
go test ./... -count=1 -timeout 900s

cd ..
$env:PYTHONIOENCODING="utf-8"
python tools/exec/check_routes.py
python tools/openapi/validate.py
python tools/openapi/check_examples.py
python tools/db/check_ddl.py
python tools/domain/check_permissions.py
```
