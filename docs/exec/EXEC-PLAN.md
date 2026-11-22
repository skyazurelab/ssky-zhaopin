# 开发执行计划（M0 骨架 + M1 认证 / 职位）

> 制定：架构侧；执行：deepseek harness（Claude Code · `auto/deepseek-v4.1-flash`）
> 工作区：`D:\code\ssky-zhaopin`，代码落在 `server/`
> 版本：v1.0 / 2026-11-20

## 0. 执行方式

| 项 | 约定 |
| --- | --- |
| 计划归属 | 本文件由架构维护，执行方只读 |
| 代码位置 | 新建 `server/`，不改 `docs/`、`sdk/`、`poc/`、`tools/` |
| 任务编排 | T1 串行（阻塞）→ T2 / T3 并行 → T4 验收 |
| 交付判据 | 每个任务必须 `go build ./... && go vet ./... && go test ./...` 全绿 |
| 契约来源 | `docs/api/openapi/*.yaml` 是唯一事实源，字段名、状态值、错误码一律以契约为准 |
| 表结构来源 | `docs/db/schema.md` 与 `docs/db/ddl/*.sql`，不得自行改列名 |

## 1. 范围

**在范围**：可运行的多租户后端骨架、认证域、职位域，含隔离测试。

**不在范围**（本期不写）：数据库迁移的存量数据导入（等 C-02）、支付与退款、真实短信/微信网关（本期出接口 + Mock 实现）、前端、平台后台业务功能。

## 2. 技术约定

- module：`recruit/server`，Go 1.25，GoFrame `v2.10.5`。
- 目录沿用规划 §2；每域自成包：`internal/modules/{auth,jobpost}`。
- 响应信封：`{code,msg,data,trace_id}`，`code=0` 成功；错误码 `40001/40101/40301/40401/40901/42201/42901/50001`；`204` 不带信封。
- 分页：`{list,total,page,page_size}`，默认 20、上限 100。
- 金额整数分（`*_cent`），时间 RFC3339 带时区、库内 UTC。
- 租户解析优先级：`Host → tenant_domain.host` > `X-Tenant: code` > `appid` 反查 > 默认 `tenant_id=1`；`/t/{code}` 仅在 `debug` 配置下启用。
- JWT claims：`tid,sub,scope,ver,jti,exp`；access 2h、refresh 30d 一次性轮换；解析后 `tid` 必须等于上下文 `tid`，否则 401。
- `g.DB()` 只允许出现在 `internal/repository/**`；其余层用 repository 方法。
- 测试库用 sqlite（`github.com/gogf/gf/contrib/drivers/sqlite/v2`），每个包在自己的 `_test.go` 里建表，不共享 fixture；生产配置为 MySQL 8。

**模块自注册（避免并行任务改同一文件）**：T1 提供

```go
// internal/bootstrap/registry.go
package bootstrap
func Register(name string, fn func(r *ghttp.RouterGroup))  // 供模块 init() 调用
func Build(r *ghttp.RouterGroup)                          // cmd 调用，按注册顺序装配
```

模块包在自己的 `init()` 里 `bootstrap.Register("auth", Register)`，`cmd` 只做 `_ "recruit/server/internal/modules/auth"` 空导入。**T2 / T3 不得修改 `cmd/`、`bootstrap/`、`middleware/`。**

## 3. 任务分解

### T1 骨架（阻塞，必须先完成）

写集：`server/**`，`internal/modules/**` 除外。

1. `go.mod`、`cmd/main.go`（`Recovery → TraceID → CORS → Tenant → Auth → Permission → Audit`）。
2. `manifest/config/config.yaml`：server / logger / database(MySQL 生产、sqlite 测试) / redis 占位。
3. `internal/middleware`：`trace.go`（生成 ULID、注入 ctx、回写 `trace_id`）、`response.go`（统一信封 + 错误码映射）、`tenant.go`、`auth.go`、`permission.go`（先按权限码表读 `docs/domain/permissions.csv` 的占位实现）、`audit.go`（结构化日志）。
4. `internal/repository/tenant/model.go`：`Model(ctx,table)` / `ModelWithoutScope(ctx,table)`，自动 `where tenant_id` 与插入填充。
5. `hack/migrate/main.go`：按 `001_platform.sql → 002_global.sql → 003_tenant.sql` 顺序执行，支持 `--dry-run`。
6. `GET /healthz`、`GET /readyz`。
7. 测试：租户隔离（A 查不到 B）、无租户上下文拒绝写入、信封与 `trace_id` 存在性。

验收：`cd server && go build ./... && go vet ./... && go test ./...` 全绿；`go run ./cmd` 起服务后 `curl localhost:8000/healthz` 返回 `code:0`。

### T2 认证域（与 T3 并行）

契约：`docs/api/openapi/auth.yaml`（23 端点）。写集：`server/api/v1/auth/**`、`server/internal/modules/auth/**`。

要点：

- 短信登录 `POST /api/v1/auth/sms-code` + `POST /api/v1/auth/login`（手机号 + 验证码），微信 `POST /api/v1/auth/wechat-login`（code 换 openid 走 Mock 网关）。
- refresh 一次性轮换、登出吊销 `jti`、`GET /api/v1/auth/me` 返回权限码与资料。
- 企业端 `POST /company/v1/auth/login`、平台端 `POST /platform/v1/auth/login`，账号表分别为 `user` / `company_member` / `admin_user`。
- 改密 `PUT /api/v1/auth/password`、资料 `GET|PUT /api/v1/auth/profile`。
- 验证码与失败次数走 `gcache` 内存实现，key 前缀 `t{tid}:`。
- 测试：三条登录链路、token 的 `tid` 与上下文不一致返回 401、refresh 二次使用失败、跨租户同手机号互不可见。

### T3 职位域（与 T2 并行）

契约：`docs/api/openapi/job-posts.yaml`（19 端点）。写集：`server/api/v1/jobposts/**`、`server/internal/modules/jobpost/**`。

要点：

- 单一 `status`：`draft/pending_review/published/rejected/offline/closed/expired`；编辑已发布职位回到 `pending_review`。
- C 端 `GET /api/v1/job-posts`、`GET /api/v1/job-posts/{id}` 匿名可访问；详情聚合企业摘要与收藏、投递状态（本期返回占位空值，字段齐全）。
- 企业端 8 个动作 + 后台单条审批 `/{id}/approve|reject|offline` 与批量 `POST /admin/v1/job-post-reviews`（逐条返回结果）。
- `refresh` 带 `Idempotency-Key`，同 key 24 小时内返回首次结果。
- 测试：跨租户列表隔离、A 的 token 访问 B 的职位 404、状态机非法迁移 409、批量审核部分失败时逐条结果正确。

### T4 验收（架构侧执行）

1. 三份回归：`go build/vet/test`、`python tools/openapi/validate.py`。
2. 端点核对：实现的路由 vs `docs/api/openapi/job-posts.yaml`、`auth.yaml`，差异写入 `docs/exec/ACCEPTANCE.md`。
3. 冒烟：双租户各建一条职位，验证互不可见；跨租户 token 返回 401/404。

## 4. 闸门

| 闸门 | 条件 |
| --- | --- |
| G1 | T1 全绿且 `/healthz` 可用 |
| G2 | T2 / T3 全绿，隔离测试通过 |
| G3 | T4 端点核对无 P0 缺口 |
| G4 | 进入业务域铺开（简历、投递、面试）需 C-01 / C-02 / C-05 落定 |

## 5. 风险与回退

- 并行任务改到同一文件：已用 `bootstrap.Register` 自注册规避，若仍冲突，改串行执行。
- 本机无 MySQL：测试统一 sqlite；迁移脚本只做语法与顺序校验，真实执行放到部署环境。
- 执行方偏离契约：以 `validate.py` + 端点核对为硬判据，不合格单点返工，不整体重来。

## 6. 执行结果（2026-11-20）

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| T1 骨架 | 已验收 | 55 个 Go 文件可编译；`/healthz` 200；中间件顺序与规划一致 |
| T2 认证域 | 已验收 | `auth.yaml` 23/23 端点；11 个域测试 + 4 个资料测试全绿 |
| T3 职位域 | 已验收 | `job-posts.yaml` 19/19 端点；7 个域测试全绿 |
| T4 验收 | 已完成 | 见 `docs/exec/ACCEPTANCE.md`；`check_routes.py` 缺失 0 |

闸门：G1 / G2 / G3 通过；G4（下一批业务域）仍等 C-01 / C-02 / C-05。

新增回归工具：`server/hack/routecheck`（导出已注册路由）+ `tools/exec/check_routes.py`（与契约比对，缺失即非零退出）。
