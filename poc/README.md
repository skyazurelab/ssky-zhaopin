# GoFrame 多租户 PoC

验证四件事：域名解析租户、JWT 携带 `tid` 且与上下文强校验、repository 层强制 `tenant_id`、跨租户读写不可见。

## 运行

```powershell
cd poc
go run .
```

默认端口 8000，sqlite 文件在 `poc/data/poc.db`，首次启动自动建表并写入两个租户：

| 租户 | 域名 | 初始职位 |
| --- | --- | --- |
| default | localhost | Go 后端工程师 / 前端工程师 |
| acme | acme.local | 产品经理 |

## 一键验证

另开一个终端：

```powershell
cd poc
powershell -NoProfile -ExecutionPolicy Bypass -File .\demo.ps1
```

脚本会登录两个租户、核对列表隔离、验证跨租户 token 返回 401、跨租户职位返回 404，并在 acme 写入一条职位后确认 default 不受影响。

## 关键实现

| 文件 | 作用 |
| --- | --- |
| `internal/middleware` 等价物 `internal/api/router.go` | Host / `X-Tenant` 解析租户，JWT `tid` 强校验 |
| `internal/repo/db.go` | `Model(ctx, table)` 自动追加 `tenant_id`；`Insert` 强制写入 |
| `internal/tenant/tenant.go` | 上下文与 `t{tid}:` key |
| `internal/auth/jwt.go` | HS256 签发与校验，拒绝过期与算法替换 |
| `internal/repo/job_test.go` | 双租户隔离测试 |

## 测试

```powershell
go test ./...
```

- `TestTenantIsolation`：A/B 各自写入后，列表只含本租户；A 读 B 的 id 返回空。
- `TestInsertRequiresTenant`：无租户上下文拒绝写入。
- JWT：过期 token 被拒。

## 与正式工程的差距

- 平台表查询（`tenant`）直接走 `repo.DB()`，正式工程应收口到 `internal/repository/platform`，并只允许访问平台表。
- 未接 Redis、限流、审计双写、impersonate；按规划 §3~§5 后续接入。
- sqlite 仅用于 PoC，正式库为 MySQL 8，`recruit_saas` 独立库。
- 响应统一 HTTP 200 + `{code,msg,data}`，与旧前端契约一致；不要用 `WriteStatus` 写状态码，否则会污染响应体。
