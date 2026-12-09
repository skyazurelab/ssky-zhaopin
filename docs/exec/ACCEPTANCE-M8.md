# M8 收口验收（2026-11-22）

M8 只做「M7 验收遗留项收口」，不新增业务域。五项全部完成，闸门全绿。

## 1. 交付清单

| # | 项目 | 结果 |
| --- | --- | --- |
| M8-1 | 代登录票据兑换 | 新增 `POST /admin/v1/auth/impersonate`、`POST /company/v1/auth/impersonate`；票据隔离、一次性消费、只读会话、双侧审计 |
| M8-2 | 支付渠道与对账 | 新增 `internal/payment`（Provider / Registry，Mock 默认，微信/支付宝 fail closed）；`hack/reconcile` 支持 `-fix` 幂等补结算 |
| M8-3 | 全局区划字典 | 新增 `internal/repository/region`；catalog/company/jobpost 三处查询统一委托；`ByCodes` 不过滤停用区划 |
| M8-4 | 权限版本吊销 | token 增加 `pver` 权限指纹，全局 `middleware.Auth` 比对；角色权限变更后旧 token 立即 401 |
| M8-5 | `files` 路由对齐契约 | 两条 `local` 驱动内部路由收编进 `files.yaml`（`x-internal: true`），契约外路由归零 |

## 2. 关键设计

- **代登录**：票据按租户隔离，目标不匹配按 404 处理防探测；`status='issued'` 原子消费；过期惰性置 `expired`；只读会话拒绝非安全方法。（2026-12-05 变更：由「不下发 refresh token」改为签发可轮换的只读 refresh token，刷新不延长总时长，见 `docs/exec/VERIFY-JOINT-2026-12-04.md` §10）
- **支付**：`Provider` 接口收口预支付、验签、解析回调、查询、退款；真实渠道缺配置时返回 `ErrNotConfigured` 并列出缺失环境变量，绝不静默降级到 Mock。
- **区划**：直接读全局库（`tenant.DB()`），不走 `tenant.Model`，避免自动追加租户条件；`ByCodes/Names` 故意不过滤 `status`，保证历史订单与职位仍能展示名称。
- **权限指纹**：`FNV-1a64(排序后的 role_id + permission_json)`，不依赖数据库返回顺序；登录、刷新、代登录签发时写入，权限缓存清理后立即生效；未用计数器，避免漏写递增。
- **files**：内部路由在 SDK 生成器与 Mock 中按 `x-internal` 跳过，不进入客户端 SDK。

## 3. 闸门结果

| 校验 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` / `go vet ./internal/...` | 通过 |
| `go test ./... -count=1` | 全绿，263 个测试函数 / 35 个测试文件 |
| `python tools/exec/check_routes.py` | 契约 **272** / 实现 **272** / 缺失 0 / **契约外 0** |
| `python tools/openapi/validate.py` | 24 契约、**272** 端点，全有效 |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 70 表 / 960 列 / 313 键 |
| `python tools/domain/check_permissions.py` | 179 条（admin 123 / company 35 / platform 21），菜单 50 |
| `python tools/openapi/check_capabilities.py` | 0 problem（212 条路径 / 24 项能力） |
| `sdk/go` `go build` / `go vet` | 通过，269 个强类型方法 |
| `sdk/ts` `tsc -p tsconfig.examples.json` | 通过 |

端点预算由 270 调整为 **272**：增加的 2 条是 `local` 存储驱动的内部路由，不是新业务能力；切 OSS 后随之下线。

## 4. 已知遗留

1. **jti 吊销覆盖范围**：`auth` 模块的登出吊销只在 auth 路由生效，业务域尚未接入；access token 有效期 2 小时，影响有限，建议与统一会话中间件一起收口。
2. **发票文件生成与下载**：依赖电子发票服务商，未实现。
3. **旧库迁移与切流**：`hack/migrate`、`hack/purge` 已在位，缺真实快照与双跑演练。
4. **真实支付渠道**：微信/支付宝适配器为骨架，需配置商户号与证书后联调。
5. **`docs/db/schema.md`**：仍为旧库生成结果，M7/M8 增量以 `docs/db/ddl/*.sql` 为准。

## 5. 回归命令

```powershell
cd D:\code\ssky-zhaopin\server
gofmt -w .\internal .\api .\cmd .\hack; gofmt -l .
go build ./...
go vet ./internal/...
go test ./... -count=1 -timeout 1200s
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\domain\check_permissions.py
python tools\openapi\check_capabilities.py
```
