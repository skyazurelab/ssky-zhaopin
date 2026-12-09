# M17 验收：微信小程序登录真实网关

日期：2026-11-23

## 1. 目标

`wechat-login` 此前只有 Mock 网关，生产环境无法把 `wx.login` / `getPhoneNumber` 的 code
换成 openid 与手机号。M17 实现真实微信网关，并保持默认 mock，避免本地与测试依赖外网。

## 2. 变更

| # | 项目 | 结果 |
| --- | --- | --- |
| M17-1 | 网关实现 | 新增 `server/internal/wechat`：`jscode2session`、`cgi-bin/token`、`getuserphonenumber` 三个接口，8 秒超时、响应体上限 64KB |
| M17-2 | 凭据来源 | `auth.wechatMode=live` 时按当前租户读取 `tenant_wechat`（`channel=mini`、`status=active`），用 `secretbox` 解密 `appsecret_enc` 后传入网关 |
| M17-3 | access_token 缓存 | 按 appid 缓存到共享 gcache，TTL = `expires_in - 5min`；token 失效（40001/40014/42001）时清缓存并重试一次 |
| M17-4 | 错误归类 | 40029/40163 → 422 `微信登录凭证无效`；40013/40125/41004 → 503 `微信登录未配置`；网络/5xx/结构异常 → 503 `微信登录暂不可用` |
| M17-5 | 模式开关 | `auth.wechatMode` 默认 `mock`，环境变量 `RECRUIT_WECHAT_MODE=live` 优先；测试可通过 `SetWechatGateway` 注入 |
| M17-6 | 契约 | `wechat-login` 增加 503 响应；`components.yaml` 新增 `ServiceUnavailable` |

## 3. 租户配置要求

平台后台写入 `tenant_wechat`：

- `channel = mini`
- `appid` 与小程序一致
- `appsecret_enc` 由平台后台用 `secretbox` 加密写入，`key_version = 1`
- `status = active`

生产环境必须配置 `RECRUIT_SECRET_KEY`，否则 `secretbox` 使用开发默认密钥，重启或换实例后无法解密。

## 4. 测试

- `internal/wechat`：
  - code 换 openid，校验 appid/appsecret/js_code/grant_type；
  - 40029/40163/40013/40125/45011/-1 错误归类；
  - HTTP 500、非法 JSON、空 openid；
  - 手机号换取与 access_token 缓存（连续两次只取一次 token）；
  - token 失效后刷新重试一次；
  - 手机号 code 无效返回 `ErrInvalidCode`。
- `modules/auth`：
  - live 模式使用租户 appid/appsecret（解密后传给网关），登录成功；
  - 租户无 `tenant_wechat` 配置 → 503；
  - 配置为 `pending` → 503；
  - 默认 mock 模式的既有登录/绑定用例保持通过。

## 5. 已知边界

1. 不保存 `session_key`，本期登录只需 openid/手机号；后续解密加密数据时再扩展。
2. 未接入 `unionid` 跨公众号/小程序合并，按租户 appid 隔离即可。
3. access_token 由各实例独立获取并使用共享缓存；多实例同时首次获取属可接受频率。
4. 模板消息、客服消息、公众号网页授权不在本期范围（见 `docs/customer-confirmations.md` C-08）。
