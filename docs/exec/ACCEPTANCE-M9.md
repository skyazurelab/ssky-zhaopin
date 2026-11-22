# M9 生产加固验收（2026-11-22）

M9 只做上线前的四项生产加固，不新增业务域、不新增契约端点。四项全部完成，回归全绿。

## 1. 交付清单

| # | 项目 | 结果 |
| --- | --- | --- |
| M9-1 | 全局会话吊销收口 | 新增 `internal/session`（`Store`）；`auth.tokenStore` 改为委托；新增全局 `middleware.Session`，登出吊销与登录态版本对**所有已注册路由**生效，解决 M8 遗留 1 |
| M9-2 | 租户状态机闸门 | 新增 `middleware.TenantLifecycle`，落地规划 §16.2：`provisioning` 仅平台端 + 认证会话，`grace` 只读 + 续费/账单，`frozen` 仅平台端 + 只读账单 + 支付回调 |
| M9-3 | Prometheus 指标 | 新增 `internal/metrics`（零依赖文本格式）+ `middleware.Metrics` + `GET /metrics`；默认关闭，按路由模板打标避免高基数 |
| M9-4 | 迁移台账 | 重写 `hack/migrate`：`schema_migration` 台账、SHA-256 checksum 漂移检测、幂等跳过，新增 `--dry-run / --status / --baseline / --seed` |

## 2. 关键设计

- **会话状态独立于业务模块**：`session.Store` 统一保存 access token 的 jti 吊销集合与登录态版本，key 全部带租户前缀；auth 模块只负责写入，全局中间件负责校验，从此不依赖 auth 模块是否先注册路由。
- **中间件顺序**：`Recovery → TraceID → CORS → Response → Tenant → Metrics → Auth → Session → TenantLifecycle → Permission → Audit`。`Session` 必须在 `Auth` 之后、`TenantLifecycle` 之前；`Metrics` 在 `Tenant` 之后才能拿到租户编码。
- **版本校验分端**：企业端读取 `company_user.token_version`，天然支持多实例即时失效；其余端使用 `session.Default()` 的进程内版本。`jti` 吊销对所有端统一生效。
- **租户状态机**：空状态按 `active` 处理，兼容未写 `status` 的存量数据；`disabled / archived` 仍由 `Tenant` 中间件在解析阶段拒绝。认证会话、webhook、支付回调与运维路径始终放行；`grace` 放行安全方法与续费/账单，`frozen` 只保留平台端与只读账单。
- **指标低基数**：标签为 `tenant / method / route / status`，`route` 取 `r.Router.Uri`（如 `/orders/{id}`），不写真实 ID；`status` 归并为 `2xx/3xx/4xx/5xx`；直方图 bucket 为 Prometheus 要求的累计值。
- **迁移 fail closed**：按文件名数字顺序执行；已登记且 checksum 一致的文件跳过；checksum 变化视为漂移并中止，避免生产库定义被静默修改；`--baseline` 只登记不执行，用于已有库接入台账。

## 3. 闸门结果

| 校验 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` / `go vet ./internal/...` | 通过 |
| `go test ./... -count=1 -timeout 1200s` | 全绿，**274** 个测试函数 / **39** 个测试文件（较 M8 新增 11 例 / 4 个文件） |
| `python tools/exec/check_routes.py` | 契约 **272** / 实现 **272** / 缺失 0 / **契约外 0**（`/metrics` 已显式忽略） |
| `python tools/openapi/validate.py` | 24 契约、**272** 端点，全有效 |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 70 表 / 960 列 / 313 键 |
| `python tools/domain/check_permissions.py` | 179 条（admin 123 / company 35 / platform 21），菜单 50 |
| `python tools/openapi/check_capabilities.py` | 0 problem（212 条路径 / 24 项能力） |
| `sdk/go` `go build` / `go vet` | 通过（本轮未改契约，SDK 无需重生成） |
| `sdk/ts` `tsc -p tsconfig.examples.json` | 通过 |

新增测试分布：`internal/session` 4 例、`internal/metrics` 2 例、`internal/middleware` 租户状态机 1 例、`internal/integration` 会话吊销 1 例、`hack/migrate` 台账/漂移/baseline 3 例。

## 4. 已知遗留

1. **会话状态仍是进程内 gcache**：单实例可直接上线；多实例需把 `session.Store` 换成 Redis 实现，方法边界保持不变，调用方无需改动。
2. **非企业端登录态版本不跨实例**：与第 1 项同源；企业端已落库 `token_version`，不受影响。
3. **租户状态推进未自动化**：只落地了访问闸门，`grace → frozen → archived` 的定时推进仍需运营任务或平台操作触发。
4. **指标维度有限**：M12 已补支付回调成功率指标；队列积压、配额使用率、`impersonate` 活跃会话尚未接入。
5. **真实支付渠道**：微信/支付宝适配器仍为骨架，需配置商户号与证书后联调。
6. **`docs/db/schema.md`**：仍为旧库生成结果，M7~M9 增量以 `docs/db/ddl/*.sql` 为准。

## 5. 回归命令

```powershell
cd D:\code\ssky-zhaopin\server
gofmt -w .\internal .\api .\cmd .\hack; gofmt -l .
go build ./...
go vet ./internal/...
go test ./... -count=1 -timeout 1200s
go run ./hack/migrate --dry-run
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\domain\check_permissions.py
python tools\openapi\check_capabilities.py
```

`GET /metrics` 默认返回 404；在 `manifest/config/config.yaml` 设置 `metrics.enabled: true` 后返回 Prometheus 文本。