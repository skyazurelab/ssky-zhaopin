# M5 验收：运营、反馈与系统配置

> 验收日期：2026-11-22　|　范围：`banners.yaml`(6) + `feedback.yaml`(12) + `system.yaml`(6)
> 结论：**通过**。193 例测试全绿，契约端点缺失 0，四个校验脚本 0 问题。

## 0. 结论

| 项 | 结果 |
| --- | --- |
| 端点 | 24 / 24 全部接通 |
| 单元与接口测试 | 20 个包、193 例，全绿 |
| `check_routes` | 契约域 159 / 实现 161 / **缺失 0**，契约外仅 `files` 域 2 条历史项 |
| `validate.py` | 268 个端点，引用、operationId、路径参数全部有效 |
| `check_examples.py` | 0 问题 |
| `check_ddl.py` | 63 表 / 888 列 / 286 键，结构有效 |
| `check_permissions.py` | 159 条权限码，全部合法 |

## 1. 端点交付

### 1.1 广告位（6）

- `GET /api/v1/banners`：匿名；`position` 必填；只返回启用且在投放窗口内的素材；`client` 为空只返回 `all`，指定端返回 `all + 该端`；最多 20 条并返回 `server_time`。
- `GET|POST /admin/v1/banners`、`GET|PATCH|DELETE /admin/v1/banners/{id}`：新建默认 `disabled`；`link_type=url` 必须是 HTTPS；`PATCH` 用 `json.RawMessage` 区分“未传”与“传 null”；删除 204。

### 1.2 反馈（6）

- C 端 `GET|POST /api/v1/feedback`、`GET /api/v1/feedback/{id}`：只允许 `scope=app`，按登录主体过滤，他人记录 404。
- 后台 `GET /admin/v1/feedback`、`GET /admin/v1/feedback/{id}`、`POST /admin/v1/feedback/{id}/reply`：支持类型、状态、关键词、SLA、时间筛选；回复写 `reply / replied_at / replied_by`，已关闭再回复返回 409。

### 1.3 投诉（6）

- C 端 `GET|POST /api/v1/complaints`、`GET /api/v1/complaints/{id}`：校验目标存在且属于本租户；已软删职位按不存在处理；匿名投诉仍可在“我的投诉”看到本人记录。
- 后台 `GET /admin/v1/complaints`、`GET /admin/v1/complaints/{id}`、`POST /admin/v1/complaints/{id}/handle`：匿名记录不下发提交人；`same_target_count` 统计近 90 天同对象投诉数；`rejected` 必须 `penalty=none`，`upheld` 必须给出处罚；重复处理 409。

### 1.4 系统支撑（6）

- `GET /api/v1/app-config`：匿名；只读取 `is_public=1` 的配置，密钥类配置不会下发。
- `GET|PATCH /admin/v1/settings`：四组配置（site/contact/recruit/notify），PATCH 为字段级增量，未传字段保持默认值或原值。
- `GET /admin/v1/dashboard`：待审职位、待审企业、待处理投诉、待回复反馈、今日投递、在招职位、活跃企业 + 7 日趋势 + 待办列表。
- `GET /admin/v1/audit-logs`：按 action、target_type、target_id、operator、时间筛选；`detail` 由 summary JSON 解析。
- `GET /admin/v1/tasks/{id}`：异步任务状态查询；跨租户或不存在 404。

## 2. 测试清单

| 模块 | 用例数 | 覆盖点 |
| --- | ---: | --- |
| `banner` | 7 | 生效过滤、位置必填、分页筛选、默认停用、部分更新、删除、跨租户 |
| `feedback` | 12 | 提交校验、只读自己、后台筛选、SLA、回复状态、投诉对象快照、匿名、状态机、跨租户 |
| `system` | 6 | 公共配置白名单、默认值与增量更新、校验错误、看板计数与趋势、审计筛选、任务查询 |

全仓测试函数由 168 增至 **193**。

## 3. 数据结构变更

| 表 | 变更 |
| --- | --- |
| `feedback` | 新增 `internal_note varchar(1000)`，后台内部备注不对外 |
| `report` | 新增 `target_title varchar(200)`（目标标题快照）、`internal_note varchar(1000)` |
| `async_task` | 新增表：任务 ID（ULID）、类型、状态、进度、结果地址、失败原因、可重试、时间戳 |

> 注意：`tools/db/gen_schema.py` 会从旧 PHP 库重新生成 `docs/db/ddl/`，会覆盖手工增量列；后续改动 DDL 后不要直接跑该脚本，需同步维护生成器或补齐补丁。

## 4. 权限映射

契约中的 `*.read/write` 与 `permissions.csv` 的 `资源.动作` 尚未统一，本轮映射如下，M6 统一改造：

| 契约 | 实现 |
| --- | --- |
| `banner.read/create/delete` | `banner.list` / `banner.update` |
| `feedback.read` | `feedback.list` |
| `feedback.update` | `feedback.reply` |
| `complaint.read` | `complaint.list` |
| `setting.read` / `setting.write` | `setting` / `setting.update` |
| `dashboard.read` | `dashboard` |
| `audit.read` | `audit_log` |
| `task.read` | `task.view` |

## 5. 已知限制

- `admin_operation_log` 无 `user_agent` 列，审计响应中该字段恒为 `null`；补列放 M6。
- 租户配置的 `updated_by` 暂不返回（`setting` 表无操作人列）。
- `async_task` 本期只有查询入口；导出、批量通知等创建方在 M6 接入后补齐。
- 异步任务表的 `id` 为 `char(26)` ULID，创建方必须自行保证唯一。

## 6. 复跑命令

```powershell
cd server
gofmt -w .\internal .\api .\cmd .\hack; gofmt -l .
go build ./...; go vet ./internal/...
$env:RECRUIT_JWT_SECRET="test-secret"; go test ./... -count=1 -timeout 900s
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\domain\check_permissions.py
```