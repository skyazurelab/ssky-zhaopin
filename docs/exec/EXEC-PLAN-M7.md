# 开发执行计划（M7 交易与平台治理）

> 制定：架构侧　|　执行：主会话串行实现，边写边验
> 工作区：`D:\code\ssky-zhaopin`，代码落地 `server/`
> 版本：v1.0 / 2026-11-22
> 上游：`docs/exec/ACCEPTANCE-M6.md`（M6 已完成，229 例测试全绿）

## 0. 执行方式

| 项 | 约定 |
| --- | --- |
| 本轮目标 | 清空 `check_routes --all` 的最后两个缺口：`orders`、`platform` |
| 排序 | T1 交易与发票 → T2 平台治理 → T3 验收 |
| 交付判据 | 每个任务 `gofmt` 无输出、`go build ./...`、`go vet ./internal/...` 通过、本域测试全绿 |
| 全局判据 | `check_routes` 缺失 0、`validate.py`/`check_examples.py`/`check_ddl.py`/`check_permissions.py` 全 0 |
| 不做 | 不派子 Agent，不再问“要不要继续”，按序干完；不接真实支付渠道 |

## 1. 范围

| 契约 | 端点 | 任务 | 说明 |
| --- | ---: | --- | --- |
| `orders.yaml` | 18 | T1 | 企业端套餐/置顶下单与支付、发票、后台订单与退款 |
| `platform.yaml` | 29 | T2 | 租户开通、域名、套餐、配额、订阅、微信配置、代登录、审计、微信回调 |
| **合计** | **47** | | 完成后全仓契约域全部落地 |

## 2. 技术约定（M7 增量）

- **支付事实与权益分离**：`payment_order` 只存交易；权益记录在 `company_package_order` / `job_top_order`，回调按 `biz_type` 分发。
- **幂等**：下单、开票、退款均落 `idempotency_key`，唯一键 `(tenant_id, idempotency_key)`；重复提交返回既有记录。
- **金额**：一律整数分，字段名 `*_cent`；比较与累计都用 `int64`，不出现浮点。
- **平台表访问**：平台表不加 `tenant_id` 作用域，统一经 `repository/platform` 的 `ModelWithoutScope`；平台模块不依赖 Host 解析。
- **密钥**：微信 `app_secret` 落密文（AES-256-GCM，`RECRUIT_SECRET_KEY` 派生），读接口只回掩码，审计不记录明文。
- **回调**：支付回调 HMAC 验签 + 金额/订单号校验；微信回调 SHA1 验签，查询参数直接读 `URL.Query()`，避免框架解析 XML。
- **审计**：平台写操作逐条落 `platform_audit_log`，`detail_json` 存 `{before, after, reason}`。

## 3. 任务分解

### M7-T1 交易与发票（18 端点）

写集：`server/api/v1/orders/**`、`server/internal/modules/order/**`、`server/internal/repository/order/**`、`server/internal/model/order.go`、`docs/db/ddl/005_m7.sql`。

- 企业端：套餐列表、当前订阅、订单列表/详情、下单、支付参数、取消、主动同步支付、发票申请与查询。
- 后台：订单列表/详情、退款、发票列表、开票、驳回。
- 支付回调：`POST /payments/callback/{channel}`，HMAC-SHA256 验签，重复回调幂等。
- 下单校验套餐上下架、置顶职位归属与状态；支付成功写订阅并按套餐重置配额。
- 发票申请合并多笔订单，`invoice_order` 唯一键防重复开票；开票/驳回只允许 `pending`。

验收：18 端点接通；8 例测试覆盖幂等下单、回调验签与重复回调、取消、退款超额 422、发票合并与重复申请 409。

### M7-T2 平台治理（29 端点）

写集：`server/api/v1/platform/**`、`server/internal/modules/platform/**`、`server/internal/repository/platform/**`、`server/internal/model/platform.go`、`server/internal/secretbox/**`、`docs/db/ddl/006_m7.sql`。

- 租户：列表（关键字/状态/套餐）、开通（单事务六类数据）、详情、改资料、停用、启用；归档租户不可停用。
- 域名：列表、绑定、校验、设主域名、解绑；主域名不可直接删。
- 套餐模板：列表（含在用租户数）、新建、详情、修改、下架。
- 配额：五类资源读取，`override` / `add` 两种调整，`0=不限`。
- 订阅：列表、手工开通/续费（自动续接）、取消。
- 微信：读写配置（密钥只写不读）、校验（双渠道都通过才 `unionid_ready`）。
- 代登录：签发票据、列表（惰性过期）、吊销。
- 审计：按动作/对象/操作人/时间过滤分页。
- 回调：`GET/POST /webhooks/wechat/message` 验签。

验收：29 端点接通；8 例测试覆盖开通一次性密码、域名校验与主域名保护、套餐唯一、配额 0=不限、订阅续接与取消、微信掩码与跨租户 appid 409、票据签发/吊销/过期、审计与回调验签。

### M7-T3 验收

- `check_routes.py` 默认域扩到 22 个，新增 `platform`。
- 五脚本 + 全量测试跑一遍，结果写 `docs/exec/ACCEPTANCE-M7.md`。
- 主规划 §12 登记 M7，§19 补资金合规，§20.1 补 ADR，§21 登记文档。

## 4. 数据库增量

- `docs/db/ddl/005_m7.sql`：`payment_order` 8 列 + 2 索引；`payment_refund` 幂等键；`invoice_request` 合并开票改造 + `email_sent_at` + 幂等键；新表 `invoice_order`。
- `docs/db/ddl/006_m7.sql`：`tenant`、`tenant_domain`、`tenant_subscription`、`tenant_wechat`、`platform_impersonation_log` 增量列；新表 `platform_audit_log`。

## 5. 权限码增量

本轮不新增权限码，全部复用 `docs/domain/permissions.csv` 已有的 `order_*`、`invoice_*`、`platform_*`（platform 21 条、admin 123 条不变）。

## 6. 执行记录

| 时间 | 任务 | 结果 |
| --- | --- | --- |
| 起始 | 计划落地 | `EXEC-PLAN-M7.md` + `TASKS-M7.csv` |
| 2026-11-22 | T1 交易与发票 | 18 端点接通，`order` 8 例通过；下单幂等、回调验签幂等、发票合并、退款超额校验 |
| 2026-11-22 | T2 平台治理 | 29 端点接通，`platform` 8 例通过；开通事务、域名校验、配额 0=不限、订阅续接、密钥掩码、票据与审计 |
| 2026-11-22 | T3 验收 | 契约 268 / 实现 270 / 缺失 0；五脚本 0 问题；30 包 250 例全绿；DDL 70 / 960 / 313 |