# M7 验收报告（2026-11-22）

M7 目标：补齐交易域与平台域，共 **47 个端点**，把「企业下单买套餐 / 平台开通与治理租户」两条链路闭合，使系统具备可售卖、可运营的最小商业闭环。

## 1. 交付范围

| 任务 | 契约 | 端点 | 模块包 | 测试用例 | 状态 |
| --- | --- | ---: | --- | ---: | --- |
| M7-T1 | `orders.yaml` | 18 | `internal/modules/order` | 8 | 完成 |
| M7-T2 | `platform.yaml` | 29 | `internal/modules/platform` | 8 | 完成 |
| M7-T3 | 验收 | — | `docs/exec`、`tools/exec` | — | 完成 |
| **合计** | | **47** | | **16** |

本轮新增 16 例，全仓 **250 个测试函数**、30 个包全绿（M6 结束时 229 例）。

## 2. 闸门结果（G7）

| 校验 | 结果 |
| --- | --- |
| `gofmt -l ./internal ./api ./cmd ./hack` | 无输出 |
| `go build ./...` | 通过 |
| `go vet ./internal/...` | 通过 |
| `go test ./... -count=1` | 30 个包全绿，250 个测试函数通过 |
| `python tools/exec/check_routes.py` | 契约 268 / 实现 270 / **缺失 0**；契约外仅 `files` 域 2 条历史项 |
| `python tools/openapi/validate.py` | **24 个契约、268 端点**，引用 / operationId / 路径参数全部有效 |
| `python tools/openapi/check_examples.py` | 0 问题（示例即测试） |
| `python tools/db/check_ddl.py` | **70 表 / 960 列 / 313 键** |
| `python tools/domain/check_permissions.py` | **179 条**权限码（admin 123 / company 35 / platform 21），菜单 50 条 |

`check_routes.py` 默认比对域扩到 22 个：新增 `platform`。

## 3. 关键实现决策

### 3.1 交易与发票（T1）

- `payment_order` 只记支付事实；权益发放落在 `company_package_order` / `job_top_order`，回调只改订单与权益表，不反写套餐模板。
- 下单幂等由 `(tenant_id, idempotency_key)` 唯一键兜底，重复提交返回既有订单（`200`），不返回 409。
- 预支付参数缓存 `pay_payload` + `pay_payload_expires_at`：有效期内重复 `/pay` 复用同一份参数，避免渠道重复下单。
- 支付回调 `POST /payments/callback/{channel}` 用 HMAC-SHA256 验签（`RECRUIT_PAY_SECRET`），校验订单号与金额；`notify_at` / `biz_synced_at` 保证重复回调不重复发权益。
- 套餐订单支付成功后写 `tenant_subscription` 并重置 `tenant_quota` 上限，与平台手工开通共用同一套「订阅 + 配额」语义。
- 发票改为「一次申请合并多笔订单」：`invoice_request` 主表 + `invoice_order` 明细，`(tenant_id, payment_order_id)` 唯一，已开票订单不可重复申请。
- 退款按订单累计已退金额校验，超额 `422`；退款是管理员动作，逐笔写平台审计。
- 后台订单/发票列表与详情独立于企业端，企业端只能看到本租户、本账号可见的订单。

### 3.2 平台治理（T2）

- 平台端不解析租户：除微信回调外全部走 `repository/platform` 的 `ModelWithoutScope`，避免平台接口被 Host 绑定。
- 租户开通单事务写六类数据：`tenant`、`admin_role`（`permission_json=["*"]`）、`admin_user`（初始密码仅一次性返回）、`tenant_subscription`、5 条 `tenant_quota`、默认子域名 `{code}.{baseDomain}`（直接 `verified`）。
- 域名分 `subdomain` / `custom`：子域名自动通过；自定义域名返回 TXT 记录 `_recruit-verify.{host} = recruit-verify={token}`，校验失败写 `last_error` 并返回 422。`platform.domainVerifyMock` 仅供测试跳过 DNS。
- 配额 `limit=0` 表示不限，DTO 返回 `limit/remaining=null`；`mode=add` 遇到 0 仍保持 0，避免「不限」被追加成有限值。
- 订阅状态映射：库内 `trial/active/grace → active`，`expired/frozen → expired`，`cancelled → cancelled`；手工开通在无 `start_at` 时自动续接上一个有效订阅的 `end_at`。
- 微信 `app_secret` 只存 AES-256-GCM 密文（`internal/secretbox`），读接口只回掩码；`appid` 全局唯一；`unionid_ready` 仅在公众号与小程序都校验通过时为 `true`。
- 代登录票据 `imp_` + 32 位 hex，5 分钟过期；列表查询时惰性把超期 `issued` 置为 `expired`；`login_url` 指向目标租户主域名，`target=company` 时走企业端入口。
- 平台审计 append-only（`platform_audit_log`），`detail_json` 存 `{before, after, reason}`，不落密码、密钥与完整手机号。
- 微信回调直接读 `URL.Query()`：GET 验签成功回 `echostr`，POST 回 `success`，均为 `text/plain`；不再让框架解析 XML 请求体。

## 4. 数据库增量

- `docs/db/ddl/005_m7.sql`（交易域）：`payment_order` 增 `title/company_user_id/expires_at/idempotency_key/pay_payload/pay_payload_expires_at/refund_amount_cent/refunded_at` 与两个索引；`payment_refund` 增退款幂等键；`invoice_request` 去掉「一订单一申请」唯一键、增 `email_sent_at` 与申请幂等键；新表 `invoice_order`。
- `docs/db/ddl/006_m7.sql`（平台域）：`tenant.remark/disabled_reason`；`tenant_domain.last_error/last_checked_at`；`tenant_subscription.source/duration_days/amount_cent/remark`；`tenant_wechat.verified_at/last_error`；`platform_impersonation_log.target/status/expires_at`；新表 `platform_audit_log`（4 个索引）。

DDL 统计：**70 表 / 960 列 / 313 键**（M6 为 68 / 941 / 305）。

## 5. 已知限制

1. **权限版本吊销**：M8 已收口。access token 增加 `pver` 权限指纹（角色集合 + 权限集合），登录/刷新/代登录时写入，全局 `middleware.Auth` 每请求比对（仅处理带指纹的 admin/platform token）；角色权限变更后旧 token 立即 401。未用计数器，避免漏写递增导致失效不彻底；升级前未带 `pver` 的存量 token 放行到自然过期。
2. **资金余额未回填**：`balance_cent` 恒为 `null`，退款只记流水，不做账户余额。
3. **区划字典**：M8 已收口到 `internal/repository/region`，统一直接读全局库（不加租户条件），`catalog`/`company`/`jobpost` 改为薄委托；`ByCodes` 不过滤 `status`，历史数据仍可解析已停用区划。
4. **`files` 两条历史路由**：M8 已收编进 `files.yaml` 并标记 `x-internal: true`（`local` 驱动专用），契约外路由归零；生产切 OSS 后随之下线。
5. **`impersonate` 兑换端点**：M8 已补齐 `/admin/v1/auth/impersonate`、`/company/v1/auth/impersonate`，支持查询参数或请求体传票据，一次性消费、按租户隔离、只读会话（写操作 403），并同时写平台与租户审计。2026-12-05 起改为下发可轮换的只读 refresh token（刷新不延长总时长，撤销或超期即 401），只有票据过期才需平台重新签发，见 `docs/exec/VERIFY-JOINT-2026-12-04.md` §10。
6. **微信消息只验签**：`POST /webhooks/wechat/message` 当前只验签并回 `success`，消息业务的异步处理留待消息中心。
7. **支付渠道**：M8 已抽出 `internal/payment` 适配层（Provider / Registry，Mock 默认，WeChat / Alipay 适配器 fail closed），新增 `hack/reconcile` 对账任务；真实商户号与证书仍未配置，默认模式下 `/pay` 返回 Mock 预支付参数。启用真实渠道需设置 `RECRUIT_PAY_PROVIDER` 及各渠道环境变量。
8. **平台账号未走角色配置**：平台账号权限沿用 `admin_user.role_id → admin_role.permission_json`，引导账号 `role_id=0` 放行并告警，正式环境需收口。
9. **`docs/db/schema.md` 未重生成**：该文件由 `tools/db/gen_schema.py` 从旧库结构产出，M7 增量以 `docs/db/ddl/005_m7.sql`、`006_m7.sql` 为准；重跑生成器后再同步为 70 表。

## 6. 回归命令

```powershell
cd D:\code\ssky-zhaopin\server
gofmt -w .\internal .\api .\cmd .\hack; gofmt -l .
go build ./...
go vet ./internal/...
go test ./... -count=1 -timeout 900s
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\domain\check_permissions.py
```

## 7. 下一步（M8）

- 迁移与灰度：旧库全量迁移脚本、双跑校验、切流演练；`hack/migrate` 与 `hack/purge` 已在位，缺真实快照。
- ~~票据兑换端点~~、~~支付渠道与对账~~、~~权限版本吊销~~、~~区划字典~~、~~`files` 路由对齐~~ 均已在 M8 完成，详见 §5。
- 仍待外部输入：发票文件生成与下载（依赖电子发票服务商）、旧库快照与切流演练。
