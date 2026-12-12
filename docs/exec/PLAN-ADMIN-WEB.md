# 后台前端开发规划（租户后台 + 平台控制台）

> 版本：v1.0 / 2026-11-23
> 范围：`frontend/admin-web`（新建）
> 依据：`docs/api/openapi/*.yaml`、`docs/domain/permissions.csv`、`docs/db/ddl/*.sql`
> 关联：C 端小程序 `frontend/mini-program`、共享 SDK `sdk/ts`
> 状态：已落地首轮（M1–M5 页面与工程完成，见 §14）

## 0. 结论摘要

- 后台前端拆成两个入口、共用一套工程：租户后台（`/`）与平台控制台（`/platform`），分别使用 `tenant_admin` 与 `platform` 两个 token 命名空间，避免串权。
- 复用现有 `@recruit/sdk`：SDK 已覆盖 `admin/v1`、`platform/v1` 的主要调用与类型，前端只实现一个 Axios 版 `Client` 适配器，不重复手写接口层。
- 页面按 OpenAPI 现状落地：租户后台 73 个路径、平台 23 个路径（共 129 个操作），其中 P0 页面覆盖审核、招聘主链路、内容运营、交易与服务、系统权限。
- 动态菜单 + 路由守卫 + 按钮级权限三层控制，全部 fail closed；`/admin/v1/menus` 为空时使用内置路由表兜底。
- 建议 5 个里程碑、约 37 人日（1 名熟练前端），可与设计、后端补接口并行。
- 联调前必须补租户后台管理员账号：当前 dev 库 `admin_user` / `admin_role` 为 0。菜单由后端代码内置的 `menuTree()` 按权限过滤返回，不依赖 `admin_menu` 表。

## 1. 目标与边界

### 1.1 本期目标

| 端 | 目标 | 优先级 |
| --- | --- | --- |
| 租户后台 | 完成招聘业务闭环：职位/企业审核、简历与投递、面试、内容、招聘会/直播/红包、订单发票、反馈投诉、审核与敏感词、账号角色与审计 | P0 |
| 平台控制台 | 完成多租户运营：租户开通与停用、域名、套餐、配额与订阅、微信配置、代登录、平台审计 | P1 |
| 公共能力 | 登录/刷新/登出、动态菜单、权限指令、统一错误与 trace_id、文件上传、表格与筛选模板、状态字典、金额/时间格式化 | P0 |

### 1.2 不在本期

- 企业端 Web 工作台（`/company/v1`）单独排期，不并入本期导航。
- 支付渠道接入、发票真实开具、微信模板消息真实发送，仅做后台操作与状态展示。
- 新增后端业务接口；本期只消费现有契约，缺口在 §9 登记。
- 报表中心/自定义 BI；工作台仅使用 `/admin/v1/dashboard` 的固定 7 日数据。

## 2. 技术选型

| 层 | 选型 | 说明 |
| --- | --- | --- |
| 框架 | Vue 3.4 + TypeScript 5.6 | 与小程序、SDK 类型体系一致 |
| 构建 | Vite 5 | 开发热更新快；生产按租户域名部署静态资源 |
| UI | Element Plus 2.8 | 表格、表单、弹窗、树、日期范围成熟，适合中后台 |
| 状态 | Pinia 2 | 只存会话、菜单、全局偏好；服务端状态交给查询库 |
| 路由 | Vue Router 4（history） | 需要可分享的筛选 URL 与 403/404 页面 |
| 服务端状态 | @tanstack/vue-query 5 | 列表缓存、失效、重试、请求去重 |
| 接口 | `@recruit/sdk` + Axios 适配器 | SDK 提供函数与类型；适配器统一解包、刷新、错误 |
| 图表 | ECharts 5 + vue-echarts | 工作台 7 日趋势、审核量对比 |
| 时间 | dayjs + timezone 插件 | 统一按 Asia/Shanghai 展示 |
| 测试 | Vitest + Vue Test Utils + Playwright | 权限/格式化单测 + 关键链路 E2E |
| 规范 | ESLint + Prettier + vue-tsc | CI 必须 `typecheck` 与 `build` 通过 |
| 效率 | unplugin-auto-import / unplugin-vue-components | 按需引入 Element Plus，减少样板 |

不引入新的低代码平台或微前端：当前只有一个后台工程，过早拆分会增加部署与权限复杂度。

## 3. 工程结构

```text
frontend/admin-web/
├── index.html
├── package.json
├── vite.config.ts                 # @recruit/sdk -> ../../sdk/ts/src 别名
├── tsconfig.json
├── .env.development               # VITE_API_BASE_URL / VITE_TENANT
├── .env.production
└── src/
    ├── main.ts
    ├── App.vue
    ├── api/
    │   ├── client.ts              # Axios 实现 SDK Client；解包 envelope
    │   ├── session.ts             # 登录/刷新/登出/me
    │   ├── upload.ts              # /files/v1/uploads
    │   └── index.ts               # 按域聚合 SDK 函数
    ├── auth/
    │   ├── token.ts               # access 内存、refresh sessionStorage
    │   └── guard.ts               # 登录态、租户、权限守卫
    ├── router/
    │   ├── index.ts
    │   ├── routes.ts              # 静态路由表（菜单兜底）
    │   └── menu.ts                # 菜单树 -> 路由
    ├── stores/
    │   ├── session.ts             # 用户、租户、scope、permissions、readonly
    │   ├── menu.ts
    │   └── app.ts                 # 侧栏折叠、主题、语言
    ├── layouts/
    │   ├── AdminLayout.vue
    │   ├── PlatformLayout.vue
    │   └── AuthLayout.vue
    ├── components/
    │   ├── PageTable.vue          # 查询区 + 表格 + 分页
    │   ├── FilterBar.vue
    │   ├── StatusTag.vue
    │   ├── DetailDrawer.vue
    │   ├── AuditTimeline.vue
    │   ├── ReasonDialog.vue       # 驳回/下架/退款/停用必填原因
    │   ├── FileUpload.vue
    │   ├── PermissionButton.vue
    │   └── EmptyState.vue / ErrorState.vue
    ├── composables/
    │   ├── useTable.ts            # 分页、筛选、URL 同步、刷新
    │   ├── usePermission.ts
    │   └── useConfirm.ts
    ├── utils/
    │   ├── format.ts              # 金额/日期/状态/脱敏
    │   ├── error.ts               # ApiError + trace_id
    │   ├── download.ts            # CSV/文件
    │   └── idempotency.ts
    ├── views/
    │   ├── auth/
    │   ├── dashboard/
    │   ├── recruit/               # 职位、企业、简历、投递、面试
    │   ├── content/               # 文章、广告位、协议
    │   ├── operations/            # 招聘会、直播、红包、分销
    │   ├── finance/               # 订单、发票
    │   ├── service/               # 反馈、投诉
    │   ├── moderation/            # 审核队列、敏感词
    │   ├── system/                # 通知、字典、设置、账号、角色、审计、任务
    │   └── platform/              # 租户、域名、套餐、配额、微信、代登录、审计
    └── styles/
        ├── tokens.css
        └── index.css
```

## 4. 认证、租户与权限

### 4.1 登录与会话

1. `POST /admin/v1/auth/login`，请求体 `{ username, password, captcha_token? }`。
2. 成功返回 `access_token`、`refresh_token`、`user`、`tenant`、`scope`、`expires_in`。
3. access token 只放内存（Pinia），refresh token 放 `sessionStorage`；关闭标签页即失效。
4. 进入应用先 `GET /admin/v1/auth/me` 拉取最新权限与角色，不能只信任登录响应。
5. 401 时单飞刷新：并发请求共享同一个 refresh Promise；刷新失败清空会话并跳登录。
6. 登出调用 `POST /admin/v1/auth/logout`，无论成功与否都清理本地会话。

### 4.2 租户解析

- 生产：租户由 Host 解析（`tenant_domain.host`），后台按租户域名部署同一份静态资源。
- 开发：`VITE_TENANT=demo`，请求统一带 `X-Tenant: demo`；Host 命中优先于 `X-Tenant`。
- 登录响应中的 `tenant` 写入会话；切换租户只允许重新登录，不在前台切换，避免 token 与数据串租户。
- 平台控制台固定 `tenant_id=0`，只访问 `/platform/v1/*`；登录态与租户后台分开存储，键名前缀 `platform_`。

### 4.3 菜单与路由

- `GET /admin/v1/menus` 返回已按权限过滤的菜单树，字段：`id / parent_id / name / path / icon / sort / children`。
- 前端维护 `path -> component` 注册表；菜单只决定“是否展示”，路由组件必须存在于注册表，未知 path 落 404。
- 菜单由后端代码内置并经权限过滤；前端仍保留 `routes.ts` 注册表，用于把菜单 path 映射到组件，并在菜单接口异常时兜底。
- 平台控制台菜单为静态配置（后端暂无 `/platform/v1/menus`），按 `platform_*` 权限码过滤。

### 4.4 权限控制

| 层级 | 实现 | 失败策略 |
| --- | --- | --- |
| 路由 | `meta.permission`，守卫检查 `me.permissions` | 无权限跳 `/403`，不隐藏后放行 |
| 菜单 | 后端菜单 + 前端二次过滤 | 无权限不渲染 |
| 按钮 | `v-permission="'job_post.approve'"` 或 `PermissionButton` | 无权限禁用/不渲染；后端仍会校验 |
| 请求 | 后端 `403` 统一拦截 | 提示“无权限执行该操作”，保留 trace_id |

规则：

- 超级管理员 `*` 直接通过；空权限数组一律拒绝。
- 审核、退款、停用、删除等高风险操作必须二次确认，并要求填写原因。
- 代登录会话只读：顶部固定提示条，隐藏/禁用所有写操作；即使前端漏判，后端写请求返回 403。

### 4.5 平台代登录

1. 平台控制台在租户详情签发 `POST /platform/v1/tenants/{tenant_id}/impersonations`。
2. 拿到一次性票据后，新开标签页访问租户后台 `/auth/impersonate?ticket=...`。
3. 租户后台调用 `POST /admin/v1/auth/impersonate` 换取只读会话，5 分钟内有效。
4. 页面显示“平台代登录 · 只读”横幅与到期倒计时；退出时清理票据。

## 5. 页面与接口映射

### 5.1 租户后台（P0）

| 模块 | 页面/路由 | 主要接口 | 权限码 |
| --- | --- | --- | --- |
| 登录 | `/login` | `POST /admin/v1/auth/login`、`GET /admin/v1/auth/me` | 匿名 |
| 工作台 | `/dashboard` | `GET /admin/v1/dashboard` | `dashboard` |
| 职位 | `/recruit/jobs`、`/recruit/jobs/:id` | `GET/PATCH /admin/v1/job-posts`、`approve/reject/offline`、`POST /admin/v1/job-post-reviews` | `job_post.*` |
| 企业 | `/recruit/companies`、`/recruit/companies/:id` | `GET /admin/v1/companies`、`PATCH`、`approve/reject`、`POST /admin/v1/company-reviews` | `company.*` |
| 简历库 | `/recruit/resumes`、`/recruit/resumes/:id` | `GET /admin/v1/resumes`、`PATCH` | `resume.*` |
| 投递 | `/recruit/applications`、`/recruit/applications/:id` | `GET /admin/v1/applications`、`GET /{id}` | `application.*` |
| 面试 | `/recruit/interviews` | `GET /admin/v1/interviews` | `interview.list` |
| 资讯 | `/content/articles`、`/content/articles/:id` | `GET/POST/PATCH/DELETE /admin/v1/articles`、`publish/offline` | `article.*` |
| 广告位 | `/content/banners` | `GET/POST/PATCH/DELETE /admin/v1/banners` | `banner.*` |
| 协议 | `/content/agreements`、`/content/agreements/:id` | `GET/POST/PATCH/DELETE`、`publish` | `agreement.*` |
| 招聘会 | `/operations/job-fairs`、`/operations/job-fairs/:id` | `GET/POST/PATCH`、`GET /{id}/signups` | `job_fair.*` |
| 直播 | `/operations/live-rooms` | `GET/POST/PATCH /admin/v1/live-rooms` | `live_room.*` |
| 红包 | `/operations/red-packets` | `GET/POST/PATCH /admin/v1/red-packets` | `red_packet.*` |
| 分销 | `/operations/distribution` | `GET /admin/v1/distribution/records` | `distribution.read` |
| 订单 | `/finance/orders`、`/finance/orders/:id` | `GET /admin/v1/orders`、`GET /{id}`、`POST /{id}/refund` | `order.*` |
| 发票 | `/finance/invoices` | `GET /admin/v1/invoices`、`issue/reject` | `invoice.*` |
| 反馈 | `/service/feedback`、`/service/feedback/:id` | `GET /admin/v1/feedback`、`POST /{id}/reply` | `feedback.*` |
| 投诉 | `/service/complaints`、`/service/complaints/:id` | `GET /admin/v1/complaints`、`POST /{id}/handle` | `complaint.*` |
| 审核队列 | `/moderation/queue`、`/moderation/records` | `GET /admin/v1/moderation/queue|records`、`approve/reject` | `moderation.*` |
| 敏感词 | `/moderation/sensitive-words` | `GET/POST/PATCH/DELETE`、`import`、`test` | `sensitive_word.*` |
| 通知 | `/system/notifications`、`/system/notification-templates` | `GET/POST /admin/v1/notifications`、`GET/PUT /notification-templates` | `notification.*` |
| 字典 | `/system/dictionaries` | `PUT /admin/v1/dictionaries/{group}` | `dictionary.update` |
| 设置 | `/system/settings` | `GET/PATCH /admin/v1/settings` | `setting.update` |
| 管理员 | `/system/admins` | `GET/POST/PATCH /admin/v1/users`、`POST /{id}/status` | `admin_user.*` |
| 角色 | `/system/roles`、`/system/roles/:id` | `GET/POST/PATCH /admin/v1/roles`、`GET /permissions/tree` | `role.*` |
| 审计 | `/system/audit-logs` | `GET /admin/v1/audit-logs` | `audit_log` |
| 任务 | 全局任务抽屉 `/system/tasks/:id` | `GET /admin/v1/tasks/{id}` | `task.view` |

> 注意：`/admin/v1/users` 是**后台管理员账号**，不是 C 端求职者。`permissions.csv` 中 `user.list` 的备注与现有 OpenAPI 冲突，见 §9。

### 5.2 平台控制台（P1）

| 模块 | 页面/路由 | 主要接口 | 权限码 |
| --- | --- | --- | --- |
| 登录 | `/platform/login` | `POST /platform/v1/auth/login`、`GET /auth/me` | 匿名 |
| 租户 | `/platform/tenants`、`/platform/tenants/:id` | `GET/POST/PATCH /platform/v1/tenants`、`disable/enable` | `platform_tenant.*` |
| 域名 | 租户详情 Tab | `GET/POST /tenants/{id}/domains`、`verify`、`set-primary`、`DELETE` | `platform_domain.*` |
| 套餐 | `/platform/packages`、`/platform/packages/:id` | `GET/POST/PATCH /platform/v1/packages` | `platform_package.*` |
| 配额/订阅 | 租户详情 Tab | `GET/PATCH /tenants/{id}/quotas`、`GET/POST /subscriptions`、`cancel` | `platform_quota.*`、`platform_subscription.*` |
| 微信 | 租户详情 Tab | `GET/PUT /tenants/{id}/wechat`、`verify` | `platform_wechat.*` |
| 代登录 | 租户详情动作 + `/platform/impersonations` | `POST /tenants/{id}/impersonations`、`GET /impersonations`、`DELETE` | `platform_impersonation.*` |
| 平台审计 | `/platform/audit-logs` | `GET /platform/v1/audit-logs` | `platform_audit_log` |

### 5.3 公共能力

- 文件上传：`POST /files/v1/uploads`（预签名可走 `presign + complete`），图片回显统一走文件服务 URL；表单只保存 URL/ID。
- 导出：当前无后端导出接口，先提供“当前筛选结果 CSV”前端导出；大数据量导出等后端补任务接口。
- 全局搜索：先不做跨模块搜索；用菜单定位 + 各列表关键词。

## 6. 关键页面交互

### 6.1 列表页模板

统一结构：标题与说明 → 筛选区 → 批量操作栏 → 表格 → 分页。

- 筛选条件同步到 URL query，刷新/分享保持状态。
- 分页参数 `page`、`page_size`（最大 100），排序 `sort=-created_at,id`。
- 表格列：主信息、状态、关键时间、操作；长文本省略 + Tooltip。
- 空状态区分“无数据”和“筛选无结果”，后者提供“清空筛选”。
- 加载中保留表头骨架；请求失败显示错误块与重试，不显示空状态。

### 6.2 审核详情

- 左侧主体信息，右侧审核动作与历史记录。
- 通过：可填备注；驳回：原因必填（>= 5 字），前端与后端双重校验。
- 批量审核：逐条展示成功/失败原因；部分失败不整体回滚，给出失败清单。
- 审核完成后刷新列表与待办计数，并写审计（后端职责，前端展示 trace_id）。

### 6.3 工作台

- 顶部待办卡片：待审职位、待审企业、待处理投诉、待回复反馈。
- 中部 7 日趋势：投递量、新增企业；ECharts 折线/柱状。
- 底部快捷入口：跳转已筛选的审核队列。
- 显示 `generated_at` 与“30 秒缓存”提示；手动刷新走重新请求。

### 6.4 订单与退款

- 金额一律以“分”存储与传输，展示转元；输入元转分，禁止浮点累加。
- 退款前展示订单实付、已退、可退上限；超限由后端 422，前端展示字段错误。
- 退款请求带 `Idempotency-Key`（UUID v4），重复点击复用同一 key。
- 退款/开票/驳回均要求原因或备注，操作后刷新详情与列表。

### 6.5 角色与权限

- 权限树只读来自 `GET /admin/v1/permissions/tree`，按 menu/action 分组。
- 角色编辑用树形勾选，父节点勾选联动子节点；提交 `permission_codes` 全量替换。
- 系统内置角色不可删除、不可改编码，只允许改名称与权限。
- 修改自己的角色前提示“可能立即失去当前页面权限”，保存后重新拉取 `me`。

### 6.6 租户详情（平台）

- Tab：资料 / 域名 / 套餐与配额 / 微信 / 代登录 / 审计。
- 停用租户需输入租户名称确认；停用后所有子域与账号立即失效。
- 域名校验展示 TXT/CNAME 记录与最近校验时间；主域名不可直接删除。
- 微信 `app_secret` 只写不读，界面显示“已配置/未配置”，不展示明文。

## 7. 数据与交互规范

| 主题 | 约定 |
| --- | --- |
| 响应包 | `{ code, msg, data, trace_id }`；`code=0` 成功，其余抛 `ApiError` |
| 错误 | 统一 toast：`msg` + 可复制 `trace_id`；字段错误映射到表单 |
| 金额 | 整数分；展示 `¥1,234.56`；输入限制两位小数 |
| 时间 | 接口 RFC3339（+08:00）；展示 `YYYY-MM-DD HH:mm`；筛选结束时间取当日 23:59:59 |
| 状态 | 每个域一张字典表，集中维护 label/tone；禁止在模板散落三元表达式 |
| 幂等 | 资金、审核、批量操作带 `Idempotency-Key`；提交中禁用按钮 |
| 并发 | 同一列表请求只保留最后一次结果；切换筛选取消旧请求 |
| 权限 | 前端只做体验控制，所有写操作以后端校验为准 |
| 富文本 | 文章/协议预览使用后端文本转段落；如接 HTML 必须 DOMPurify |
| 可访问性 | 表单 label 关联、键盘可操作、对比度达 WCAG AA |
| 响应式 | 1440 为主；1280 正常；1024 侧栏折叠、表格横向滚动 |

## 8. 里程碑

| 里程碑 | 范围 | 交付物 | 退出标准 | 人日 |
| --- | --- | --- | --- | ---: |
| M1 基座与认证 | 工程脚手架、SDK 适配器、登录/刷新/登出、布局、动态菜单、权限守卫、工作台 | 可登录的空壳后台 + 工作台 | 登录→me→菜单→工作台全通；401 刷新单飞；403 页面正确 | 5 |
| M2 招聘主链路 | 职位审核、企业审核、简历库、投递、面试、审核队列 | 审核与招聘域页面 | 审核通过/驳回/批量、简历查看、投递详情、面试列表可用 | 9 |
| M3 内容与运营 | 文章、广告位、协议、招聘会、直播、红包、分销、通知 | 内容与运营域页面 | 文章发布/下线、协议版本发布、招聘会报名名单、通知发送可用 | 8 |
| M4 交易与服务 | 订单、发票、反馈、投诉、敏感词、字典、设置 | 交易与服务域页面 | 退款幂等、发票开具/驳回、反馈回复、投诉处理、敏感词测试可用 | 7 |
| M5 平台与验收 | 平台登录、租户、域名、套餐、配额/订阅、微信、代登录、平台审计；E2E 与文档 | 平台控制台 + 验收报告 | 租户开通→域名校验→配额调整→代登录全通；E2E 与构建通过 | 8 |
| **合计** | | | | **37** |

排期建议：

- M1 第 1 周完成；M2 与 M3 可并行（若 2 名前端），否则顺序执行。
- M4 依赖订单/退款接口联调环境；M5 依赖平台账号与租户开通流程。
- 设计稿需在 M1 结束前冻结列表、详情、审核三类模板，避免逐页返工。

## 9. 风险与后端缺口

| # | 问题 | 影响 | 建议 | 优先级 |
| --- | --- | --- | --- | --- |
| 1 | `admin_user`、`admin_role` 当前为空 | 后台无法登录 | 提供 `make seed-admin`，或先走平台开通租户流程生成管理员 | 阻塞 |
| 2 | `/admin/v1/users` 是后台管理员，但 `permissions.csv` 的 `user.*` 指向“求职者列表” | C 端用户管理页无法按权限备注实现 | 已解决（2026-12-12）：新增 `/admin/v1/job-seekers` 列表/详情/封禁三端点，后台补“求职者管理”列表页与详情页，`permissions.csv` 与 PAGE-MAP 同步，见 `docs/exec/ACCEPTANCE-JOBSEEKER.md` | 已解决 |
| 3 | 有 `notice.*` 权限与菜单，但没有 `/admin/v1/notices` 接口 | 公告管理页无法落地 | 暂用“通知群发”替代；后端补公告 CRUD | 中 |
| 4 | 租户后台 `package.*`、`subscription.*` 无对应 admin 接口（仅平台域） | 租户侧套餐/订阅页无数据源 | 本期隐藏租户侧入口，只在平台控制台实现 | 中 |
| 5 | `job_fair.export` 权限存在，但无导出端点 | 报名名单只能前端导出当前页 | 先做 CSV 当前结果导出；大数据量待后端任务 | 低 |
| 6 | 无后台文件列表接口，仅上传 | 不能做独立文件库 | 上传组件嵌入业务表单，不做文件管理页 | 低 |
| 7 | `/admin/v1/dashboard` 无时间范围参数，固定 7 日 | 工作台不能切换周期 | 本期固定 7 日；后续加 `days` 参数 | 低 |
| 8 | 平台无 `/platform/v1/menus` | 平台菜单需前端静态维护 | 前端静态路由 + `me.permissions` 过滤 | 低 |
| 9 | 后端菜单 path 与前端路由注册表不一致 | 点击菜单落 404 | 建立 path 契约测试：菜单返回值必须能在注册表命中 | 中 |
| 10 | C 端 `/api/v1/notifications` 绑定了 admin 权限码，求职者 token 返回 403（小程序联调发现） | 小程序通知页不可用 | 后端将该路由改为 app 域权限码或新增 app 通知权限 | 高（影响小程序） |
| 11 | 浏览历史 `RecordBrowse` 未接入职位详情（小程序联调发现） | 小程序“浏览历史”恒为空 | 职位详情读取时调用 `catalog.RecordBrowse` | 中（影响小程序） |
| 12 | 无 `GET /api/v1/profile`（小程序联调发现） | 资料编辑只能回填登录返回的昵称/头像 | 补 profile 读取接口或扩展 `/auth/me` | 中（影响小程序） |
| 13 | `/admin/v1/menus` 只返回 5 个一级菜单（工作台 / 招聘 / 企业 / 内容 / 系统） | 广告位、协议、直播、红包、订单、发票、反馈、投诉、通知、模板、字典、设置、审计、敏感词等**已实现页面不在菜单中**，只能直达 URL 访问 | 已解决（2026-12-12）：`menuTree()` 覆盖全部页面（含新增分销记录），并加 `TestMenuPathsMatchFeatureRoutes` 守住「菜单 path 必须已注册」，前端兜底菜单同步；异步任务只从任务创建方回链，不设独立入口 | 已解决 |
| 14 | 无 `DELETE /admin/v1/roles/{id}` | 自定义角色只能新建不能删除，E2E 无法造临时角色做权限保存回归 | 补角色删除/停用接口；补齐后可增加“创建角色 → 勾选权限 → 保存”E2E | 中 |
| 15 | 代登录会话无 refresh token（access 仅内存） | 代登录期间刷新页面即掉线回登录页 | 已修复（2026-12-05）：后端为 readonly 会话签发可轮换的 refresh token（带 `act_by`/`imp`/`readonly`/`deadline`，刷新不延长总时长，撤销即 401），前端 access 仍只在内存、refresh 进 `sessionStorage`，契约与 §4.1 安全约定不变，见 `docs/exec/VERIFY-JOINT-2026-12-04.md` §10 | 中 |

> 进展（2026-11-23）：风险 1 已在 dev 库解决（按 `auth.HashPassword` 算法写入 `admin` / `ops` 账号，详见 `frontend/admin-web/README.md` §4）；风险 2–8 仍按“前端降级 + 后端补接口”处理；风险 9 的 path 契约已由 `src/router/routes.ts` 导出的 `REGISTERED_PATHS` 固化，`stores/menu.ts` 在开发期对未知 path 打印告警（不阻断渲染）；本轮已补 Playwright 23 条用例（登录、职位审核弹窗、资讯全链路、退款弹窗、角色权限、平台租户、代登录只读、响应式三档）。风险 13/14/15 为本轮联调与 E2E 新发现，建议下个迭代排期。

## 10. 验收标准

1. `npm run typecheck`、`npm run build`、ESLint 全部通过；产物可直接部署到租户域名。
2. 路由权限矩阵：对每个路由用“有权限/无权限/空权限”三种 token 验证，无权限必须落 403。
3. 登录链路：错误密码、账号锁定、token 过期、refresh 失败、登出后再访问，均有明确提示与正确跳转。
4. 所有 P0 页面调用真实接口，不出现 mock 数据；列表分页、筛选、排序、空状态、错误重试可用。
5. 审核链路：职位/企业单条与批量审核、驳回原因必填、部分失败清单、审计记录可查。
6. 交易链路：订单详情金额正确、退款幂等、超额退款展示后端 422、发票开具/驳回可用。
7. 平台链路：开通租户→生成管理员→绑定并校验域名→调整配额→代登录只读，全流程通过。
8. 关键页面 E2E：登录、职位审核、文章发布、订单退款、角色权限保存至少 5 条 Playwright 用例。
   → 已完成 23 条（`frontend/admin-web/e2e/`，`npm run test:e2e` 全绿），覆盖上列 5 条链路 + 平台租户/套餐/审计 + 代登录只读 + 响应式。
9. 1024/1280/1440 三档宽度无横向错位；侧栏折叠、表格滚动、弹窗高度正常。
   → 三档宽度与侧栏折叠由 `e2e/responsive.spec.ts` 断言并留存截图；弹窗高度仍建议人工抽查。
10. 错误提示包含 trace_id 且可一键复制；控制台无未捕获异常与 4xx/5xx 静默失败。
   → 已完成（2026-12-07）：`TraceId.vue` 收敛 17 处错误块并带复制按钮，E2E 断言复制成功。

## 11. 工作量估算

| 角色 | 工作 | 人日 |
| --- | --- | ---: |
| 前端 | 页面、组件、联调、E2E | 37 |
| 设计 | 模板与关键页面 | 8 |
| 后端 | 缺口接口、种子数据、联调支持 | 6 |
| 测试 | 验收与回归 | 5 |

前端可按 2 人并行压缩到约 5 周：一人负责 M1/M2/系统权限，一人负责 M3/M4/平台；M5 合并验收。

## 12. 联调前置与命令

前置：

1. Go API 已启动（默认 `http://127.0.0.1:8000`），MySQL/Redis 正常。
2. 租户存在（dev 默认 `demo`），且已生成后台管理员与角色权限。
3. 准备至少 1 个待审职位、1 个待审企业、1 笔订单、1 条反馈，覆盖审核与交易页面。

本地启动（规划落地后）：

```bash
cd frontend/admin-web
npm install
npm run dev
```

环境变量：

```dotenv
VITE_API_BASE_URL=http://127.0.0.1:8000
VITE_TENANT=demo
```

平台控制台入口：`http://127.0.0.1:5173/platform/login`；租户后台入口：`http://127.0.0.1:5173/login`。

## 13. 附录：契约统计

- OpenAPI 路径：租户后台 73 个、平台 23 个；操作数 129 个（含同路径多方法）。
- 权限码：`docs/domain/permissions.csv` 中 admin 123 条、company 35 条、platform 21 条。
- SDK：`sdk/ts/src` 已按域生成 admin/platform 调用与类型；新增接口应改 `tools/sdk/gen_ts.py` 后重新生成，不手写补丁。
- 数据库：后台相关表见 `docs/db/ddl/003_tenant.sql`、`001_platform.sql`、`002_global.sql`、`004_m6.sql`、`006_m7.sql`。

## 14. 实施进度（2026-11-23）

工程位置：`frontend/admin-web`（约 45 个源文件，未改动 Go 后端与旧 PHP 项目）。运行与环境变量见该目录 `README.md`。

| 里程碑 | 状态 | 交付内容 |
| --- | --- | --- |
| M1 基座与认证 | 完成 | Vite + TS + Element Plus 工程、Axios↔SDK 适配（单飞 401 刷新、代登录只读拦截）、双 scope 会话、动态菜单 + 兜底、路由守卫与 `/403`、工作台（7 卡片 + 双折线 + 待办） |
| M2 招聘主链路 | 完成 | 职位列表/详情（通过、驳回、强制下架、删除、批量审核与失败清单）、企业列表/详情（审核、停用、恢复）、简历库、投递、面试 |
| M3 内容与运营 | 完成 | 资讯、广告位、协议、招聘会（含报名名单）、内容审核队列、直播间、红包活动；通知与模板 |
| M4 交易与服务 | 完成 | 订单（详情 + 幂等退款）、发票（开具/驳回）、反馈（回复）、投诉（处理）、敏感词（增删改查/导入/测试）、数据字典、系统设置、操作日志、异步任务 |
| M5 平台与验收 | 完成（弹窗高度人工抽查待补） | 平台登录、租户列表/开通、租户详情（域名、配额、订阅、微信、代登录）、套餐模板、平台审计、Playwright E2E（23 条）+ 响应式三档断言 |

与 §3 规划结构的差异（实现时按后端菜单聚合）：

- `views/operations/` 合并进 `views/content/`（招聘会、直播、红包）。
- `views/moderation/` 合并进 `views/content/moderation` 与 `views/system/sensitive-words`。
- 未落地 `distribution` 页面（后端仅有权限码、无菜单与接口，处理方式同 §9 风险 3/4）。

验证结果：

| 项 | 结果 |
| --- | --- |
| `npm run typecheck` / `npm run build` | 通过 |
| dev server 下 20 个页面/布局模块编译 | 全部 200，无告警 |
| 租户后台接口矩阵 | 12 个端点全 200（含 `permissions/tree` 31 个节点） |
| 平台接口矩阵 | 10 个端点全 200（platform `me` 返回 21 项权限） |
| 字典写读回环 | `PUT` → `GET` 一致 |
| Playwright E2E（`npm run test:e2e`） | 23 passed / 0 failed，43s；用例清单见 `frontend/admin-web/README.md` §8.1 |
| 响应式（1024/1280/1440） | 无页面级横向溢出；1024 侧栏自动折叠 64px，1280+ 展开 224px |
| 代登录只读 | 票据落地 → 只读横幅 → 职位页写按钮 disabled；后端对写请求返回 403 |
| 角色通配保护 | `tenant_admin`（`*`）保存后仍为“全部权限（*）”（修复前会被清空为空数组） |

遗留（对应 §10 验收标准）：

1. 后端菜单缺项（§9 风险 13）：多个已实现页面（订单、发票、投诉、字典、设置、审计、敏感词等）无法从侧边栏进入，只能直达 URL —— 需要后端补 `menuTree()`。
2. 角色无删除接口（§9 风险 14）：E2E 暂不覆盖“创建角色并勾选权限”。
3. 代登录会话刷新即掉线（§9 风险 15），需产品确认是否放宽 token 存储策略。
4. ~~dev 库数据字典为空，页面按“未初始化可新增”降级，建议后端补字典种子 SQL。~~ 已解决（2026-12-10）：开通租户时在同一事务内写入 12 组默认字典；见 `VERIFY-JOINT-2026-12-04.md` §20。存量租户仍需手工初始化。
5. 弹窗高度与表单密度仍需人工抽查（自动化只覆盖溢出与折叠）。

## 15. UI 视觉优化（2026-11-23 追加）

范围：仅 `frontend/admin-web/src` 下样式与布局标记，未改接口、文案、路由与 E2E 选择器。

### 15.1 设计基线

| 维度 | 落地 |
| --- | --- |
| Token 层 | `src/styles/tokens.css` 定义中性色（slate）、语义色 + `-soft` 浅色底、三级圆角、三级阴影、布局尺寸；并覆盖 Element Plus `--el-color-primary/success/warning/danger` 及 light/dark 派生色，使 EP 默认色板与品牌色一致 |
| 全局层 | `src/styles/index.css` 统一 `.page`/`.page-title`/`.panel`/`.filters`/表格/按钮/标签/输入/分页/弹窗/卡片样式；面板内第二组筛选自动渲染为浅灰虚线「批量操作条」；筛选区日期区间选择器收敛为 300px |
| 布局层 | 侧栏深色渐变 + 胶囊菜单 + 激活项左侧 3px 色条；折叠态内缩为圆角方块，子菜单折叠时以底色标示激活；顶栏 60px + 圆形头像 + 昵称；平台控制台使用红色系品牌变体 |
| 页面层 | 工作台统计卡改 CSS Grid（4 列，第 7 张跨 2 列补位）+ 图标块 + 30px 数字 + hover 抬升；趋势与待办改等高双栏；登录页径向光晕背景 + 44px Logo + 42px 主按钮 |

### 15.2 验收

| 项 | 结果 |
| --- | --- |
| `npm run typecheck` | 0 error |
| `npm run build` | 通过（`dist/` 产物正常） |
| `npm run test:e2e` | 23 passed / 0 failed，46.7s |
| 响应式 | 1024 侧栏 64px 圆角方块、1280/1440 展开 224px；三档无页面级横向溢出 |
| 截图复核 | `test-results/screens/`（工作台/职位管理/订单管理 × 1024/1280/1440）+ 登录页、平台控制台、职位详情人工复核通过 |

### 15.3 后续可选项（未实施）

1. 顶栏补面包屑与全局搜索（需路由 meta 补充层级信息）。
2. 表格列宽按内容自适应（职位列表在 1440 下仍需横向滚动，操作列固定可见）。
3. 明暗主题切换（token 已分层，补 `[data-theme]` 覆盖即可）。
4. 列表页骨架屏替代 `v-loading` 遮罩，减少首屏闪烁。

## 16. 菜单补齐（2026-12-12）

对应 §9 风险 13。`adminusers.menuTree()` 的后端菜单已覆盖全部已落地页面，前端兜底菜单与路由注册表同步。

| 项 | 变化 |
| --- | --- |
| 菜单项 | `menuTree()` 此前已补到 6 个一级菜单、20 余个子项（订单、发票、套餐、反馈、投诉、通知、模板、字典、设置、审计、敏感词、文件库均在内），唯一缺的是有接口无入口的「分销记录」：本轮新增 `/content/distribution`（`distribution.read`）与 `Distribution.vue`，并给兜底菜单补上此前漏掉的「套餐与订阅」 |
| 契约测试 | 后端 `TestMenuPathsMatchFeatureRoutes`：通配管理员拿到的菜单叶子 path 必须落在前端注册表，且注册表不得有「无菜单入口」的页面；新增/改名页面漏改任一侧都会失败 |
| 前端 E2E | `system.spec.ts` 新增「后端菜单每个入口都能命中真实页面」：逐一点击 `el-menu-item` 的 `index`，断言不落 404 |
| 未设独立入口 | 异步任务只有 `GET /admin/v1/tasks/{id}`（无列表端点），不挂菜单，仍由导出/批量操作完成后回链 |
| 文档 | `PAGE-MAP.md` 求职者条目改为 `/admin/v1/job-seekers`；§10 验收标准第 10 条更新为已完成 |
