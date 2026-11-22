# M10 租户生命周期自动化验收（2026-11-22）

M10 只补 M9 遗留的租户状态推进，不新增业务域、不新增契约端点。

## 1. 交付清单

| # | 项目 | 结果 |
| --- | --- | --- |
| M10-1 | 状态推进规则 | 新增 `internal/lifecycle`：`active` 到期 → `grace`（`grace_until = expires_at + 15 天`），`grace` 宽限期满 → `frozen`，注销（`deleted_at`）满 90 天 → `archived` |
| M10-2 | 定时任务 | 新增 `internal/jobs`，用 `gcron` 注册每日 02:00 订阅推进、03:00 归档；`lifecycle.enabled` 默认关闭 |
| M10-3 | 运维补跑 | 新增 `hack/lifecycle`，支持 `--dry-run / --phase / --now / --batch / --dsn`，可由外部调度器调用 |
| M10-4 | 一致性与可观测 | 状态更新与审计同事务；条件更新保证多实例幂等；最近一期订阅同步；新增 `tenant_status_transitions_total{from,to}` 指标 |

## 2. 关键设计

- **纯函数决策**：`decide(row, now)` 只依赖租户时间字段，所有时间统一 UTC；测试可以固定 `now` 做确定性断言。
- **条件更新**：`UPDATE tenant SET status=:to WHERE id=:id AND status=:from`，多实例同时执行也只有一方生效；批次按 `id > cursor` 游标推进，避免重复扫描。
- **软删注意**：GoFrame 对含 `deleted_at` 的表自动追加 `deleted_at IS NULL`，归档查询与更新显式 `Unscoped()`，否则永远查不到注销租户。
- **不改历史订阅**：只更新该租户最新一期 `tenant_subscription`，历史周期保留原状态，续费记录不被污染。
- **审计同事务**：每次推进写一条 `tenant_operation_log`（`actor_type=system`、`actor_name=lifecycle`、`action=tenant.grace|frozen|archived`、含 from/to/grace_until），状态与审计不会脱节。
- **不覆盖平台决策**：`disabled` 是商务/合规决定，自动任务跳过；`archived` 为终态；`expires_at` 为空的租户（如默认租户）不参与到期推进。
- **指标低基数**：只记录起止状态两个标签，不引入租户 ID 等高基数维度。

## 3. 闸门结果

| 校验 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` / `go vet ./internal/... ./hack/... ./cmd/...` | 通过 |
| `go test ./... -count=1 -timeout 1200s` | 全绿，**275** 个测试函数 / **40** 个测试文件 |
| `python tools/exec/check_routes.py` | 契约 **272** / 实现 **272** / 缺失 0 / 契约外 0 |
| `python tools/openapi/validate.py` | 24 契约、272 端点，全有效 |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 70 表 / 960 列 / 313 键 |
| `python tools/domain/check_permissions.py` | 179 条，菜单 50 |
| `python tools/openapi/check_capabilities.py` | 0 problem（212 条路径 / 24 项能力） |

**CLI 冒烟**（sqlite，固定 `now=2026-11-22T12:00:00Z`）：

```text
[to_grace] expired-active (active -> grace, grace_until=2026-12-05 00:00:00)
[to_frozen] expired-grace (grace -> frozen)
[archived] deleted-old (active -> archived)
tenant lifecycle: now=2026-11-22T12:00:00Z dry_run=false to_grace=1 to_frozen=1 archived=1
```

订阅状态同步为 `grace / frozen / expired`，审计记录 3 条 `actor_type=system`；重复执行变更数为 0。

## 4. 已知遗留

1. **进程内调度**：`gcron` 跟随应用进程，多实例会重复触发（条件更新保证结果幂等，但会多一次查询）；生产可只在一个实例开启，或关闭 `lifecycle.enabled` 改用外部调度器执行 `hack/lifecycle`。
2. **物理删除未实现**：归档只改状态；ADR-002 的 90 天后物理删除仍需 `hack/purge` 或独立归档任务。
3. **到期提醒未实现**：`grace` / `frozen` 的短信、微信二次提醒尚未接入通知模块。
4. **会话状态仍为进程内**：M9 遗留，多实例需替换 `session.Store` 为 Redis。
5. **指标维度仍有限**：M12 已补支付回调成功率指标 `payment_notify_total`；队列积压、配额使用率仍未覆盖。

## 5. 回归命令

```powershell
cd D:\code\ssky-zhaopin\server
gofmt -w .\internal .\cmd .\hack; gofmt -l .
go build ./...
go vet ./internal/... ./hack/... ./cmd/...
go test ./... -count=1 -timeout 1200s
go run ./hack/lifecycle --dry-run   # 需可连数据库
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\domain\check_permissions.py
python tools\openapi\check_capabilities.py
```

生产开启方式：`manifest/config/config.yaml` 设置 `lifecycle.enabled: true`；执行窗口由 `advanceCron` / `archiveCron` 控制（服务器本地时区）。