# 页面 → 端点映射

> 前端页面清单与所需端点对照。**契约是唯一事实源**（`docs/api/openapi/*.yaml`），本表只说明「这个页面打开时要打哪些接口、字段从哪来」。
> 旧接口清单见 `docs/inventory/routes.csv`（仅作能力参考），新旧对照见 `docs/api/RESOURCE-MAP.md`。

## 0. 通用约定

| 项 | 约定 |
| --- | --- |
| 版本前缀 | C 端 `/api/v1`、企业端 `/company/v1`、后台 `/admin/v1`、平台 `/platform/v1`、文件 `/files/v1` |
| 认证 | 全部走 `Authorization: Bearer <token>`；三端 token 不通用，`aud` 校验 |
| 分页 | `page`/`page_size`（默认 1/20，上限 100），响应 `{list,total,page,page_size}` |
| 错误 | 统一信封 `{code,msg,data}`，`code != 0` 即失败；`msg` 可直接展示 |
| 时间 | ISO 8601 带时区（`2026-11-20T10:00:00+08:00`） |
| 金额 | 整数分；前端负责格式化，禁止浮点运算 |
| 图片 | 一律返回 CDN/签名 URL + `file_id`，上传走 `POST /files/v1/uploads` |
| 幂等 | 下单、刷新职位、领取红包、支付回调必须带 `Idempotency-Key` |
| 首屏 | 首页只打 `GET /api/v1/home`；其余页面首屏 ≤ 2 个请求 |

## 1. C 端（小程序 / H5）

| 页面 | 主要端点 | 关键字段来源 | 说明 |
| --- | --- | --- | --- |
| 启动/更新检查 | `GET /api/v1/app-config` | `AppConfig.min_version`、`features` | 强制更新与功能开关，无需登录 |
| 登录/注册 | `POST /api/v1/auth/login`、`/auth/sms-code`、`/auth/register`、`/auth/wechat-login` | `token`、`refresh_token`、`Profile` | 微信静默登录失败再走短信 |
| 忘记密码 | `POST /api/v1/auth/password/reset` | — | 短信码 + 新密码，一次性 |
| 首页 | `GET /api/v1/home` | `banners`、`quick_entries`、`categories`、`recommend_jobs`、`latest_articles`、`notices`、`unread_notification_count` | 单接口聚合；任一区块失败返回 `[]` 并置 `degraded` |
| 职位搜索/列表 | `GET /api/v1/job-posts` | `JobPostSummary[]`（含 `company` 摘要）、`stats` | 筛选：`keyword/city_code/category_id/employment_type/salary_min_cent/experience_level` |
| 职位详情 | `GET /api/v1/job-posts/{id}` | `job` + `description/requirement` + `company` + `is_favorite` + `application_status` | 匿名可访问；一次拿到投递/收藏态，省 3 次串行 |
| 企业列表 | `GET /api/v1/companies` | `CompanySummary[]` | 行业/规模/城市筛选 |
| 企业主页 | `GET /api/v1/companies/{id}` | `company` + `active_job_count` + `jobs[]` | `jobs` 只给摘要，分页见职位列表 |
| 收藏 | `GET /api/v1/favorites`、`PUT|DELETE /api/v1/favorites/{job_id}` | `Favorite`（内嵌 `job` 摘要） | 收藏为幂等 PUT |
| 浏览历史 | `POST|GET|DELETE /api/v1/browse-history` | `BrowseHistoryItem`（内嵌 `job`） | 职位详情打开时 `POST` 上报，同一职位只刷新时间；支持清空 |
| 我的投递 | `GET /api/v1/applications` | `ApplicationSummary[]` | 状态时间线单独取详情 |
| 投递详情 | `GET /api/v1/applications/{id}` | `ApplicationSummary` + `ApplicationEvent[]` | 撤回：`POST /{id}/withdraw` |
| 我的面试 | `GET /api/v1/interviews`、`/{id}/confirm`、`/{id}/cancel` | `InterviewSummary` | 需展示 `duration_minutes`、`location`/`meeting_url` |
| 消息列表 | `GET /api/v1/conversations`、`/unread-count` | `ConversationSummary[]` | 轮询未读数即可，列表懒加载 |
| 会话详情 | `GET|POST /api/v1/conversations/{id}/messages` | `Message[]` | 发送用 `client_msg_id` 去重；标记已读 `POST /{id}/read` |
| 通知中心 | `GET /api/v1/notifications`、`/unread-count`、`/read-all` | `Notification[]` | `link` 决定跳转目标 |
| 简历列表 | `GET /api/v1/resumes` | `ResumeSummary[]` | 含 `is_default`、`is_public`、`is_top` |
| 简历编辑 | `GET|PUT /api/v1/resumes/{id}`、`POST /{id}/default`、`PATCH /{id}/visibility` | `Resume` + `ResumeEducation/Work/Project` | 子表整表提交，服务端做 diff |
| 简历附件 | `POST /api/v1/resumes/{id}/attachments`、`DELETE /{id}/attachments/{attachmentId}` | `ResumeAttachment` | 附件关联 `file_id` |
| 我的资料 | `GET /api/v1/auth/me`、`PUT /api/v1/profile`、`PUT /api/v1/profile/password` | `Profile` | 改密后旧 token 立即失效 |
| 文章列表/详情 | `GET /api/v1/articles`、`/{id}` | `ArticleSummary` | 分类：`news/guide/policy` |
| 招聘会 | `GET /api/v1/job-fairs`、`/{id}`、`POST|DELETE /{id}/signup` | `JobFairSummary`、`JobFairSignup` | 报名用 `capacity` + `signup_deadline` 校验 |
| 直播 | `GET /api/v1/live-rooms`、`/{id}`、`POST /{id}/reserve` | `LiveRoomSummary` | 预约与报名共用 `event_signup` |
| 红包 | `GET /api/v1/red-packets`、`POST /{id}/claim` | `RedPacket` | 领取幂等；`my_claimed_amount_cent` 有值即已领 |
| 分销 | `GET /api/v1/distribution`、`/distribution/records` | `DistributionSummary`、`CommissionRecord[]` | 邀请码/佣金汇总 |
| 活动汇总 | `GET /api/v1/activities/summary` | `ActivitiesSummary` | 活动 Tab 一次三块 |
| 反馈 | `GET|POST /api/v1/feedback`、`GET /{id}` | `Feedback` | 带 `page_url/app_version/device` 便于定位 |
| 举报投诉 | `GET|POST /api/v1/complaints`、`GET /{id}` | `Complaint` | 可匿名；`evidence_urls` 传 `file_id` |
| 协议 | `GET /api/v1/agreements`、`/{code}` | `AgreementBrief` | 需 `requires_consent` 的弹窗同意 |
| 字典/地区 | `GET /api/v1/dictionaries/{group}`、`/regions`、`/industries`、`/job-categories` | `DictionaryItem`、`RegionItem`、`IndustryItem`、`JobCategoryNode` | 本地缓存 24h，按 `updated_at` 失效 |
## 2. 企业端

| 页面 | 主要端点 | 关键字段来源 | 说明 |
| --- | --- | --- | --- |
| 登录/注册 | `POST /company/v1/auth/login`、`/auth/register` | `token`、`CompanyMember` | 注册后 `company.status = pending_review` |
| 工作台 | `GET /company/v1/dashboard` | `recruiting_job_count`、`today_apply_count`、`pending_apply_count`、`pending_interview_count`、`unread_message_count`、`package`、`todos` | 单接口，聚合 6 项计数 |
| 企业资料 | `GET|PATCH /company/v1/profile` | `CompanyDetail`/`Company` | 改名触发重新认证 |
| 实名认证 | `GET|PUT /company/v1/company-auth` | `CompanyAuthInfo` | 幂等 PUT；审核中重复提交 409 |
| 企业相册 | `PATCH /company/v1/profile`（`image_file_ids`） | `CompanyImage[]` | 全量提交（增删排序一次生效） |
| 子账号 | `GET|POST /company/v1/members`、`PATCH|DELETE /{id}`、`POST /{id}/reset-password` | `CompanyMember[]` | `DELETE` = 停用；主账号不可停用/重置 |
| 职位列表 | `GET /company/v1/job-posts` | `JobPostSummary[]` + `stats` | 按状态分组计数 |
| 职位编辑 | `POST /company/v1/job-posts`、`GET|PATCH|DELETE /{id}` | `JobPost` + `description/requirement` | 编辑已发布 → 回 `draft` |
| 职位动作 | `POST /{id}/submit|close|refresh|duplicate` | — | `refresh` 扣配额，需幂等键 |
| 投递列表 | `GET /company/v1/applications` | `ApplicationSummary[]` | 未读用 `is_unread` |
| 投递详情 | `GET|PATCH /company/v1/applications/{id}` | 摘要 + `ApplicationEvent[]` | PATCH 只允许推进状态，不允许回退 |
| 人才库 | `GET /company/v1/talents`、`/{id}` | `TalentSummary` | 只有 `is_public=1` 的简历可搜；`sort` 支持 `id/updated_at/work_years/education_level`；列表 30 次/分钟、详情 60 次/分钟；看详情扣 `resume_view` 配额 |
| 面试管理 | `GET|POST /company/v1/interviews`、`PATCH /{id}`、`POST /{id}/complete|cancel` | `InterviewSummary` | 改期 = 取消 + 新建 |
| 在线沟通 | `GET|POST /company/v1/conversations`、`/{id}/messages`、`/unread-count` | `ConversationSummary`、`Message` | 与 C 端同构，`peer.type` 区分求职者 |
| 套餐与订单 | `GET /company/v1/packages`、`/subscriptions/current`、`GET|POST /company/v1/orders`、`/{id}/pay|cancel|sync-payment` | `Package`、`Subscription`、`Order`、`PayParams` | 支付后以回调为准，前端只轮询 `GET /{id}` |
| 发票 | `GET|POST /company/v1/invoices`、`GET /{id}` | `Invoice` | 必须绑定 `payment_order`，金额只读 |
| 通知 | `GET /company/v1/notifications`、`/unread-count`、`/read-all` | `Notification[]` | — |

## 3. 后台（运营）

| 页面 | 主要端点 | 关键字段 | 说明 |
| --- | --- | --- | --- |
| 登录 | `POST /admin/v1/auth/login`、`/refresh`、`/logout`、`GET /me` | `AdminUser` + `roles`+`permission_codes` | 权限码驱动菜单与按钮 |
| 工作台 | `GET /admin/v1/dashboard`（`days=7|30|90`） | `counts`、`todos`、`applications_trend`、`new_companies_trend` | 待办跳转用 `path`；趋势区间默认近 7 日 |
| 职位审核 | `GET /admin/v1/job-posts`、`POST /{id}/approve|reject|offline`、`POST /admin/v1/job-post-reviews` | `JobPost`、`JobPostAuditRecord` | 批量走集合资源，逐条返回 |
| 职位管理 | `GET|PATCH|DELETE /admin/v1/job-posts/{id}` | `JobPost` | — |
| 企业审核 | `GET /admin/v1/companies`、`/{id}`、`POST /{id}/approve|reject`、`POST /admin/v1/company-reviews` | `AdminCompanyDetail`（profile/owner/auth/job_stats/package） | 一屏看完再批 |
| 企业管理 | `PATCH /admin/v1/companies/{id}` | `Company` | 停用/注销副作用见状态机文档 |
| 求职者 | `GET /admin/v1/job-seekers`、`GET /{id}`、`POST /{id}/status` | `JobSeeker`、`JobSeekerCounts` | 封禁即时踢下线（`ver` 递增）；`PATCH` 支持修改昵称/手机号/邮箱，校验失败回 422 |
| 简历库 | `GET /admin/v1/resumes`、`GET|PATCH /{id}` | `ResumeSummary` | `status=blocked` 屏蔽 |
| 投递记录 | `GET /admin/v1/applications`、`/{id}` | `ApplicationSummary` + 事件 | 只读排查 |
| 面试记录 | `GET /admin/v1/interviews` | `InterviewSummary` | 只读 |
| 订单 | `GET /admin/v1/orders`、`/{id}`、`POST /{id}/refund` | `Order` | 退款需二次确认 + 原因 |
| 发票 | `GET /admin/v1/invoices`、`POST /{id}/issue|reject` | `Invoice` | `file_url` 留空由系统生成 PDF 开票凭证 |
| 套餐与订阅 | `GET /admin/v1/packages`、`GET /admin/v1/subscriptions` | `Package` + `quota`、`AdminSubscription` | 只读：租户后台查看可售套餐与企业订阅/配额用量；写权限码保留未实现 |
| 招聘会 | `GET|POST /admin/v1/job-fairs`、`PATCH /{id}`、`GET /{id}/signups`、`GET /{id}/signups/export` | `JobFairSummary`、`JobFairSignup[]` | 报名导出为同步 CSV，筛选与列表一致 |
| 直播 | `GET|POST /admin/v1/live-rooms`、`PATCH /{id}` | `LiveRoomSummary` | 推流地址由后台生成 |
| 红包 | `GET|POST /admin/v1/red-packets`、`PATCH /{id}` | `RedPacket` | 发放在活动 Tab |
| 分销 | `GET /admin/v1/distribution/records` | `CommissionRecord[]` | 结算状态只读 |
| 文章 | `GET|POST /admin/v1/articles`、`PATCH|DELETE /{id}`、`POST /{id}/publish|offline` | `ArticleSummary` | `published_at` 只在首次发布写 |
| 广告位 | `GET|POST /admin/v1/banners`、`PATCH|DELETE /{id}` | `Banner` | `position` + `client` 控制投放位置 |
| 协议 | `GET|POST /admin/v1/agreements`、`PATCH|DELETE /{id}`、`POST /{id}/publish` | `AgreementBrief` | 同 `code` 仅一个 `published` |
| 公告 | `GET|POST /admin/v1/announcements`、`PUT /{id}`、`POST /{id}/publish` | `Announcement` | 发布/下线切换；支持分端投放 |
| 通知模板 | `GET /admin/v1/notification-templates`、`PUT /{code}` | `NotificationTemplate` | 改模板即时生效，灰度按渠道 |
| 内容审核 | `GET /admin/v1/moderation/queue`、`/records`、`POST /{target_type}/{target_id}/approve|reject` | `ModerationRecord` | 与职位/企业审核并列的第二道 |
| 敏感词 | `GET|POST /admin/v1/sensitive-words`、`POST /import|/test`、`PATCH|DELETE /{id}` | `SensitiveWord`、`SensitiveMatch` | 命中即写 `moderation_log` |
| 意见反馈 | `GET /admin/v1/feedback`、`/{id}`、`POST /{id}/reply` | `Feedback` | 回复同步发站内通知 |
| 举报投诉 | `GET /admin/v1/complaints`、`/{id}`、`POST /{id}/handle` | `Complaint` | 处置可联动下架/停用 |
| 管理员与角色 | `GET|POST /admin/v1/users`、`/{id}`、`POST /{id}/status`、`GET|POST /admin/v1/roles`、`GET /admin/v1/permissions/tree`、`GET /admin/v1/menus` | `AdminUser`、`Role`、`PermissionNode`、`MenuItem` | 权限码来源 `docs/domain/permissions.csv` |
| 字典 | `GET|PUT /admin/v1/dictionaries/{group}` | `DictionaryItem[]` | 修改即生效，C 端缓存 24h |
| 设置 | `GET|PATCH /admin/v1/settings` | `TenantSiteSettings`、`TenantContactSettings`、`TenantRecruitSettings` | 招聘规则（审核开关、有效期）在此 |
| 操作日志 | `GET /admin/v1/audit-logs` | `TenantAuditLog` | 含代操作标记 |
| 文件库 | `GET /admin/v1/files`、`DELETE /admin/v1/files/{id}` | `FileObject` | 本租户文件；按用途/上传端/文件名筛选 |
| 异步任务 | `GET /admin/v1/tasks/{id}` | `AsyncTask` | 批量导出/导入进度 |

## 4. 平台端（SaaS 运营）

| 页面 | 主要端点 | 关键字段 | 说明 |
| --- | --- | --- | --- |
| 租户列表 | `GET /platform/v1/tenants` | `Tenant`（含 `user_count`/`company_count`） | 状态筛选 |
| 平台菜单 | `GET /platform/v1/menus` | `MenuItem` | 按平台权限码过滤，前端异常时回退本地菜单 |
| 开通租户 | `POST /platform/v1/tenants` | `Tenant` + `TenantInitialAdmin` | 返回初始密码，仅展示一次 |
| 租户详情 | `GET|PATCH /platform/v1/tenants/{id}`、`POST /{id}/disable|enable` | `Tenant` | 停用原因必填 |
| 域名 | `GET|POST /platform/v1/tenants/{tenant_id}/domains`、`POST /domains/{id}/verify|set-primary`、`DELETE /domains/{id}` | `Domain`、`DnsRecord` | 未校验通过不可访问 |
| 套餐模板 | `GET|POST /platform/v1/packages`、`PATCH /{id}` | `PackageTemplate` | 影响所有租户可购套餐 |
| 配额 | `GET|PATCH /platform/v1/tenants/{tenant_id}/quotas` | `PlatformQuotaItem[]` | `limit/used/remaining` |
| 订阅 | `GET|POST /platform/v1/tenants/{tenant_id}/subscriptions`、`POST /subscriptions/{id}/cancel` | `PlatformSubscription` | 续费 → `tenant.status = active` |
| 微信配置 | `GET|PUT /platform/v1/tenants/{tenant_id}/wechat`、`POST /wechat/verify` | `WechatConfig`、`WechatAccountConfig` | 密钥只回显掩码 |
| 代操作 | `POST /platform/v1/tenants/{tenant_id}/impersonations`、`GET /impersonations`、`DELETE /{id}` | `Impersonation` | 票据 15 分钟，全量审计 |
| 平台审计 | `GET /platform/v1/audit-logs` | `PlatformAuditLog` | 只读 |

## 5. 前端适配工作量（相对旧接口）

| 端 | 变化 | 预估 |
| --- | --- | --- |
| C 端 | 首页由 5 请求合并为 1；收藏/投递态并入详情；分页字段统一 `page/page_size` | 5 人天 |
| C 端 | 消息发送加 `client_msg_id`；状态枚举由数字改字符串 | 3 人天 |
| 企业端 | 职位编辑后状态提示；刷新/置顶需幂等键；工作台改聚合接口 | 4 人天 |
| 后台 | 审核改集合资源 + 逐条结果；权限码驱动按钮；字典/设置拆分 | 3 人天 |
| 合计 | 页面组件保留，只改请求层与少量状态展示 | **约 15 人天** |

