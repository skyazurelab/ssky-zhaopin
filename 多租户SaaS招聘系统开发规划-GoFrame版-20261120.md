# 多租户 SaaS 招聘系统开发规划（Go + GoFrame · 单库 · 租户独立账号）

> 版本：v3.0　2026-11-20
> 取代：`多租户SaaS招聘系统开发规划-20261120.md` 中的 D1 与技术栈
> 决策：**租户独立账号 + Go 语言 + GoFrame v2 + 多租户共用一个新建 MySQL 库（不与 PHP 共用）**
> 租户边界：**业务完全独立（账号、品牌、域名、公众号、小程序、支付），物理共享一个库**
> 平台权限：**平台管理员以租户总管理员身份进入租户后台操作，全程审计双写；平台后台不做跨租户数据聚合**
> 微信生态：**每个租户独立公众号 + 独立小程序（appid 独立）**
> 微信开放平台：**各租户自持，不共用平台开放平台，`unionid` 不跨租户通用**
> 性质：**后端重写，不是改造**；三套前端保留页面与组件，请求层按新 API 适配。
> v2.2 变更：新增 §3.7 隔离档位、§4.5 平台进入租户、§5.4 审计双写；平台表 7 → 8 张；工期按增量修订
> v2.3 变更：**Go 使用独立库 `recruit_saas`，不与 PHP 共用**；§9 重写为双库迁移与切流；全量工期 237 → 247
> v2.4 变更：新增 §14 里程碑与关键路径、§15 接口盘点与追平优先级、§16 平台表字段与租户状态机、§17 开通 SOP、§18 环境发布与可观测、§19 成本与合规、§20 决策记录；关闭 §13 两项待确认
> v2.5 变更：**旧接口只作能力参考，不再 1:1 复刻**；§6 重写为 OpenAPI 优先的 API 规范，§15 改为能力盘点与端点预算（约 250 条）；新增 `docs/api/API-DESIGN.md`、`RESOURCE-MAP.md`；前端由“零改动”改为请求层适配
> v2.6 变更：补齐能力缺口 —— 个人资料与改密、行政区划、租户配置、通知模板、微信服务器回调；契约 259 → **268** 个端点，预算上限 260 → **270**；`validate.py` 增加重复键检测，新增 `check_examples.py` 做示例即测试
> v2.7 变更：从契约生成 TypeScript SDK 与 Mock 服务；`tsc --noEmit` 通过，Mock 覆盖 268 条路由，前端可脱离后端联调
> v2.8 变更：新增 Go SDK —— `sdk/go/dto` 由契约生成（23 文件 / 276 端点字段全覆盖），`sdk/go/client` 生成 273 个强类型方法（仅 multipart 上传例外），另含信封拆包、`ApiError` 与幂等键支持；`go build`、`go vet`、`go test` 全绿，quickstart 已对 Mock 跑通
> v2.9 变更：补齐数据层与领域文档 —— `docs/db/schema.md`（61 表）、`docs/db/ddl/`（可执行 MySQL 8 DDL）、`docs/db/legacy-mapping.md`（列级映射与码值转换）、`docs/domain/state-machines.md`（各域状态机与定时任务）、`docs/domain/permissions.csv`（159 条权限码）、`docs/api/PAGE-MAP.md`（页面→端点）、`docs/customer-confirmations.md`（9 项待客户确认）；列名与契约对齐（21 组改名 + 49 个补列），新增 `tools/db/check_ddl.py`、`tools/domain/check_permissions.py`

v3.0 变更：**M0 骨架 + M1 两个业务域已落地并验收** —— `server/`（GoFrame v2.10.5，55 文件 / 11,142 行 / 44 测试全绿），实现 `auth.yaml` 23 个端点与 `job-posts.yaml` 19 个端点，租户隔离与状态机有测试覆盖；新增 `docs/exec/EXEC-PLAN.md`（执行计划）、`docs/exec/ACCEPTANCE.md`（验收报告）、`server/hack/routecheck` 与 `tools/exec/check_routes.py`（端点与契约比对）

## 0. 结论摘要

- 这是重写而不是加字段：现有 PHP 后端（236 文件 / 346 个路由接口 / 79 模型）作为业务能力参考与回滚备份，Go 侧按新规范重新设计 API。
- 数据库：多租户共用**新建的独立库**（`recruit_saas`），**与现有 PHP 生产库完全分离**；46 张表带 `tenant_id`，4 张保持平台全局，另增 **8 张平台表**（含 `tenant_wechat`、`platform_impersonation_log`）。
- “各租户完全独立”落到 **L2 档**：业务逻辑、账号、品牌、微信、支付、域名全部独立；物理上共享库，因此故障域、备份粒度、DDL 无法独立（详见 §3.7）。
- 平台侧没有跨租户业务查询能力：平台管理员**进入某个租户**后才能看该租户数据，且以该租户总管理员身份操作，真实操作者另存审计。
- 前端复用：三套前端保留页面与组件，请求层按新 API 重写（约 15 人天）；省掉的是 8~10 周整站重写，不是零改动。
- 微信生态：每租户独立公众号/小程序/商户号，新增 `tenant_wechat` 与统一微信网关，另有 8 人天的多租户构建流水线。
- 工期：**MVP 约 130 人天（3 人 8~9 周）**；全量工作量约 **255 人天，含 20% buffer 约 305~310**，3~4 人 6 个月。
- 最大风险：不是 GoFrame，而是“边重写边加多租户”导致范围失控；必须功能冻结 + 契约先行 + 分批切换。

## 1. 技术选型

| 层 | 选型 | 说明 |
| --- | --- | --- |
| 语言 | Go 1.22+ | 单二进制部署，并发与内存表现好 |
| 框架 | GoFrame v2（`github.com/gogf/gf/v2`） | 自带 ghttp / gdb / gvalid / gcache / gcron / glog / gcfg |
| 数据库 | MySQL 8.0（独立库 `recruit_saas`） | **与现有 PHP 库物理分离**，Go 不连旧库；迁移走离线批量 + binlog 增量 |
| 缓存 | Redis 7 | 租户前缀 key、登录限流、验证码、IM 未读 |
| 前端 | 现有 Vue3 / uni-app | 页面复用，请求层适配新 API |
| 网关 | Nginx | 域名 → 租户、灰度按路径切流 |
| 部署 | Docker + 单二进制 | 与现有 deploy/docker 目录对齐 |

**GoFrame 的适配点**

- `gf gen dao` 可从迁移后的库直接生成 entity/do/dao，45+ 张表省大量样板代码。
- `api/v1` 定义 + `gf gen ctrl` 生成控制器骨架，适合按资源批量生成 CRUD；配合 OpenAPI 校验减少手写。
- `ghttp.MiddlewareHandlerResponse` 默认响应与现有 `{code,msg,data}` 不一致，需要自定义统一响应中间件，保持前端统一处理入口。
- **GoFrame 没有 ThinkPHP 那种模型全局作用域**，租户过滤必须在 repository 层强制，详见 §3.3。
- GoFrame 中间件可以双向包装（`r.Middleware.Next()` 前后均有执行点），审计中间件正是靠这一点在请求结束后落库。

## 2. 工程结构

```
recruit-saas/
├── api/v1/                 # 接口定义（按 admin / company / app / platform 分组）
├── internal/
│   ├── cmd/                # 启动、路由注册、中间件装配
│   ├── controller/         # 只做参数绑定与响应，不写 SQL
│   ├── service/            # 接口定义（gf gen service 生成）
│   ├── logic/              # 业务编排
│   ├── repository/         # 唯一允许访问 g.DB() 的层，强制带 tenant_id
│   ├── dao/                # gf gen dao 生成
│   ├── model/              # entity / do / bo
│   ├── middleware/         # tenant / auth / permission / impersonate / audit / recovery
│   └── consts/
├── manifest/config/        # config.yaml（数据库、Redis、支付、短信）
├── hack/                   # 迁移、代码生成、CI 脚本
├── utility/                # 加密、ULID、树结构、导出
└── tests/                  # 单测、集成、隔离矩阵
```

## 3. 多租户实现（单库）

### 3.1 租户识别

1. 域名优先：`Host → tenant_domain.host → tenant_id`（主域名、子域名、自定义域名）。
2. 小程序/APP：服务端按 `appid` 反查 `tenant_wechat` 得到租户，客户端**不传**租户参数，避免被伪造。
3. Header 兜底：`X-Tenant: {code}`，仅用于内部服务调用与灰度。
4. 路径兜底：`/t/{code}/api/...` 仅用于调试与灰度，生产环境关闭。
5. 未识别回落 `default` 租户（`tenant.id = 1`），保证存量域名可用。
6. 中间件顺序：`Recovery → CORS → Tenant → Auth → Impersonate → Permission → Audit`。

**租户码输入框不作为主入口**：体验差，且容易被枚举猜租户。PC/H5 一律走独立域名或子域名，小程序走 `appid` 反查。

### 3.2 上下文

```go
// internal/middleware/tenant.go
func Tenant(r *ghttp.Request) {
    tid, code := resolveTenant(r)
    ctx := tenant.With(r.Context(), tenant.Info{ID: tid, Code: code})
    r.SetCtx(ctx)
    r.Middleware.Next()
}
```

JWT 解析后再校验：token 里的 `tid` 必须等于上下文 `tid`，否则 401，防止换 Header 越权。

### 3.3 数据访问强制隔离

GoFrame 没有全局作用域，用“**唯一入口 + CI 禁令 + 集成测试**”三重保证：

- 所有 SQL 只能出现在 `internal/repository`，controller / logic 禁止 `g.DB()`。
- repository 统一从 `tenant.Model(ctx, table)` 取模型，自动追加 `tenant_id`，插入自动填充。
- 平台维护类查询走 `tenant.ModelWithoutScope(ctx, table)`，只允许 `internal/repository/platform` 调用，且只能访问 8 张平台表。
- **不为 impersonate 保留任何 bypass 开关**：平台管理员进入租户后，SQL 条件与租户自己登录时完全一致。
- CI 用 `golangci-lint` 的 `forbidigo` 禁止 `g.DB()`、`g.DB().Model(` 出现在 repository 之外。
- 每个 repository 方法必须有双租户集成测试（A 查不到 B）。

```go
// internal/repository/tenant/model.go
func Model(ctx context.Context, table string) *gdb.Model {
    m := g.DB().Model(table).Ctx(ctx)
    if info := tenant.FromCtx(ctx); info.ID > 0 {
        m = m.Where("tenant_id", info.ID)
    }
    return m
}
```

### 3.4 插入与更新

- `do` 结构体统一带 `TenantId`，repository 的 `Create/Update` 自动写入。
- 禁止业务层传 `tenant_id`，避免被参数覆盖：`do` 中该字段只在 repository 赋值。
- 批量写入、`Save`、原生 SQL 全部收口到 repository，逐个审计。

### 3.5 缓存、文件、任务

- 缓存：`gcache`/`gredis` key 统一 `t{tid}:` 前缀，封装 `tenant.Key(ctx, "login:"+mobile)`。现有 PHP 侧 55 处 `Cache::` 调用点逐一对齐。
- 文件：`uploads/t{tid}/{scope}/{ymd}`，数据库只存相对路径；旧文件只读兼容。
- 定时：`gcron` 平台调度器遍历启用租户，任务内建立租户上下文；单租户失败隔离 + Redis 分布式锁。
- 队列：任务 payload 带 `tenant_id`，worker 启动即注入上下文。
- 短信/邮件/微信模板：签名、模板 ID、发件人**必须按租户取**，否则会发出带别家品牌的短信——这是最容易穿帮的一处。

### 3.6 平台后台边界

平台后台（`/platform/*`）**只做租户生命周期管理**，不含业务数据列表：

| 平台可做 | 平台不可做 |
| --- | --- |
| 开通/停用/注销租户 | 跨租户职位、简历、投递、聊天列表 |
| 套餐、配额、续费、到期提醒 | 跨租户人才库、跨租户简历检索 |
| 域名与微信配置的绑定校验 | 跨租户金额、订单明细聚合 |
| 租户访问记录与操作审计 | 任何"全局业务数据"导出 |
| 计数类看板（租户数、在用套餐、用量） | 明细数据看板 |

- 计数类指标不算查看数据：只返回 `count/sum`，不得返回可下钻的明细行。
- 需要看某租户的业务数据时，只能走 §4.5 的“进入租户”，进入后拿到的是单租户会话。
- 平台账号 `admin_user.tenant_id = 0`，`scope=platform`，**无法直接调用任何业务接口**。

### 3.7 隔离档位与“完全独立”的可落边界

“各租户完全独立”有四个档位，本项目落在 **L2**：

| 档位 | 形态 | 数据隔离 | 成本 | 结论 |
| --- | --- | --- | --- | --- |
| L1 | 单库 + `tenant_id` | 逻辑隔离 | 基线 | v2.0 起点 |
| **L2** | **单库 + `tenant_id` + 独立品牌/域名/微信/支付 + 独立备份导出** | **逻辑隔离 + 业务完全独立** | **+26 人天** | **本项目目标** |
| L3 | 单实例多 schema，按租户切库 | 库级隔离 | 改造翻倍 | 不选 |
| L4 | 租户独立实例/独立库 | 物理隔离 | 运维成本 N 倍 | 不选，违背“一个库” |

**L2 能做到**

- 账号独立：同手机号在不同租户是两条记录，密码、状态、角色互不影响。
- 品牌独立：logo、主题色、域名、协议文案、短信签名、邮件模板、微信模板全部按租户取。
- 微信/支付独立：独立 appid、独立商户号、资金不经平台。
- 存储独立：文件目录、缓存 key、队列任务全部带租户维度。
- 运维独立：配额、限流、审计、导出、注销（软删 + 归档 90 天）。

**L2 做不到（必须在合同与销售口径中说清）**

- 故障域共享：单租户的慢查询或批量导出会拖慢全站，只能靠配额、限流、慢查询熔断缓解。
- 备份只能整库，无法“只恢复 A 租户”；按租户恢复只能靠逻辑导出。
- DDL 影响全部租户，发版必须支持向后兼容的加列/建索引流程。
- 若某租户要求物理隔离、数据出境、等保独占资源，L2 不满足，只能迁往 L4。

**独立性的产品代价**

账号完全独立后，**跨租户人才库、跨租户职位推荐、平台级简历库**在现有账号体系下不具备。**本期明确不做**，也不预留相关字段与接口；若将来要做，属于独立的数据共享产品，需单独立项。

## 4. 账号与权限（租户独立）

### 4.1 四类主体

| 主体 | 表 | 唯一键 | 说明 |
| --- | --- | --- | --- |
| 平台员工 | `admin_user`（tenant_id=0） | `(tenant_id, username)` | 只能进平台后台 |
| 租户员工 | `admin_user`（tenant_id>0） | `(tenant_id, username)` | 租户后台 |
| 企业账号 | `company_user` | `(tenant_id, mobile)` | 同一手机号可在不同租户注册 |
| 求职者 | `user` | `(tenant_id, mobile)` | **每个租户独立账号**，不再全平台通用 |

### 4.2 登录流程

```
域名 → 租户 → 登录页带 tenant.code
提交手机号/密码 → 按 (tenant_id, mobile) 查用户 → 校验密码 → 签发 JWT(tid, uid, scope)
```

- 同一手机号在 A、B 两个租户是两条独立记录，密码可不同、状态可不同。
- 短信验证码按租户隔离，避免 A 租户的验证码在 B 租户可用。
- 微信登录：每租户独立小程序 appid，`openid` 天然隔离；`(tenant_id, openid)` 唯一，同一微信人在不同租户是两条独立账号。

### 4.3 权限

- 沿用权限码模型：`admin_role` / `admin_menu` + `permission_json`。
- `admin_menu` 仍是产品菜单模板（全局），角色按租户创建。
- 平台菜单与租户菜单用 `scope` 字段区分，登录后按 scope 返回。
- 企业端权限继续走 `company_user` 角色字段，增加租户校验。

### 4.4 微信生态（每租户独立）

- 每个租户有自己的公众号与小程序 appid，配置统一落在 `tenant_wechat`，平台不共享 appid、secret、商户号。
- `openid` 天然按 appid 隔离：同一微信人在 A、B 租户是两条 `user` 记录，`(tenant_id, openid)` 唯一。
- 开放平台归属：**各租户自持**，平台不申请统一开放平台。因此 `unionid` 只在同一租户内有效，跨租户完全不可用；`(tenant_id, unionid)` 建普通索引，不做全局唯一。
- 开通校验：要求租户提供开放平台 appid（或公众号与小程序同主体证明），无法确认时 `unionid_ready=false`，绑定页提示“公众号与小程序账号暂不互通”。
- 租户内多端打通：同一租户的公众号与小程序若绑定在**同一个开放平台账号**下，`unionid` 可把 H5 与小程序识别为同一个人，避免重复注册。
- 未绑定开放平台时退化为 `openid` 各管各的：同一人在公众号是账号 A、在小程序是账号 B，这是真实业务损失，开通时必须提示。
- 统一网关：`/wechat/{tenantCode}/mp/callback`、`/wechat/{tenantCode}/mini/login`、`/wechat/{tenantCode}/pay/notify`，先解析租户再验签。
- `access_token` / `jsapi_ticket` 按 `t{tid}:wx:{appid}` 缓存，多租户互不覆盖。
- 订阅消息/模板消息 ID、客服消息配置存 `template_ids_json`，由租户后台维护。
- 网页授权域名、小程序 request/uploadFile 合法域名必须指向该租户域名，开通时校验。

**支付模式**：租户独立小程序后，微信支付要求 appid 与商户号绑定/关联，“平台代收”不可行。

- 方案 A（推荐）：租户直收，租户提供 `mch_id` 与证书，平台只做接入与对账。
- 方案 B：平台申请服务商，租户作为特约子商户进件，平台可分账，资质与进件成本更高。

**构建与发布**：uni-app 一套代码，按租户注入 appid、主题、域名，CI 矩阵构建 N 个包；`miniprogram-ci` 上传，密钥按租户托管。N 个小程序意味着 N 次提审、年审、隐私协议维护，运营成本要计入排期。

### 4.5 平台进入租户后台（impersonate）

**定位**：平台不提供“跨租户查询入口”，只提供“进入某租户”。进去后用该租户总管理员身份操作，因此不存在任何能一次看多租户的 SQL 通道。

**这是默认行为，不做租户侧配置项**——客户不会配置，配置项只会增加客服成本。信任由“事后全透明”兜底，不靠“事前同意”。

#### 4.5.1 票据签发

```
POST /platform/tenants/{id}/impersonate
  body: { scope: "readonly" | "full", reason: "客户报障 #1234" }
  → { ticket, expires_in: 1800 }
```

- 票据一次性、30 分钟有效、绑定平台会话，平台侧登出即吊销。
- 换取租户 token 后，`impersonation_id` 必须始终存在，不得脱离票据续期。
- 平台 **禁止** 使用租户超管密码登录，只能走票据换发。

#### 4.5.2 token 双主体

```json
{
  "tid": 1024,
  "sub": 37,
  "sub_type": "tenant_admin",
  "act": "impersonate",
  "act_by": 8,
  "act_by_name": "平台客服-张三",
  "readonly": true,
  "imp": "imp_01J8X...",
  "exp": 1790000000
}
```

| 字段 | 用途 | 谁读 |
| --- | --- | --- |
| `sub` | 鉴权、权限判断、`created_by` 落库 | 业务层 |
| `act_by` / `imp` | 真实操作者、审计归属 | 审计层 |
| `readonly` | 网关拦截写请求 | 网关/中间件 |

业务代码**完全不感知** `act_by`，所以 PHP 时期写的业务逻辑可以原样搬运；只有审计中间件读它。

#### 4.5.3 身份双写规则

- 业务表（创建人、操作人、消息发送者）记录 `sub`（租户超管），这是不可改的，否则业务逻辑会出现“查不到操作人”。
- 审计表记录 `act_by`（平台管理员）+ `imp`，这是真实责任人。
- 租户侧的“操作日志”页面必须能渲染 `actor_type=platform` 标记，展示为「平台代操作」。
- 平台代发的站内信、短信、微信通知，署名带「平台代发」，避免租户用户误以为是自己老板发的。

#### 4.5.4 高危操作拦截

以下操作在 impersonate 下直接 403，无论 `scope` 是 `readonly` 还是 `full`：

- 修改租户超管密码、手机号、绑定微信——等于永久接管账号。
- 解绑公众号/小程序、更换支付商户号与证书。
- 删除租户、批量删除业务数据、清空人才库。
- 修改套餐、配额、计费——这类操作只能在平台后台做，不在租户侧开口。
- 导出全量简历/人才库（可导出抽样，上限 200 条，且必须记录 `imp`）。

其余日常操作（审核职位、回复消息、处理投递、改配置）按超管权限正常执行。

#### 4.5.5 readonly 是平台内部角色，不是租户配置项

- 一线客服：`readonly=true`，网关层拦所有非 GET 请求。
- 技术负责人：`readonly=false`，写操作需在票据里填 `reason`。
- 这个分级在平台侧 RBAC 配置，租户完全无感知，也不需要租户配置。

#### 4.5.6 前端

- 进入后跳转到该租户域名，复用同一套租户后台代码，**不做第二套“平台版后台”**。
- 顶部固定一条醒目提示：「平台视角 · 星河科技 · 只读」，右侧「退出平台视角」。
- 退出即销毁 token 并写审计结束时间。

## 5. 数据模型

### 5.1 全局表（4 张，不加 tenant_id）

- `admin_menu`：产品菜单模板
- `industry`：行业字典
- `job_category`：职位分类
- `package`：套餐模板

### 5.2 租户表（49 张）

原 45 张 + `user` + 新增 `file`、`notification_template`、`payment_refund`，合计 49 张。因为采用租户独立账号，`user` 必须带 `tenant_id`。完整字段与索引见 `docs/db/schema.md`，可执行 DDL 见 `docs/db/ddl/003_tenant.sql`。
包含：admin_user / admin_role / admin_operation_log、company 系列、job 系列、resume 系列、interview、chat、favorite、browse_history、report、notice、banner、article、agreement、feedback、payment_order、job_top_order、job_fair、event_signup、live_room、red_packet、distribution_*、invoice_request、moderation_log、signup_export_log、setting、dict_item、sensitive_word、user_notice。

### 5.3 新增平台表（8 张）

`tenant`、`tenant_domain`、`tenant_config`、`tenant_quota`、`tenant_subscription`、`tenant_operation_log`、`tenant_wechat`、`platform_impersonation_log`。

`tenant_wechat` 关键字段：`tenant_id`、`channel(mp/mini)`、`appid`、`appsecret_enc`、`token`、`aes_key_enc`、`mch_id`、`mch_key_enc`、`cert_path`、`template_ids_json`、`status`、`open_platform_appid`、`unionid_ready`；`appid` 全局唯一，用于小程序登录反查租户。`open_platform_appid` 记录该租户所属开放平台主体，`unionid_ready` 表示其公众号与小程序是否已确认在同一开放平台下。

### 5.4 审计双写

`platform_impersonation_log`（append-only）：

| 字段 | 说明 |
| --- | --- |
| `id` | ULID |
| `tenant_id` / `tenant_name` | 目标租户（冗余名称，防租户改名后无法追溯） |
| `platform_admin_id` / `platform_admin_name` | 平台操作者 |
| `ticket_id` | 票据编号，与 token `imp` 对应 |
| `scope` | readonly / full |
| `reason` | 票据必填的进入原因 |
| `started_at` / `ended_at` / `duration_sec` | 会话时间 |
| `ip` / `user_agent` | 来源 |
| `modules` | 访问过的模块摘要（JSON） |
| `write_actions` | 写操作计数与首条摘要 |

`tenant_operation_log`（租户侧）新增三列：

- `actor_type`：`tenant_admin` / `platform`
- `actor_id`：真实操作者 ID
- `impersonation_id`：平台进入时才有值，关联 `platform_impersonation_log.id`

**append-only 的实现保证**

- 应用层不提供 delete/update 接口，DAO 不生成对应方法。
- 数据库账号只授予 `INSERT`，不授予 `UPDATE`/`DELETE`。
- 按天分区或按月归档到独立表，归档只增不减。
- 租户可导出自己的访问记录；导出本身也写一条日志。

### 5.5 索引与迁移

- 每张租户表：`tenant_id` 为联合索引第一列；列表查询走 `(tenant_id, status, created_at)`。
- **唯一键全部带租户前缀**：`(tenant_id, mobile)`、`(tenant_id, username)`、`(tenant_id, code)`。存量库中所有 unique 约束需逐个排查重建，遗漏会导致跨租户插入冲突。
- `(tenant_id, unionid)` 普通索引，不唯一；`unionid` 可为空（未绑定开放平台或纯账号密码用户）。
- `payment_order.order_no` 用 ULID/雪花，保持全局唯一。
- 迁移顺序：新建 `recruit_saas` → 建表（含 tenant_id 与复合唯一键）→ 全量导入 → binlog 增量追平 → 校验 → 切流。旧库不执行任何 DDL。
- `user` 的迁移注意：存量手机号全部归属默认租户；后续租户注册同一手机号是新记录，不冲突。
- 表结构以 `docs/db/schema.md` 为唯一说明；可执行 DDL 在 `docs/db/ddl/`（001 平台 / 002 全局 / 003 租户）。改完跑 `python tools/db/gen_schema.py` 重生成、`python tools/db/check_ddl.py` 自检（主键/索引/金额/标准列）。

## 6. API 设计与前端协作

**旧接口只作能力参考，不作契约。** 现有 346 条路由用于查漏和理解业务，新接口按 `docs/api/API-DESIGN.md` 重新设计，目标是规范、少而实用、可生成 SDK。

### 6.1 设计原则

- 按资源与用例建模，不按旧控制器的 `add/edit/del` 逐个翻译。
- 端点总量预算 **272 条**；当前 276 条（超出 4 条，均为补齐既有页面缺口：浏览历史上报、角色删除、租户侧套餐查询与订阅查询），后续只允许“替换式”新增，不为新需求临时加端点。
- OpenAPI 3.1 是唯一事实源，Go 结构与 TypeScript 类型都从它生成，前端不再手写 URL。
- 列表接口只返回列表需要的字段；C 端首页、职位详情、企业工作台用聚合接口，减少串行请求。
- 不暴露通用 CRUD：每个资源只开放产品实际需要的动作，日志类资源只读。

### 6.2 URL 与方法

| 端 | 前缀 | 说明 |
| --- | --- | --- |
| C 端 | `/api/v1` | H5 / 小程序 |
| 租户后台 | `/admin/v1` | 租户管理员与员工 |
| 企业端 | `/company/v1` | 企业账号 |
| 平台后台 | `/platform/v1` | 平台运营与客服 |
| 微信回调 | `/webhooks/wechat/{tenantCode}` | 支付 / 公众号 / 小程序 |

- 资源用复数、kebab-case：`/job-posts`、`/resumes`、`/applications`。
- 嵌套最多两层：`/companies/{companyId}/job-posts`。
- 状态迁移用动作子资源：`POST /job-posts/{id}/approve`；其余一律用标准方法。
- 查询参数显式命名，禁止 `?where=` 透传；租户不进路径，由 Host / appid 解析。

**旧新对照**

| 旧 | 新 |
| --- | --- |
| `GET /admin/zpxx/index` | `GET /admin/v1/job-posts` |
| `POST /admin/zpxx/add` | `POST /admin/v1/job-posts` |
| `POST /admin/zpxx/edit` | `PATCH /admin/v1/job-posts/1` |
| `POST /admin/zpxx/del` | `DELETE /admin/v1/job-posts/1` |
| `GET /admin/role/permission-tree` | `GET /admin/v1/permissions/tree` |
| `GET /company/v1/chat/conversations/:id/messages` | `GET /company/v1/conversations/{id}/messages` |

### 6.3 响应、错误与分页

- 保留 `{code,msg,data,trace_id}` 信封，同时 HTTP 状态码保持正确；`code=0` 表示成功。
- 错误码分段：`40001` 参数、`40101` 认证、`40301` 权限、`40401` 不存在、`40901` 冲突、`42201` 业务规则、`42901` 限流、`50001` 内部错误。
- 校验失败返回 `422` + `data.errors:[{field,code,message}]`，前端可直接定位字段。
- 分页统一 `page/page_size/total/list`，`page_size` 默认 20、最大 100；聊天与动态流用游标。
- 金额一律整数分 `amount_cent`，时间一律 RFC3339；不再出现 float 金额与本地时区字符串。

### 6.4 认证、幂等与文件

- 每端统一 `POST /auth/login`、`POST /auth/refresh`、`POST /auth/logout`、`GET /auth/me`。
- Access Token 2 小时，Refresh Token 30 天一次性轮换；JWT 只放 `tid/sub/scope/ver/jti`，权限码从 `/auth/me` 取。
- 资金、投递、退款类 POST 必须带 `Idempotency-Key`，Redis 保存 24 小时。
- 上传统一 `POST /files`；大于 5MB 走 presign 直传；限制 MIME 与 20MB，按租户前缀落盘。
- 微信回调先按 `tenantCode` 找租户再验签，按 `event_id` 幂等，落库后立即 200、业务异步处理。

### 6.5 旧接口处置

| 处置 | 判定 | 约数 |
| --- | --- | --- |
| 重写保留 | 核心能力保留，路径与字段重新设计 | 190 |
| 合并 | `add/edit` → POST/PATCH；`index+read` → list/detail | 100 |
| 聚合 | 首页、详情、工作台多接口合一 | 12 |
| 下沉平台 | 套餐、订阅、租户配置移到 `/platform/v1` | 18 |
| 删除 | 死接口、`mockPaid` 等测试入口 | 26 |

按动作模式估算，最终以能力清单为准；`docs/inventory/routes.csv` 只用于查漏，不是验收基线。

### 6.6 前端影响与切流

- 三套前端的页面与组件保留，**请求层按新契约重写**，约 15 人天；不再承诺“零改动”。
- 不做同端新旧接口混跑：按端整体切换 `admin-web + /admin/v1` → `uni-app + /api/v1` → `company-web + /company/v1`，每端切换前跑关键链路 E2E。
- 小程序用强制更新 + 最低版本校验，旧版本不做 API 兼容层。
- PHP 侧功能冻结，只修 P0；切换后保留 24 小时回滚窗口。
- `/platform/*` 与 `/webhooks/wechat/*` 独立限流、独立验签，不参与前端灰度。
- impersonate 接口单独限流，`reason` 做长度与敏感词校验。

### 6.7 已起草契约

| 文件 | 范围 | 端点 |
| --- | --- | --- |
| `docs/api/openapi/components.yaml` | 信封、错误码、分页、认证方案、城市/行业/分类/企业摘要，被各域引用 | — |
| `docs/api/openapi/auth.yaml` | 四端登录、刷新、登出、当前用户、个人资料与改密、平台代登录兑换 | 25 |
| `docs/api/openapi/job-posts.yaml` | 职位：C 端检索、企业端管理、后台审核 | 19 |
| `docs/api/openapi/companies.yaml` | 企业：C 端主页、资料、认证、子账号、工作台、后台审核 | 18 |
| `docs/api/openapi/home.yaml` | C 端首页聚合 | 1 |
| `docs/api/openapi/applications.yaml` | 投递：C 端投递与撤回、企业端状态流转、后台只读 | 9 |
| `docs/api/openapi/resumes.yaml` | 简历：C 端维护、企业端人才库、后台封禁 | 14 |
| `docs/api/openapi/files.yaml` | 文件：直接上传、直传签名、完成确认、元数据与删除 | 5 |
| `docs/api/openapi/interviews.yaml` | 面试：两端确认/改期/完成/取消，后台只读 | 11 |
| `docs/api/openapi/conversations.yaml` | 会话：两端会话、消息游标分页、发送去重 | 12 |
| `docs/api/openapi/notifications.yaml` | 通知：两端收件箱、已读、后台群发与模板 | 13 |
| `docs/api/openapi/articles.yaml` | 资讯：C 端列表与详情、后台发布与下线 | 9 |
| `docs/api/openapi/banners.yaml` | 广告位：按位置投放、生效窗口、曝光点击统计 | 6 |
| `docs/api/openapi/agreements.yaml` | 协议：版本化、预约生效、发布即归档旧版 | 8 |
| `docs/api/openapi/orders.yaml` | 交易：套餐订阅、置顶订单、支付参数、发票与退款 | 18 |
| `docs/api/openapi/platform.yaml` | 平台：租户、域名、套餐、配额、订阅、微信配置与回调、代登录、审计 | 29 |
| `docs/api/openapi/feedback.yaml` | 反馈与投诉：C 端提交、进度查询、后台回复与处置 | 12 |
| `docs/api/openapi/moderation.yaml` | 内容审核：待审队列、通过/驳回、敏感词库与匹配预览 | 10 |
| `docs/api/openapi/job-fairs.yaml` | 招聘会：C 端浏览与报名、后台场次与名单 | 9 |
| `docs/api/openapi/activities.yaml` | 运营：直播、红包、分销佣金、活动聚合 | 15 |
| `docs/api/openapi/admin-users.yaml` | 后台账号、角色、权限树与菜单 | 11 |
| `docs/api/openapi/system.yaml` | 工作台、租户审计、租户配置、异步任务、App 配置 | 6 |
| `docs/api/openapi/catalog.yaml` | 字典、行业、职位分类、行政区划、收藏、浏览历史 | 10 |

- 每个域一个文件，只复用 `components.yaml` 的公共组件，不重复定义信封。
- 状态用单一 `status` 字段表达，不再保留旧库 `audit_status` + `publish_status` 双字段。
- 本地校验：`python tools/openapi/validate.py`（引用、operationId、路径参数、重复键）与 `python tools/openapi/check_examples.py`（示例即测试）、`python tools/openapi/check_capabilities.py`（能力清单对账）；CI 再加 spectral + oasdiff。
- 当前合计 **276** 个端点，作为后端实现与 SDK 生成的基线；新增或调整字段先改契约。

## 7. 参考项目

| 项目 | 借鉴点 |
| --- | --- |
| GoFrame 官方示例（`github.com/gogf/gf`） | 工程分层、`gf gen` 代码生成、标准响应与中间件 |
| gin-vue-admin（`github.com/flipped-aurora/gin-vue-admin`） | Go 后台的目录分层、JWT、权限与代码生成 |
| go-admin（`github.com/go-admin-team/go-admin`） | Go + Vue 后台的 CRUD 与数据权限组织方式 |
| ruoyi-vue-pro（`github.com/YunaiV/ruoyi-vue-pro`） | `tenant_id` + 忽略表 + 租户切换 + 套餐配额的多租户模型 |
| OpenCATS（`github.com/opencats/OpenCATS`） | 候选人-职位-客户、招聘流水线 |
| Odoo `hr_recruitment` | 职位→申请人→阶段→面试→录用的状态机 |
| OrangeHRM | Vacancy / Candidate / Interview 数据模型 |

> 许可证以各仓库 LICENSE 为准；GPL 项目只借鉴设计与流程，不复制代码。

## 8. 实施计划

| 阶段 | 内容 | 人天 | 周期（3 后端并行） |
| --- | --- | --- | --- |
| P0 工程骨架 | 目录、配置、日志、统一响应、CI、Docker、迁移工具 | 8 | 2 周 |
| P1 租户底座 | 中间件、TenantContext、repository 强制层、JWT、权限、菜单、微信登录 | 30 | 4 周 |
| P1.5 独立性贯穿 | 缓存/文件/队列前缀、唯一索引改造、品牌文案外部化、租户配置收敛 | 14 | 2 周 |
| P2 核心招聘 | 企业/认证/职位/审核、简历/投递/面试/人才库、上传/字典/设置 | 54 | 6 周 |
| P3 交易与运营 | 支付/套餐/订单/置顶/发票、IM/通知、内容、招聘会/直播/红包/分销 | 64 | 6 周 |
| P3.5 多租户小程序 | uni-app 多租户构建、appid/主题注入、miniprogram-ci 上传 | 8 | 2 周 |
| P4 平台后台 | 租户开通向导、套餐配额、域名、impersonate 票据与审计、访问记录页 | 26 | 3 周 |
| P5 联调迁移 | OpenAPI/E2E 回归、隔离矩阵（含 impersonate 越权）、压测、双库迁移与切流演练、灰度 | 43 | 5 周 |

- **MVP = P0 + P1 + P1.5 + P2 核心链路**：106 人天 + 测试 24 = **130 人天**，3 人 8~9 周。
- 全量对齐：**255 人天**，加 20% buffer ≈ **305~310 人天**，3~4 人 6 个月。
- 前端只做租户上下文、平台后台 8 页、顶部平台视角提示条，约 18 人天，可与后端并行。

**相对 v2.1 的增量（约 +36 人天）**

| 来源 | 人天 |
| --- | --- |
| impersonate 票据、scope 校验、吊销 | 4 |
| 审计双写贯穿（中间件 + 业务日志 + 前端标记） | 5 |
| 唯一索引改造（50 表逐个排查） | 4 |
| 缓存/文件/队列前缀贯穿 | 6 |
| 租户访问记录页 + 进入通知 + 平台计数看板 | 4 |
| 双租户隔离与越权测试用例 | 3 |
| 双库分离与迁移切换（独立库、清洗、binlog 增量、演练） | 10 |

> 接口重设计的影响：端点由 346 收敛到 268，后端 CRUD 约 -12 人天；前端请求层与字段适配约 +15 人天；OpenAPI 基座 +5 人天。净影响约 +8 人天，全量基线 247 → 255 人天，buffer 后约 306 人天；MVP 仍按 130 人天管理。

## 9. 数据库分离与迁移切换

### 9.1 两库边界

| 库 | 用途 | 生命周期 |
| --- | --- | --- |
| `recruit_legacy`（现有 PHP） | 切流前继续服务；切流后只读 | 只读保留 30 天，归档后下线 |
| `recruit_saas`（Go 专用） | 全部租户业务数据 | 长期，独立备份与恢复策略 |

- **不做双写、不做实时双向同步**，两库之间只有一次性全量 + 切流前的 binlog 增量。
- Go 的 DSN 只允许指向 `recruit_saas`；启动自检校验库名，不符直接退出。
- CI 扫描仓库与配置模板，禁止出现旧库 DSN；连接串走环境变量，不落代码。
- 契约对比可让对照程序读旧库快照，但生产 Go 进程不持有旧库连接。

### 9.2 迁移步骤

> **硬性前置条件**：在预发环境用旧库全量副本完整跑两遍迁移，第二遍必须零差异（行数、主键集合、金额合计、状态分布、抽样 diff 全为 0）。未达成不进入正式切流。

1. **建库建表**：按 §5 目标结构在 `recruit_saas` 建表，utf8mb4、InnoDB、`tenant_id` 打头；旧库零 DDL。
2. **全量导入**：离线程序按表分批读旧库、清洗、写新库；断点续跑、可重放、单表可重跑。
3. **增量追平**：切换前用 binlog 订阅（`go-mysql` / canal）把 PHP 的写入实时追到新库，延迟稳定低于 1s 才进入切流。
4. **短只读窗口**：切流时 PHP 侧禁写 5~10 分钟，确认队列无积压，最后一批增量落库。
5. **校验**：行数、主键集合、金额合计、状态分布、抽样详情逐条 diff；不一致不切。
6. **切流**：Nginx 按 §9.3 顺序切 Go，PHP 退为只读，旧库保留。
7. **观察与回滚**：24 小时回滚窗口内可切回 PHP，见 §9.5。

### 9.3 灰度顺序

- 按端整体切换：`admin-web + /admin/v1` → `uni-app + /api/v1` → `company-web + /company/v1` → 微信回调。
- 不做同端新旧接口混跑：新前端只调新 API；后台与企业端随发布刷新，H5 通过版本号刷新。
- 小程序先发新版并开启强制更新与最低版本校验；旧版本只保留登录与“请更新”提示，不长期维护两套 API。
- 每端切换后至少观察 30 分钟：错误率、P95、登录成功率、支付成功率；任一项劣化超阈值立即回退到 PHP。
- 微信回调最后切：回调重放与验签失败会直接影响用户下单，且补偿困难。
- PHP 侧进入功能冻结，只修 P0；同一模块不得两边同时改。

### 9.4 数据清洗要点

- 字符集统一 utf8mb4：旧库若存在 latin1/gbk 混存，逐列转换并校验长度截断。
- 金额统一 `decimal(10,2)`，旧库的 float 或「分」整数在迁移时换算，并做总额比对。
- 时间统一按 UTC 存储、按租户时区展示；旧库 `datetime` 无时区，一律按 Asia/Shanghai 解释。
- 状态/枚举：旧库 int 与字符串混用，迁移前出映射表；未知值落到 `legacy_unknown` 并告警，不阻塞主流程。
- 脏数据先出清单再动手：空手机号、同租户内重复手机号、孤儿外键、`company_id` 指向已删企业。重复手机号按「保留最近登录、其余打标记」处理，不物理删除。
- 附件：文件整体拷贝到 `uploads/t1/...`，URL 改写脚本可重跑；旧路径保留映射表，便于回滚。

### 9.5 回滚的边界

- 回滚窗口 **24 小时**，窗口内可切回 PHP（旧库仍完整）。
- 回滚会丢失 Go 期间的新增数据（注册、投递、订单、支付），需按 binlog 反向回放到旧库，属人工介入动作，非零成本。
- 因此切流排在业务低峰（建议周一 02:00），切流前 7 天必须完整演练一次，含回滚演练。

## 10. 测试与验收

- 单元测试：`gtest`，repository 覆盖率优先。
- 集成测试：Docker MySQL + Redis，双租户 fixture。
- 隔离矩阵：另加“同手机号在两个租户注册/登录互不影响”“同一微信人在 A、B 两个租户得到两条无关账号，`openid` 与 `unionid` 均不串”“A 租户配置的微信模板不会串到 B”。
- impersonate 用例（必测）：
  - 平台票据只能落在一个租户，改 `Host`/`X-Tenant` 后请求仍被拒。
  - `readonly` 票据调任意写接口返回 403。
  - impersonate 下修改超管密码、解绑小程序、批量删除全部 403。
  - 每次进入都生成 `platform_impersonation_log`，退出写 `ended_at`。
  - 租户操作日志出现 `actor_type=platform` 与 `impersonation_id`。
  - 平台 token 直接调 `/admin/*`、`/api/*` 一律 401。
- 契约测试：OpenAPI 校验 + Schemathesis 回放；Playwright 只跑关键链路，不做旧字段逐项 diff。
- 压测：1000 租户、100 万职位，列表 P95 < 300ms；慢查询 0。
- 迁移验收：全量导入前后行数、主键集合、金额合计、状态分布一致；抽样 500 条详情 diff 为 0；演练环境跑通一次完整回滚。
- 安全：IDOR、JWT 伪造、验证码跨租户、支付回调重放、导出越权、票据重放。

## 11. 风险与对策

| 风险 | 等级 | 对策 |
| --- | --- | --- |
| 重写期间需求继续变更 | 高 | 功能冻结 + 变更走二期 |
| Go 团队不熟业务，理解偏差 | 高 | PHP 代码作为能力参考 + 能力清单逐条验收 + 业务方确认 |
| 接口范围失控 | 高 | 端点预算 272 + 能力清单 + 每两周砍一次 P2 |
| 租户隔离漏条件 | 高 | repository 唯一入口 + CI 禁令 + 双租户测试 |
| 平台代操作责任不清 | 高 | 审计双写 + 标签区分 + 合同写明“以平台审计日志为准” |
| impersonate 票据泄漏 | 高 | 30 分钟 TTL、绑定平台会话、可吊销、单独限流 |
| 租户侧看到“超管做了我没做过的事” | 中 | `actor_type=platform` 标记 + 进入通知 + 访问记录页 |
| 审计日志被改 | 中 | append-only：应用不提供改删接口 + DB 只授 INSERT |
| 双库切换丢数据 | 高 | 24 小时回滚窗口 + binlog 反向回放 + 切流前完整演练 |
| 旧库脏数据导致迁移失败 | 高 | 先出清洗清单，未知值隔离到 `legacy_unknown`，不阻塞主流程 |
| 误连旧库 | 中 | DSN 白名单 + 启动库名自检 + CI 扫描仓库与配置模板 |
| 支付/IM 边角逻辑丢失 | 中 | 单独列能力覆盖清单，逐条对照旧代码 |
| 小程序提审/年审/隐私协议按租户增长 | 中 | 建发布流水线与材料模板，运营人力计入成本 |
| 单库噪声邻居 | 中 | 复合索引、限流、慢查询治理，预留分区/拆库 |
| 前端适配返工 | 高 | OpenAPI 先评审 + 自动生成 TS 类型 + 按端整体切流 |

## 12. 团队与下一步

- 团队：Go 后端 3、前端 1、测试/运维 0.5。
- 第一步 PoC（1 周）：搭 GoFrame 骨架，建 `tenant` + `job` 两张表，跑通“两个域名 → 两个租户 → 职位互不可见”，验证 repository 强制层与 JWT。
- 第二步：迁移脚本 + `gf gen dao` 生成 46 张表；接入一个租户的公众号/小程序配置，验证 `code2session` 与 `openid` 落库。
- 第三步：实现 impersonate 票据与审计双写，跑通“平台管理员进入 A 租户 → 以超管身份改一条职位 → 租户侧看到平台代操作标记”。
- 第四步：按 P0/P1 能力清单实现核心链路，接入 Playwright 关键链路验收。

**已完成（2026-11-20）**

- 接口盘点：`tools/inventory/scan_routes.py` → `docs/inventory/routes.csv`，解析 346 条，P0 104 / P1 164 / P2 78；同时修正原“354 接口”含 8 个分组节点的统计口径。
- 双租户 PoC：`poc/` 使用 GoFrame v2.10.5 + sqlite，`go test ./...` 与 `poc/demo.ps1` 均通过，覆盖 Host 解析、JWT `tid` 强校验、repository 强制 `tenant_id`、跨租户 404 与写隔离。
- API 规范：`docs/api/API-DESIGN.md`、`docs/api/RESOURCE-MAP.md`，端点预算 272（上限 272），旧接口仅作能力参考。
- TypeScript SDK：`tools/sdk/gen_ts.py` 生成 `sdk/ts/src`（类型、客户端、按域的 `operationId` 函数），`sdk/ts/examples/quickstart.ts` 参与编译校验。
- Mock 服务：`sdk/mock/server.py` 直接以契约示例启动，276 条路由，静态段优先匹配，支持 CORS，前端无需等后端。
- Go SDK：`tools/sdk/gen_go.py` 生成 `sdk/go/dto`（23 个文件，同 `package dto`，金额 `*_cent` 为 `int64`，可选结构体与时间戳用指针保证 PATCH 语义）；`tools/sdk/gen_go_client.py` 生成 273 个强类型方法到 `sdk/go/client`，参数收在 `XxxArgs`，可选数值查询参数用 `*int`/`*bool`，`Client.Do` 负责统一信封拆包、`ApiError`（`status/code/msg/trace_id/data`）与 `Idempotency-Key`。`go test ./...` 覆盖运输层与生成方法的 URL/查询/请求体拼装，`examples/quickstart` 已对 Mock 跑通。

**已完成（2026-11-21）**

- M0 基座：`server/` 骨架 + 8 个中间件（Recovery / TraceID / CORS / Response / Tenant / Auth / Permission / Audit）+ 61 张表 DDL（`docs/db/ddl/`，`tools/db/check_ddl.py` 校验 858 列 277 键）+ 统一错误码与响应信封。
- M1 身份与职位：`auth`（21 端点）+ `jobpost`（19 端点）落地，JWT 带 `tid`，权限码由 `docs/domain/permissions.csv` 生成；跨租户一律 404。
- M2 核心业务域：`files`（5）、`resumes`（14）、`applications`（9）、`interviews`（11）共 39 个契约端点接通，83 例测试全绿，`check_routes` 缺失 0、契约外仅 4 条已登记项；详见 `docs/exec/ACCEPTANCE-M2.md`。
- M3 通知与在线沟通：`notifications` 13 + `conversations` 12 共 25 个契约端点接通，4 类事件（投递成功、投递状态变更、面试邀约、面试变更）已接线，新增 25 例测试，全仓 107 例全绿；`check_routes` 缺失 0，实施记录见 `docs/exec/EXEC-PLAN-M3.md §7`，验收见 `docs/exec/ACCEPTANCE-M3.md`。
- M4 缺陷收口与 C 端底座（已完成）：行政区划内置表 + `GET /api/v1/regions`、`job.deleted_at` 软删 90 天 + `hack/purge`、权限按 `admin_role.permission_json` 判定（fail closed）、目录与收藏 10 端点、首页聚合 1 端点、企业域 16 端点；全仓 168 例全绿，见 `docs/exec/ACCEPTANCE-M4.md`。
- 工程闸门：`validate.py` 276 端点无坏引用、`check_examples.py` 0 problem、`check_ddl.py` 通过；`gofmt / go build / go vet / go test` 全绿。

**已完成（2026-11-22）**

- M4-T4 目录与收藏：`catalog.yaml` 10 端点（字典、行业、分类、收藏、浏览历史、区划）全部接通；收藏幂等、`total` 与列表同条件、字典整组替换单事务；`catalog` 模块 33 例。
- M4-T5 首页聚合：`GET /api/v1/home` 一次返回 6 区块，区块独立降级并写 `degraded`，单区块 800ms 超时；匿名路由支持可选登录态。
- M4-T6 企业域：C 端企业列表/主页、企业资料、子账号、工作台、后台企业审核共 16 端点；企业改名自动回审；主账号不可停用/重置；跨租户一律 `404`；`company` 模块 16 例。
- M4-T7 验收：`check_routes` 契约 135 / 实现 137 / **缺失 0**，契约外仅 `files` 域 2 条历史项；`validate / check_examples / check_ddl / check_permissions` 全部 0 问题；DDL 62 表 / 874 列 / 283 键。
- 工程基线：19 个包、**168 个测试函数**全绿；`gofmt / go build / go vet` 通过。

**M5 运营与系统支撑（已完成 2026-11-22）**

- M5-T1 广告位：6 端点，C 端按位置与端过滤生效素材，后台 CRUD；新建默认停用、HTTPS 校验、投放窗口；`banner` 模块 7 例。
- M5-T2 反馈：6 端点，C 端只看自己；后台列表/详情/回复，48h SLA 标记；`feedback` 模块（含投诉）12 例。
- M5-T3 投诉：6 端点，目标存在性与租户归属校验、标题快照、匿名隐藏提交人、处罚状态机；重复处理 409。
- M5-T4 系统支撑：6 端点，`app-config` 只下发 `is_public=1` 配置；settings 字段级 PATCH；工作台计数 + 7 日趋势；审计查询；异步任务查询；`system` 模块 6 例。
- M5-T5 验收：全仓 **193 例测试**全绿；`check_routes` 缺失 0；`validate / check_examples / check_ddl / check_permissions` 全部 0 问题；DDL **63 表 / 888 列 / 286 键**。详见 `docs/exec/ACCEPTANCE-M5.md`。
**M6 内容与运营（已完成 2026-11-22）**

- M6-T1 内容审核：10 端点，人工队列 `moderation_task` 与敏感词命中日志分表；状态机 `pending → approved|rejected`，重复操作 409；敏感词租户内唯一、导入去重、`POST /test` 只读匹配；`moderation` 模块 9 例。
- M6-T2 资讯：9 端点，C 端只返回 `published`，后台 `draft/published/offline` 三态；首次发布不覆盖 `published_at`，已发布须先下线才能删；`article` 模块 7 例。
- M6-T3 招聘会：9 端点，只列未结束的已发布场次；报名复用 `event_signup` 幂等（首次 201 / 重复 200）；后台报名名单分页含联系方式；`jobfair` 模块 5 例。
- M6-T4 协议：8 端点，同 `code` 多版本（`version` 改 `int`），C 端取已发布且已生效的最高版本，支持历史版本回看；草稿可改可删、已发布 409；`agreement` 模块 6 例。
- M6-T5 管理员与角色：11 端点，管理员 5 + 角色 5 + 菜单树 1；角色改为多对多并集，账号非 `active` 直接 fail closed；不可删除自己、不可停用最后一个超管；权限缓存新增 `InvalidateCache`；`adminusers` 模块 6 例。
- M6-T6 运营活动：15 端点，直播 7 + 红包 6 + 分销 2；直播 `live_status` 与启停分离、终态不可回退；红包由唯一键防重且重复领取返回首次金额；分销返回派生邀请码与佣金三档汇总；`activity` 模块 8 例。
- M6-T7 验收：契约 **268 端点**，本轮新增 62；全仓 **229 例测试**全绿；`check_routes` 默认域扩到 20 个、缺失 0（契约外仅 `files` 域 2 条历史项）；`validate / check_examples / check_ddl / check_permissions` 全部 0 问题；DDL **68 表 / 941 列 / 305 键**、权限码 **179 条**。详见 `docs/exec/ACCEPTANCE-M6.md`。

**M7 交易与平台治理（已完成 2026-11-22）**

- M7-T1 交易与发票：18 端点，套餐/置顶下单、预支付参数缓存、HMAC 回调验签与幂等、取消与主动同步、发票合并多笔订单、后台退款与开票；`order` 模块 8 例。
- M7-T2 平台治理：29 端点，租户开通单事务（角色 + 管理员 + 订阅 + 配额 + 默认域名）、域名 TXT 校验与主域名保护、套餐模板、配额 `0=不限`、订阅续接、微信配置密文与掩码、代登录票据、平台审计、微信回调验签；`platform` 模块 8 例。
- M7-T3 验收：契约 **268 端点**全部落地（24 个文件 / 208 条路径）；全仓 **250 例**、30 包全绿；`check_routes` 默认域 22 个、缺失 0（契约外仅 `files` 2 条历史项）；`validate / check_examples / check_ddl / check_permissions` 全部 0 问题；DDL **70 表 / 960 列 / 313 键**、权限码 179 条。详见 `docs/exec/ACCEPTANCE-M7.md`。

**M8 收口（已完成 2026-11-22）**

- M8-1 代登录兑换：新增 `POST /admin/v1/auth/impersonate`、`POST /company/v1/auth/impersonate`，支持查询参数或请求体传票据；票据按租户隔离、`target` 端点校验、一次性原子消费、过期惰性置 `expired`；会话只读（非安全方法 403），当时不下发 refresh token（2026-12-05 已补可轮换的只读 refresh，刷新不延长总时长，见 `docs/exec/VERIFY-JOINT-2026-12-04.md` §10）；平台与租户双侧审计。契约 268 → **270**，auth 模块新增 4 例。
- M8-2 支付渠道与对账：抽出 `internal/payment`（Provider / Registry，Mock 默认，WeChat / Alipay 适配器 fail closed），`order` 服务改为按渠道路由；新增 `hack/reconcile`（`-hours/-tenant/-channel/-fix`，输出差异报告并可幂等补结算）。
- M8-3 全局区划字典：新增 `internal/repository/region` 作为唯一入口（`List/ChildrenOf/ByCodes/Names`），直接读全局库不加租户条件；`catalog`、`company`、`jobpost` 三处区划查询改为薄委托；`ByCodes` 故意不过滤 `status`，保证历史订单/职位仍能解析已停用区划名称；region 包 2 例测试。
- M8-4 权限版本吊销：`access token` 增加 `pver`（角色集合 + 权限集合的 FNV-1a 指纹），登录、刷新、代登录签发时写入；全局 `middleware.Auth` 在每次请求比对当前指纹，角色权限变更（已清权限缓存）后旧 token 立即 401。只有 `admin` / `platform` 有角色权限，其余端固定 0；升级前未带指纹的存量 token 放行到自然过期。auth 模块新增 1 例、permission 仓库新增 1 例。
- M8-5 `files` 路由对齐契约：`GET /files/v1/content/*any`、`PUT /files/v1/local-uploads/{id}` 收编进 `files.yaml` 并标记 `x-internal: true`，`local` 驱动下线时同步删除；契约外路由归零，端点总数 272/272。
- M8 验收：契约 272 / 实现 272 / 契约外 0，263 例测试全绿，DDL 70 表；详见 `docs/exec/ACCEPTANCE-M8.md`。

**M9 生产加固（已完成 2026-11-22）**

- M9-1 全局会话吊销收口：新增 `internal/session` 进程级 `Store`（租户前缀、jti 吊销、登录态版本）；auth 模块改为委托写入；新增全局 `middleware.Session`，在 `Auth` 之后校验吊销与版本，覆盖所有业务域路由，解决 M8 遗留的“先注册路由不生效”问题；企业端版本读取 `company_user.token_version`。
- M9-2 租户状态机闸门：新增 `middleware.TenantLifecycle`，按 §16.2 限制 `provisioning`（仅平台端 + 认证会话）、`grace`（只读 + 续费/账单）、`frozen`（平台端 + 只读账单 + 支付回调）；空状态兼容为 `active`。
- M9-3 Prometheus 指标：新增零依赖 `internal/metrics` 与 `middleware.Metrics`，输出 `http_requests_total` 与 `http_request_duration_seconds` 直方图；标签用路由模板避免高基数；`GET /metrics` 默认关闭，`metrics.enabled: true` 开启。
- M9-4 迁移台账：`hack/migrate` 新增 `schema_migration` 台账、SHA-256 checksum 漂移检测、幂等跳过，支持 `--dry-run / --status / --baseline / --seed`；已有库可 baseline 后再双跑。
- M9 验收：契约 272 / 实现 272 / 契约外 0，**274 例**测试全绿（39 个测试文件），DDL 70 表；详见 `docs/exec/ACCEPTANCE-M9.md`。

**M10 租户生命周期自动化（已完成 2026-11-22）**

- M10-1 状态推进规则：新增 `internal/lifecycle`，`active` 到期 → `grace`（`grace_until = expires_at + 15 天`），`grace` 宽限期满 → `frozen`，注销（`deleted_at`）满 90 天 → `archived`；`disabled` 与 `archived` 不自动变更，`expires_at` 为空不参与推进。
- M10-2 定时任务：新增 `internal/jobs`，用 `gcron` 注册每日 02:00 订阅推进与 03:00 归档；`lifecycle.enabled` 默认关闭，执行窗口可由 `advanceCron / archiveCron` 覆盖。
- M10-3 运维补跑：新增 `hack/lifecycle`，支持 `--dry-run / --phase / --now / --batch / --dsn`，可由外部调度器调用，便于灰度与演练。
- M10-4 一致性与可观测：状态更新与 `tenant_operation_log` 审计同事务；条件更新保证多实例幂等；只同步最近一期订阅；新增 `tenant_status_transitions_total{from,to}` 指标。
- M10 验收：契约 272 / 实现 272 / 契约外 0，**275 例**测试全绿（40 个测试文件），DDL 70 表；CLI 冒烟通过；详见 `docs/exec/ACCEPTANCE-M10.md`。

**M11 认证/会话共享状态（已完成 2026-11-22）**

- M11-1 缓存抽象：新增 `internal/cachex`，按 `cache.driver` 选择 `memory` / `redis`；默认内存保持单实例行为，未知驱动启动期失败；共享 Redis 明确拒绝 `Clear`（避免 `FLUSHDB`）。
- M11-2 启动接线：新增 `cmd/runtime.go`，启动期把 `session.SetDefaultStore` 与 `auth.SetCache` 指向同一缓存实例，早于路由装配；全局 `middleware.Session` 与 auth 模块共享吊销/版本状态。
- M11-3 多实例原子计数：新增 `cachex.Increment`（Redis `INCRBY + PEXPIRE`，内存互斥锁），验证码失败计数、登录失败计数、登录态版本与 refresh 世代统一走该入口；版本/世代写失败使改密流程失败关闭。
- M11-4 refresh 世代：refresh 载荷增加 `rver`，改密只递增世代，轮换时比对拒绝旧 token；移除 Redis 下全 key `KEYS` 扫描。
- M11-5 读失败失败关闭：吊销、登录态版本与 refresh 世代读取失败不再按 `false / 0` 放行，全局会话中间件与 auth 登录、刷新、登出、模拟登录统一返回 503；`/readyz` 同时 PING 共享缓存。
- M11 验收：契约 272 / 实现 272 / 契约外 0，**284 例**测试全绿（43 个测试文件）；miniredis 跨 wrapper、故障注入与跨进程冒烟通过；详见 `docs/exec/ACCEPTANCE-M11.md`。

**M12 生产可运维性收尾（已完成 2026-11-22）**

- M12-1 原子租约：新增 `cachex.Acquire`，Redis 用单条 `SET NX PX`，内存用 `SetIfNotExist`；短信发送冷却改用该入口，消除 `SETNX + PEXPIRE` 两步间崩溃留下无 TTL key 的风险。
- M12-2 支付回调指标：新增 `payment_notify_total{tenant,channel,result}`，渠道归并为 `wechat / alipay / unknown`，结果为 `success / failed / invalid / ignored`，可用于计算回调成功率。
- M12 验收：契约 272 / 实现 272 / 契约外 0，**285 例**测试全绿（43 个测试文件）；详见 `docs/exec/ACCEPTANCE-M12.md`。

**M13 套餐配额强制校验（已完成 2026-11-22）**

- M13-1 统一配额仓储：新增 `internal/repository/quota`，以 `company_package_order` 快照为准，职位/刷新/简历 `limit=0` 视为不限、置顶赠送 `0` 表示无赠送；`Check` 做只读预检，`Consume` / `ConsumeTX` 用 `used < limit` 条件更新原子扣减。
- M13-2 职位发布：草稿不占额度；提交式创建与草稿提交先预检；审核通过时在事务内首次扣减 `job_post_used`，已发布职位重新审核不重复扣减。
- M13-3 职位刷新：刷新与 `job_refresh_used` 扣减同事务；幂等键命中缓存时不重复扣减。
- M13-4 简历查看：仅首次查看某份简历扣减 `resume_view_used`，重复查看与并发唯一键冲突均不重复计费；人才详情与企业查看投递详情共用额度，耗尽返回 422 + `quota_exceeded`。
- M13-5 子账号席位：创建子账号时按套餐模板 `member_limit` 校验活跃非主账号数，用尽返回 422 + `quota_exceeded`；重新启用已停用子账号同样占用席位并校验额度；实例内按企业串行化，MySQL 事务内对套餐订单行 `FOR UPDATE` 后计数，避免并发超卖。
- M13-6 可观测：新增 `package_quota_exhausted_total{tenant,resource}` 与 `package_quota_usage_ratio{tenant,resource}`，资源取 `job_post / job_refresh / resume_view / boost / member`；使用率随套餐发放/续费重置，并随预检、扣减、子账号创建刷新。
- M13-7 到期过滤：`ActivePackage`、`GetActiveSubscription` 与配额 `Check/Consume` 查询均增加 `(end_at IS NULL OR end_at > now)`，状态尚未推进的到期套餐不再出现在企业侧套餐信息中，也不能继续抵扣赠送额度。
- M13-8 置顶赠送抵扣：套餐有可用 `boost_count` 时，置顶下单在同一事务内创建已支付零金额订单、立即激活职位并扣减 `boost_used`；无赠送、已用尽或套餐到期时回落到付费下单，幂等键重复不重复扣减。
- M13-9 存储额度：`storage_mb` 走平台台账 `tenant_quota`，文件上传 / 预签名按 `file` 表实时汇总校验，超出返回 422 + `quota_exceeded`；登记与删除后回写 `used_value`，有效期外未完成的预签名自动释放。
- M13 验收：契约 272 / 实现 272 / 契约外 0，**302 例**测试全绿（45 个测试文件），DDL 68 表 / 949 列 / 307 键（合并增量后 973 列 / 312 键）；详见 `docs/exec/ACCEPTANCE-M13.md`。

**M13 收尾：详情用户态与配额 / 敏感词对齐（已完成 2026-11-22）**

- `GET /api/v1/job-posts/{id}` 的 `is_favorite` 改为按 `favorite` 表真实读取，不再恒为 `false`。
- `application_status` 取该用户对该职位最近一条投递状态（含 `withdrawn`），未投递为 `null`，取值与 `applications.yaml` 的 `ApplicationStatus` 一致。
- 仅 `scope=app` 且 subject 为正整数时返回用户态；未登录、后台/企业 token、非法 subject 一律返回 `null`，保持匿名可访问与字段稳定。
- 收藏/投递查询失败降级为“未收藏/null”并写告警日志，不阻塞公开详情；跨租户与跨用户由 repository 统一隔离。
- 配额错误对齐契约：企业侧职位发布 / 刷新、人才详情、子账号席位额度不足统一返回 422 + `data.errors[0].code=quota_exceeded`；后台审核通过时并发耗尽仍按契约返回 409。
- 企业查看投递详情同样校验 `resume_view` 额度：首次查看计费、换职位重复查看免费；额度耗尽返回 422 + `quota_exceeded`，投递状态保持 `submitted`。
- 子账号席位并发防超卖：`CreateMemberWithQuota` 实例内按企业串行化，MySQL 事务内锁套餐订单行后重新计数；同时按 `end_at` 过滤到期套餐，与 `ActivePackage` 口径一致。
- 重新启用占席位：`PATCH /company/v1/members/{id}` 将停用子账号改回 active 时走 `EnableMemberWithQuota`，事务内校验席位，超额返回 422 + `quota_exceeded`；契约补充该 422 响应。
- 存储额度消费：文件上传 / 预签名按 `tenant_quota.storage_mb` 实时校验并回写 `used_value`，超出返回 422 + `quota_exceeded`；用量以 `file` 表汇总，过期预签名自动释放。
- Schema 文档刷新与 004 收敛：新增 `tools/db/gen_schema_from_ddl.py`，从可执行 DDL 按文件顺序合并增量；`docs/db/schema.md` 更新为 68 表 / 973 列 / 312 键；`004_m6.sql` 去掉与 003 重复的建表/加列，仅保留 `moderation_task` 与协议版本规整。
- 简历创建 / 全量更新在落库前校验启用中的高危敏感词（`level=block`），命中返回 422 `sensitive_word`；`review` 级词不拦截。


## 13. 待确认

- 续费到期后的降级策略：只读冻结（建议，15 天）还是直接停用。
- 租户注销后的数据保留期（建议 90 天软删 + 归档，期间可恢复）。

> v2.4 已关闭以上两项，决策见 §20 ADR-001 / ADR-002；剩余待客户确认项见 §20.2。
## 14. 里程碑与关键路径

### 14.1 阶段闸门

每阶段结束必须过闸，不过闸不进入下一阶段；闸门由后端负责人 + 测试共同签字。

| 闸门 | 时点 | 通过标准 |
| --- | --- | --- |
| G0 骨架可用 | P0 末 | 本地一条命令起服务；`/healthz` 返回库/Redis 状态；CI 能拦住 repository 外的 `g.DB()` |
| G1 双租户可跑 | P1 末 | 两个域名各登录一个租户，JWT 中的 `tid` 与域名冲突时 401；A 租户查不到 B 的任何业务行 |
| G2 独立性验收 | P1.5 末 | 唯一索引全部带 `tenant_id`；缓存/文件/队列 key 抽查无裸 key；短信签名按租户取 |
| G3 核心链路闭环 | P2 末 | 企业注册→认证→发职位→审核→求职者投递→企业处理→面试，全链路在 Go 侧跑通 |
| G4 交易与微信闭环 | P3 末 | 下单→支付→回调→订单状态一致；小程序 `code2session` 落库；退款与对账可查 |
| G5 平台侧可用 | P4 末 | 开通向导可建出租户；impersonate 票据换发、只读拦截、审计落库、租户侧标记全部通过 |
| G6 可切流 | P5 末 | 迁移双跑零差异；隔离矩阵与关键链路 E2E 全绿；回滚演练成功一次 |

### 14.2 MVP 周排期（3 后端 + 1 前端 + 0.5 测试）

| 周 | 后端 | 前端 | 闸门 |
| --- | --- | --- | --- |
| W1 | P0 骨架、统一响应、CI、Docker、迁移工具壳 | 租户上下文改造启动 | G0 |
| W2 | P1 租户中间件、JWT、权限、菜单、微信登录 | 登录页带 `tenant.code`、域名适配 | |
| W3 | P1 repository 强制层、双租户测试框架、平台表建表 | 平台后台框架 + 租户列表页 | |
| W4~W5 | P1 收尾；P1.5 唯一索引、缓存/文件/队列前缀、品牌外置 | 平台后台租户详情/套餐页 | G1 / G2 |
| W6~W8 | P2 企业/认证/职位/审核；简历/投递/面试/人才库 | 新 API 类型生成与 E2E 接入 | |
| W9~W10 | P2 收尾、上传/字典/设置；联调与缺陷修复 | 平台视角提示条、进入租户页 | G3 |

W1~W9 为计划工期，W10 作为缓冲与试用准备周，不计入 130 人天的关键路径。MVP 末可对外试用，但**不具备交易与多租户小程序**。

### 14.3 全量周排期（W11~W26）

| 周 | 内容 | 说明 |
| --- | --- | --- |
| W11~W13 | P3 支付/套餐/订单/置顶/发票 | 支付回调与对账先于业务页面 |
| W14~W16 | P3 IM/通知/内容/招聘会/直播/红包/分销 | 按 §15 的 P2 清单削峰，非核心可延后 |
| W17~W18 | P3.5 多租户小程序构建流水线 | 先 2 个租户验证，再批量 |
| W19~W21 | P4 平台后台：开通向导、配额、域名、impersonate、访问记录 | 依赖 G1 的 JWT 与审计中间件 |
| W22~W24 | P5 迁移程序、双跑校验、压测、隔离矩阵 | 迁移与业务开发并行，但切流窗口独占 |
| W25 | 全链路演练（含回滚）、灰度第一档 | 只切后台只读 |
| W26 | 灰度推进至 C 端与微信回调、观察期 | 保留 24h 回滚窗口 |

### 14.4 关键路径与排期约束

- 关键路径：**唯一索引盘点 → 建表 → 迁移程序 → 双跑校验 → 切流**。这条链上任何一天延误都直接推迟上线，其余模块可并行。
- 次关键路径：**JWT/权限 → impersonate → 审计双写 → 平台后台验收**。
- 不可压缩项：微信认证（5~15 天）、短信签名审核（1~3 天）、小程序提审（1~7 天）、迁移双跑（至少 2 轮）。这些必须从上线日倒排，不能挤在最后两周。
- 人力曲线：W1~W10 满编；W11~W21 可降到 2 后端（交易与平台各 1）；W22~W26 需要全员 + 运维在场。

## 15. 能力盘点与接口范围控制

旧接口是**能力证据**，不是验收基线。`docs/inventory/routes.csv` 的 346 条保留用于查漏；真正驱动开发的是 `docs/api/RESOURCE-MAP.md` 的能力清单与 272 条端点预算（上限 272）。

### 15.1 从接口清单到能力清单

1. 按角色与场景拆能力：谁能做什么、在哪个页面、需要哪些数据、失败如何提示。
2. 每条能力标注旧接口来源（可多个），确认没有遗漏后，旧接口即可退出视野。
3. 能力进 `docs/inventory/capabilities.csv`，字段：`capability, actor, surface, priority, legacy_refs, endpoints, status, owner`。
4. 能力验收用 E2E 与业务签字，不再做“旧接口逐字段 diff”。

### 15.2 优先级与预算

| 级别 | 判定 | 处理 |
| --- | --- | --- |
| P0 | 登录注册、职位发布与审核、简历投递、企业认证、上传、字典、设置；不做则业务停摆 | MVP 必做，W10 前完成 |
| P1 | 支付订单、IM、通知、人才库、面试、内容管理；影响收入与留存 | 全量第一阶段 |
| P2 | 招聘会、直播、红包、分销、发票、报表导出；低频或可人工兜底 | 全量第二阶段，可延至上线后 |
| P3 | 死接口、调试接口、已被新用例替代的旧能力 | 不做，登记后关闭 |

**硬规则**：P0 端点不超过 90 条，总量不超过 272 条。超出时先砍 P2，不允许靠加班消化；P2 上线前可返回“功能升级中”，但页面必须有明确提示，不能静默 404。

### 15.3 单接口完成定义（DoD）

- OpenAPI 已合并，`spectral` 通过，字段有类型、示例与错误码。
- TypeScript 类型生成通过，前端不手写 URL 与字段。
- 双租户用例：A 的 token 拿不到 B 的资源，返回 404 而非 403。
- 写接口有幂等或防重（订单、支付、投递、短信）。
- 缓存 key、上传路径、队列 payload、短信/微信模板均带租户维度。
- 关键链路 E2E 通过；列表接口在 10 万行租户数据下 P95 < 300ms。
- 没有为兼容旧接口而保留的临时分支。

### 15.4 节奏与报表

- 纯 CRUD（代码生成后补业务）3~5 个/人天；含状态机或外部调用 1~2 个/人天。
- 该系数在 G2 后用实际数据校准，偏差超过 20% 立即调整 W11 之后的排期。
- 每周五出一次报表：能力覆盖率、端点预算使用率、P0 燃尽、P2 剩余。**不再用“旧接口对齐数”作为进度。**

## 16. 平台表字段与租户状态机

### 16.1 平台表字段

`tenant`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | bigint PK | 租户 ID，默认租户固定为 1 |
| `code` | varchar(32) UK | 租户码，`^[a-z][a-z0-9-]{2,31}$`，用于路径/日志/票据 |
| `name` / `short_name` | varchar(100/50) | 全称与简称，短信与页面标题用简称 |
| `status` | varchar(16) | `provisioning/active/grace/frozen/archived` |
| `package_id` | int | 当前套餐模板 |
| `contact_name` / `contact_mobile` / `contact_email` | varchar | 商务联系人，不参与登录 |
| `timezone` / `locale` | varchar(32/16) | 默认 `Asia/Shanghai` / `zh-CN` |
| `logo_url` / `theme_color` | varchar | 品牌，缓存 5 分钟 |
| `primary_domain` | varchar(128) | 冗余主域名，便于列表展示 |
| `trial_ends_at` / `expires_at` / `grace_until` | datetime | 到期与宽限 |
| `created_at` / `updated_at` / `deleted_at` | datetime | 软删 |

`tenant_domain`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` / `tenant_id` | bigint | |
| `host` | varchar(128) UK | 全局唯一，含子域名与自定义域名，统一小写去端口 |
| `type` | varchar(16) | `primary/sub/custom` |
| `is_primary` | tinyint | 每租户仅一条 |
| `verify_token` / `verified_at` | varchar/datetime | 自定义域名 TXT 校验 |
| `ssl_status` | varchar(16) | `pending/issued/failed` |
| `status` | tinyint | 停用后不参与 Host 解析 |

`tenant_config`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `tenant_id` + `config_key` | UK | 一租户一键一行，避免加字段要 DDL |
| `value_json` | json | 结构化配置 |
| `is_secret` | tinyint | 密钥类只存密文，接口永不回显 |
| `version` | int | 乐观锁，防后台并发覆盖 |

`tenant_quota`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `tenant_id` + `resource` | UK | `job_active/resume_view/storage_mb/admin_seat/sms_daily/api_qps/export_rows` |
| `limit_value` / `used_value` | bigint | 用量按周期重置 |
| `period` | varchar(16) | `none/day/month/total` |
| `reset_at` | datetime | 下次重置时间 |

`tenant_subscription`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `tenant_id` / `package_id` | bigint/int | |
| `status` | varchar(16) | `trial/active/grace/frozen/expired` |
| `start_at` / `end_at` / `grace_until` | datetime | 状态由定时任务推进 |
| `auto_renew` | tinyint | |
| `source_order_id` | varchar(32) | 关联支付订单，便于对账 |

`tenant_wechat`：按 §5.3 字段实现，补充约束 `UNIQUE(tenant_id, channel)`、`UNIQUE(appid)`；`appsecret_enc`/`mch_key_enc` 使用 AES-GCM 加密，主密钥在环境变量，密文带 `key_version` 前缀便于轮换。

`platform_impersonation_log`：按 §5.4 字段实现，只授 `INSERT`；`ticket_id` 全局唯一；`modules` 与 `write_actions` 由审计中间件在请求结束时合并写入，避免每请求一行。

### 16.2 租户状态机

```
provisioning → active → grace → frozen → archived
                    ↘ active（续费回到）
```

| 状态 | 登录 | 业务读写 | 数据 | 触发 |
| --- | --- | --- | --- | --- |
| `provisioning` | 仅平台 | 全禁 | 初始化中 | 开通向导 |
| `active` | 正常 | 正常 | 正常 | 支付成功/开通完成 |
| `grace` | 正常 | 只读 | 正常 | 到期后第 1 天，15 天宽限 |
| `frozen` | 仅超管看账单 | 403（含 C 端） | 保留 | 宽限结束 |
| `archived` | 禁 | 禁 | 归档 90 天后物理删除 | 注销或长期欠费 |

- 状态推进只允许定时任务与平台后台操作，业务侧无接口可改。
- 每次状态变更写 `tenant_operation_log` 与平台审计，并向租户超管发通知。
- `frozen` 下微信回调仍需接收（避免支付成功但订单丢失），只做落库不执行业务。

## 17. 租户开通 SOP

标准开通 3 个工作日；含微信认证/小程序提审的，按最长项倒排。

| 步骤 | 责任 | 动作 | 验收 |
| --- | --- | --- | --- |
| 1 资质 | 商务 | 营业执照、法人信息、域名主体、行业类目 | 主体与域名备案主体一致 |
| 2 建租户 | 平台运营 | 开通向导填 `code/name/package/contact` | 状态 `provisioning`，默认角色与字典初始化完成 |
| 3 域名 | 运维 | DNS 指向、证书签发、`tenant_domain` 校验 | HTTPS 可访问，Host 能解析到正确 `tid` |
| 4 品牌 | 运营 | logo、主题色、协议、短信签名、邮件发件人 | 短信签名审核通过，页面无平台残留品牌 |
| 5 微信 | 运维 + 租户 | 公众号/小程序 appid、secret、IP 白名单、服务器域名、支付商户号 | `code2session` 成功；`unionid_ready` 有明确结论 |
| 6 初始化 | 运营 | 超管账号、角色（**必须写 `admin_role.permission_json`**）、行业/职位分类、默认套餐 | 超管可登录，菜单按 `scope` 正确返回，后台接口无 403 |
| 7 验收 | 测试 | 双端登录、发职位、投递、微信登录、0.01 元支付、短信 | 全部通过后置 `active` |

**高频卡点**

| 卡点 | 影响 | 预处理 |
| --- | --- | --- |
| 域名未备案 | 无法解析/被拦截 | 签约前确认备案主体 |
| 小程序类目不符 | 提审被拒 | 开通前核对类目与资质 |
| 支付未关联 appid | 无法下单 | 商户平台先完成 appid 关联 |
| 短信签名被拒 | 注册链路断 | 提前 3 天提交，准备备用签名 |
| 开放平台未绑定 | `unionid` 不通 | 明确告知“公众号与小程序暂不互通” |
| 小程序服务器域名未配 | 请求失败 | 上线前逐项核对 request/uploadFile/downloadFile |
| 角色未写 `permission_json` | 该租户**全部后台接口 403**（权限中间件 fail closed） | 开通向导强制校验，见 §17.1 |

### 17.1 权限初始化（开通必做）

权限中间件对 `admin` scope 是 fail closed 的：`admin_user.role_id` 为空、角色停用、或 `permission_json` 为 `NULL`/`[]`，该租户**所有** `/admin/v1/**` 一律 403。因此开通向导的「建租户」与「初始化」两步必须同步写角色权限。

**最小可用初始化（owner 角色拿全集）**

```sql
-- 1) 角色：permission_json 存权限码数组，"*" 表示该 scope 全集
INSERT INTO admin_role (tenant_id, name, code, permission_json, status)
VALUES (:tid, '超级管理员', 'owner', JSON_ARRAY('*'), 'enabled');

-- 2) 超管账号绑定该角色
INSERT INTO admin_user (tenant_id, username, password, nickname, role_id, status)
VALUES (:tid, :username, :pwd_hash, '超级管理员', LAST_INSERT_ID(), 'enabled');
```

**分角色时**：把 `JSON_ARRAY('*')` 换成该角色允许的权限码子集（取值见 `docs/domain/permissions.csv` 中 `scope=admin` 的 103 条），例如：

```sql
JSON_ARRAY('job_post.list','job_post.view','job_post.approve','company.list','company.audit')
```

**校验口径**

| 检查 | 期望 |
| --- | --- |
| `SELECT permission_json FROM admin_role WHERE tenant_id=? AND status='enabled'` | 非 NULL 且非空数组 |
| 超管 `GET /admin/v1/auth/me` | 返回权限码列表，顺序稳定 |
| 超管 `GET /admin/v1/job-posts` | `200`，不是 `403` |
| 改角色后 | 最长 60 秒生效（仓库层缓存），或由后台主动失效 |

**变更约束**：后台改角色权限后需失效 `permission` 包缓存（当前未导出失效接口，M5 随 `admin-users` 域补齐）。在此之前，生产改权限后需等 60 秒或重启实例。
## 18. 环境、配置与发布

### 18.1 环境

| 环境 | 用途 | 数据 |
| --- | --- | --- |
| local | 开发 | Docker MySQL/Redis，双租户 fixture |
| dev | 联调 | 共享，允许重置 |
| staging | 验收与迁移演练 | 生产脱敏快照，配置与生产同构 |
| prod | 生产 | 独立库 `recruit_saas` |

### 18.2 配置与密钥

- 优先级：代码默认值 < `config.yaml` < 环境变量 < `tenant_config`（仅业务配置）。
- 密钥（DB、Redis、微信 secret、商户密钥、JWT signing key）只走环境变量或密钥管理，**不入库、不进镜像、不进日志**。
- `tenant_wechat` 的密文字段带 `key_version`，支持主密钥轮换；轮换脚本先解密重加密再切换。
- 配置读取统一封装，禁止业务代码直接 `g.Cfg().Get()` 取租户相关项。
- 认证/会话共享状态由 `cache.driver` 控制：`memory`（单实例默认）或 `redis`（多实例，使用 `redis.default`）。多实例必须设为 `redis`，否则验证码、失败计数、refresh、jti 吊销和登录态版本只在单进程内有效。`/readyz` 对共享缓存做 PING，缓存不可用时返回 503。

### 18.3 发布与回滚

- 单二进制 + 镜像；镜像不可变，回滚即换 tag，目标 5 分钟内完成。
- DDL 采用 expand-contract：先加列/加索引（可空、带默认），下个版本再收紧；**禁止与业务发布同批做删列/改类型**。
- 每个新接口或新链路带 feature flag，按租户灰度；平台侧可一键关停某租户的新链路。
- 发布检查单：迁移脚本已 dry-run、慢查询无新增、双租户用例通过、回滚 tag 已备。

### 18.4 可观测

- 日志统一字段：`ts, level, tid, tenant_code, uid, imp, trace_id, method, path, code, cost_ms`；手机号/身份证/简历正文脱敏。
- 指标按租户打标：QPS、P95、5xx、登录失败率、支付成功率、队列积压、慢查询数、`impersonate` 活跃会话。M9 已落地 `GET /metrics` 的 HTTP 请求量/耗时（租户、方法、路由模板、状态段），默认关闭；M10 增加 `tenant_status_transitions_total{from,to}`；M11 起 `/readyz` 同时检查主库与认证共享缓存；M12 增加 `payment_notify_total{tenant,channel,result}`，用于支付回调成功率；M13 增加 `package_quota_exhausted_total{tenant,resource}` 与 `package_quota_usage_ratio{tenant,resource}`，并落库 `job_post_used / job_refresh_used / resume_view_used / boost_used` 扣减基数，用于套餐使用率与额度耗尽告警（置顶赠送用尽后回落付费）；使用率建议阈值为 `> 0.8` 持续 10 分钟。
- 告警阈值建议：5xx > 1% 持续 5 分钟；登录失败率 > 20%；支付成功率 < 95%；单租户 P95 > 800ms；队列积压 > 1 万；迁移延迟 > 5s；单租户配额耗尽 5 分钟 > 20 次。
- 审计告警：平台进入租户即通知该租户超管；批量导出、改支付配置、删除数据实时告警到平台安全群。

## 19. 成本与合规

### 19.1 成本估算（量级参考，按 50 租户 / 日活 2 万估）

| 项 | 估算 | 说明 |
| --- | --- | --- |
| 应用服务器 | 3 台 4C8G | 可容器化，按租户数扩容 |
| MySQL | 主从 8C16G + 500G SSD | 独立库，备份与只读分离 |
| Redis | 4G 主从 | 缓存、锁、限流 |
| 对象存储 + CDN | 按量 | 简历附件是大头，需生命周期策略 |
| 短信 | 0.04~0.05 元/条 | 验证码 + 通知，按租户计量 |
| 微信认证 | 公众号/小程序各约 300 元/年 | 每租户独立，N 租户即 N 份 |
| 域名/证书 | 按租户 | 自定义域名由租户承担 |
| 人力 | 3~4 人 × 6 个月 | 见 §8 |

### 19.2 合规要点

- 简历、手机号、身份信息属个人信息：收集需告知目的与范围，提供撤回与删除入口。
- 平台与租户的关系是受托处理：合同需附数据处理条款，明确平台仅在运维与代操作范围内接触数据。
- 日志与导出脱敏；导出必须记录操作者、范围、条数，平台代导出额外记 `imp`。
- 日志留存不少于 6 个月；交易与发票数据按财税法规单独留存，不随租户注销删除。
- 不做数据出境；租户要求物理隔离或独占资源时，明确 L2 不满足，转 L4 单独立项。
- 等保建议按二级准备：边界防护、审计、备份、应急预案；上线前做一次越权与弱口令扫描。
- 营销活动（红包 / 分销佣金）需明示活动规则与有效期；现金红包与佣金涉税，发放主体与个税口径由租户自行承担，平台只提供记录与统计。
- 活动名单与佣金明细属交易类数据，按财税要求单独留存，不随租户注销删除；导出同样记录操作者与条数。
- 资金链路：平台不代收，订单与退款只记交易事实；对账与资金清算由租户自己的商户号完成，平台只提供订单号与流水。
- 发票：平台只受理申请与流转状态，实际开票主体是租户；发票文件与税号信息按财税要求单独留存，不随租户注销删除。
- 支付回调密钥（`RECRUIT_PAY_SECRET`）与微信密钥（`RECRUIT_SECRET_KEY`）必须走密钥管理，禁止写入代码、仓库与日志；轮换时保留旧版本解密能力。

## 20. 决策记录

### 20.1 已决策

| 编号 | 决策 | 结论 | 理由 |
| --- | --- | --- | --- |
| ADR-001 | 续费到期 | 15 天只读宽限，之后 `frozen`：仅超管可看账单，业务全 403，数据保留 | 比直接停用减少客诉，比无限宽限可控 |
| ADR-002 | 租户注销 | 90 天软删 + 归档，可恢复；到期物理删除，交易/发票数据按法规留存 | 平衡误操作恢复与存储成本 |
| ADR-003 | 支付模式 | 方案 A：租户直收，平台只接入与对账 | 独立 appid 下代收不可行，资质成本最低 |
| ADR-004 | 微信开放平台 | 各租户自持，平台不共用 | 避免平台主体承担 N 个租户的合规与封禁风险 |
| ADR-005 | 隔离档位 | L2：单库 + `tenant_id` + 业务完全独立 | 成本与独立性平衡，L3/L4 运维不可承受 |
| ADR-006 | 数据库 | 新建 `recruit_saas`，一次性全量 + binlog 增量，24h 回滚 | 不与 PHP 共用，避免 DDL 与故障互相牵连 |
| ADR-007 | 平台代操作 | 默认允许，票据化 + 审计双写 + 租户侧标记 | 客服效率优先，靠事后透明而非事前审批 |
| ADR-008 | 职位删除 | 软删：`job.deleted_at` 置位，列表/详情按 `deleted_at IS NULL` 过滤；保留 90 天后由 `hack/purge` 物理清理 | 误删可恢复；与投递记录解耦，清理只删无投递的职位 |
| ADR-009 | 行政区划 | 内置 `region` 表（全局，GB/T 2260 六级码截断到省/市/区县三级），种子来自 `modood/Administrative-divisions-of-China` | 不依赖第三方 API，离线可用；编码与旧库 `city_code` 一致 |
| ADR-010 | 权限粒度 | 租户后台按 `admin_user.role_id → admin_role.permission_json` 校验，未知角色 fail closed；平台引导账号（`role_id=0`）放行并告警；租户开通必须写角色权限（§17.1） | 先把权限收口到角色，平台账号等角色配置入口上线后再收紧 |
| ADR-011 | 运营活动口径 | 直播以 `live_status` 表达进度、`status` 只表启停，`ended/cancelled` 为终态；红包一人一次由 `(tenant_id, red_packet_id, user_id)` 唯一键兜底；分销只读展示，结算与入账留资金域 | 进度与启停语义分离，避免「停用但显示直播中」；唯一键防并发重复领取；分销先出数据不碰钱，降低资金风险 |
| ADR-012 | 套餐定价与配额 | 套餐模板由平台维护，价格与配额调整只影响后续新购；已开通订阅按 `duration_days` / `amount_cent` 快照留存 | 避免调价追溯改历史账单 |
| ADR-013 | 发票合并 | 一张申请可合并多笔已支付未开票订单，`invoice_order` 唯一键防重复；开票主体为租户 | 减少小额发票数量，同时避免重复开票 |
| ADR-014 | 支付回调 | 先按 mock 渠道实现，验签、金额校验与幂等按生产标准落地；接真实商户号只替换渠道适配器 | 不阻塞联调，接入成本可控 |
| ADR-015 | 微信回调 | GET 验签回 `echostr`、POST 回 `success`，只做验签与即时确认，业务异步处理留给消息中心 | 微信要求 5 秒内响应，先保证可用与安全 |

### 20.2 仍需客户确认（维护在 `docs/customer-confirmations.md`）

- 套餐档位与各资源配额的具体数值（决定 `tenant_quota` 初始数据）。
- 存量数据全部归属默认租户 `id=1` 是否可接受，是否需要按企业拆分出多个租户。
- SLA 与故障赔付口径；是否承诺单租户恢复时间（L2 下只能整库恢复）。
- 是否允许租户绑定自有支付商户号之外的收款方式（如线下对公）。

## 21. 文档索引

| 文档 | 作用 | 谁维护 |
| --- | --- | --- |
| `多租户SaaS招聘系统开发规划-GoFrame版-20261120.md` | 总体方案、里程碑、成本、决策记录 | 架构 |
| `docs/api/API-DESIGN.md` | URL、方法、错误码、分页、幂等、上传、回调等通用规范 | 后端 + 前端 |
| `docs/api/openapi/*.yaml` | **契约唯一事实源**：276 个端点 / 214 条路径 / 23 个文件 | 后端 |
| `docs/api/RESOURCE-MAP.md` | 旧控制器 → 新资源映射 | 后端 |
| `docs/api/PAGE-MAP.md` | 页面 → 端点 → 字段来源，含前端适配工作量 | 前端 |
| `docs/inventory/routes.csv` | 旧平台 346 条路由清单（仅作能力参考） | 后端 |
| `docs/inventory/capabilities.csv` | 24 条能力种子，驱动排期与验收 | 产品 |
| `docs/db/schema.md` | 62 张表字段与索引（由生成器产出，勿手改） | 后端 |
| `docs/db/ddl/*.sql` | 可直接执行的 MySQL 8 DDL | 后端 |
| `docs/db/legacy-mapping.md` | 旧库 → 新库表级/列级映射、码值转换、迁移要点 | 后端 |
| `docs/db/seed/*.sql` | 种子数据（行政区划 3351 行），`hack/migrate --seed` 加载 | 后端 |
| `docs/domain/state-machines.md` | 各域状态机、迁移动作、权限、定时任务 | 后端 + 产品 |
| `docs/domain/permissions.csv` | 179 条权限码（admin 123 / company 35 / platform 21） | 产品 + 后端 |
| `docs/exec/AUDIT-M3.md` | M0~M3 交付审计：覆盖矩阵、缺口分级、修复记录 | 架构 |
| `docs/exec/EXEC-PLAN-M3.md` | M3 执行计划：通知域 / 会话域 / 事件接线（25 端点 / 12.5 人天） | 架构 |
| `docs/exec/TASKS-M3.csv` | M3 任务清单（机器可读） | 架构 |
| `docs/exec/ACCEPTANCE-M3.md` | M3 验收报告（25/25 端点、25 例测试、已知限制 5 条） | 架构 |
| `docs/exec/EXEC-PLAN-M4.md` | M4 执行计划：3 项 P0 缺陷 + C 端底座 + 企业域（27 端点 / 23 人天） | 架构 |
| `docs/exec/TASKS-M4.csv` | M4 任务清单（机器可读，含 T1~T3 已完成项） | 架构 |
| `docs/exec/ACCEPTANCE-M4.md` | M4 缺陷收口验收：行政区划 / 职位软删 / 权限细粒度 + 部署注意 | 架构 |
| `docs/exec/EXEC-PLAN-M5.md` | M5 执行计划：广告位 / 反馈 / 投诉 / 系统配置（24 端点 / 13 人天） | 架构 |
| `docs/exec/TASKS-M5.csv` | M5 任务清单（机器可读，T1~T5 全部完成） | 架构 |
| `docs/exec/ACCEPTANCE-M5.md` | M5 验收报告（24/24 端点、193 例测试、权限映射与已知限制） | 架构 |
| `docs/exec/EXEC-PLAN-M6.md` | M6 执行计划：审核 / 资讯 / 招聘会 / 协议 / 管理员 / 运营活动（62 端点 / 20 人天） | 架构 |
| `docs/exec/TASKS-M6.csv` | M6 任务清单（机器可读，T1~T7 全部完成） | 架构 |
| `docs/exec/ACCEPTANCE-M6.md` | M6 验收报告（62/62 端点、229 例测试、已知限制 6 条） | 架构 |
| `docs/exec/EXEC-PLAN-M7.md` | M7 执行计划：交易与发票 / 平台治理（47 端点 / 18 人天） | 架构 |
| `docs/exec/TASKS-M7.csv` | M7 任务清单（机器可读，T1~T3 全部完成） | 架构 |
| `docs/exec/ACCEPTANCE-M7.md` | M7 验收报告（47/47 端点、250 例测试、已知限制 8 条） | 架构 |
| `docs/exec/ACCEPTANCE-M9.md` | M9 生产加固验收（会话吊销 / 租户状态机 / 指标 / 迁移台账，274 例测试） | 架构 |
| `docs/exec/ACCEPTANCE-M10.md` | M10 租户生命周期自动化验收（到期推进 / 归档 / 审计 / 指标，275 例测试） | 架构 |
| `docs/exec/ACCEPTANCE-M11.md` | M11 认证/会话共享状态验收（memory/redis 缓存、原子计数、refresh 世代、读失败 503，284 例测试） | 架构 |
| `docs/exec/ACCEPTANCE-M12.md` | M12 生产可运维性收尾（原子租约、支付回调指标，285 例测试） | 架构 |
| `docs/exec/ACCEPTANCE-M13.md` | M13 套餐配额强制校验（职位发布 / 刷新 / 简历查看 / 子账号席位 / 置顶赠送抵扣 / 存储额度，302 例测试） | 架构 |
| `docs/exec/EXEC-PLAN.md` | 开发执行计划（T1 骨架 / T2 认证 / T3 职位 / T4 验收） | 架构 |
| `docs/exec/EXEC-PLAN-M2.md` | M2 执行计划：文件上传 / 简历 / 投递 / 面试（39 端点 / 15 人天） | 架构 |
| `docs/exec/TASKS-M2.csv` | M2 任务清单（机器可读，驱动派活与进度核对） | 架构 |
| `docs/exec/ACCEPTANCE-M2.md` | M2 验收报告（2026-11-21 已完成：39/39 端点、83 例测试、已知限制 22 条） | 架构 |
| `docs/exec/ACCEPTANCE.md` | M0+M1 验收报告与已知限制 | 架构 |
| `docs/customer-confirmations.md` | 9 项开工前必须落定的客户确认 | 商务 + 架构 |
| `sdk/README.md` | TS / Go SDK 与 Mock 服务用法 | 前端 + 后端 |
| `tools/` | 契约校验、SDK 生成、DDL 生成与自检、Mock | 后端 |

### 21.1 回归命令

```powershell
$env:PYTHONIOENCODING="utf-8"
python tools/openapi/validate.py
python tools/openapi/check_examples.py
python tools/openapi/check_capabilities.py
python tools/db/gen_schema.py
python tools/db/check_ddl.py
python tools/domain/check_permissions.py
python tools/exec/check_routes.py
cd server; gofmt -l .; go build ./...; go vet ./...; go test ./...; cd ..
cd sdk/go; go build ./...; go vet ./...; go test ./...
node sdk/ts/node_modules/typescript/bin/tsc -p sdk/ts/tsconfig.examples.json
```

### 21.2 开发准入条件（Go/No-Go）

| 条件 | 状态 |
| --- | --- |
| 契约冻结：276 个端点可校验、示例即测试通过 | 已满足 |
| SDK 可生成并可编译（TS + Go） | 已满足 |
| 表结构可执行、列名与契约对齐、自检通过 | 已满足 |
| 状态机与权限码落到文档 | 已满足 |
| 前端页面与端点对齐 | 已满足 |
| M0 骨架 + M1 认证/职位已落地并验收（44 测试全绿） | 已满足 |
| 客户确认 9 项 | **未满足**（C-01~C-09，其中 C-01/C-02 阻塞迁移与下单） |
| 旧库字典码值核对 | **未满足**（C-05，需客户跑 5 条 SQL） |
