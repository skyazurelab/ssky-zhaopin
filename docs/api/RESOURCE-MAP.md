# 资源与端点映射

> 旧控制器 → 新资源。只列主要域，完整旧路由见 `docs/inventory/routes.csv`。

## 认证与账号

| 旧控制器 | 新资源 | 端点 |
| --- | --- | --- |
| Login、Password、Auth | `/auth` | `POST /login`、`POST /refresh`、`POST /logout`、`GET /me`、`POST /password/reset` |
| Admins、Role、Menu | `/admins`、`/roles`、`/permissions`、`/menus` | 标准 5 件套；权限树 `GET /permissions/tree` |
| Account、Profile | `/profile` | `PUT /profile` 更新资料、`PUT /profile/password` 改密 |

## 企业与职位

| 旧控制器 | 新资源 | 端点 |
| --- | --- | --- |
| Company、Authcompany、CompanyAuth | `/companies`、`/company-auth` | 列表/详情/审核 `POST /companies/{id}/approve` |
| Zpxx、Job、Jobauditlog | `/job-posts` | 标准 5 件套；`POST /{id}/approve`、`/reject`、`/offline` |
| Data、Dict、Industry、Sort、Region | `/dictionaries`、`/industries`、`/job-categories`、`/regions` | 读多写少；后台只保留字典维护端点 |

## 简历与流程

| 旧控制器 | 新资源 | 端点 |
| --- | --- | --- |
| Resume、Talent、ResumeTop | `/resumes`、`/talent` | 标准 5 件套；`POST /resumes/{id}/refresh` |
| Apply、Jobapplylog | `/applications` | `POST /applications`、`PATCH /{id}`（状态）、`GET /{id}` |
| Interview | `/interviews` | 标准 5 件套；`POST /{id}/cancel`、`/confirm` |
| Favorite、Browse、Collection | `/favorites`、`/browse-history` | `PUT/DELETE /favorites/{jobId}`；浏览记录 `POST /browse-history` 上报、`GET` 查询、`DELETE` 清空 |

## 沟通与通知

| 旧控制器 | 新资源 | 端点 |
| --- | --- | --- |
| Chat、ChatOpen | `/conversations`、`/messages` | 列表、历史、发送；未读数 `GET /conversations/unread-count` |
| Notice、Usernotice、Email、Subscribe | `/notifications`、`/notification-templates` | 列表、已读、全部已读；模板 `GET/PUT /admin/v1/notification-templates` |

## 系统与配置

| 旧控制器 | 新资源 | 端点 |
| --- | --- | --- |
| Setting | `/admin/v1/settings` | `GET`、`PATCH`，站点/联系方式/招聘规则/通知开关按分组部分更新 |
| Region | `/api/v1/regions` | 按 `parent_code` 逐级查询，匿名可访问，可缓存 24 小时 |
| Notice模板 | `/admin/v1/notification-templates` | 列表 + 按 `code` 覆盖保存，不支持新增或删除模板 |

## 交易与运营

| 旧控制器 | 新资源 | 端点 |
| --- | --- | --- |
| Payment、Order、Companypackageorder | `/orders`、`/payments` | 下单、支付参数、回调、退款；`GET /orders/{id}` |
| Package、Member | `/packages`、`/subscriptions` | 平台维护套餐；租户查订阅 |
| Topping、Jobtoporder、ResumeTop | `/boosts` | 创建置顶订单、查状态 |
| Invoice | `/invoices` | 申请、列表、详情、下载 |
| Jobfair、Signup | `/job-fairs`、`/signups` | 列表/详情/报名/取消 |
| Live、Redpacket、Distribution、Activity、Ad | `/live-rooms`、`/red-packets`、`/distribution`、`/activities`、`/ads` | 按资源收敛，活动聚合用 `GET /activities/summary` |

## 内容与治理

| 旧控制器 | 新资源 | 端点 |
| --- | --- | --- |
| Article、Banner、Slider、Agreement | `/articles`、`/banners`、`/agreements` | 标准 5 件套；C 端只读 |
| Feedback、Complaint、Moderation、Sensitive | `/feedback`、`/complaints`、`/moderation`、`/sensitive-words` | 提交、列表、处理动作 |
| Report、Audit、Operation | `/dashboard`、`/audit-logs` | 报表并入工作台聚合，不单独建 `/reports`；招聘会报名导出为同步 CSV，批量导入/导出仍走异步任务 |

## 平台侧（新增）

| 资源 | 端点 |
| --- | --- |
| `/platform/v1/tenants` | 列表、详情、创建、停用、注销、进入租户 |
| `/platform/v1/domains` | 绑定、校验、设为主域名 |
| `/platform/v1/packages`、`/quotas`、`/subscriptions` | 套餐模板、配额、续费 |
| `/platform/v1/wechat` | 公众号/小程序配置、`unionid_ready` 校验 |
| `/platform/v1/impersonations` | 票据签发、吊销、访问记录 |
| `/platform/v1/audit-logs` | 平台操作审计，只读 |

## 回调（新增）

| 端点 | 说明 |
| --- | --- |
| `GET /webhooks/wechat/message` | 微信服务器地址校验，回显 `echostr` |
| `POST /webhooks/wechat/message` | 消息与事件推送，验签 + 按 `MsgId` 幂等，异步处理 |
| `POST /payments/callback/{channel}` | 支付结果通知，按 `out_trade_no` 幂等 |

## 聚合端点

| 端点 | 替代 |
| --- | --- |
| `GET /api/v1/home` | 首页 banner + 分类 + 推荐职位 + 公告 |
| `GET /api/v1/job-posts/{id}` | 职位详情 + 企业摘要 + 当前用户收藏/投递状态 |
| `GET /company/v1/dashboard` | 企业工作台计数与待办 |
| `GET /admin/v1/dashboard` | 租户后台计数与待办 |
