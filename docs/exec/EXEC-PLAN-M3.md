# 开发执行计划（M3 通知 / 在线沟通）

> 制定：架构侧；执行：deepseek harness（DeepSeek Harness · `auto/deepseek-v4.1-flash`）
> 工作区：`D:\code\ssky-zhaopin`，代码落地 `server/`
> 版本：v1.0 / 2026-11-21
> 上游：`docs/exec/EXEC-PLAN-M2.md`（M2 已完成，见 `ACCEPTANCE-M2.md`）

## 0. 执行方式

| 项 | 约定 |
| --- | --- |
| 计划归属 | 本文档由架构维护，执行方只读 |
| 代码位置 | 只写 `server/`，不改 `docs/`、`tools/`、`hack/`、`sdk/`、`poc/` |
| 任务编排 | M3-T1 通知域 → M3-T2 会话域 → M3-T3 事件接线 → M3-T4 验收 |
| 交付判据 | 每个任务 `gofmt / go build / go vet / go test` 全绿 |
| 契约来源 | `notifications.yaml`（13）、`conversations.yaml`（12）为唯一事实源 |
| 表结构来源 | `docs/db/schema.md`：`user_notice`、`notification_template`、`notice`、`chat_conversation`、`chat_message` |

**为什么 T1 / T2 必须串行**：T3 事件接线要同时用到通知与会话的 service；T1、T2 虽然写集不相交，但 T1 的 `Notify` 方法签名会被 T2 复用，先定签名再并行会反复返工，故串行。

## 1. 范围

**在范围**：2 个契约域 25 条端点 / 18 条路径。

| 契约 | 路径 | 端点 | 说明 |
| --- | --- | --- | --- |
| `notifications.yaml` | 11 | 13 | C 端与企业端收件箱、未读数、已读；后台群发、发信记录、模板 |
| `conversations.yaml` | 7 | 12 | C 端与企业端会话列表、发起、消息（游标分页）、发送、已读 |

**不在范围**：WebSocket / 长连接推送、短信与邮件真实网关、微信订阅消息、队列消费者、前端页面。

## 2. 技术约定

M3 在 M2 约定之上新增以下条款，与 M2 冲突时以本节为准。

- **通知即收件箱**：所有业务事件写入 `user_notice`，一条事件一个收件人一行；`link_type` / `link_value` 存结构化跳转，不下发 URL。
- **端隔离**：C 端只查 `receiver_type='user' AND receiver_id=当前用户`；企业端只查 `receiver_type='company_user'`，`receiver_id` 用企业子账号 ID；企业主账号与子账号共享收件箱时按 `company_id` 无法区分，本期按子账号隔离并在验收报告登记。
- **已读幂等**：重复标记返回 `204`；`read-all` 返回影响条数，支持 `type` 收窄。
- **模板**：`code` 预置，只允许改 `title` / `body` / `is_enabled`；正文超 1000 字或引用未声明变量返回 `422`；缺失变量发送时填空串。
- **群发**：`notice` 表承载群发记录（`title/content/target_type/status/published_at`）；`audience.type=ids` 上限 500，超过或全量走 `202 + task_id`（本期用 `gcache` 记录任务占位，不接队列）。
- **通道**：`channels` 含 `sms/email/wechat_subscribe` 时不实际发送，只落 `user_notice` 并在返回体标注 `queued`；真实网关属 M5。
- **会话唯一性**：`UNIQUE(tenant_id, user_id, company_id, job_id)`；重复发起返回已有会话 `200 + reused=true`，不报错。
- **发起前置**：C 端需已投递该企业（`job_apply` 存在）；企业端需候选人投递过本企业或简历公开且 `active`；不满足 `403`。
- **消息去重**：`client_msg_id` 在同一会话内唯一；重复提交返回已存在消息 `200`。
- **未读计数**：`chat_conversation.user_unread / company_unread` 为权威值，发送时对端 +1、已读时清零，事务内更新，不做实时 `COUNT`。
- **首次企业回复**：企业首次发消息时把对应投递推进到 `communicating`（调 `application.Service` 的公开方法，不直接 `UPDATE job_apply`）。
- **游标分页**：`cursor` 为上一页最后一条消息 ID 的 base64（`id` 方向倒序），`limit` 1–100 默认 30。
- **跨模块边界**：只能调用对方 `service`；`g.DB()` 只允许出现在 `internal/repository/**`。

## 3. 任务分解

### M3-T1 通知域（13 端点，4 人天）

**写集**：`server/api/v1/notifications/**`、`server/internal/modules/notification/**`、`server/internal/repository/notification/**`

**契约端点**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/notifications` | C 端列表，`type` / `is_read` 筛选，默认 90 天 |
| GET | `/api/v1/notifications/unread-count` | 总数 + 按类型分布 |
| GET | `/api/v1/notifications/{id}` | 详情，不自动已读 |
| POST | `/api/v1/notifications/{id}/read` | 标记已读，`204` |
| POST | `/api/v1/notifications/read-all` | 全部/按类型已读，返回条数 |
| GET | `/company/v1/notifications` | 企业端列表，`unread_only` |
| GET | `/company/v1/notifications/unread-count` | 企业端未读 |
| POST | `/company/v1/notifications/{id}/read` | 企业端已读 |
| POST | `/company/v1/notifications/read-all` | 企业端全部已读 |
| GET | `/admin/v1/notifications` | 发信记录（`notice`），按 `status` / `target_type` / 时间筛选 |
| POST | `/admin/v1/notifications` | 群发或定向发送 |
| GET | `/admin/v1/notification-templates` | 模板列表 |
| PUT | `/admin/v1/notification-templates/{code}` | 按 code 幂等保存 |

**对外 service（供 M2 域与 T3 调用）**

```go
// Notify 写入站内信，返回收件人数。
func (s *Service) Notify(ctx context.Context, event NoticeEvent) (int, error)
// NoticeEvent: ReceiverType, ReceiverIDs, Type, Title, Content, LinkType, LinkValue
```

**关键设计取舍**

- `Notify` 只落库、不做模板渲染；渲染留给调用方或后续模板引擎，避免 M2 域依赖模板表。
- 模板保存按 `(tenant_id, code, channel)` 覆盖，`code` 不存在返回 `404`，不允许新建。
- 群发先写 `notice`（`status='published'`，`published_at=now`），再按 `audience` 批量写 `user_notice`；单次事务，失败整体回滚。
- 后台发信记录不返回通道明细（`notice` 无对应列），通道统计待队列接入。

**测试清单**：`TestNotificationListOnlyOwnScope`、`TestNotificationUnreadCount`、`TestNotificationReadIdempotent`、`TestNotificationReadAllByType`、`TestCompanyNotificationIsolation`、`TestAdminBroadcastToUsers`、`TestAdminBroadcastToCompanies`、`TestBroadcastOver500Queued`、`TestNotificationTemplateUpdate`、`TestTemplateUnknownVariable422`、`TestNotificationCrossTenant404`。

**DoD**：13 端点接通；11 例测试全绿；跨租户与跨接收人一律 404/不泄露。

**不要做的事**：不改 M2 四个域；不接真实短信/邮件/微信网关；不加表列。

### M3-T2 会话域（12 端点，5 人天）

**写集**：`server/api/v1/conversations/**`、`server/internal/modules/conversation/**`、`server/internal/repository/conversation/**`

**契约端点**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET / POST | `/api/v1/conversations` | 我的会话 / 发起（重复返回已有，`reused=true`） |
| GET | `/api/v1/conversations/unread-count` | 总未读 + 有未读会话数 |
| GET / POST | `/api/v1/conversations/{id}/messages` | 消息历史（游标）/ 发送（`client_msg_id` 去重） |
| POST | `/api/v1/conversations/{id}/read` | 标记已读，可带 `through_message_id` |
| GET / POST | `/company/v1/conversations` | 企业端会话列表 / 发起 |
| GET | `/company/v1/conversations/unread-count` | 企业端未读 |
| GET / POST | `/company/v1/conversations/{id}/messages` | 企业端历史 / 发送 |
| POST | `/company/v1/conversations/{id}/read` | 企业端已读 |

**关键设计取舍**

- 会话可见性：C 端按 `user_id`；企业端按 `company_id`（同企业成员共享），`assignee_id` 仅展示首次接单的子账号。
- 发送消息事务内：插 `chat_message` → 更新 `chat_conversation` 的 `last_message / last_message_at / last_sender_type` → 对端未读 +1。
- `type=image|file` 必须带 `file_id`，校验文件属于当前租户且 `scan_status IN ('clean','pending')`；否则 `422`。
- 企业首次回复时调 `application.Service.MarkCommunicating(ctx, applicationID, companyID)`（T2 需先向 application 域加该方法，写在 T2 写集外，需架构确认）。
- 游标：`cursor` 编码最后一条的 `id`；返回 `next_cursor`，无更多返回空串。

**测试清单**：`TestOpenConversationReused`、`TestOpenConversationRequiresApplication`、`TestConversationListUnreadCount`、`TestSendMessageDedupByClientMsgID`、`TestSendMessageUpdatesUnread`、`TestMarkReadThroughMessage`、`TestMessageCursorPagination`、`TestCompanySharedInbox`、`TestFirstCompanyReplyAdvancesApply`、`TestCrossTenantConversationInvisible`。

**DoD**：12 端点接通；10 例测试全绿；跨租户与跨本人一律 404。

**不要做的事**：不做 WebSocket；不做消息撤回与编辑；不加表列。

### M3-T3 事件接线（2 人天）

**写集**：`server/internal/modules/{application,interview}/**`（只加调用点）+ `server/internal/modules/notification/**`（如需补方法）

**接线清单**

| 事件 | 触发点 | 收件人 | 模板/标题 |
| --- | --- | --- | --- |
| 投递成功 | `application.Create` 成功后 | 企业主账号 | 「收到新的投递」 |
| 投递状态变更 | `application.CompanyUpdateStatus` / `Withdraw` | 求职者 | 「投递状态更新」 |
| 面试邀约 | `interview.Create` 成功后 | 求职者 | 「面试邀约」 |
| 面试改期/取消 | `interview.Update` / 两端 cancel | 对端 | 「面试变更」 |

**约束**：通知失败不得回滚主业务（记录日志后继续）；每处调用只加 1–3 行，不改原有逻辑；事件文案走常量，不散落字符串。

**测试清单**：`TestApplyCreateNotifiesCompany`、`TestApplyStatusNotifiesUser`、`TestInterviewCreateNotifiesUser`、`TestNotifyFailureDoesNotRollback`。

**DoD**：4 个事件各写一条 `user_notice`；通知失败不影响主流程成功。

### M3-T4 验收（1.5 人天）

按 `docs/exec/ACCEPTANCE-M3.md` 逐项核对：端点 25/25、缺失 0、契约外仅登记项、测试全绿、`validate/check_examples/check_ddl` 全通过。

## 4. 闸门

| 闸门 | 判据 |
| --- | --- |
| G3-d 通知 | 13 端点、未读与已读幂等、群发落库、模板校验 |
| G3-e 会话 | 12 端点、去重、未读计数、游标分页、企业共享收件箱 |
| G3-f 事件接线 | 4 类事件均有站内信，且失败不回滚主业务 |

## 5. 风险

| 风险 | 触发信号 | 处置 |
| --- | --- | --- |
| 通知写库拖慢主流程 | 投递接口 P95 明显上升 | `Notify` 改为批量插入 + 异步（M4 队列） |
| 未读计数漂移 | 并发发送后角标与实际不符 | 以 `chat_message.read_at` 重建计数，提供修复 SQL |
| 群发误伤 | `audience=all_users` 发到测试租户 | 上线前限制全量群发需二次确认（M4） |
| 企业收件箱粒度 | 子账号之间互相看不到通知 | 本期按子账号隔离，M4 引入 `company_id` 维度 |

## 6. 执行结果

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| M3-T1 通知域 | 已完成（2026-11-21） | 新增 `api/v1/notifications`、`internal/repository/notification`、`internal/modules/notification` 三个包 + `cmd/modules_m3.go` 空导入；13 条契约端点、13 条权限绑定；11 例测试通过；`gofmt/build/vet/test` 全绿，契约缺失 0 |
| M3-T2 会话域 | 已完成（2026-11-21） | 新增 `api/v1/conversations`、`internal/repository/conversation`、`internal/modules/conversation` 三个包 + `cmd/modules_m3.go` 空导入；12 条契约端点、6 条企业端权限绑定；10 例测试通过；`application` 域只新增 `MarkCommunicating`；`gofmt/build/vet/test` 全绿 |
| M3-T3 事件接线 | 已完成（2026-11-21） | `application` 3 个调用点、`interview` 4 个调用点，均在主事务提交后；`notification.Service` 新增 `NotifyCompanyOwner`；4 例测试通过 |
| M3-T4 验收 | 已完成（2026-11-21） | 见 `docs/exec/ACCEPTANCE-M3.md`：25/25 端点、缺失 0、107 例测试全绿 |

## 7. 实施记录

### 7.1 M3-T1 通知域

- **模块装配**：新增 `server/api/v1/notifications`、`server/internal/repository/notification`（`notice.go` / `user_notice.go` / `template.go`）、`server/internal/modules/notification`，`cmd/modules_m3.go` 只做空导入，`cmd/main.go` 未动。
- **路由与权限**：13 条端点按 `notifications.yaml` 逐条注册；C 端与企业端收件箱 9 条绑 `notification`，后台发信 2 条绑 `notification.send`，模板 2 条绑 `notification.template`。静态段 `/unread-count`、`/read-all` 注册在 `/:id` 之前，否则 `read-all` 会被当成 id。
- **路由自检**：`tools/exec/check_routes.py` 的 `DEFAULT_TARGETS` 与 `server/hack/routecheck/main.go` 的空导入同步加入 `notifications`。当前 94 条契约 / 98 条实现，缺失 0，契约外仍是 4 条已登记项（`company-auth` 两条 + files 内部两条）。
- **`Notify` 只落库**：`Service.Notify(ctx, NotifyInput)` 只写一行 `user_notice`，不渲染模板、不推通道，供 M3-T3 直接复用；渲染只发生在群发与模板预览路径。
- **群发**：先写 `notice`（`status='published'`、`published_at=now`）再批量写 `user_notice`，单事务，失败整体回滚；`audience.type=ids` 超过 500 或全量时返回 `202 + task_id`，任务占位存 `gcache`，真实队列属 M4。
- **模板**：`code` 只读，`PUT` 只改 `title / body / is_enabled`；引用未声明变量返回 `422 unknown_variable`，`body` 超 1000 字返回 `422`，两种失败都不落库。
- **执行方式变更**：子会话 shell 被沙箱拦截（`SetNamedSecurityInfoW failed (Win32 5)`），首轮任务因此空手而归。重派时把「子会话只用文件读写工具、禁止任何 shell」写进约束，编译 / 测试 / 格式化由架构侧在主会话执行，子会话只负责写代码，效率反而更高。
- **验收**：`gofmt -l` 干净，`go build ./...` / `go vet ./...` / `go test ./...` 全绿（13 个包，notification 11 例）。
- **两处测试缺陷修正**：`TestTemplateUnknownVariable422` 原先硬编码种子文案做比对，必然失败，改为读回种子行的 `body`；`TestNotificationCrossTenant404` 给两个租户复用了同一个 `company_user.id=5001` 触发主键冲突，租户二改用 5002。两处都是测试自身问题，未改 service 行为。
- **已知弱项**：企业端收件箱按 `company_user_id` 隔离，同企业子账号之间互相看不到通知（M4 引入 `company_id` 维度）；`channels` 含 `sms / email / wechat_subscribe` 时只落 `user_notice` 并标 `queued`；群发任务没有进度查询接口。

### 7.2 M3-T2 会话域

- **模块装配**：新增 `server/api/v1/conversations`、`server/internal/repository/conversation`（`conversation.go` / `message.go`）、`server/internal/modules/conversation`；`cmd/modules_m3.go` 补一行空导入，`cmd/main.go` 未动。
- **路由顺序**：C 端与企业端各自把 `/unread-count` 注册在 `/:id/messages` 之前，两个域的 12 条端点顺序与契约一致。
- **权限口径**：`permissions.csv` 里与会话相关的码只有 company scope 的 `c_conversation` / `c_conversation.send`，没有 C 端码。企业端 6 条全部绑定（发送走 `.send`），C 端 6 条只要求登录，缺口已登记。
- **企业共享收件箱**：可见性按 `company_id`，不是按 `company_user_id` 隔离；`company_user_id` 只表示首个接单的账号，发送消息时更新为当前发送人，列表里以 `assignee` 展示。
- **发送单事务**：插 `chat_message` → 更新 `last_message`（截断 200 字）/`last_message_at`/`last_sender_type` → 对端未读 +1，三步同一事务；`client_msg_id` 命中 `(conversation_id, client_msg_id)` 直接返回已有消息 `200`，不重复加未读。
- **游标分页**：`cursor` 是最后一条消息 id 的 base64，`id` 倒序，`limit` 1–100 默认 30，无更多时 `next_cursor` 为空串。
- **首次企业回复推进投递**：企业发出该会话第一条消息时调 `application.Service.MarkCommunicating`；失败只记日志，不影响发送。
- **跨域接口最小化**：`MarkCommunicating` 最初复用了 `repo.GetForCompany`，而后者会走 `decorate()` 联查 `job / job_company / resume / user`，跨域调用既慢又多一层依赖。已改为新增轻量 `repo.GetStatusForCompany`（只 `Fields("id, status")`），`GetForCompany` 保持原样。
- **验收**：`gofmt -l` 干净（4 个文件由架构侧执行 `gofmt -w`），`go build ./...` / `go vet ./...` / `go test ./...` 全绿（14 个包）。
- **三处缺陷修正**：`markRead` 回写未读时漏写 `updated_at`，GoFrame 自动维护时间写成 `null`，触发 `NOT NULL constraint failed`，已显式补 `updated_at`（并排查本域全部 `Update()`）；`TestCrossTenantConversationInvisible` 里公司端路由误用 C 端 token 导致 403 而非 404，已拆成两条断言。
- **已知弱项**：C 端会话无独立权限码；无 WebSocket，新消息靠客户端轮询；消息不可撤回/编辑。

### 7.3 M3-T3 事件接线

- **四个调用点**：`application.Create`（投递成功 → 企业主账号）、`application.CompanyUpdateStatus` 与 `Withdraw`（→ 求职者）、`interview.Create`（→ 求职者）、`interview.Update` 与两端 `Cancel`（→ 对端）。
- **统一入口**：新增 `notification.Service.NotifyCompanyOwner(ctx, CompanyEventInput)`，由通知域自己解析 `company_user` 主账号（`is_owner=1 AND status='active'`），企业没有可用主账号时直接返回 `nil`。这样 `application` / `interview` 不需要跨域读 `company_user`。
- **时机**：所有调用都在主业务事务提交之后、`return` 之前；没有任何通知写入主事务。
- **失败隔离**：一律 `if err := ...; err != nil { g.Log().Warningf(...) }`，不返回错误、不 panic。`TestNotifyFailureDoesNotRollback` 通过移除 `user_notice` 表验证主业务仍成功。
- **文案与链接**：标题/正文抽成包级常量；`LinkType` 用 `application` / `interview`，`LinkValue` 存业务 id 的十进制字符串，不下发 URL。
- **已知弱项**：通知不去重，同一业务动作重试会多一条；正文不含岗位/企业名称以外的上下文。

### 7.4 M3-T4 验收

- 验收报告见 `docs/exec/ACCEPTANCE-M3.md`：25/25 端点、缺失 0、契约外 4 条已登记项、107 例测试全绿、四个校验脚本全过。
- 真实 MySQL 冒烟未做（C-02 未关闭），本期以 httptest 级集成测试覆盖 7 步链路。
