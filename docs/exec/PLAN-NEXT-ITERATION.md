# 下一迭代开发计划（2026-12-07）

> 依据：`docs/exec/VERIFY-JOINT-2026-12-04.md` §11 与 2026-12-07 功能完善度审核结论。
> 当前基线：契约 286/286 端点实现一致，`go test ./...` 46 包通过，后台 E2E 28 通过 / 1 跳过，小程序 H5 与 mp-weixin 构建通过。

## 1. 范围

本轮只补齐「交易闭环 + 到期触达 + 后台易用性」，不引入消息队列与外部服务商；发票文件、人才库额度等依赖外部能力的项列入 P2。

## 2. 优先级与工作项

### P0（本轮迭代，约 4 人日）

| # | 工作项 | 范围 | 验收 | 估时 |
| --- | --- | --- | --- | --- |
| P0-1 | 租户后台「取消订阅」 | `POST /admin/v1/subscriptions/{id}/cancel`（`subscription.cancel`）；置 `status=cancelled`、记录取消时间与操作人；`quota.Check` 依赖 `status='active'` 立即停止扣减；后台订阅行加二次确认 | 取消后列表显示「已取消」、`GET /company/v1/subscriptions/current` 返回空、重复取消 409、无权限 403、E2E 覆盖 | 1.5 |
| P0-2 | 订阅到期提醒 | 新增 `server/internal/jobs/subscription_reminder.go`（gcron，受 `lifecycle.enabled` 控制）；每日扫描 7/3/1 天后到期的订阅，写 `notice` + `user_notice` | 造 3 天后到期数据跑一次任务，企业收到站内信且不重复；通道（短信/微信）按模板配置生效 | 2 |
| P0-3 | `trace_id` 一键复制 | 错误块与列表错误提示加复制按钮 | 点击复制成功、E2E 断言按钮存在 | 0.5 |

**P0-2 约束**：不得走 `notification.Send` 的全量/定时分支——该分支只返回 `task_id` 写入 gcache、不落库；定时任务必须直接写 `notice` / `user_notice`。

### P1（下个迭代，约 7.5 人日）

| # | 工作项 | 范围 | 验收 | 估时 |
| --- | --- | --- | --- | --- |
| P1-1 | 后台代企业续费 | `POST /admin/v1/companies/{id}/package-orders` 复用下单与支付回调逻辑，生成新一期订阅；支持幂等键 | 代下单 → 支付回调 → 订阅顺延、配额重置；重复下单幂等 | 2 |
| P1-2 | 公告管理 CRUD | `notice` 表与 `notice.*` 权限已存在，补 4 端点 + 后台页；先定「公告 vs 系统通知」写入规范 | 新增/编辑/发布/下线闭环，小程序与企业端可见性符合规范 | 2 |
| P1-3 | 招聘会报名导出 | `GET /admin/v1/job-fairs/{id}/signups/export` 流式 CSV（`job_fair.export`） | 导出条数与列表一致，表头与字段齐全 | 1.5 |
| P1-4 | 工作台时间范围 + 配额使用率 | `/admin/v1/dashboard` 增 `days` 参数；补 `package_quota_usage` gauge 定期采集 | 7/30/90 天切换生效；gauge 有值可查 | 2 |

### P2（排期后）

| # | 工作项 | 阻塞原因 |
| --- | --- | --- |
| P2-1 | ~~发票文件生成/下载~~ | 已完成（2026-12-08）：`internal/invoice` 生成 A4 PDF 开票凭证，`file_url` 留空自动落盘并回填；正式税务发票仍需服务商 |
| P2-2 | ~~人才库额度真实扣减、限流 429、多字段 sort、敏感词 422~~ | 已完成（2026-12-08）：额度与敏感词此前已落地；本轮补多字段 `sort` 与 429 限流 |
| P2-3 | ~~软删职位 90 天物理删除接入任务~~ | 已完成（2026-12-08）：`internal/purge` + `lifecycle.purgeCron` 每日 04:00；`hack/purge` 复用同一实现 |
| P2-4 | ~~订阅过期状态物化~~ | 已完成（2026-12-08）：`internal/expiry` + `lifecycle.subscriptionExpiryCron` 每日 00:10，读取侧保留 `end_at` 兜底 |
| P2-5 | ~~独立文件库、平台侧 `/platform/v1/menus`~~ | 已完成（2026-12-08）：后台文件库列表/筛选/删除 + 平台菜单端点 |

## 3. 依赖与顺序

1. P0-1 → P1-1：同一订阅链路，先做停用再做续费，复用订阅快照与订单逻辑。
2. P0-2 依赖通知模板与通道配置；与 P1-2 都写 `notice`，先定写入规范再并行。
3. P0-3、P1-3、P1-4 互不依赖，可并行。

## 4. 统一验收口径

- 端点：`docs/api/openapi/*.yaml` 契约同步，`tools/exec/check_routes.py --all` 保持「路由与契约完全一致」，SDK 重新生成。
- 测试：`go test ./... -count=1`、`go vet ./...`、后台 `npm run typecheck` / `npm run build` / `npx playwright test` 全绿。
- 文档：每项完成后在 `docs/exec/VERIFY-JOINT-2026-12-04.md` 追加一节，记录数据与截图路径。
- 提交策略：不 commit，由用户决定归档时机。

## 5. 风险

| 风险 | 影响 | 应对 |
| --- | --- | --- |
| 过期状态不落库，取消与到期语义混用 | 报表口径可能重复计算 | 列表与筛选用 `end_at` 推导；取消只作用于 `status='active'` 且未到期的记录 |
| `notification` 无队列，定时/全量发送不落库 | 提醒可能丢失 | P0-2 直接写表，不经 `Send` 的队列分支 |
| 代企业续费涉及资金 | 误操作无法回滚 | 幂等键 + 审计日志 + 仅平台/租户管理员权限 |

## 6. 执行记录

| 日期 | 工作项 | 状态 | 备注 |
| --- | --- | --- | --- |
| 2026-12-07 | 计划落成 | 完成 | 本文档 |
| 2026-12-07 | P0-1 取消订阅 | 完成 | 后端 + SDK + 后台按钮 + E2E；`go test` 44 包全绿 |
| 2026-12-07 | P0-2 到期提醒 | 完成 | `internal/reminder` + gcron；SQLite/MySQL 双模式 5 例通过 |
| 2026-12-07 | P0-3 trace_id 复制 | 完成 | `TraceId.vue` 收敛 17 处；E2E 断言复制成功 |
| 2026-12-07 | P1-1 代企业续费 | 完成 | `POST /admin/v1/companies/{id}/package-orders` + 幂等键 + 后台弹窗；E2E 覆盖 |
| 2026-12-07 | P1-2 公告管理 CRUD | 完成 | 4 端点 + `Announcements.vue`；发布/下线幂等，公告只写 `notice` |
| 2026-12-07 | P1-3 招聘会报名导出 | 完成 | 同步 CSV，筛选/排序与列表一致；`downloadAdminCsv` + 详情页按钮 |
| 2026-12-07 | P1-4 工作台时间范围 + 配额 gauge | 完成 | `days=7/30/90`；`package_quota_usage_ratio` 每 10 分钟采集 |
| 2026-12-08 | P2-3 软删职位物理清理 | 完成 | `internal/purge` + `lifecycle.purgeCron`；3 例测试，`hack/purge` 复用 |
| 2026-12-08 | P2-2 人才库排序与限流 | 完成 | `sort` 白名单多字段；列表 30/分钟、详情 60/分钟，429 带 `Retry-After` |
| 2026-12-08 | P2-4 订阅过期落库 | 完成 | `internal/expiry` + 每日 00:10 任务；4 例测试，读取侧推导保留兜底 |
| 2026-12-08 | P2-1 发票文件生成 | 完成 | `internal/invoice` 自包含 PDF（CJK 字体）+ `order.renderInvoiceFile`；开票 `file_url` 改为可选，定向测试 4 例 |
| 2026-12-08 | P2-5 文件库与平台菜单 | 完成 | `GET/DELETE /admin/v1/files` + `GET /platform/v1/menus`；后台 `FileLibrary.vue`；E2E 覆盖筛选/删除与平台菜单 |
