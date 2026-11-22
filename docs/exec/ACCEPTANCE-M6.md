# M6 验收报告（2026-11-22）

M6 目标：补齐内容审核、资讯、招聘会、协议、管理员与角色、运营活动六个域，共 **62 个端点**，把 C 端「看内容 / 报名 / 领福利 / 拉新」与后台「审内容 / 管账号 / 配活动」的闭环补全。

## 1. 交付范围

| 任务 | 契约 | 端点 | 模块包 | 测试用例 | 状态 |
| --- | --- | ---: | --- | ---: | --- |
| M6-T1 | `moderation.yaml` | 10 | `internal/modules/moderation` | 9 | 完成 |
| M6-T2 | `articles.yaml` | 9 | `internal/modules/article` | 7 | 完成 |
| M6-T3 | `job-fairs.yaml` | 9 | `internal/modules/jobfair` | 5 | 完成 |
| M6-T4 | `agreements.yaml` | 8 | `internal/modules/agreement` | 6 | 完成 |
| M6-T5 | `admin-users.yaml` | 11 | `internal/modules/adminusers` | 6 | 完成 |
| M6-T6 | `activities.yaml` | 15 | `internal/modules/activity` | 8 | 完成 |
| **合计** | | **62** | | **41** | |

本轮新增测试 41 例，全仓累计 **229 例**（M5 结束时 193 例）。

## 2. 闸门结果（G6）

| 校验 | 结果 |
| --- | --- |
| `gofmt -l ./internal ./api ./cmd ./hack` | 无输出 |
| `go build ./...` | 通过 |
| `go vet ./internal/...` | 通过 |
| `go test ./... -count=1` | 28 个包全绿，229 例通过 |
| `python tools/exec/check_routes.py` | 契约 221 / 实现 223 / **缺失 0**；契约外仅 `files` 域 2 条历史项 |
| `python tools/openapi/validate.py` | 23 个契约、**268 端点**，引用 / operationId / 路径参数全部有效 |
| `python tools/openapi/check_examples.py` | 0 问题（示例即测试） |
| `python tools/db/check_ddl.py` | **68 表 / 941 列 / 305 键**，审计列与命名全部通过 |
| `python tools/domain/check_permissions.py` | **179 条**权限码（admin 123 / company 35 / platform 21），菜单 50 条 |

`check_routes.py` 的默认比对域已扩到 20 个：新增 `admin-users`、`activities`。

## 3. 关键实现决策

### 3.1 内容审核（T1）

- 审核队列与敏感词命中日志分表：`moderation_task`（人工队列）+ `moderation_log`（自动命中记录），避免「谁在等审」和「为什么不通过」混在一张表。
- 队列默认 `pending`，排序为 `priority` 降序 + `created_at` 升序；`target_type` 支持逗号多选。
- `approve/reject` 只允许 `pending → approved|rejected`，重复操作 `409`；通过后按 `target_type` 回调对应域，未实现域只留记录不越权改表。
- 敏感词 `keyword` 租户内唯一（重复 `409`），导入支持 `text` 按行切分与 `items` 数组，返回 `{created,updated,skipped,invalid[]}`。
- `POST /test` 纯只读匹配：返回 `action` 与命中位置，不写库、不累加 `hit_count`。

### 3.2 资讯（T2）

- 状态三态 `draft/published/offline`；新建默认 `draft`。
- C 端只返回 `published`，按 `is_top` 降序 + `published_at` 降序；列表不返回正文，详情 `view_count + 1`。
- `publish` 只在首次写入 `published_at`，重发不覆盖首发时间；`offline` 只允许从 `published`。
- 删除为硬删，已发布必须先下线（`409`），避免直接删除线上内容。

### 3.3 招聘会（T3）

- C 端只返回 `status=published` 且未结束的场次；`upcoming=true` 时按开始时间升序。
- 报名复用 `event_signup`（`target_type=job_fair`），由 `(tenant_id,target_type,target_id,user_id)` 兜底幂等：首次 `201`，重复返回既有记录 `200`。
- 报名校验手机号格式与简历归属；取消报名为软状态 `cancelled`，不物理删除。

### 3.4 协议（T4）

- 同一 `code` 支持多版本，唯一键 `(tenant_id, code, version)`；`version` 由 `varchar` 改为 `int unsigned`。
- C 端只返回 `published` 且 `effective_at <= now()` 的最高版本；`requires_consent` 可过滤；支持 `?version=` 回看历史版本。
- 草稿可改可删，已发布修改 `409`；`publish` 支持预约生效时间，默认当前时间。

### 3.5 管理员与角色（T5）

- 管理员 `username` 租户内唯一；创建时 `password ≥ 8` 位并落 `bcrypt`。
- 角色与管理员改为多对多（`admin_user_role`），权限解析取多角色并集；账号 `status != active` 直接 fail closed。
- 不可删除自己、不可停用最后一个启用中的超管；主账号保护与 T5 的「超管」判定共用同一段逻辑。
- `hack/gen-permissions` 额外生成 `consts.PermissionDef` / `PermissionCatalog`（含 `Scope`），角色保存时按目录校验权限码。
- 权限缓存新增 `InvalidateCache(ctx)`，改角色后立即失效，不再等 60 秒。

### 3.6 运营活动（T6）

- 直播：`live_status` 独立于启停 `status`；C 端排除 `cancelled`，进行中排最前；`playback_url` 只在 `ended` 后下发。
- 预约复用 `event_signup`（`target_type=live_room`），重复预约返回既有记录；`reserve_count` 只在首次预约时 +1。
- 后台直播状态机 `scheduled → live → ended`，`cancelled` 可从任一非终态进入；`ended/cancelled` 为终态，回退 `409`。
- 红包：C 端只返回 `scheduled/active`；领取由 `(tenant_id, red_packet_id, user_id)` 唯一键防重，重复领取返回首次金额，不重复入账。
- 红包金额在 `[per_user_min, per_user_max]` 内随机并受剩余额度截断；领取与红包计数器在同一事务内完成。
- 分销：`GET /distribution` 返回 6 位派生邀请码、邀请链接、邀请/注册人数与佣金三档汇总；佣金明细按 `biz_type` 映射 `scene`。
- 后台佣金记录可查邀请人与订单号（`order_no` 当前恒为 `null`，资金域未接入）。

## 4. 数据库增量

- `003_tenant.sql`：`live_room` 新增 `host_name`、`playback_url`；新增 `live_room_job`；`red_packet_claim` 增加 `(tenant_id, red_packet_id, user_id)` 唯一键。
- `004_m6.sql`：`moderation_task`、`admin_user_role`、`agreement` 多版本改造、`live_room` 两列、`live_room_job`、红包唯一键，均为可重放的增量语句。
- `admin_role` 扩列 `description`、`is_system`。

DDL 统计：**68 表 / 941 列 / 305 键**（M5 为 63 / 888 / 286）。

## 5. 已知限制

1. **区划名称依赖租户库**：直播关联职位的 `city_name` 与既有职位域一致，按 `region` 表（当前挂在租户库）解析；接入全局字典服务后改走全局库。
2. **红包余额未接入**：`balance_cent` 恒为 `null`，领取只记 `red_packet_claim` 与活动计数，真实入账由资金域处理。
3. **分销未做租户开关**：`enabled` 恒为 `true`，邀请码由用户 ID 派生（同租户内稳定）；租户级开关与结算规则待运营确认。
4. **`order_no` 暂空**：佣金记录只存 `biz_type + biz_id`，订单号需订单域（M7 `orders`）落地后回填。
5. **权限版本号**：角色权限变更已能即时失效缓存，但旧 token 的版本吊销（`permission_revision`）仍留待 M7 与 token 刷新策略一起做。
6. **`files` 两条历史路由**：`GET /files/v1/content/*any`、`PUT /files/v1/local-uploads/:id` 仍为契约外实现，属上传域历史设计，未在 M6 调整。

## 6. 回归命令

```powershell
cd D:\code\ssky-zhaopin\server
gofmt -w .\internal .\api .\cmd .\hack; gofmt -l .
go build ./...
go vet ./internal/...
go test ./... -count=1 -timeout 900s
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\domain\check_permissions.py
```

## 7. 下一步（M7）

- `orders.yaml` 18 端点：套餐订单、支付回调、发票、退款。
- `platform.yaml` 29 端点：租户开通、套餐配额、平台账号、Impersonate 票据、平台审计。
- 收口项：权限版本吊销、资金域余额、全局区划字典、`files` 路由对齐契约。