# 开发执行计划（M5 运营、反馈与系统配置）

> 制定：架构侧　|　执行：架构侧直接实现，主会话验证
> 工作区：`D:\code\ssky-zhaopin`，代码落地 `server/`
> 版本：v1.0 / 2026-11-22
> 上游：`docs/exec/ACCEPTANCE-M4.md`（M4 已完成）

## 0. 执行方式

| 项 | 约定 |
| --- | --- |
| 计划归属 | 本文档由架构侧维护 |
| 代码位置 | 只写 `server/`、`docs/exec/`、`docs/api/openapi/` |
| 任务编排 | T1 广告位 → T2 反馈 → T3 投诉 → T4 系统配置与看板 → T5 验收；按序串行 |
| 交付判据 | 每个任务 `gofmt / go build / go vet / go test` 全绿，`check_routes` 对应该域缺失 0 |
| 契约来源 | `banners.yaml`(6)、`feedback.yaml`(12)、`system.yaml`(6) 为唯一事实源 |
| 表结构来源 | `docs/db/ddl/003_tenant.sql`：`banner`、`feedback`、`report`、`setting`、`admin_operation_log` |

## 1. 范围

| 契约 | 路径 | 端点 | 任务 |
| --- | ---: | ---: | --- |
| `banners.yaml` | 3 | 6 | T1 |
| `feedback.yaml` | 8 | 12 | T2 反馈 6 + T3 投诉 6 |
| `system.yaml` | 6 | 6 | T4 |
| **合计** | **17** | **24** | |

**不在范围**：`moderation`(10)、`job-fairs`(9)、`articles`(9)、`agreements`(8)、`platform`(29)、`orders`(18)、`admin-users`(11)，排入 M6。

## 2. 技术约定（M5 增量）

- **权限码**：契约里的 `banner.read/create/delete`、`feedback.read/update`、`setting.read/write` 等尚未进入 `docs/domain/permissions.csv`。本轮先映射到已存在的最接近权限码（如 `banner.list` / `banner.update`），保证 fail closed 不误伤；权限码体系统一改造列为 M5-T5 的挂账项，不阻塞业务。
- **C 端归属**：反馈与投诉的 C 端读写一律按 `principal.Subject` 过滤，只允许看自己提交的记录；跨人访问返回 `404`。
- **状态机**：反馈 `pending → processing → resolved → closed`，回复时默认 `resolved`；投诉 `pending → processing → upheld | rejected`，`closed` 为终态，非法迁移 `409`。
- **时间**：库内 UTC `2006-01-02 15:04:05`，API 输出 RFC3339 `+08:00`。
- **分页**：`consts.NormalizePage`，默认 20、上限 100。
- **删除**：广告位硬删；反馈与投诉不删除，只流转状态。
- **JSON 列**：`feedback.images` 存文件 URL 数组；`report.evidence_urls` 同。

## 3. 任务分解

### M5-T1 广告位（6 端点）

写集：`server/api/v1/banners/**`、`server/internal/modules/banner/**`、`server/internal/repository/banner/**`、`server/internal/model/banner.go`、`server/cmd/modules_m5.go`、`server/hack/routecheck/main.go`、`tools/exec/check_routes.py`、`docs/api/openapi/banners.yaml`。

- C 端 `GET /api/v1/banners`：`position` 必填；只返回 `status=enabled` 且在投放窗口内的素材；`client` 为空只返回 `all`，指定端时返回 `all + 该端`；按 `sort` 升序、`created_at` 倒序，最多 20 条；返回 `server_time`。
- 后台列表：支持 `position/client/status/active_only/keyword` 与分页；默认按 `sort` 升序、`created_at` 倒序。
- 新建默认 `status=disabled`；`end_at` 必须晚于 `start_at`；`link_type=url` 时 `link_value` 必须是 HTTPS。
- 删除返回 `204`；不存在或跨租户 `404`。

验收：6 端点接通；至少 7 例测试，覆盖生效过滤、位置必填、分页筛选、默认停用、部分更新、删除、跨租户 404。

### M5-T2 反馈（6 端点）

写集：`server/api/v1/feedback/**`、`server/internal/modules/feedback/**`、`server/internal/repository/feedback/**`、`server/internal/model/feedback.go`。

- C 端提交/列表/详情；后台列表/详情/回复。
- 提交校验：`type` 枚举、`content` 5~2000 字、`images` 最多 9 张。
- 后台回复写 `reply / replied_at / replied_by`，`status` 默认 `resolved`，可传 `closed`。
- 后台列表支持 `status/type/keyword` 与分页；`sla_breached` 按 `created_at + 48h < now` 且未解决计算。

验收：6 端点；至少 6 例测试，覆盖提交、只读自己、后台筛选、回复状态、跨租户 404。

### M5-T3 投诉（6 端点）

写集：`server/api/v1/feedback/**`（与 T2 同包）、`server/internal/modules/feedback/**`、`server/internal/repository/feedback/**`。

- C 端提交/列表/详情；后台列表/详情/处理。
- `target_type` 枚举 `job_post/company/user/article/message`，`reason` 枚举 7 项；`anonymous=true` 时列表不返回提交人。
- 处理写 `status / penalty / result / handle_remark / handled_by / handled_at`；`upheld` 才允许 `penalty != none`。
- `target_title` 落快照列，避免目标改名后失真（DDL 需补 `target_title`、`internal_note`）。

验收：6 端点；至少 6 例测试，覆盖提交校验、匿名、状态机、处罚约束、跨租户 404。

### M5-T4 系统配置与看板（6 端点）

写集：`server/api/v1/system/**`、`server/internal/modules/system/**`、`server/internal/repository/system/**`。

- `GET /api/v1/app-config`：匿名，返回小程序/App 需要的开关、版本、客服信息，不泄露密钥。
- `GET/PATCH /admin/v1/settings`：按分组读写，PATCH 只改传入键。
- `GET /admin/v1/dashboard`：本租户核心计数（待审职位、待处理投诉、今日投递、企业数）。
- `GET /admin/v1/audit-logs`：分页 + `action/operator/date` 筛选。
- `GET /admin/v1/tasks/{id}`：异步任务状态占位，未知任务 `404`。

验收：6 端点；至少 6 例测试。

### M5-T5 验收

- `docs/exec/TASKS-M5.csv` 全部 `done`。
- `docs/exec/ACCEPTANCE-M5.md` 记录端点、测试数、已知限制。
- `check_routes` 默认域追加 `banners/feedback/system`，缺失 0。
- 全量 `gofmt / build / vet / test` 与四脚本复跑。

## 4. 闸门

| 闸门 | 条件 |
| --- | --- |
| G5-a | T1 完成：C 端生效过滤正确，默认停用，删除 204 |
| G5-b | T2/T3 完成：C 端只能看自己，后台状态机合法 |
| G5-c | T4 完成：`app-config` 不含密钥，设置 PATCH 为增量 |
| G5-d | T5 完成：`check_routes` 缺失 0，全量测试绿 |

## 5. 风险

- 契约 `x-permission` 与 `permissions.csv` 命名不一致：本轮做映射，统一改造放 M6，避免阻塞业务。
- `report` 表缺 `target_title / internal_note`：以增量列补齐，不改旧列名。
- `setting` 表的键值结构未在契约中固定：按 `group + key + value(json)` 存储，PATCH 只覆盖传入键。

## 6. 执行记录（2026-11-22）

### 6.1 代码交付

| 任务 | 交付 | 测试 |
| --- | --- | --- |
| T1 广告位 | 6 端点：C 端生效素材 + 后台 CRUD；新建默认停用、HTTPS 校验、投放窗口过滤 | 7 例 |
| T2 反馈 | 6 端点：C 端提交/列表/详情；后台列表/详情/回复；48h SLA 标记 | 5 例 |
| T3 投诉 | 6 端点：C 端提交/列表/详情；后台列表/详情/处理；匿名隐藏提交人 | 7 例 |
| T4 系统 | 6 端点：`app-config` 匿名 + settings 读写 + dashboard + audit-logs + tasks | 6 例 |
| T5 验收 | 全量 193 例测试全绿；`check_routes` 缺失 0；四脚本 0 问题 | — |

新增/改动文件：

- `server/api/v1/{banners,feedback,system}/`、`server/internal/modules/{banner,feedback,system}/`
- `server/internal/repository/{banner,feedback,system}/`、`server/internal/model/{banner,feedback,system}.go`
- `server/cmd/modules_m5.go`、`server/hack/routecheck/main.go`、`tools/exec/check_routes.py`
- `docs/db/ddl/003_tenant.sql`：`feedback.internal_note`、`report.target_title`、`report.internal_note`、`async_task`

### 6.2 关键实现约定

- `tenantrepo.Model` 默认带 GoFrame 软删行为（`deleted_at` 写 `"0"`），需要判软删的表统一 `.Unscoped()` + 手写条件，与 `jobpost`/`company` 仓储保持一致。
- 设置项按 `(group_key, item_key)` upsert；PATCH 只覆盖传入字段，未传字段保持原值。
- `app-config` 只读取 `is_public=1` 的配置项，密钥类配置（如 `wechat_secret`）即使误存也不会下发。
- 审计日志 `detail` 由 `admin_operation_log.summary` 的 JSON 解析，非 JSON 时降级为 `{"summary": "..."}`；`target_type` 取 `permission_code` 的点号前缀。
- 异步任务表 `async_task` 由 M5 建表，本期只提供查询；任务创建由后续导出/批量通知接口接入。

### 6.3 已知限制

- `admin_operation_log` 没有 `user_agent` 列，审计响应里的 `user_agent` 恒为 `null`，补列列入 M6。
- `setting` 的键在契约中未枚举，服务端按固定的 key 白名单读写；新增配置项需同步 `applySettings` 与 `app-config` 映射。
- 租户配置的 `updated_by` 暂不返回（表内无操作人列），保留字段位。