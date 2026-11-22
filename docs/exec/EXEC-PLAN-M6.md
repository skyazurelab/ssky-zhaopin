# 开发执行计划（M6 内容运营与租户治理）

> 制定：架构侧　|　执行：主会话串行实现，边写边验
> 工作区：`D:\code\ssky-zhaopin`，代码落地 `server/`
> 版本：v1.0 / 2026-11-22
> 上游：`docs/exec/ACCEPTANCE-M5.md`（M5 已完成，193 例测试全绿）

## 0. 执行方式

| 项 | 约定 |
| --- | --- |
| 本轮目标 | 清空 `check_routes --all` 中除 `orders`、`platform` 外的全部缺口 |
| 排序 | T1 内容审核 → T2 资讯 → T3 招聘会 → T4 协议 → T5 管理员与角色 → T6 运营活动 → T7 验收 |
| 交付判据 | 每个任务 `gofmt` 无输出、`go build ./...`、`go vet ./internal/...` 通过、本域测试全绿 |
| 全局判据 | `check_routes` 缺失 0（含新域）、`validate.py`/`check_examples.py`/`check_ddl.py`/`check_permissions.py` 全 0 |
| 不做 | 不派子 Agent，不再问“要不要继续”，按序干完 |

## 1. 范围

| 契约 | 端点 | 任务 | 说明 |
| --- | ---: | --- | --- |
| `moderation.yaml` | 10 | T1 | 人工审核队列 + 敏感词库 |
| `articles.yaml` | 9 | T2 | 资讯 C 端 2 + 后台 7 |
| `job-fairs.yaml` | 9 | T3 | 招聘会 C 端 4 + 后台 5 |
| `agreements.yaml` | 8 | T4 | 协议 C 端 2 + 后台 6 |
| `admin-users.yaml` | 11 | T5 | 管理员 5 + 角色 5 + 菜单 1 |
| `activities.yaml` | 15 | T6 | 直播 7 + 红包 6 + 分销 2（有余量则做） |
| **合计** | **62** | | 剩余 `orders`(18) + `platform`(29) 留 M7 |

## 2. 技术约定（M6 增量）

- **审核队列表**：新增 `moderation_task`（人工队列），`moderation_log` 保留为敏感词命中日志，两者不混用。
- **审核动作**：`approve/reject` 只允许 `pending → approved|rejected`，重复操作 `409`；通过后按 `target_type` 回调对应域状态（职位上架、企业生效、文章发布），未实现域只记记录不越权改表。
- **权限码**：契约里的 `x-permission` 直接落 `docs/domain/permissions.csv`（`资源.动作` 风格），新增 12 条后重跑 `hack/gen-permissions`。
- **软删除**：有 `deleted_at` 的表一律 `Unscoped() + Where("deleted_at IS NULL")`，禁止依赖 GoFrame 自动软删。
- **C 端身份**：`scope != app` 返回 403；`Subject` 取最后一个 `:` 之后的数字作为用户 ID。
- **幂等**：报名、领取、签到类写接口以 `(tenant_id, 业务键, user_id)` 唯一约束兜底，重复提交返回既有记录而非 409。

## 3. 任务分解

### M6-T1 内容审核（10 端点）

写集：`server/api/v1/moderation/**`、`server/internal/modules/moderation/**`、`server/internal/repository/moderation/**`、`server/internal/model/moderation.go`、DDL 增量、权限码。

- 队列：默认 `pending`，`target_type` 逗号多选，`priority` 降序 + `created_at` 升序；支持 `keyword` 模糊 `target_title`。
- 记录：支持 `target_type/target_id/status/reviewer_id/created_from/created_to`，用于单对象反查。
- 敏感词：`keyword` 租户内唯一，重复创建 `409`；`PATCH` 增量；`DELETE` 硬删；`export` 不做。
- 导入：`text` 按行切分或 `items` 数组，`merge` 覆盖、`skip` 跳过；返回 `{created,updated,skipped,invalid[]}`，单词上限 50 字。
- 测试：`POST /test` 只读匹配，返回 `action`（有 `block` 命中即 `block`，否则 `review`/`pass`）与 `positions`，不写库、不累加 `hit_count`。

验收：10 端点接通；≥8 例测试，覆盖队列排序、状态机 409、跨租户 404、重复词 409、导入去重、测试接口不落库。

### M6-T2 资讯（9 端点）

- C 端：只返回 `published`，按 `is_top` 降序 + `published_at` 降序；列表不返回正文；详情 `view_count + 1`。
- 后台：`draft/published/offline` 三态；新建默认 `draft`；`publish` 写 `published_at`（已发布重发不覆盖首次时间）；`offline` 只允许从 `published`。
- 删除：硬删，已发布需先下线（`409`）。

### M6-T3 招聘会（9 端点）

- C 端：只返回 `status=published` 且 `end_at >= now()`；`city_code` 过滤；报名写 `event_signup`（`biz_type=job_fair`），重复报名返回既有记录。
- 后台：`draft/published/closed`；`signups` 分页返回报名人摘要与联系方式。

### M6-T4 协议（8 端点）

- C 端：`GET /api/v1/agreements` 返回当前生效版本清单（`code/title/version/effective_at/requires_consent`）；`/{code}` 返回正文，仅 `published`。
- 后台：`code` 租户内唯一；`publish` 写 `effective_at`；`DELETE` 仅允许 `draft`。

### M6-T5 管理员与角色（11 端点）

- 管理员：`username` 租户内唯一；创建时 `password` 必填（≥8 位），落 `bcrypt`；不可删除自己、不可停用最后一个启用中的超管。
- 角色：`code` 租户内唯一；`permission_json` 必须是已知权限码数组；更新角色后写 `permission_revision` 递增，旧 token 由中间件按 `ver` 拒绝（本任务只落库与接口）。
- 菜单树：按 `admin_menu` 组装两层，`status=enabled`，按 `sort` 升序；`permissions/tree` 返回 `permissions.csv` 全量树。

### M6-T6 运营活动（15 端点，择机）

- 直播：C 端列表/详情/预约；后台增改查。
- 红包：C 端列表/领取，后台增改查；领取用 `red_packet_claim` 唯一键防重。
- 分销：`GET /api/v1/distribution` 返回当前用户邀请码与统计；记录分页；后台全量记录。

### M6-T7 验收

- `check_routes.py` 默认域扩到 `moderation/articles/job-fairs/agreements/admin-users`（T6 完成再加 `activities`）。
- 五脚本 + 全量测试跑一遍，结果写 `docs/exec/ACCEPTANCE-M6.md`。
- 主规划 §12/§19 登记新增文件与端点数。

## 4. 数据库增量

新增 `docs/db/ddl/004_m6.sql`：

- `moderation_task`：`id/tenant_id/target_type/target_id/target_title/priority/status/submitter_type/submitter_id/submitter_name/snapshot_json/reason/note/reviewer_id/reviewed_at/created_at/updated_at`，索引 `(tenant_id,status,priority,created_at)`、`(tenant_id,target_type,target_id)`、`(tenant_id,created_at)`。

其余表复用现有 DDL，只补索引或注释，不改列。

## 5. 权限码增量

`docs/domain/permissions.csv` 追加（父级沿用既有 menu）：

- `moderation.read`、`moderation.review`
- `sensitive_word.read`
- `article.read`、`article.create`、`article.delete`
- `job_fair.read`、`job_fair.create`
- `agreement.read`、`agreement.create`、`agreement.delete`
- `admin_user.read`、`role.read`
- `live_room`、`live_room.read/create/update`、`red_packet`、`red_packet.read/create/update`、`distribution`、`distribution.read`（T6）

## 6. 执行记录

| 时间 | 任务 | 结果 |
| --- | --- | --- |
| 起始 | 计划落地 | `EXEC-PLAN-M6.md` + `TASKS-M6.csv` |
| 2026-11-22 | T1 内容审核 | 10 端点接通，`moderation` 9 例通过；`moderation_task` + 敏感词导入 + 只读测试接口 |
| 2026-11-22 | T2 资讯 | 9 端点接通，`article` 7 例通过；三态机 + 首发时间不覆盖 + 硬删前置校验 |
| 2026-11-22 | T3 招聘会 | 9 端点接通，`jobfair` 5 例通过；报名复用 `event_signup` 幂等 |
| 2026-11-22 | T4 协议 | 8 端点接通，`agreement` 6 例通过；多版本模型 + 预约生效 + 历史回看 |
| 2026-11-22 | T5 管理员与角色 | 11 端点接通，`adminusers` 6 例通过；多角色并集、超管保护、权限缓存失效 |
| 2026-11-22 | T6 运营活动 | 15 端点接通，`activity` 8 例通过；直播状态机、红包唯一键、分销统计 |
| 2026-11-22 | T7 验收 | 五脚本 0 问题；全仓 229 例全绿；`check_routes` 缺失 0；报告见 `ACCEPTANCE-M6.md` |