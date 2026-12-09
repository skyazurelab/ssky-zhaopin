# 招聘后台前端（租户后台 + 平台控制台）

Vue 3 + TypeScript + Vite 5 + Element Plus 的中后台工程，一个代码库两个入口：

- 租户后台：`/`（`tenant_admin` token，全部 `/admin/v1/*`）
- 平台控制台：`/platform`（`platform` token，全部 `/platform/v1/*`）

只对接本仓库的 Go/GoFrame 后端（`server/`），接口与类型全部来自共享 SDK `@recruit/sdk`（`sdk/ts/src`，通过 Vite/TS 别名直接引用源码），不手写接口层。

## 1. 技术选型

| 层 | 选型 | 说明 |
| --- | --- | --- |
| 框架 | Vue 3.5 + TypeScript 5.6 | 与小程序、SDK 类型体系一致 |
| 构建 | Vite 5 | `@` → `src`，`@recruit/sdk` → `../../sdk/ts/src/index.ts` |
| UI | Element Plus 2.8 + icons | 表格、表单、树、抽屉 |
| 状态 | Pinia 2 | 仅会话、菜单、布局偏好 |
| 路由 | Vue Router 4（history） | 静态注册表 + 守卫 |
| 接口 | `@recruit/sdk` + Axios 适配器 | 适配器负责解包、单飞刷新、只读拦截 |
| 图表 | ECharts 5 + vue-echarts | 工作台 7 日趋势 |

## 2. 目录结构

```text
playwright.config.ts      # E2E 配置（读 e2e/.env.e2e.local，管理 dev server 启停）
e2e/
  support/                # 登录夹具、global-setup/teardown、dev-seed.sql
  *.spec.ts               # 认证 / 招聘 / 内容 / 交易 / 系统 / 平台 / 代登录 / 响应式
src/
├── api/client.ts        # Axios → SDK fetchImpl 适配；401 单飞刷新；代登录只读拦截
├── auth/token.ts        # access 内存、refresh sessionStorage；admin / platform 双命名空间
├── config.ts            # VITE_API_BASE_URL、VITE_TENANT
├── router/              # routes.ts（含 REGISTERED_PATHS 契约导出）、index.ts（守卫）
├── stores/              # session（登录/me/代登录）、menu（后端菜单 + 兜底）、app
├── composables/         # useTable、usePermission
├── components/          # PageHeader / DataTable / StatusTag / PermissionButton / ReasonDialog / SectionTabs
├── dict/status.ts       # 全部状态字典（label + tone），禁止在模板里写三元
├── utils/               # error(trace_id)、format(金额分/时间)、download(CSV)、idempotency
├── layouts/             # AdminLayout、PlatformLayout
└── views/               # auth / dashboard / recruit / content / finance / service / system / platform
```

## 3. 本地运行

前置：Go API 已启动，MySQL / Redis 正常，且租户 `demo` 下有后台管理员（见 §4）。

```bash
cd frontend/admin-web
npm install
npm run dev            # http://127.0.0.1:5173
```

其它命令：

```bash
npm run typecheck      # vue-tsc --noEmit
npm run build          # typecheck + vite build
npm run build:only     # 仅 vite build
npm run preview
npm run test:e2e       # Playwright E2E（自动拉起 5174 端口的 dev server）
npm run test:e2e:headed   # 有头模式，便于观察
npm run test:e2e:report   # 查看上轮 HTML 报告
```

E2E 前置：

1. Go API 已启动（默认 `http://127.0.0.1:8000`；本地可用 `E2E_API_BASE_URL` 指向其它端口）。
2. 复制 `e2e/.env.e2e.example` 为 `e2e/.env.e2e.local` 并填写 §4 的账号密码（该文件已在 `.gitignore` 中）。
3. 可选：执行 `e2e/support/dev-seed.sql` 造 1 笔已支付订单与 1 条待开发票，否则「订单/退款」用例会跳过。

```bash
mysql -h127.0.0.1 -P13306 -urecruit -p recruit < e2e/support/dev-seed.sql
```

E2E 默认端口 `5174`（可用 `E2E_PORT` 覆盖）。若该端口已有 dev server 会直接复用；由用例拉起的实例会在测试结束后自动关闭（Windows 下先 `process.kill`，再 `taskkill`/`Stop-Process` 兜底）。

环境变量（`.env.development` / `.env.production`，也可用同名进程环境变量覆盖）：

```dotenv
VITE_API_BASE_URL=http://127.0.0.1:8000
VITE_TENANT=demo
```

- `VITE_TENANT` 仅在开发环境使用，请求带 `X-Tenant: demo`；生产由租户域名（Host）解析，无需该头。
- 平台控制台不发送 `X-Tenant`（`tenant_id = 0`）。

入口：

- 租户后台登录：`http://127.0.0.1:5173/login`
- 平台登录：`http://127.0.0.1:5173/platform/login`
- 代登录落地页：`http://127.0.0.1:5173/auth/impersonate?ticket=...`

## 4. 开发账号（本地 dev 库）

dev 库初始 `admin_user` / `admin_role` 为空，登录会 401。已按后端 `auth.HashPassword` 的算法（`pbkdf2-sha256$120000$<salt>$<key>`，salt 16B、key 32B）写入以下种子：

| 端 | 账号 | 密码 | 角色 / 权限 |
| --- | --- | --- | --- |
| 租户后台（`X-Tenant: demo`） | `admin` | `admin/Admin@12345` | `tenant_admin`，`permission_json = ["*"]` |
| 平台控制台 | `ops` | `Ops@123456` | `admin_user.tenant_id = 0`，scope=platform 全平台权限 |

复现方式（任选其一）：

1. 按 `auth.HashPassword` 生成哈希后写库：

```sql
INSERT INTO admin_role (tenant_id, name, code, description, is_system, permission_json, status)
VALUES (1, '租户管理员', 'tenant_admin', '拥有租户后台全部权限', 1, '["*"]', 'enabled');

INSERT INTO admin_user (tenant_id, username, password_hash, name, role_id, status)
VALUES (1, 'admin', '<pbkdf2-sha256$...>', '租户管理员', <role_id>, 'active');

INSERT IGNORE INTO admin_user_role (tenant_id, admin_user_id, role_id) VALUES (1, <user_id>, <role_id>);

-- 平台账号：tenant_id = 0，role_id 可为 0，权限由 scope=platform 的权限表决定
INSERT INTO admin_user (tenant_id, username, password_hash, name, role_id, status)
VALUES (0, 'ops', '<pbkdf2-sha256$...>', '平台运营', 0, 'active');
```

2. 或走平台接口：平台控制台开通租户（`POST /platform/v1/tenants`）会自动创建初始管理员并返回一次性初始密码。

## 5. 认证、菜单与权限

- 登录：`POST /admin/v1/auth/login`（或 `/platform/v1/auth/login`）→ access/refresh + user/tenant/scope。
- access token 只存内存，refresh token 存 `sessionStorage`（关闭标签即失效），两个 scope 键名前缀隔离。
- 进入应用先 `GET .../auth/me` 拉取最新角色与权限，不信任登录响应里的权限。
- 401 单飞刷新（并发请求共享同一个 refresh Promise）；刷新失败清空会话并跳登录。
- 菜单：租户后台用 `GET /admin/v1/menus`（后端按权限过滤），接口异常时用 `stores/menu.ts` 内置兜底菜单；平台菜单为前端静态配置。
- 三层控制：路由 `meta.permission` → 菜单过滤 → 按钮 `PermissionButton`；`*` 直通，空权限一律拒绝，越权跳 `/403`。
- 平台代登录会话只读：顶部黄色横幅 + 到期时间，非 GET 请求在前端适配器直接拦截（后端仍会 403）。
- 代登录会话也带 refresh token（同样只进 `sessionStorage`，每次刷新轮换）：按 F5 后重新拉 access 并保持只读，不再掉回登录页。刷新只续 access，不延长总时长——`expires_at` 固定为票据兑换时刻 + access TTL，刷新接口返回的 `expires_at` 不变；代登录记录被撤销或超过 `deadline` 时 refresh 直接 401。后端在刷新时按票据里的 `act_by`/`imp` 重新签发只读声明，只读不会因刷新丢失。

## 6. 页面清单

### 6.1 租户后台

| 模块 | 路由 | 主要接口 |
| --- | --- | --- |
| 登录 | `/login` | `adminLogin`、`adminMe` |
| 工作台 | `/dashboard` | `adminGetDashboard` |
| 职位 | `/recruit/jobs`、`/recruit/jobs/:id` | 列表 / 详情 / 通过 / 驳回 / 下架 / 删除 / 批量审核 |
| 企业 | `/recruit/companies`、`/recruit/companies/:id`（`/companies` 重定向） | 列表 / 详情 / 审核 / 停用 / 恢复 |
| 简历库 | `/recruit/resumes`、`/recruit/resumes/:id` | 列表 / 详情 / 屏蔽 / 恢复 |
| 投递 | `/recruit/applications`、`/recruit/applications/:id` | 列表 / 详情 |
| 面试 | `/recruit/interviews` | 列表（时间区间、状态） |
| 资讯 | `/content/articles`、`/content/articles/new`、`/content/articles/:id` | CRUD + 发布 / 下线 |
| 广告位 | `/content/banners` | CRUD |
| 协议 | `/content/agreements`、`/content/agreements/:id`（`/system/agreements` 重定向） | CRUD + 发布 |
| 招聘会 | `/content/job-fairs`、`/content/job-fairs/:id` | CRUD + 报名名单 + CSV |
| 内容审核 | `/content/moderation` | 审核队列 / 记录 / 通过 / 驳回（含处罚） |
| 直播 | `/content/live-rooms` | 列表 / 新建 / 编辑 |
| 红包 | `/content/red-packets` | 列表 / 新建 / 编辑 |
| 订单 | `/finance/orders`、`/finance/orders/:id` | 列表 / 详情 / 退款（`Idempotency-Key`） |
| 发票 | `/finance/invoices` | 列表 / 开具 / 驳回 |
| 套餐与订阅 | `/finance/plans` | 套餐模板卡片（`adminListPackages`）+ 企业订阅列表（`adminListSubscriptions`，按企业/状态筛选，展示剩余天数与四类配额用量；只读） |
| 反馈 | `/service/feedback`、`/service/feedback/:id` | 列表 / 详情 / 回复 |
| 投诉 | `/service/complaints`、`/service/complaints/:id` | 列表 / 详情 / 处理 |
| 账号 | `/system/users` | 列表 / 新建（一次性初始密码）/ 编辑 / 启停 |
| 角色 | `/system/roles` | 角色列表 + 权限树勾选（`/admin/v1/permissions/tree`）+ 删除自定义角色（内置角色与仍有账号的角色受保护） |
| 消息推送 | `/system/notifications` | 广播列表 + 定向 / 全量发送（含定时） |
| 通知模板 | `/system/notification-templates` | 列表 / 编辑（标题、正文、启用） |
| 数据字典 | `/system/dictionaries` | 按分组整组覆盖（`apiGetDictionary` + `adminReplaceDictionary`） |
| 参数设置 | `/system/settings` | 站点 / 联系方式 / 招聘规则 / 通知开关 |
| 操作日志 | `/system/audit-logs` | 列表 / 详情抽屉 / CSV |
| 敏感词 | `/system/sensitive-words` | 列表 / 新增 / 编辑 / 删除 / 批量导入 / 文本测试 |
| 异步任务 | `/system/tasks/:id` | 状态轮询、进度、结果下载 |

### 6.2 平台控制台

| 模块 | 路由 | 主要接口 |
| --- | --- | --- |
| 登录 | `/platform/login` | `platformLogin`、`platformMe` |
| 租户列表 | `/platform/tenants` | 列表 + 开通（返回默认域名与一次性初始密码） |
| 租户详情 | `/platform/tenants/:id` | 资料编辑、停用 / 恢复、域名（新增 / 校验 / 设主 / 删除）、配额覆盖、订阅开通 / 取消、微信配置与联通性校验、代登录签发 / 吊销 |
| 套餐模板 | `/platform/packages`、`/platform/packages/:id`（`new` 为新建） | 列表 + 用量摘要；编辑价格（元↔分）、配额、卖点、推荐、状态 |
| 平台审计 | `/platform/audit-logs` | 列表 / 详情 / CSV |

## 7. 交互与数据约定

| 主题 | 约定 |
| --- | --- |
| 响应包 | `{ code, msg, data, trace_id }`；`code=0` 成功，其余由 SDK 抛 `ApiError` |
| 错误 | 列表页内联错误块（含 `trace_id` + 重试），操作类用 toast |
| 金额 | 传输与存储为整数分；展示 `¥1,234.56`；输入元转分（`yuanToCent`，禁止浮点累加） |
| 时间 | 接口 RFC3339（`YYYY-MM-DDTHH:mm:ss+08:00`），展示 `YYYY-MM-DD HH:mm` |
| 状态 | 统一 `dict/status.ts`（label + tone），新增状态只改字典 |
| 幂等 | 退款等资金操作带 `Idempotency-Key`，重复点击复用同一 key |
| 高风险操作 | 审核驳回、下架、停用、取消订阅、吊销票据等必须填原因并二次确认 |
| 并发 | `useTable` 用序号丢弃过期响应，防止筛选切换错乱 |
| 只读会话 | 代登录会话隐藏写按钮 + 前端拦截非 GET |

### 7.1 视觉规范（UI Token）

全站视觉统一由 `src/styles/tokens.css` 驱动，页面不写死色值与圆角；改主题只改 token。

| 分类 | Token | 说明 |
| --- | --- | --- |
| 中性色 | `--app-bg`、`--app-panel`、`--app-border`、`--app-text` / `-sub` / `-weak` | slate 冷灰体系，正文 `#1c2434`，辅助文字 `#8a93a8` |
| 语义色 | `--app-primary`、`--app-danger`、`--app-warning`、`--app-success`（各带 `-soft` 浅色底） | 主色 `#2563eb`；浅色底用于图标块、标签、提示条 |
| 圆角 | `--app-radius-sm` / `--app-radius` / `--app-radius-lg` | 6 / 10 / 14px；按钮与输入框 6–8px，面板 14px |
| 阴影 | `--app-shadow-sm` / `--app-shadow` / `--app-shadow-lg` | 面板默认 `-sm`，悬停/浮层逐级加深 |
| 布局 | `--app-sidebar-width`（224px）/ `--app-header-height`（60px） | 窄屏 <1200 自动折叠为 64px |
| Element Plus | `--el-color-*` 系列被 token 覆盖 | 主色、成功/警告/危险色与品牌色一致，避免默认 `#67c23a/#e6a23c/#f56c6c` 突兀 |

组件层约定（`src/styles/index.css` 全局）：

- `.page` 20px 内边距；`.page-title` 20px 标题 + 12px 灰色副标题。
- `.panel` 白底 + 14px 圆角 + 柔和阴影；面板内第二组 `.filters`（批量操作）自动渲染成浅灰虚线操作条。
- 表格：表头 `#f8fafc` + 600 字重、行高 11px 内边距、hover 淡蓝底；固定列（操作列）表头底色对齐。
- 侧栏：深色渐变底，菜单项为圆角胶囊，激活项左侧 3px 主色条；折叠态内缩成圆角方块。
- 顶栏：60px 高 + 轻阴影，右侧用户区为「圆形头像 + 昵称 + 下拉」。
- 登录页：品牌色径向光晕背景 + 44px 圆角 Logo + 42px 高主按钮。

## 8. 验证记录（2026-11-23）

| 项 | 结果 |
| --- | --- |
| `npm run typecheck` | 通过（0 error） |
| `npm run build` | 通过，产物 `dist/` |
| `npm run dev` + 全量路由模块编译 | 20 个页面/布局模块均 200，无编译告警 |
| 租户后台接口矩阵 | `auth/me`、`menus`、`dashboard`、`users`、`roles`、`permissions/tree`、`settings`、`audit-logs`、`sensitive-words`、`notification-templates`、`notifications`、`job-posts` 全 200 |
| 平台接口矩阵 | `auth/me`（21 项权限）、`tenants`、`tenants/{id}`、`domains`、`quotas`、`subscriptions`、`wechat`、`impersonations`、`packages`、`audit-logs` 全 200 |
| 字典写读回环 | `PUT /admin/v1/dictionaries/education` → `GET /api/v1/dictionaries/education` 数据一致 |
| Playwright E2E | `npm run test:e2e`：**28 条 / 27 passed / 1 skipped / 0 failed**（`impersonation` 需平台票据，取消订阅需 dev 库有 active 订阅，二者不具备时自动跳过），54s（chromium，1440×900） |
| 响应式回归 | 工作台/职位/订单/套餐与订阅 4 个页面在 1024 / 1280 / 1440 三档均无页面级横向溢出；1024 自动折叠侧栏（64px），1280+ 展开（224px） |
| 代登录只读 | 平台签发票据 → 落地 `/dashboard` → 横幅「只读会话」→ 职位页写按钮全部 `disabled` → 按 F5 仍停留原页、横幅与禁用态保持 |
| 角色通配保护 | `tenant_admin`（`*`）保存后权限仍为「全部权限（*）」，不再被覆盖成空数组；内置角色行不出现「删除」 |
| 角色删除 | 新建自定义角色 → 列表出现 → 二次确认删除 → 列表消失；角色下仍有账号时前端提示、后端 409 |
| 套餐与订阅（2026-12-07） | `adminListPackages` 返回 3 个套餐（含配额/卖点/推荐），`adminListSubscriptions` 返回 3 条订阅（2 active / 1 expired，剩余 13/84 天）；订阅状态按 `end_at` 推导，`status=active` 只返回未到期记录、`status=expired` 兼顾存量 `expired` 行；`boost_limit=0` 显示「未赠送」而非「不限」；浏览器 1280 宽下提案卡 315px × 3 列、无横向溢出；E2E 新增「两个标签可加载」 |
| 下一迭代 P1（2026-12-07） | 代企业续费弹窗预填企业并提交 `package-orders`（E2E 断言请求体与幂等键）；公告管理页支持列表/新增/编辑/发布/下线；招聘会详情页新增「导出报名 CSV」；工作台支持近 7/30/90 日切换，趋势标题与接口 `days` 同步 |

### 8.1 E2E 用例清单

| 文件 | 覆盖点 |
| --- | --- |
| `e2e/auth.spec.ts` | 登录成功进工作台、密码错误提示 + trace_id、未登录跳转携带 `redirect`、退出登录清空会话 |
| `e2e/recruit.spec.ts` | 职位列表与状态筛选、职位详情 + 驳回弹窗必填校验（取消不提交）、企业/投递/面试列表 |
| `e2e/content.spec.ts` | 资讯「创建 → 发布 → 下线 → 删除」闭环（自清理）、内容审核与招聘会页面 |
| `e2e/finance.spec.ts` | 订单列表与详情、退款弹窗（金额/已退金额展示 + 原因必填）、发票列表、套餐与订阅双标签 |
| `e2e/system.spec.ts` | 通配角色权限树只读且保存不清空、自定义角色新建→删除、账号/设置/字典/审计页加载、敏感词页 |
| `e2e/platform.spec.ts` | 平台登录进租户列表、租户详情六个标签页、套餐模板与平台审计 |
| `e2e/impersonation.spec.ts` | 平台签发代登录票据 → 只读横幅 → 写按钮禁用 → 站内路由跳转 → 页面刷新后仍保持只读（见 §9-12） |
| `e2e/responsive.spec.ts` | 1024/1280/1440 无横向溢出 + 侧栏折叠断言，并输出截图到 `test-results/screens/` |

### 8.2 UI 优化轮次（2026-11-23）

只改样式与布局标记，未触碰接口、文案与路由；E2E 选择器（`.stat`、`.page-title h2`、`.topbar .user`、`.sidebar-menu`）全部保持。

| 范围 | 改动 |
| --- | --- |
| `styles/tokens.css` | 补齐中性色/语义色/圆角/阴影梯度，覆盖 Element Plus 主色与成功/警告/危险色板 |
| `styles/index.css` | 面板阴影与 14px 圆角、表头底色 + 行 hover、按钮/标签/输入框/弹窗圆角、筛选区日期选择器收敛宽度、批量操作条 |
| `layouts/AdminLayout.vue` | 侧栏渐变底 + 胶囊菜单 + 激活态左侧色条 + 折叠态圆角方块；顶栏 60px + 圆形头像 |
| `layouts/PlatformLayout.vue` | 同上（红色系品牌） |
| `views/dashboard/Index.vue` | 统计卡改 CSS Grid（4 列，第 7 张跨 2 列补位）+ 图标块 + 30px 大数字 + 悬停抬升；趋势/待办改为等高双栏 |
| `views/auth/Login.vue`、`PlatformLogin.vue` | 径向光晕背景、44px 圆角 Logo、42px 高主按钮、底部分隔信息区 |

验证：`npm run typecheck` 0 error、`npm run build` 通过、`npm run test:e2e` **23 passed / 46.7s**；三档截图见 `test-results/screens/`。

> 提示：若长时间运行的 `vite dev` 在改样式后出现 `xAxis "0" not found`，是 ECharts 在 HMR 下丢失组件注册导致的开发态现象，重启 dev server 即恢复（生产构建与全新启动的 dev server 均正常）。

### 8.3 回归补强（2026-12-04）

| 项 | 结果 |
| --- | --- |
| 菜单补全 | 后端 `menuTree()` 扩到 7 个一级菜单（内容运营 6 / 交易 2 / 客服 2 / 系统设置 9 子项），`stores/menu.ts` 兜底同步 |
| 表格列宽 | `DataTable` 操作列默认 240→120，逐页收窄；1440 视口下 22 张表格 `scrollWidth` 与容器同为 1138，固定列遮挡 0 px |
| 404 响应 | 修复状态处理器二次写包，`/api/v1/*` 404 只返回一段 JSON，后台详情页显示「资源不存在」 |
| C 端通知 | `/api/v1/notifications` 与 `unread-count` 对求职者 token 返回 200 |
| 巡检 | 25 个后台页面全部 ok（无 4xx/5xx、无控制台报错） |
| E2E | 23 passed / 0 failed（指向工作区 8031 服务） |
| 菜单选中态 | 企业管理、协议管理菜单路径与真实路由对齐（`/recruit/companies`、`/content/agreements`），参数设置页标题与菜单统一；25 个菜单项逐一点击，路径 / 标题 / 高亮全部一致 |

完整数据见 `docs/exec/VERIFY-JOINT-2026-12-04.md`。

## 9. 已知缺口

| # | 现象 | 影响 | 处理 |
| --- | --- | --- | --- |
| 1 | dev 库 `admin_user` / `admin_role` 初始为空 | 无法登录 | 已按 §4 写入种子；建议后端补 `make seed-admin` |
| 2 | 数据字典表为空，任意分组 `GET /api/v1/dictionaries/{group}` 返回 404「字典分组不存在」 | 字典页初始无数据 | 页面已按 404 提示“暂未初始化，可直接新增后保存”，保存走整组覆盖即可创建 |
| 3 | ~~`/admin/v1/notice*` 无接口~~ | ~~公告管理页未落地~~ | 已修复（2026-12-07）：新增 `/admin/v1/announcements` 列表/新增/编辑/发布下线 4 端点与 `content/announcements` 页面 |
| 4 | ~~租户侧 `package.*` / `subscription.*` 无 admin 接口~~ | ~~租户后台无套餐页~~ | 已修复（2026-12-07）：新增 `GET /admin/v1/packages`、`GET /admin/v1/subscriptions`（只读，`package.list` / `subscription.list`），后台 `/finance/plans` 双标签页落地；写权限码保留未实现 |
| 5 | 无后端导出接口 | 大数据量导出 | 招聘会报名已支持后端同步 CSV（2026-12-07）；其余页面仍按当前筛选项前端导出 |
| 6 | 无独立文件库接口（仅上传） | 不做文件管理页 | 上传组件嵌入业务表单 |
| 7 | ~~`/admin/v1/dashboard` 无时间范围参数~~ | ~~工作台固定 7 日~~ | 已修复（2026-12-07）：新增 `days=7/30/90`，后台工具栏切换 |
| 8 | 无 `/platform/v1/menus` | 平台菜单前端静态维护 | `stores/menu.ts` 中 `PLATFORM_MENU` |
| 9 | 浏览器验收此前无自动化 | 视觉回归风险 | 已补 Playwright（响应式 + 关键链路，见 §8.1），仍建议人工抽查弹窗高度 |
| 10 | 后端 `/admin/v1/menus` 曾只返回 5 个一级菜单，已实现页面不在菜单里 | 只能直达 URL | 已修复（2026-12-04）：`adminusers.menuTree()` 补全为 7 个一级菜单，页面全部可达 |
| 11 | 无 `DELETE /admin/v1/roles/{id}` | 自定义角色只能新建不能删除 | 已修复（2026-12-05）：后端补删除接口（204/403/404/409），角色页加删除入口与二次确认，E2E 覆盖「新建 → 删除」 |
| 12 | 代登录会话没有 refresh token（access token 只在内存） | 代登录期间按 F5 会掉回登录页 | 已修复（2026-12-05）：后端给只读会话签发可轮换的 refresh token（payload 带 `act_by`/`imp`/`readonly`/`deadline`），刷新时重新签发只读声明且不延长总时长；前端解析并持久化 `readonly`/`expires_at`/`impersonation_id`。E2E 补 `page.reload()` 断言，浏览器实测 `POST /admin/v1/auth/refresh` 200 后仍在原页 |
| 13 | dev 库无订单与发票数据 | 「订单/退款」用例自动跳过 | 已提供 `e2e/support/dev-seed.sql`，本地按此造数后用例可跑 |
| 14 | 职位管理等宽表在 1280/1440 需横向滚动，固定操作列遮挡右侧列 | 数据列需左右滚动查看 | 已修复（2026-12-04）：操作列 120–240 自适应 + 逐页收窄列宽，1440 下全部表格无横向滚动 |
