# 短信网关接入验收（2026-12-14）

> 背景：`VERIFY-JOINT-2026-12-04.md` §6 遗留「短信与支付仍为开发态替身」。支付侧已有 `internal/payment` 的 wechat/alipay 适配器（缺商户配置即 `ErrNotConfigured`），短信侧此前只有日志 Mock，**非开发环境也会静默成功**，属于上线阻塞项。

## 1. 改动

| 层 | 内容 |
| --- | --- |
| 新增包 | `server/internal/sms`：`Sender` 接口（`Send` / `Readiness` / `Mode`），两个实现 `Log`（开发）与 `Gateway`（HTTP） |
| 网关约定 | `POST {RECRUIT_SMS_GATEWAY_URL}`，JSON `{mobile, template, scene, code, text}`，带 `Authorization: Bearer <token>`（有配置才带）；2xx 视为送达，其余状态码把响应体带进错误；请求超时 5s |
| 选择方式 | `RECRUIT_SMS_PROVIDER=gateway` 走网关；其余（含未设置）走日志。网关缺 `URL` 或 `TEMPLATE` 时 `Send` 返回 `ErrNotConfigured`，**不会静默成功** |
| 接入点 | `auth/sms.go` 的 `smsSender(ctx)` 每次按环境变量取实现；`SetSmsSender` 保留为测试注入 |
| 失败处理 | 下发失败时清掉刚写入的验证码与 60 秒冷却位，避免「没收到码却被锁一分钟」 |
| 兼容 | `auth.SmsSender` 改为 `sms.Sender` 的别名，旧测试注入方式（`SetSmsSender`）不变 |

## 2. 配置（生产必填）

| 变量 | 说明 |
| --- | --- |
| `RECRUIT_SMS_PROVIDER=gateway` | 开启真实下发 |
| `RECRUIT_SMS_GATEWAY_URL` | 网关地址 |
| `RECRUIT_SMS_TEMPLATE` | 服务商模板码 |
| `RECRUIT_SMS_GATEWAY_TOKEN` | 鉴权 token（网关不鉴权可留空） |
| `RECRUIT_SMS_TEXT` | 正文模板，`{code}` 为验证码占位 |

同时 `auth.devSmsCode` 必须为 `false`（否则固定码 `123456` 可直接通过）。

## 3. 验证

| 项 | 命令 | 结果 |
| --- | --- | --- |
| 格式 | `gofmt -l ./api ./internal ./cmd ./hack` | 无输出 |
| 构建 / 静态检查 | `go build ./...`、`go vet ./internal/sms/ ./internal/modules/auth/` | 通过 |
| 新增单测 | `go test ./internal/sms/ -count=1` | 7 例通过：日志实现、缺配置、成功下发、429 带状态码、默认走日志、gateway 缺配置、脱敏、默认缓存 |
| 认证回归 | `go test ./internal/modules/auth/ -count=1` | 通过（验证码发送/校验/限流用例未受影响） |
| 全量 | `go test ./...` | 通过 |

## 4. 上线注意

- 未配置 `RECRUIT_SMS_PROVIDER=gateway` 时行为与之前一致（只写日志），本地开发无需改动。
- 生产启动前先确认三件事：`auth.devSmsCode=false`、`RECRUIT_SMS_PROVIDER=gateway`、网关地址可连通；否则登录验证码接口会返回 500（这是有意为之，避免“看起来发了其实没发”）。
- 短信签名与模板报备仍待客户确认（`docs/customer-confirmations.md` C-08）；当前实现只约定“模板码 + 正文”，不绑定具体服务商协议。

## 5. 未纳入

- 服务商 SDK 直连（阿里云/腾讯云签名计算）：当前用通用 HTTP 网关，需要直连时按同 `Sender` 接口再加一个实现即可。
- 发送失败重试与短信配额扣减：验证码场景失败即返回错误由用户重试；配额见后续任务。
