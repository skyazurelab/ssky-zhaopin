# M16 验收：平台账号 TOTP 二次验证

日期：2026-11-22

## 1. 目标

`auth.yaml` 一直把 `totp_code` 描述为“平台账号强制二次验证”，但实现只校验了 6 位格式，
平台超管账号实际仍是单因素登录。M16 补齐真实的 RFC 6238 TOTP 校验、防重放与运维绑定流程，
不新增契约端点。

## 2. 变更

| # | 项目 | 结果 |
| --- | --- | --- |
| M16-1 | TOTP 内核 | 新增 `server/internal/totp`：HMAC-SHA1 / 6 位 / 30 秒，Base32 无填充密钥，允许前后 1 个时间步的时钟偏差，常量时间比较并返回命中的时间步 |
| M16-2 | 数据结构 | 新增 `docs/db/ddl/007_m16.sql`：`admin_user` 增加 `totp_secret`、`totp_enabled`、`totp_last_step`；平台账号仍为 `tenant_id = 0` |
| M16-3 | 登录校验 | 密码通过后执行二次验证：已绑定但缺码返回 401 + `data.totp_required=true`；错码计入登录失败次数；密钥损坏或读库失败失败关闭，不放行为单因素登录 |
| M16-4 | 防重放 | `totp_last_step` 以 `WHERE totp_last_step < ?` 条件更新，同一时间步重复提交返回 401，并发登录只有一个请求能消费该步 |
| M16-5 | 强制绑定开关 | `auth.requirePlatformTotp`（环境变量 `RECRUIT_AUTH_REQUIRE_PLATFORM_TOTP` 优先）默认为 false；开启后未绑定账号返回 401 + `data.totp_enrollment_required=true` |
| M16-6 | 运维命令 | 新增 `hack/admin-totp`：`--status` 查看、`--generate` 生成密钥并启用、`--disable` 停用并清空密钥，`--generate` 输出一次 `otpauth://` 链接 |
| M16-7 | 契约 | `auth.yaml` 补充 `totp_code` 的必填条件、401 数据结构与绑定命令说明 |

## 3. 上线顺序

1. 执行迁移：`go run ./hack/migrate`（新增 007，只加列，不影响存量登录）。
2. 为每个平台账号绑定验证器：

   ```powershell
   cd server
   go run ./hack/admin-totp --username ops --generate
   ```

   把输出的 `secret` 或 `otpauth://` 链接录入验证器；密钥只显示一次，重新绑定会废止旧密钥。
3. 确认全部平台账号可正常登录后，再打开强制开关：

   ```yaml
   auth:
     requirePlatformTotp: true
   ```

   或临时用 `RECRUIT_AUTH_REQUIRE_PLATFORM_TOTP=true`。未绑定账号会被拒绝登录，避免只留密码入口。
4. 账号丢失验证器时由运维重新执行 `--generate`；停用账号权限前可执行 `--disable`。

## 4. 测试

- `internal/totp`：RFC 6238 附录 B 的 6 个 SHA1 向量、时钟偏差、格式错误、密钥生成与 otpauth URI。
- `modules/auth`：
  - 已绑定账号缺码 → 401 + `totp_required`；
  - 错码 → 401 并计入失败次数；
  - 正确码 → 200，签发平台 token；
  - 同一时间步重放 → 401；
  - 下一时间步 → 200；
  - 未绑定账号默认仍可登录；
  - 强制开关打开后未绑定账号 → 401 + `totp_enrollment_required`。

## 5. 安全说明与遗留

1. `totp_secret` 目前以 Base32 明文存库，依赖数据库账号权限与备份加密；后续可加 KMS/配置密钥的 AES-GCM 封装。
2. 未实现恢复码；验证器丢失依赖运维重新绑定，重绑会使旧密钥立即失效。
3. 平台账号仍存放在 `admin_user(tenant_id=0)`，沿用既有约定，不新增 `platform_admin` 表。
4. 登录失败次数与密码错误共用 5 次 / 锁定 10 分钟策略，TOTP 错码同样受保护。
