# 三端联合验证报告（2026-12-04）

范围：`server/`（Go）、`frontend/admin-web`、`frontend/mini-program`。
本轮性质：先按问题清单修复，再对三端做一轮联合回归。

## 1. 环境

| 组件 | 地址 | 说明 |
| --- | --- | --- |
| Go API（Docker） | http://127.0.0.1:8000 | `recruit-app-1`，镜像为旧代码；`docker compose up --build` 因拉不到 `docker/dockerfile:1` 失败，本轮未更新 |
| Go API（工作区代码） | http://127.0.0.1:8031 | `go run ./cmd`，配置 `.tmp/config.local.yaml`（cache=memory、`auth.devSmsCode`） |
| MySQL / Redis | 127.0.0.1:13306 / 16379 | 容器均 `Up (healthy)` |
| 后台前端 dev | http://127.0.0.1:5173 | `VITE_API_BASE_URL=http://127.0.0.1:8031`、`VITE_TENANT=demo` |
| 小程序 H5 dev | http://127.0.0.1:8090 | 指向 8031，430×932 移动视口 |

## 2. 本轮修复清单

| # | 问题 | 处理 | 落点 |
| --- | --- | --- | --- |
| 1 | 404/405 响应出现两段拼接 JSON | 状态处理器先判断响应是否已写入，已写入则跳过 | `server/cmd/main.go` |
| 2 | C 端 `GET /api/v1/notifications*` 返回 403（路由错绑 admin 权限码） | 改为仅登录校验；企业端通知改用 `PermCNoticeRead`；权限表补 `c_notice` / `c_notice.read` | `server/internal/modules/notification/module.go`、`docs/domain/permissions.csv` |
| 3 | 小程序 H5 登录后回跳丢失 `id` 参数 | 选项改从 `$page.options` 兜底读取 | `frontend/mini-program/src/utils/navigation.js` |
| 4 | 协议定时发布用例依赖未来固定日期，时间一到必失败 | 改为相对当前时间 +3 天 | `server/internal/modules/agreement/module_test.go` |
| 5 | 后台菜单只返回 5 个一级菜单，多数页面只能直达 URL | 补全至 7 个一级菜单：内容运营 6 项、交易管理 2 项、客户服务 2 项、系统设置 9 项；前端兜底菜单同步 | `server/internal/modules/adminusers/service.go`、`frontend/admin-web/src/stores/menu.ts` |
| 6 | 1440 宽度下多张表格横向滚动、固定操作列遮挡末列 | `DataTable` 操作列默认 240→120，逐页收窄列宽与操作列宽度 | `frontend/admin-web/src/components/DataTable.vue` 及 14 个页面 |
| 7 | 站内信正文出现英文枚举（“状态更新为 withdrawn”） | 投递状态统一转中文文案（已投递/已查看/沟通中/面试中/已录用/不合适/已撤回） | `server/internal/modules/application/service.go` |
| 8 | 未登录访问招聘会详情会被简历接口 401 踢到登录页 | 仅在已登录时加载简历列表，访客可正常浏览 | `frontend/mini-program/src/pages/sub/activities/jobfair.vue` |

## 3. 后端

| 检查 | 结果 |
| --- | --- |
| `go build ./...` | 通过 |
| `go vet ./...` | 通过 |
| `go test ./... -count=1` | 通过，42 个包全绿，0 FAIL |
| `tools/exec/check_routes.py` | 272 个文档端点 = 272 个实现端点 |
| `tools/domain/check_permissions.py` | 181 条权限码（admin 123 / company 37 / platform 21），合法 |
| `tools/openapi/check_capabilities.py` | 212 个约定路径 / 24 个能力，0 问题 |
| `tools/openapi/check_examples.py` | 0 问题 |

接口实测（8031）：

| 用例 | 结果 |
| --- | --- |
| `GET /api/v1/job-posts/999999` | `404`，响应体仅一段 JSON（`40401 资源不存在`） |
| C 端 `GET /api/v1/notifications` | `200` |
| C 端 `GET /api/v1/notifications/unread-count` | `200`，`unread_total=3`（`by_type.application=3`） |
| 后台 `GET /admin/v1/menus` | `200`，7 个一级菜单：工作台 / 招聘 4 / 企业 0 / 内容 6 / 交易 2 / 客服 2 / 系统 9 |

## 4. 后台前端

| 检查 | 结果 |
| --- | --- |
| `npm run typecheck` / `npm run build` | 通过（主包 1.16 MB，未做分包） |
| 25 页巡检 | 全部 `ok`，无 4xx/5xx，无控制台报错 |
| 表格宽度（1440 视口，容器 1138） | 22 张表格 `scrollWidth = 1138`，固定列遮挡 0 px；`/content/moderation`、`/system/notification-templates` 复测已达标（平台租户/套餐页需平台账号，由 E2E 覆盖） |
| Playwright E2E（`E2E_API_BASE_URL=http://127.0.0.1:8031`） | 23 passed / 0 failed，45 s |
| 404 页面 | `/recruit/jobs/999999` 显示「资源不存在」，不再出现两段 JSON |
| 侧边栏 | 7 个一级菜单渲染正常，含新区块图标（钱包、客服） |

## 5. 小程序端

构建：`npm run build:h5`、`npm run build:mp-weixin` 均 `DONE Build complete`。

H5 运行态（登录用户 `13900001234`，验证码 `123456`）：

| 用例 | 结果 |
| --- | --- |
| 职位详情点「立即投递」（未登录） | 跳转 `login?redirect=…jobs/detail?id=1002`，`id` 已保留 |
| 验证码登录后回跳 | 回到 `/pages/sub/jobs/detail?id=1002`，页面标题与职位数据正常，登录请求命中 8031 |
| 21 个页面巡检 | 20 个页面 0 报错；1 个 404 为故意使用不存在的企业 id（页面正确显示「资源不存在」） |
| 访客访问招聘会详情 | 页面正常渲染，不再触发 401 跳登录（本轮修复） |

## 6. 未完成 / 建议

- ~~Docker 镜像仍是旧代码~~ 已补（见 §19）：2026-12-09 经国内镜像站拉取基础镜像后重建 `recruit-server:local`，容器已启动并通过健康检查。
- ~~主包 1.16 MB 未分包~~ 已澄清（2026-12-14）：1.16 MB 指后台 `admin-web` 构建产物，不是小程序。小程序 mp-weixin 主包实测 176 KB、子包 `pages/sub` 约 136 KB，远低于微信 2 MB/20 MB 限制，无需分包；同时删除了 7 张零引用 demo 图片（125 KB，主包 276 KB → 176 KB）。
- ~~短信仍为开发态替身~~ 已补（2026-12-14）：新增 `internal/sms` 网关适配，`RECRUIT_SMS_PROVIDER=gateway` 后走 HTTP 网关，缺配置直接报错；见 `docs/exec/ACCEPTANCE-SMS-GATEWAY.md`。支付侧一直是可配置的 wechat/alipay 适配器，只差商户凭据。小程序仍未配置正式 appid。
- ~~后端仍缺代登录 refresh~~ 已补（见 §10）；`DELETE /admin/v1/roles/{id}` 已补（见 §9）。
- ~~未登录访问「我的投递/收藏/通知」等受限页仍是「先 401 再跳登录」~~ 已补（见 §8）：`requireLogin` 前置拦截，游客页面零 401。

> 2026-12-09 状态：P2 全项已完成；`scripts/check.ps1` 全绿，后台 E2E 28 通过 / 1 跳过，小程序 H5 与 mp-weixin 构建通过。剩余仅部署与外部服务商事项（旧 Docker 镜像、主包体积、短信/支付替身）。

## 7. 补充：浏览历史写入（2026-12-05）

补齐 `POST /api/v1/browse-history`，小程序职位详情打开时自动上报，浏览历史不再恒为空。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 契约 | `docs/api/openapi/catalog.yaml` 新增 `apiRecordBrowseHistory`（204 / 400 / 401 / 404 / 422）与 `BrowseHistoryRecordRequest` | `validate.py` 273 个端点、`check_examples` 0 问题、`check_routes` 273 = 273 |
| 后端 | `internal/modules/catalog`：`POST` 路由 + `RecordBrowseJob`，同职位只刷新 `updated_at`；写入失败返回 500，主流程用的 `RecordBrowse` 仍为静默 | 新增 `TestRecordBrowseRoute`（401/403/400/422/404/去重/刷新/列表回读） |
| SDK | `tools/sdk/gen_ts.py`、`gen_go.py`、`gen_go_client.py` 重新生成 | Go SDK `go build`、TS examples `tsc` 均通过 |
| 小程序 | `src/api/index.js` 增 `recordBrowseHistory`；职位详情加载成功后调用（仅登录、失败静默） | H5 实测：打开职位 1003 触发 `POST 204`，浏览历史显示 2 条并按时间倒序 |

全量回归：`go test ./... -count=1` 全绿；`build:h5`、`build:mp-weixin` 通过；后台 Playwright E2E 23 passed。

## 8. 补充：游客态与菜单选中态（2026-12-05）

| 端 | 问题 | 处理 | 验证 |
| --- | --- | --- | --- |
| 小程序 | 游客直接打开「我的收藏 / 投递 / 面试 / 通知 / 浏览历史」会先发一次 401 再跳登录，且登录后落回首页 | `requireLogin` 在加载前拦截；`http.js` 的 401 兜底改用 `goLogin()` 携带当前页与参数 | 游客 5 个页面均零 401，跳转带 `redirect`；登录后回到原页面并正常出数据 |
| 后台 | 「企业管理」「协议管理」菜单路径与真实路由不一致，侧边栏选中态丢失 | 菜单路径改为 `/recruit/companies`、`/content/agreements`（旧路径保留重定向） | 四个页面实测 `is-active` 命中，25 页巡检仍全部 ok |
| 后台 | 菜单「参数设置」页内标题写作「系统设置」，与菜单不一致 | 路由 meta 与页面标题统一为「参数设置」 | 25 个菜单项逐一点击，路径 / 标题 / 高亮全部一致 |

## 9. 补充：角色删除（2026-12-05）

补齐 `DELETE /admin/v1/roles/{id}`，后台角色页可直接删除不再使用的自定义角色。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 权限 | `docs/domain/permissions.csv` 新增 `role.delete`（action / admin / role / sort 164），`go run ./hack/gen-permissions` 重新生成 | `check_permissions.py`：182 条权限码（admin 124 / company 37 / platform 21）合法 |
| 契约 | `docs/api/openapi/admin-users.yaml` 新增 `adminDeleteRole`，响应 204 / 403 / 404 / 409，`x-permission: role.delete` | `validate.py` 274 个端点、`check_examples` 0 问题、`check_routes` 274 = 274 |
| 后端 | `adminusers`：`DELETE` 路由 + `DeleteRole`；内置角色 409、角色下仍有账号 409（提示账号数）、不存在 404；删除在同一事务里清 `admin_role` 与 `admin_user_role` | 新增 `TestDeleteRole`：占用 409 / 内置 409 / 404 / 无权限 403 / 204 后角色与关联均消失 |
| SDK | 三个生成脚本重跑 | Go SDK `go build`、TS examples `tsc` 均通过 |
| 后台 | `Roles.vue`：自定义角色行新增「删除」（`role.delete` 门控，内置角色不显示），二次确认后调用接口；账号数 > 0 时先给出提示 | `typecheck`、`build` 通过；E2E 新增「可新建并删除自定义角色」 |

全量回归：`go vet ./...`、`go test ./... -count=1` 通过（42 个包、0 FAIL）；后台 Playwright E2E 24 passed；`npm run build` 通过（主包 1.16 MB）。

## 10. 补充：代登录会话刷新（2026-12-05）

修复已知缺口 #12：代登录会话的 access token 只在内存，按 F5 会掉回登录页。现在只读会话同样拿到 refresh token，刷新后仍是只读，且**不延长授权总时长**。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 契约 | `auth.yaml`：`ImpersonationResult` 新增 `refresh_token`；新增 `RefreshResult` / `RefreshEnvelope` / `RefreshOK`，4 个 `/auth/refresh` 的 200 统一为 `RefreshOK`（新增可选 `readonly` / `impersonation_id` / `expires_at`），普通登录响应不变 | `validate.py` 274 端点 OK、`check_examples` 0 问题、`check_capabilities` 0 问题；`check_routes` 274 = 274 |
| 后端 | `refreshPayload` 增 `act_by`/`imp`/`readonly`/`deadline`；`IssueImpersonation` 同时签发 access + refresh（refresh TTL = 剩余时长）；`refreshSession` 识别只读 payload 转入 `refreshImpersonation`：校验 deadline、记录存在且未撤销、租户一致后重新签发并保留只读声明。兑换时 `deadline = now + accessTTL`，每次刷新 access TTL = `min(accessTTL, 剩余)`，总窗口不延长 | 新增 `TestImpersonationRefreshKeepsReadonly`：刷新成功并轮换 refresh、claims 保留 `readonly`/`act_by`/`imp`、旧 refresh 重放 401、写操作 403、记录 revoked 后刷新 401 |
| SDK | 三个生成脚本重跑 | Go SDK `go build`、TS examples `tsc -p tsconfig.examples.json` 均通过；TS 类型 `RefreshResult = LoginResult & { readonly?; impersonation_id?; expires_at? }` |
| 后台 | `token.ts` 存 `expires_at`/`impersonation_id`；`api/client.ts` 刷新时解析 `readonly`/`expires_at`/`impersonation_id` 并同步只读态；`stores/session.ts` 落地代登录时保存 refresh、`bootstrap` 刷新后恢复只读与到期时间 | `typecheck`、`build` 通过；E2E `impersonation.spec.ts` 增加 `page.reload()` 后仍在 `/recruit/jobs`、横幅可见、写按钮 `disabled` |

全量回归：`go vet ./...`、`go test ./... -count=1` 通过（42 个包、0 FAIL）；后台 Playwright E2E **24 passed**（含刷新断言）；Kettu 浏览器实测：平台 `ops` 签发 admin 票据 → 落地只读会话 → 职位页写按钮全 `disabled` → 按 F5 触发 `POST /admin/v1/auth/refresh 200` 仍在原页、`sessionStorage` 只有 refresh token 且 `readonly: true`、`expires_at` 不变；小程序 H5 首页冒烟 `GET /api/v1/home 200` 正常渲染。

## 11. 补充：租户侧套餐与订阅（2026-12-07）

修复已知缺口 #4：租户后台此前没有任何 `package.*` / `subscription.*` 读取入口，套餐只在平台控制台可见。本轮按只读口径落地两个 GET，写权限码（`package.update`、`subscription.cancel`）保持保留、不实现。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 契约 | `orders.yaml` 新增 `GET /admin/v1/packages`（`adminListPackages`，`package.list`）与 `GET /admin/v1/subscriptions`（`adminListSubscriptions`，`subscription.list`，参数 `company_id` / `status` / `page` / `page_size`），新增 `AdminSubscription`、分页信封与响应示例 | `validate.py` 276 端点全有效、`check_examples` 0 问题、`check_capabilities` 0 问题；`check_routes` 契约 276 = 实现 276 |
| 后端 | `order` 域：`AdminListPackages` 复用套餐映射（可选配额）；`AdminListSubscriptions` 批量取套餐/企业名/在用子账号数（2 次查询，无 N+1），输出 `days_left` 与职位/简历/刷新/子账号四类 `used/limit/remaining`；仓储新增 `ListSubscriptions`（`Count` + `.Page()` 分页）与 `CountActiveMembersByCompanies` | `go test ./internal/modules/order/... -count=1` 通过（5.16s）；`go vet ./internal/modules/order/...` 通过；新增 `TestAdminListPackagesAndSubscriptions` 覆盖 200 / 403、`TestAdminSubscriptionsDeriveExpiredFromEndAt` 覆盖过期推导与筛选 |
| SDK | `gen_go.py` → `gen_go_client.py`（273 方法）→ `gen_ts.py` 重跑 | Go `go build ./...`、`go vet ./...` 通过；TS `tsc -p tsconfig.examples.json --noEmit` 通过 |
| 后台 | 新增 `/finance/plans`（`Plans.vue`）：套餐模板卡片（价格/原价/时长/配额/卖点/推荐）+ 企业订阅表（企业、套餐、状态、起止、剩余天数、四类配额用量，按企业 ID/状态筛选）；菜单「交易管理 → 套餐与订阅」；新增 `SUBSCRIPTION_STATUS` 字典；无 `subscription.list` 时隐藏订阅标签 | `npm run typecheck`、`npm run build` 通过；E2E `finance.spec.ts` 新增「套餐与订阅两个标签可加载」 |
| 小程序 | 9 个受限页（收藏/浏览历史/投递/面试/通知/反馈/资料编辑/聊天/简历编辑）在 `onLoad`/`onShow` 顶部前置 `requireLogin()`，下拉刷新分支同步短路 | 游客直达 `/pages/sub/profile/history`：地址栏立即变为登录页，`browser_network_requests` 中**没有任何 `/api/v1/**` 请求**（零 401）；短信登录后回跳原页并渲染 2 条浏览记录 |
| 数据 | dev 库原无套餐与订阅数据，本轮写入 3 个套餐（标准/专业/旗舰）与 3 条订阅（2 active + 1 expired）用于联调 | `adminListPackages` 返回 3 条、配额 20/100/5/3 等正确；`adminListSubscriptions` 返回 3 条，剩余天数 13 / 84 / 0 |

订阅状态口径：`company_package_order.status` 只在开通时写 `active`，到期不落库；列表返回与 `status` 筛选统一按 `end_at` 推导——`status=active` 只返回 `end_at` 为空或未到期的记录，`status=expired` 覆盖已到期与显式 `expired`，到期记录的 `days_left` 为 0，与配额判定（`quota.Check`）口径一致。

全量回归：后台 Playwright E2E **24 passed / 1 skipped / 0 failed**（47.9s；`impersonation` 需平台票据，dev 环境跳过）；Kettu 浏览器 1280 宽实测 `/finance/plans`：套餐卡片 315px × 3 列、343px 等高，页面 `scrollWidth = clientWidth = 1280` 无横向溢出；控制台仅 Vite 连接日志。

## 12. 补充：取消订阅 / 到期提醒 / trace_id 复制（2026-12-07）

按 `docs/exec/PLAN-NEXT-ITERATION.md` 的 P0 执行，三项全部落地。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 契约 | `orders.yaml` 新增 `POST /admin/v1/subscriptions/{id}/cancel`（`adminCancelSubscription`，`x-permission: subscription.cancel`，200 / 403 / 404 / 409），新增 `AdminSubscriptionAction` 与响应信封 | `check_routes.py --all`：契约 277 = 实现 277 |
| 后端 · 取消 | 仓储 `GetSubscription` / `CancelSubscription`（条件更新 `status='active' AND (end_at IS NULL OR end_at > now)`）；服务 `AdminCancelSubscription` 处理 404/409，并发下受影响 0 行返回 409，成功后清理 5 类配额 gauge；路由挂 `subscription.cancel` | 新增 `TestAdminCancelSubscription`：企业当前订阅非空 → 企业 scope 取消 403 → 管理员取消 200 `cancelled` → 重复 409 → `GET /company/v1/subscriptions/current` 为 `null` → `status=cancelled` total=1 → 不存在 404 |
| 后端 · 到期提醒 | 新增 `internal/reminder`：逐租户扫描 `DATE(end_at) = today+N`（N=7/3/1）的 active 订阅，取企业主账号，按模板 `subscription_expiring`（优先 inapp，缺省内置文案）渲染 `{{company}}/{{package}}/{{days}}/{{end_date}}`，`notice` + `user_notice` 同事务写入；`link_type=subscription`、`link_value=<订阅ID>:<天数>` 幂等。`jobs/subscription_reminder.go` 用 `gcron.AddSingleton` 注册，复用 `lifecycle.enabled` 开关，默认 `0 30 2 * * *`（`lifecycle.subscriptionReminderCron`） | 新增 `internal/reminder` 5 例：写入并渲染、重复执行只跳过、模板覆盖、`sms` 通道计数、无主账号跳过 + dry-run 零写库 + 非 active 租户忽略；SQLite 与 MySQL（真实 DDL）双模式均通过 |
| SDK | `gen_go.py` → `gen_go_client.py`（274 方法）→ `gen_ts.py` 重跑 | Go `go build ./...`、`go vet ./...` 通过；后台 `vue-tsc` 通过 |
| 后台 · 取消 | `Plans.vue` 订阅行新增「取消订阅」（`subscription.cancel` 门控，仅 `active` 显示），`ElMessageBox` 二次确认（确认取消 / 再想想），成功后刷新列表 | Kettu 浏览器实测：生效中行显示按钮、已取消行显示「—」；弹窗文案「取消「云启网络科技有限公司」的订阅「专业版」？取消后配额立即停止扣减，且不可恢复。」，点「再想想」关闭且数据不变 |
| 后台 · trace_id | 新增 `components/TraceId.vue`（文本 + 复制按钮 + 「已复制」态），替换 `DataTable` 与 16 处详情页/登录页/工作台的 trace 展示 | E2E 拦截 `GET /admin/v1/subscriptions` 返回 500 + `trace_id: e2e-trace-0001`：错误块显示、点「复制」提示「trace_id 已复制」、剪贴板回读一致 |
| E2E | `finance.spec.ts` 新增「生效中的企业订阅二次确认后可取消」（无 active 行时 skip）与「接口失败时 trace_id 可一键复制」 | `finance.spec.ts` 6 passed；全量 **27 passed / 0 failed**（50.4s） |

说明：

- 到期提醒的短信/邮件/微信通道目前按模板配置计数并记日志，仓库内没有服务商实现，实际落库通道只有站内信（inapp）。
- dev 库因取消用例发生数据变化：订阅 1 为 `cancelled`，订阅 2 在每次 E2E 后会被取消；本轮实测结束后已把订阅 2 恢复为 `active` 保留演示数据。
- E2E 与小程序无关（提醒只写 `company_user` 收件箱），小程序 `build:h5` 复跑通过。

全量回归：`go vet ./...` 通过；`go test ./... -count=1` **44 个包全绿**（含新增 `internal/reminder`）；后台 `npm run typecheck`、`npm run build` 通过；Playwright E2E 27 passed。

## 13. 补充：下一迭代 P1-1 ~ P1-4（2026-12-07）

按 `docs/exec/PLAN-NEXT-ITERATION.md` 的 P1 执行，四项全部落地。本轮不 commit。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 契约 | `orders.yaml` 新增 `POST /admin/v1/companies/{company_id}/package-orders`（`adminCreatePackageOrder`，`subscription.renew`，必带 `Idempotency-Key`，200/403/404/409/422）；`notifications.yaml` 新增公告列表/新增/编辑/发布下线 4 端点（`notice.read` / `notice.update`）；`job-fairs.yaml` 新增 `GET /admin/v1/job-fairs/{id}/signups/export`（`job_fair.export`，`text/csv`）；`system.yaml` 的 dashboard 新增 `days` 枚举 7/30/90（默认 7）与 422 | `check_routes.py --all`：契约 **283 = 实现 283**；`validate.py` 283 端点 / 220 路径 / 24 schema；`check_examples.py`、`check_capabilities.py` 均 0 问题 |
| 后端 · 代续费 | `order` 域新增 `AdminCreatePackageOrder`：校验企业与套餐，写一笔线下已支付 `package` 订单并立即开通订阅；企业已有生效订阅时新一期从原 `end_at` 顺延，否则从现在开始；配额重置为套餐上限；同一幂等键重放返回首次订单与订阅 | `TestAdminCreatePackageOrder`：企业 scope 403 → 缺幂等键 422 → 管理员 200（订单 `paid`、订阅 `active`、配额 used=0）→ 同键重放订单/订阅 ID 不变且库中仅 1 条 → 企业侧 `GET /company/v1/subscriptions/current` 立即生效 → 再购从上一期 `end_at` 开始 → 未知企业 404 / 未知套餐 422 |
| 后端 · 公告 | `notification` 域新增 `AdminAnnouncements` / `AdminCreateAnnouncement` / `AdminUpdateAnnouncement` / `AdminPublishAnnouncement`：公告只写 `notice`，不写个人收件箱；`status=draft/published`，发布记录首次 `published_at`，重复发布幂等，下线回草稿但保留发布时间 | `TestAdminAnnouncementLifecycle`：企业 scope 403 → 新建草稿（默认 draft、无发布时间）→ 关键字/状态筛选 → 编辑标题与目标端 → 发布记录时间 → 重复发布 `published_at` 不变 → 下线回 draft → 非法 action 422 → 不存在 404 |
| 后端 · 导出 | `jobfair` 域抽出 `signupQuery`，新增 `ListSignupsForExport`（不分页、筛选/排序同列表）与 `ExportSignups`；handler 输出 UTF-8 BOM + `encoding/csv`，表头 10 列：报名ID/姓名/手机号/状态/来源/简历ID/公司/意向岗位/备注/报名时间，时间转 CST `2006-01-02 15:04:05` | `TestExportSignupsCSVMatchesList`：CSV 行数与列表 total 一致、表头正确、排序一致、`source` 筛选生效、空导出仅表头，422/404/403 覆盖 |
| 后端 · 工作台 | `AdminDashboard` 新增 `Days`，趋势字段改名 `applications_trend` / `new_companies_trend`；`Dashboard(ctx, days)` 空值按 7，仅接受 7/30/90，其他 422；`buildTrend` 按自然日补零 | `TestDashboardCountsAndTrends`：默认 `days=7` 且两组趋势各 7 点、今日计数落在最后一点；`days=30` 30 点、`days=90` 90 点；`days=14` 422；待办四类齐全 |
| 后端 · 配额 gauge | 仓储新增 `ListActiveSubscriptionUsage`（每企业取 `id` 最大且未到期的 active 订阅，附套餐上限）；新增 `jobs/quota_usage.go`，`metrics.enabled=true` 时注册 cron（默认 `0 */10 * * * *`）并在启动后先跑一次；输出 5 类 `package_quota_usage_ratio{tenant,resource}`（`job_post` / `job_refresh` / `resume_view` / `boost` / `member`），同租户多企业取使用率最高的一条；无生效订阅时删除旧快照 | `TestCollectQuotaUsageRefreshesGauges`：1 租户 2 订阅，5 类比例 0.90/0.20/0.02/1.00/0.50；冻结租户不采集；订阅全部过期后 gauge 被清理 |
| SDK | `gen_go_client.py` 修复可选整数枚举 query 的空值判断（`schema_zero`），重生成 Go/TS SDK（**280 个操作方法**） | Go `go build ./...`、`go vet ./...` 通过；TS `tsc -p tsconfig.examples.json` 通过 |
| 后台 | `finance/Plans.vue` 新增「代企业续费」弹窗（预填企业、套餐、线下备注）；`content/Announcements.vue` 落地公告列表/新增/编辑/发布/下线；`content/JobFairDetail.vue` 新增「导出报名 CSV」（`job_fair.export` 门控，`downloadAdminCsv` 处理 BOM/401 刷新/错误 msg）；工作台工具栏新增近 7/30/90 日切换，标题与请求 `days` 同步 | `npm run typecheck`、`npm run build` 通过；E2E 新增「代企业续费弹窗预填企业并提交正确请求」并通过 |
| E2E | `finance.spec.ts` 下拉选项改为在可见的 `.el-select-dropdown` 内定位；全量 Playwright **28 条 / 27 passed / 1 skipped / 0 failed**（54.4s；`impersonation` 本轮执行通过） | skip 项为「生效中的企业订阅二次确认后可取消」：本轮联调消耗了 dev 库 active 订阅，首次运行该用例为 pass |

说明：

- 代续费走线下结算，不调用微信/支付宝；订单 `pay_channel` 为空、`paid_cent` 等于应付金额，订阅立即生效，避免把后台代操作混入真实支付回调。
- 招聘会导出为同步 CSV（当前量级足够），不再写 `signup_export_log`；需要大数据量导出时仍走异步任务体系。
- 配额 gauge 仅在后端配置 `metrics.enabled=true` 时注册；`metrics.Reset()` 会清空测试中的 gauge 快照。
- dev 库的 active 订阅被取消用例消耗后，E2E 的取消用例自动 skip；如需复跑，先在后台代企业续费一笔即可恢复。

Kettu 浏览器实测（5174 → 8123）：工作台默认「近 7 日」，切到「近 30 日」后标题同步为「近 30 日趋势」且 `GET /admin/v1/dashboard?days=30` 返回 200；招聘会 502 详情页显示「导出报名 CSV」，点击后提示「报名名单已导出」且 `GET /admin/v1/job-fairs/502/signups/export` 返回 200；公告管理页加载 3 条公告，编辑/下线按钮按权限显示。

全量回归：`go vet ./...` 通过；`go test ./... -count=1` **44 个包全绿**；契约 / 权限 / 示例 / 能力校验全部通过；后台 `npm run typecheck`、`npm run build` 通过；Playwright E2E 27 passed / 1 skipped。

## 14. 补充：软删职位物理清理接入定时任务（2026-12-08）

按 `docs/exec/PLAN-NEXT-ITERATION.md` 的 P2-3 执行。此前 90 天物理删除只能手工跑 `hack/purge`，本轮把它接进进程内任务，CLI 与定时任务复用同一实现。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 清理核心 | 新增 `server/internal/purge`：`JobPosts(ctx, db, now, options)` 删除 `deleted_at` 早于保留期且无 `job_apply` 的职位；支持 `DryRun`、`Batch`；`job` 表缺 `deleted_at` 时返回零值不报错；有投递的职位计入 `Skipped` 并保留 | `internal/purge` 3 例：dry-run 只统计不删除、分批删除并跳过有投递、旧表缺列不动 |
| 定时任务 | 新增 `jobs.RegisterPurgeJob`，与租户生命周期共用 `lifecycle.enabled` 开关；默认每日 04:00（`lifecycle.purgeCron`），保留期 `lifecycle.purgeRetentionDays=90`，批大小 `lifecycle.purgeBatch=200`；删除数与跳过数写日志，跳过时额外告警 | `go test ./internal/jobs/...` 通过；配置见 `server/manifest/config/config.yaml` |
| CLI | `hack/purge` 改为薄入口，保留 `--days/--dry-run/--batch/--dsn`，内部调用同一 `purge.JobPosts` | `go build ./hack/purge`、`go vet ./hack/purge` 通过 |
| 注册 | `cmd/main.go` 启动时注册 `RegisterPurgeJob`，失败即退出 | `go vet ./...` 通过 |

说明：本轮只覆盖**职位软删后的物理清理**；`tenant` 注销归档后的业务数据物理删除仍是独立议题（涉及交易/发票留存），不在本次范围内。

全量回归：`go vet ./...` 通过；`go test ./... -count=1` **44 个包全绿**。

## 15. 补充：人才库多字段排序与限流（2026-12-08）

按 `docs/exec/PLAN-NEXT-ITERATION.md` 的 P2-2 收尾：额度扣减与敏感词 422 此前已落地，本轮补上多字段 `sort` 与 429 限流。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 排序 | `GET /company/v1/talents` 接受 `sort`，白名单为 `id`、`updated_at`、`work_years`、`education_level`，逗号分隔多字段，`-` 前缀倒序；非白名单字段忽略并回退默认排序（置顶优先 + `updated_at` 倒序） | 新增 `TestTalentListSupportsMultiFieldSort`：`work_years` 升序、`-work_years` 降序、`work_years,-id` 多字段；`sort=password` 仍 200 且回退默认 |
| 限流 | 人才库按「企业 + 操作人 + 动作 + 分钟」做固定窗口计数：列表 30 次/分钟、详情 60 次/分钟；超限返回 429，带 `Retry-After` 响应头与 `data.retry_after`；计数走 `cachex`，Redis 后端可跨实例共享 | 新增 `TestTalentListRateLimit`：前 30 次 200，第 31 次 429、`code=42901`、`Retry-After` 与 `retry_after` 均在 1..60 |
| 错误响应 | `resp.Error` 增加可选 `Headers`，`Response` / `Recovery` 中间件写出错误前统一设置，供 429 等需要响应头的场景复用 | 既有中间件测试与全量测试通过 |
| 契约 | `resumes.yaml` 两个人才库端点补 429（引用 `TooManyRequests`），列表描述补充可排序字段与回退规则 | `check_routes.py --all`：283 = 283；`validate.py` 283 端点 / 220 路径 / 24 schema；示例与能力检查 0 问题 |

说明：

- 限流是固定分钟窗口，key 带分钟桶，不会出现持续请求导致窗口永不重置的问题。
- 单实例默认内存计数；多实例部署把 `cache.driver` 设为 `redis` 后，各实例共享同一组计数。
- 额度扣减口径未变：首次查看扣 1 次并写 `company_resume_view`，重复查看不扣；无有效套餐时按历史兼容不限制。

全量回归：`go vet ./...` 通过；`go test ./... -count=1` **44 个包全绿**；人才库模块新增 2 例测试通过。

## 16. 补充：套餐订阅过期落库（2026-12-08）

按 `docs/exec/PLAN-NEXT-ITERATION.md` 的 P2-4 收尾：此前 `company_package_order` 的过期只按 `end_at` 推导，报表若直接按 `status` 汇总会把过期订阅算成生效中，本轮把过期状态物化。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 落库 | 新增 `internal/expiry`：把 `status='active'` 且 `end_at <= now` 的行置为 `expired` 并刷新 `updated_at`；按 id 分批（默认 200），更新时再次限定 `status='active'`，重复执行幂等 | 4 例测试：到期置位且不动未来/关闭/待支付/长期有效行、`updated_at` 刷新、dry-run 只统计、第二次执行 0 行、旧表缺列安全返回 |
| 任务 | `jobs.RegisterSubscriptionExpiry` 复用 `lifecycle.enabled` 开关，默认每日 00:10（`lifecycle.subscriptionExpiryCron`），批大小 `lifecycle.subscriptionExpiryBatch` | `go test ./internal/expiry ./internal/jobs` 通过 |
| 兼容 | 读取侧仍保留 `end_at` 推导兜底：订阅列表筛选、配额扣减、`company.ActivePackage`、席位统计均未改动，任务未开启或刚到期时口径不变 | 全量测试通过 |
| 配置 | `config.yaml` 增加 `subscriptionExpiryCron` / `subscriptionExpiryBatch` | `cmd/main.go` 启动时注册 |

说明：`tenant_subscription` 由 `lifecycle` 任务随 `tenant.expires_at` 同步，不在本任务范围；本项只处理企业套餐快照。

全量回归：`go vet ./...` 通过；`go test ./... -count=1` **45 个包全绿**。

## 17. 补充：发票文件生成（2026-12-08）

按 `docs/exec/PLAN-NEXT-ITERATION.md` 的 P2-1 收尾：开票时 `file_url` 不再必填，留空由服务端生成一份 PDF 开票凭证。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 生成器 | 新增 `internal/invoice`：A4 单页 PDF，中文用 `STSong-Light` + `UniGB-UCS2-H` 预定义 CJK 字体，文本按 UTF-16BE 十六进制写入；含发票号、日期、购买方、抬头、税号、类型、金额、订单、邮箱与备注 | `internal/invoice` 3 例：PDF 头尾/字体/中文十六进制/金额符号、空文档占位、长文本折行 |
| 存储 | `invoice.Store` 复用 `storage.Driver`，key 为 `invoices/<yyyymm>/<id>-<hex16>.pdf`，返回既有匿名内容地址 `/files/v1/content/<key>`；不写 `file` 表，不占租户存储额度 | `TestAdminIssueInvoiceGeneratesFile`：只传 `invoice_no` 开票，断言 URL 前缀、`.pdf` 后缀与磁盘 `%PDF-1.4` 文件 |
| 开票 | `AdminIssueInvoice` 的 `file_url` 改为可选，为空时调用 `renderInvoiceFile` 生成并回填；接入服务商时只需替换该函数 | `go test ./internal/modules/order ./internal/invoice` 通过 |
| 契约 | `orders.yaml` 开票端点 `required` 只保留 `invoice_no`，`file_url` 注明留空自动生成 | `validate.py` 通过；`check_routes.py --all` 286 = 286 |

说明：生成的是**系统开票凭证**，不是合法税务发票；页脚已注明正式税务发票以服务商开具文件为准。

## 18. 补充：独立文件库与平台菜单（2026-12-08）

按 `docs/exec/PLAN-NEXT-ITERATION.md` 的 P2-5 收尾。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 文件库 API | `GET /admin/v1/files`（`file.list`）：本租户分页列表，支持 `purpose`、`owner_type`、`keyword`；`DELETE /admin/v1/files/{id}`（`file.delete`）：删除记录与对象、同步用量，被简历附件引用的文件返回 409 | `TestAdminFileLibraryListAndDelete`：筛选、跨租户隔离、后台删除后剩 1 条 |
| 权限 | `permissions.csv` 新增 `file.list` / `file.delete`，重新生成 `permissions_generated.go`（187 码） | `go run ./hack/gen-permissions` 后 `go build ./...` 通过 |
| 平台菜单 | `GET /platform/v1/menus` 返回租户管理/套餐模板/平台审计三项，每项带 `permission`；口径同 `/admin/v1/menus`，`*` 展开为全部平台权限码，匿名 401 | `TestPlatformMenus`：bootstrap 账号 3 项、路径顺序、权限码、匿名 401 |
| 后台页面 | 新增 `views/system/FileLibrary.vue`（用途/上传端/关键字筛选、打开链接、删除确认）；系统设置菜单加入「文件库」；平台布局改用 `loadPlatformMenu` 优先请求 `/platform/v1/menus`，异常回退本地菜单 | `npm run typecheck`、`npm run build` 通过；Playwright `system.spec.ts`（含文件库上传→筛选→删除）、`platform.spec.ts` 全绿 |
| 契约/SDK | `files.yaml` 补列表/删除端点与 `FilePage`；`platform.yaml` 补菜单端点与 `MenuItem`；重新生成 Go/TS SDK | `validate.py` 286 端点 / 223 路径 / 24 schema；示例与能力检查 0 问题 |

全量回归：`gofmt -l` 无输出；`go vet ./...` 通过；`go test ./... -count=1` **46 个包全绿**；`check_routes.py --all` 契约 286 = 实现 286；后台 `npm run typecheck` / `npm run build` 通过；后台 Playwright 全量最终一轮 **28 通过、1 跳过、0 失败**（新增文件库上传→筛选→删除用例，平台用例断言 `/platform/v1/menus` 返回）。

统一门禁（2026-12-09）：`scripts/check.ps1` 全部通过；DDL 68 表 / 953 列 / 307 键，`schema.md` 已同步（68 建表 / 980 列 / 312 键）；权限码 187（菜单 51、后台 129、企业 37、平台 21）；Go SDK `build`/`vet` 与 TS SDK 示例编译通过；小程序 `build:h5` 与 `build:mp-weixin` 均通过。

## 19. 补充：Docker 镜像更新与容器验收（2026-12-09）

此前容器一直运行修复前的旧镜像，`docker compose build` 因 Docker Hub 直连超时失败。本轮完成镜像重建与容器验收。

| 步骤 | 操作 | 结果 |
| --- | --- | --- |
| 基础镜像 | 经 `docker.m.daocloud.io` 拉取 `golang:1.25-alpine`、`alpine:3.21`、`docker/dockerfile:1`，打回本地标准标签 | 拉取成功，未修改 `Dockerfile` |
| 构建 | `docker compose build app` | `recruit-server:local` 重建成功 |
| 启动 | `docker compose up -d app`；migrate 容器先执行 | migrate 正常退出，app 容器启动 |
| 健康检查 | `docker inspect recruit-app-1` + `GET http://127.0.0.1:8000/healthz` | `healthy`；返回 `code:0`、`status:ok` |
| 新端点抽查 | 管理员登录后 `GET /admin/v1/files`；匿名 `GET /platform/v1/menus` | 文件库 200；平台菜单 401（符合鉴权预期） |

## 20. 补充：新租户默认数据字典（2026-12-10）

此前开通租户后 `dict_item` 为空，C 端与后台字典下拉无选项、`GET /api/v1/dictionaries/{group}` 对空组返回 404。

| 层 | 改动 | 验证 |
| --- | --- | --- |
| 默认字典 | 新增 `server/internal/modules/platform/default_dictionaries.go`：12 个分组（gender/education/experience/company_scale/financing_stage/salary_unit/job_status/application_status/interview_status/invoice_type/feedback_type/complaint_reason）共 66 条，码值对齐小程序 `format.js` | `gofmt -l` 无输出 |
| 开通事务 | `TenantBundle` 新增 `Dictionaries []g.Map`；`CreateTenantBundle` 在同一事务内逐条插入 `dict_item`（自动补 `tenant_id`），失败整体回滚 | `go build ./internal/...` 通过 |
| 服务层 | `CreateTenant` 构建 bundle 时调用 `buildDefaultDictionaryRows()` | 开通后 `dict_item` 非空 |
| 测试 | `seedSchema` 补 `dict_item` 表与唯一键；`TestTenantLifecycle` 断言新租户至少 10 条字典 | 平台 9 个用例全绿 |

全量回归（2026-12-10）：`go test ./... -count=1` 46 个包全绿（含 platforms 18.1s、catalog 36.7s）。
