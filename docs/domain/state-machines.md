# 状态机与迁移规则

> **唯一事实源**：`docs/api/openapi/*.yaml` 里的 `*Status` 枚举。本文只回答「谁能把状态从 A 改成 B、走哪个接口、需要什么权限、有什么副作用」。
> 状态值必须三处一致：契约枚举、`docs/db/ddl/*.sql` 的列注释、本文。改完跑 `python tools/openapi/validate.py`、`python tools/db/check_ddl.py`。
> 权限码见 `docs/domain/permissions.csv`；租户生命周期见规划 §16.2。

## 0. 通用规则

1. **单列状态**：每张表只有一个 `status`。历史库的 `audit_status + publish_status` 已合并（见 `docs/db/legacy-mapping.md`），不再新增并列状态列。
2. **条件更新**：迁移一律 `UPDATE ... SET status = :to WHERE id = :id AND status = :from`。影响行数为 0 说明状态已变，返回 `409 STATE_CONFLICT`，不要静默覆盖。
3. **审计**：每次迁移写一条记录（`admin_operation_log` / `tenant_operation_log` / 业务 log 表），至少包含 `operator_type + operator_id + from + to + reason + at`。批量操作逐条落库、逐条返回结果。
4. **定时任务单向推进**：到期类（`expired`、`ended`、`grace → frozen`）只由定时任务推进，不做反向；任务必须幂等，用 `WHERE status = :from AND expires_at <= NOW()` 圈定，分页游标 + 行锁（`FOR UPDATE SKIP LOCKED`）。
5. **终态不可回退**：`closed`、`archived`、`refunded`、`completed` 为终态。需要「复活」时新建记录，不复用旧 ID。
6. **时间驱动状态不冗余判断**：列表查询同时带 `status` 与 `expires_at` 兜底（`status = 'published' AND (expires_at IS NULL OR expires_at > NOW())`），避免定时任务延迟期间展示过期数据。
7. **驳回必带理由**：任何 `rejected` 迁移必须写 `reason`/`remark`，且对用户可见。

## 1. 通用错误码

| 场景 | code | HTTP | 说明 |
| --- | --- | --- | --- |
| 当前状态不允许该动作 | `STATE_CONFLICT` | 409 | 附 `current_status` 与 `allowed_from` |
| 目标对象不属于当前租户 | `TENANT_MISMATCH` | 403 | 不区分「不存在」，统一 403/404 防枚举 |
| 无权限码 | `FORBIDDEN` | 403 | 附缺失的 `permission_code` |
| 配额不足 | `QUOTA_EXCEEDED` | 409 | 附 `resource`、`limit`、`used` |
| 重复提交（幂等键命中） | 复用首次响应 | 200 | 不报错，返回同一结果 |
| 定时任务与手工操作并发 | `STATE_CONFLICT` | 409 | 前端提示刷新后重试 |

## 2. 租户 tenant（平台域）

状态（契约 `TenantStatus`）：`provisioning` → `active` → `grace` → `frozen` → `archived`，另可被平台 `disabled`。

| 迁移 | 触发 | 接口 | 触发方 | 副作用 |
| --- | --- | --- | --- | --- |
| — → `provisioning` | 平台开通租户 | `POST /platform/v1/tenants` | 平台运营 | 建库/建 schema、生成默认管理员、初始化字典与套餐配额 |
| `provisioning` → `active` | 域名校验通过 + 初始化完成 | 内部（开通 SOP 第 6 步） | 系统 | 开放双域名访问 |
| `active` → `grace` | 订阅到期 | 定时任务（每日 02:00） | 系统 | 写 `grace_until = expires_at + 15 天`；只读，禁新增数据 |
| `grace` → `frozen` | 宽限期满 | 定时任务 | 系统 | 停写、仅保留登录查看；短信/微信通知二次提醒 |
| `grace`/`frozen` → `active` | 续费到账 | 支付回调 → 订阅续期 | 系统 | 结束只读/停写，恢复配额 |
| `active`/`grace`/`frozen` → `disabled` | 平台手工停用 | `POST /platform/v1/tenants/{id}/disable` | 平台运营 | 全站 503 提示页；保留数据 |
| `disabled` → `active`（或回到停用前状态） | 平台手工恢复 | `POST /platform/v1/tenants/{id}/enable` | 平台运营 | 恢复访问 |
| 任意 → `archived` | 注销满 90 天 | 定时任务（每日 03:00） | 系统 | 逻辑归档；到期后按 ADR-002 物理删除业务数据，交易/发票留存 |

- 状态与「只读」的关系：`grace` 只读、`frozen` 停写。网关按 `tenant.status` 统一拦截写方法，不靠各接口自己判断。
- `disabled` 与 `frozen` 的区别：前者是**商务/合规**决定，后者是**欠费**结果；两者都停写，但 `disabled` 返回专门的提示页。
- 平台审计：所有平台侧变更写 `platform_impersonation_log` / `tenant_operation_log`（`actor_type = platform`）。

## 3. 企业 company

状态（`CompanyStatus`）：`pending_review` / `active` / `rejected` / `disabled` / `closed`。

| 迁移 | 触发 | 接口 | 权限 | 触发方 | 副作用 |
| --- | --- | --- | --- | --- | --- |
| — → `pending_review` | 企业注册并提交资料 | `POST /company/v1/auth/register` | 公开 | 企业 | 建 `company` + `company_user`（owner）|
| `pending_review` → `active` | 后台审核通过 | `POST /admin/v1/companies/{id}/approve` 或 `POST /admin/v1/company-reviews` | `company.approve` | 后台 | 允许发布职位、查看简历 |
| `pending_review` → `rejected` | 后台驳回 | `POST /admin/v1/companies/{id}/reject` | `company.reject` | 后台 | 必填理由；企业可改资料重新提交 |
| `rejected` → `pending_review` | 企业补充资料重提 | `PATCH /company/v1/profile` + `PUT /company/v1/company-auth` | 企业 | 企业 | 清空上次驳回理由，重置审核时间 |
| `active` ⇄ `disabled` | 平台停用/恢复 | `PATCH /admin/v1/companies/{id}`（`status`） | `company.disable` | 后台 | 职位一并下架（不删），企业端只读 |
| `active`/`disabled` → `closed` | 企业注销 | `PATCH /admin/v1/companies/{id}` | `company.close` | 后台 | 职位全下架、成员停用、置只读 |

- **企业改名触发重新认证**：`name` 变更后 `company_auth.status` 回到 `pending_review`，防「先过审再改名」。
- 企业状态与企业认证状态是两条独立线：`company.status` 决定能否经营，`company_auth.status` 决定是否已实名。

## 4. 企业认证 company_auth

状态：`pending_review` / `approved` / `rejected`。接口 `GET|PUT /company/v1/company-auth`（幂等 PUT），审核由 `POST /admin/v1/company-reviews` 承载。

| 迁移 | 触发 | 规则 |
| --- | --- | --- |
| — → `pending_review` | 首次提交 | 营业执照、法人、企业对公信息齐全才允许提交 |
| `pending_review` → `approved` | 后台通过 | 记录 `reviewed_at`、`reviewer` |
| `pending_review` → `rejected` | 后台驳回 | 必填理由；再次提交回到 `pending_review` |
| 审核中重复提交 | — | 返回 `409`，不允许覆盖在审材料 |

## 5. 职位 job

状态（`JobPostStatus`）：`draft` / `pending_review` / `published` / `rejected` / `offline` / `closed` / `expired`。

| 迁移 | 触发 | 接口 | 权限 | 触发方 |
| --- | --- | --- | --- | --- |
| — → `draft` | 新建未提交 | `POST /company/v1/job-posts`（`submit=false`） | `job_post.create` | 企业 |
| `draft` → `pending_review` | 提交审核 | `POST /company/v1/job-posts/{id}/submit` | `job_post.submit` | 企业 |
| — → `pending_review` | 新建即提交 | `POST /company/v1/job-posts`（`submit=true`） | `job_post.create` | 企业 |
| `pending_review` → `published` | 审核通过 | `POST /admin/v1/job-posts/{id}/approve`、`POST /admin/v1/job-post-reviews` | `job_post.approve` | 后台 |
| `pending_review` → `rejected` | 审核驳回 | `POST /admin/v1/job-posts/{id}/reject` | `job_post.reject` | 后台 |
| `rejected`/`published`/`offline` → `draft` | 编辑已发布职位 | `PATCH /company/v1/job-posts/{id}` | `job_post.update` | 企业 |
| `published` → `offline` | 平台下架 | `POST /admin/v1/job-posts/{id}/offline` | `job_post.offline` | 后台 |
| `published` → `closed` | 招满/企业关闭 | `POST /company/v1/job-posts/{id}/close` | `job_post.close` | 企业 |
| `published` → `published` | 刷新（重新排序，非状态迁移） | `POST /company/v1/job-posts/{id}/refresh` | `job_post.refresh` | 企业 |
| `published` → `expired` | 到期 | 定时任务（每小时） | 系统 | — |

- **编辑已发布职位自动回 `draft`**（或直接 `pending_review`，按 `job_review_required` 配置），必须重新审核才能再次曝光；前端提示「修改后需重新审核」。
- `refresh` 扣减套餐配额，必须带幂等键（`Idempotency-Key`），重复请求返回首次结果。
- `expired` 由 `job.expires_at` 驱动；`expires_at` 为空表示长期有效（按租户 `job_expire_days` 默认值写入）。
- `duplicate` 生成 `draft` 副本，不复制审核记录与置顶状态。

## 6. 投递 job_apply

状态（`ApplicationStatus`）：`submitted` / `viewed` / `communicating` / `interviewing` / `offered` / `rejected` / `withdrawn`。

| 迁移 | 触发 | 接口 | 触发方 |
| --- | --- | --- | --- |
| — → `submitted` | 求职者投递 | `POST /api/v1/applications` | 求职者 |
| `submitted` → `viewed` | 企业打开简历 | `PATCH /company/v1/applications/{id}`（`status=viewed`，隐式） | 企业 |
| `viewed`/`submitted` → `communicating` | 发起沟通 | `POST /company/v1/conversations` 或 `PATCH /company/v1/applications/{id}` | 企业 |
| 任意 → `interviewing` | 创建面试 | `POST /company/v1/interviews` | 企业 |
| 任意 → `offered` | 标记录用 | `PATCH /company/v1/applications/{id}` | 企业 |
| 任意 → `rejected` | 不合适 | `PATCH /company/v1/applications/{id}` | 企业 |
| 任意（非终态）→ `withdrawn` | 求职者撤回 | `POST /api/v1/applications/{id}/withdraw` | 求职者 |

- `viewed` 是**幂等的一次性迁移**：同一投递只记第一次查看时间（`last_action_at`）。
- 企业侧回退（如 `offered` → `communicating`）不开放；改错由客服介入，走审计。
- 每次迁移写 `job_apply_log`（`from_status`、`to_status`、`operator_type`、`remark`），用户侧时间线直接读该表。
## 7. 面试 interview

状态（`InterviewStatus`）：`pending` / `confirmed` / `completed` / `cancelled` / `no_show`。

| 迁移 | 触发 | 接口 | 触发方 |
| --- | --- | --- | --- |
| — → `pending` | 企业发起面试 | `POST /company/v1/interviews` | 企业 |
| `pending` → `confirmed` | 求职者确认 | `POST /api/v1/interviews/{id}/confirm` | 求职者 |
| `pending`/`confirmed` → `cancelled` | 任一方取消 | `POST /api/v1/interviews/{id}/cancel`、`POST /company/v1/interviews/{id}/cancel` | 双方 |
| `pending`/`confirmed` → `no_show` | 到点未参加 | 定时任务（`scheduled_at + 2h`） | 系统 |
| `confirmed` → `completed` | 企业标记完成并填反馈 | `POST /company/v1/interviews/{id}/complete` | 企业 |

- 改期 = 取消旧面试 + 新建一条，保留完整历史。
- `duration_minutes` 用于计算 `no_show` 判定时点与冲突检测。

## 8. 支付订单 payment_order

状态（`OrderStatus`）：`pending_payment` / `paid` / `cancelled` / `expired` / `refunding` / `refunded`。

| 迁移 | 触发 | 接口 | 触发方 |
| --- | --- | --- | --- |
| — → `pending_payment` | 下单 | `POST /company/v1/orders` | 企业 |
| `pending_payment` → `paid` | 支付回调成功 | `POST /payments/callback/{channel}` | 渠道 |
| `pending_payment` → `cancelled` | 用户取消 | `POST /company/v1/orders/{id}/cancel` | 企业 |
| `pending_payment` → `expired` | 超时未付（15 分钟） | 定时任务（每分钟） | 系统 |
| `paid` → `refunding` | 发起退款 | `POST /admin/v1/orders/{id}/refund` | 后台 |
| `refunding` → `refunded` | 渠道退款成功 | 退款回调/主动查询 | 渠道 |

- **回调幂等**：`(channel, transaction_no)` 唯一；重复回调只更新 `notify_at`，不重复发货。`biz_synced_at` 非空即视为已发货，二次回调直接返回成功。
- **发货必须与支付解耦**：`paid` 后先写 `payment_order.status`，再异步发放套餐/置顶（写 `biz_synced_at` 兜底重试）。
- 手工对账（`POST /company/v1/orders/{id}/sync-payment`）只允许在 `pending_payment` 状态调用。
- 套餐订单 `company_package_order`、置顶订单 `job_top_order` 复用同一状态集：`pending_payment` / `active` / `expired` / `closed`。

## 9. 退款 payment_refund

状态：`pending` / `succeeded` / `failed` / `cancelled`（新表，契约 `POST /admin/v1/orders/{id}/refund`）。

| 迁移 | 触发 | 说明 |
| --- | --- | --- |
| — → `pending` | 后台发起退款 | 校验可退金额 ≤ `paid_cent - 已退`，写 `reason`、操作人 |
| `pending` → `succeeded` | 渠道成功 | 回写 `payment_order.refund_amount_cent`/`refunded_at`，订单转 `refunded` |
| `pending` → `failed` | 渠道失败 | 保留失败原因，允许重试（新退款单） |
| `pending` → `cancelled` | 后台撤销 | 仅未提交渠道前允许 |

## 10. 发票 invoice_request

状态（`InvoiceStatus`）：`pending` / `issuing` / `issued` / `rejected` / `cancelled`。

| 迁移 | 触发 | 接口 | 触发方 |
| --- | --- | --- | --- |
| — → `pending` | 企业申请开票 | `POST /company/v1/invoices` | 企业 |
| `pending` → `issuing` | 后台接单 | `POST /admin/v1/invoices/{id}/issue` | 后台 |
| `issuing` → `issued` | 上传发票文件 | 同上传后二次提交 | 后台 |
| `pending`/`issuing` → `rejected` | 驳回 | `POST /admin/v1/invoices/{id}/reject` | 后台 |
| `pending` → `cancelled` | 企业撤销 | 企业侧取消（未开票） | 企业 |

- 金额以 `payment_order.amount_cent` 为准，禁止手填；同一订单不可重复开票（`UNIQUE(tenant_id, payment_order_id)`）。

## 11. 反馈 feedback / 投诉举报 report

**feedback**（`FeedbackStatus`）：`pending` → `processing` → `resolved` / `closed`；后台回复走 `POST /admin/v1/feedback/{id}/reply`（回复不强制改状态）。

**report**（`ComplaintStatus`）：`pending` → `processing` → `upheld` / `rejected` / `closed`；接口 `POST /admin/v1/complaints/{id}/handle`。

| 字段 | 规则 |
| --- | --- |
| `result` | 处理结论（对举报人可见） |
| `penalty` | 处置措施：`none` / `warning` / `offline_job` / `disable_company` / `ban_user` |
| 联动 | `offline_job` → 对应 `job.status = offline`；`disable_company` → `company.status = disabled`；两者都写审核日志 |

- 举报处理必须留痕：`handled_by`、`handled_at`、`handle_remark` 三项非空才算完成。
- 匿名举报（`anonymous = 1`）不记录 `reporter_user_id`，避免前端泄露。

## 12. 招聘会 job_fair / 报名 event_signup

**job_fair**（`JobFairStatus`）：`draft` → `published` → `ended` / `cancelled`；`ended` 由 `end_at` 驱动（定时任务）。

**event_signup**（`JobFairSignupStatus`）：`pending` → `confirmed` | `rejected`；已确认后可 `checked_in`；用户可 `cancelled`。

| 迁移 | 触发 | 规则 |
| --- | --- | --- |
| — → `pending` | 用户报名 | `POST /api/v1/job-fairs/{id}/signup`；`capacity` 满则 409 |
| `pending` → `confirmed` | 后台审核 | `signup_enabled` 且无人工审核时为自动确认 |
| `pending`/`confirmed` → `cancelled` | 用户取消 | `DELETE /api/v1/job-fairs/{id}/signup` |
| `confirmed` → `checked_in` | 现场签到 | 后台导出/签到接口 |

- `signup_deadline` 之后禁止新增报名；导出走 `signup_export_log` 审计。

## 13. 简历 resume

状态（`ResumeStatus`）：`active` / `blocked`（仅后台可改，`PATCH /admin/v1/resumes/{id}`）。
- `is_public` 与 `status` 解耦：`is_public=0` 只是不进人才库搜索，仍可正常投递。
- `is_default` 每用户唯一（`UNIQUE(user_id)` 由应用保证 + 迁移查重）。
- `top_expire_at` 到期后 `is_top` 自动失效，由查询条件判定，不改库。

## 14. 内容与运营

| 对象 | 状态集 | 关键迁移 |
| --- | --- | --- |
| `article` | `draft` / `published` / `offline` | `POST /admin/v1/articles/{id}/publish`、`/offline`；`published_at` 只在首次发布写入 |
| `agreement` | `draft` / `published` / `archived` | `POST /admin/v1/agreements/{id}/publish`；同一 `code` 只允许一个 `published` 版本 |
| `banner` | `enabled` / `disabled` | 时间窗 `start_at`/`end_at` 由查询过滤，不改状态 |
| `red_packet` | `scheduled` / `active` / `ended` / `disabled` | 领取写 `red_packet_claim`，`claim_count` 与 `claimed_amount_cent` 原子自增；`POST /api/v1/red-packets/{id}/claim` 必须幂等 |
| `live_room` | `scheduled` / `live` / `ended` / `cancelled` | 推流状态由回调驱动，`live_status` 与 `status` 分列（启停 vs 直播进度） |
| `chat_conversation` | `active` / `closed` | 关闭后禁止发消息，保留历史 |
| 审核队列（`moderation`） | `pending` / `approved` / `rejected` | `POST /admin/v1/moderation/{target_type}/{target_id}/approve\|reject` |

## 15. 定时任务清单

| 任务 | 频率 | 推进 | 幂等键 |
| --- | --- | --- | --- |
| 职位到期 | 每小时 | `published` → `expired` | `(job_id, expires_at)` |
| 订单超时 | 每分钟 | `pending_payment` → `expired` | `order_no` |
| 置顶/套餐订阅到期 | 每小时 | `active` → `expired` | `(biz_type, biz_id)` |
| 租户宽限（M10 已实现） | 每日 02:00 | `active` → `grace` → `frozen` | `tenant_id + 当日` |
| 租户归档（状态已实现，物理删除待补） | 每日 03:00 | 注销满 90 天 → `archived`；物理删除仍由 `hack/purge` 负责 | `tenant_id + 日期` |
| 面试未到场 | 每小时 | `pending`/`confirmed` → `no_show` | `interview_id` |
| 招聘会结束 | 每小时 | `published` → `ended` | `fair_id` |
| 红包结束 | 每小时 | `active` → `ended` | `packet_id` |
| 通知重试 | 每分钟 | 短信/微信失败重投（≤3 次） | `(template_code, biz_id)` |

## 16. 与契约的已知待办

| 项 | 现状 | 处理 |
| --- | --- | --- |
| `tenant.status` | 契约已含 `provisioning/active/grace/frozen/disabled/archived` | 与规划 §16.2 一致，已同步 |
| `interview.status` | 已加 `no_show` | 与 DDL 一致 |
| `event_signup.status` | 契约由 `signed/checked_in` 改为 `pending/confirmed/checked_in/cancelled/rejected` | 与 DDL、审核字段一致 |
| `company_closed` 后职位处理 | 契约未定义批量副作用 | 实现时按本文「全下架、不删除」执行，并在 `PATCH /admin/v1/companies/{id}` 文档补注 |