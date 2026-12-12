# 求职者管理（后台）验收报告

> 日期：2026-12-12
> 范围：`/admin/v1/job-seekers` 三端点、后台“求职者管理”列表/详情页、封禁联动
> 结论：后端与前端均已就绪，可按 `008_jobseeker.sql` 增量上线

## 1. 交付物

| 层 | 内容 |
| --- | --- |
| 契约 | `docs/api/openapi/job-seekers.yaml`（列表 / 详情 / 状态变更），权限码 `user.list`、`user.view`、`user.status` |
| 后端 | `server/api/v1/jobseeker`、`server/internal/repository/jobseeker`、`server/internal/modules/jobseeker` |
| 前端 | `views/recruit/JobSeekers.vue`、`JobSeekerDetail.vue`、`dict/profile.ts`、`router/routes.ts`、`stores/menu.ts` 兜底菜单 |
| SDK | `sdk/ts/src/job-seekers.ts`、`sdk/go/client/job_seekers.go`、`sdk/go/dto/job_seekers.go`（由契约生成） |
| 数据库 | `docs/db/ddl/008_jobseeker.sql`（`user_status_log`，独立增量，未改 003） |
| 菜单 | `adminusers/service.go` 招聘管理 ID 25 → `/recruit/job-seekers` |

## 2. 本轮修复

| 问题 | 处理 |
| --- | --- |
| 封禁未踢下线 | 封禁前 `session.BumpVersion(ScopeApp, id)`，Session 中间件按 `ver` 拒绝旧 access；refresh 侧 `status != active` + `ver` 双重校验 |
| 封禁失败被静默吞掉 | 版本提升失败直接 500 返回，不再出现“状态已禁用但 token 仍可用”；状态日志写失败落 `g.Log` |
| 默认简历取错 | 按项目约定 `is_default DESC, id ASC`，且过滤 `status='active'` |
| 封禁用户简历仍进人才库 | `resume.ListTalents` / `GetTalent` 增加 `user.status` 条件（账号解封后自动恢复可见） |
| 状态变更非原子 | `WHERE id AND status=oldStatus` 条件更新，0 行返回 409 |
| 新表塞进 003 触发 checksum 漂移 | 拆到 `008_jobseeker.sql`，003 恢复为原文件（逐字节一致） |
| 菜单上线但无页面 | 两个页面落地并注册路由，`REGISTERED_PATHS` 可命中 |
| 契约改了 SDK 没生成 | 重新执行 `gen_ts.py` / `gen_go.py` / `gen_go_client.py` |

## 3. 验证结果

| 项 | 命令 | 结果 |
| --- | --- | --- |
| 格式 | `gofmt -l ./api ./internal ./cmd ./hack` | 无输出 |
| 构建 / 静态检查 | `go build ./...`、`go vet ./...` | 通过 |
| 后端全量（SQLite） | `go test ./...` | 全部通过 |
| 后端全量（MySQL 8.4） | `RECRUIT_TEST_DRIVER=mysql go test ./internal/...` | 全部通过 |
| 契约路由 | `python tools/exec/check_routes.py` | 契约 289 = 实现 289 |
| SDK TS | `tsc -p sdk/ts/tsconfig.examples.json` | 通过 |
| SDK Go | `go build/vet/test ./...`（`sdk/go`） | 通过 |
| 前端 | `npm run typecheck`、`npm run build` | 通过 |
| 迁移 | `migrate --dry-run` / `--status` | 8 个文件 83 条语句；本地库 applied=8 pending=0 drift=0 |

## 4. 浏览器实测（本地 dev：后端 :8031 + 前端 :5173）

以 `admin` 登录演示租户后：

1. 菜单“招聘管理 → 求职者管理”可进入，列表显示汇总卡（当前筛选 1 人 · 正常 1 · 有简历 1）。
2. 关键词“张小明”查询命中 1 条，URL 带上 `keyword`，计数同步刷新。
3. 封禁弹窗输入 1 个字被拦截（“请填写至少 2 个字的说明”），改为“验收测试：违规内容”后封禁成功，提示“已封禁…该账号已强制下线”，行状态变“已封禁”、计数变为正常 0 / 已封禁 1。
4. 详情页展示账号与默认简历（简历名、状态、学历、工作年限、求职状态、简历总数 1 份），解封后状态回到“正常”。
5. 审计日志记录三次请求，`permission_code` 分别为 `user.list`、`user.view`、`user.status`；`user_status_log` 写入 active→disabled（含原因）与 disabled→active 两条。

## 5. 上线注意

- 只新增 `008_jobseeker.sql`；已执行过 003 的库直接 `migrate` 即可，不会再报 checksum 漂移。
- 曾被临时版本 003 登记过 checksum 的环境，需把 `schema_migration` 中 `003_tenant.sql` 的 checksum 改回原文件值（本地开发库已按此修复）。
- 封禁依赖共享缓存：多实例部署须配置 `cache.driver=redis`，否则各实例版本号不共享。

## 6. 未纳入本期

- 封禁/解封记录暂无查询端点，后台详情页不展示历史（数据已落 `user_status_log`）。
- `user.update` 权限码存在但未提供编辑端点，本期不支持后台改资料。
