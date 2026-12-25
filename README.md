# 多租户 SaaS 招聘系统

Go + GoFrame 的单库多租户招聘后端。当前覆盖 M1–M13：认证、职位、企业、简历投递、面试、IM/通知、支付订单、平台后台、租户生命周期与套餐配额。契约共 283 个端点，OpenAPI 是唯一事实源。

## 目录

| 目录 | 说明 |
| --- | --- |
| `server/` | Go 后端（`cmd` 启动、`internal` 业务、`api` 请求/响应类型、`hack` 运维命令） |
| `docs/` | OpenAPI 契约、DDL、状态机、执行计划与验收报告 |
| `sdk/` | Go / TypeScript SDK 与 Python Mock |
| `tools/` | 契约、DDL、权限、路由、SDK 校验与生成脚本 |
| `poc/` | 早期技术验证，不参与根构建 |
| `deploy/` | 容器与部署配置 |

## 环境要求

- Go 1.25
- Python 3.10+（契约与 DDL 校验）
- Node 18+（TS SDK 类型检查）
- Docker Desktop（容器化运行与 MySQL 测试）

## 快速开始（Docker）

```powershell
Copy-Item .env.example .env
# 修改 .env 中的 RECRUIT_JWT_SECRET
docker compose up -d --build
Invoke-RestMethod http://127.0.0.1:8000/healthz
Invoke-RestMethod http://127.0.0.1:8000/readyz
```

- `migrate` 容器会执行 `docs/db/ddl/*.sql` 与 `docs/db/seed/*.sql`，重复启动会按台账跳过。
- MySQL 暴露在 `127.0.0.1:13306`，Redis 暴露在 `127.0.0.1:16379`。
- 应用日志与上传文件使用命名卷 `recruit_logs`、`recruit_uploads`。

## 本地开发

只启动依赖，后端在宿主机运行：

```powershell
Copy-Item .env.example .env
docker compose up -d mysql redis
.\scripts\dev.ps1 -Seed -Dsn "mysql:recruit:recruit_dev_pw@tcp(127.0.0.1:13306)/recruit?charset=utf8mb4&parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27"
```

`dev.ps1` 会读取 `.env`，先执行迁移与种子，再 `go run ./cmd`。已有数据库时加 `-SkipMigrate`。

## 回归

```powershell
.\scripts\check.ps1
```

等价于：gofmt、`go build`、`go vet`、全量测试、OpenAPI/DDL/权限/路由校验、Go/TS SDK 构建。快速跳过测试可加 `-SkipTest`。

Unix 或未来 CI 可使用 `make check`、`make test`、`make contract`、`make sdk`。

### MySQL 双驱动

默认测试使用 sqlite。验证 MySQL 8：

```powershell
docker compose up -d mysql redis
$env:RECRUIT_TEST_DRIVER = "mysql"
$env:RECRUIT_TEST_DSN = "mysql:root:root_dev_pw@tcp(127.0.0.1:13306)/recruit_test?charset=utf8mb4&parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27"
.\scripts\check.ps1
```

测试按包创建/删除独立库 `recruit_t_<hash>`（库名须以 `_test` 结尾），执行真实 DDL，运行前清空数据；不会触碰 `recruit` 业务库。示例使用 compose 的 root 账号（需要建库/删库权限），CI 使用已全局授权的 `recruit` 账号。`RECRUIT_TEST_DSN` 支持 `mysql:` / `pgsql:` / `opengauss:` / `dm:` 前缀，格式见 `docs/db/deploy-timezone.md`。

## 环境变量

| 变量 | 用途 | 默认 |
| --- | --- | --- |
| `GF_GCFG_FILE` | GoFrame 配置文件路径 | `manifest/config/config.yaml` |
| `RECRUIT_JWT_SECRET` | JWT 签名密钥，优先级高于配置文件 | 空（必须配置） |
| `UPLOAD_ROOT` | 本地上传根目录 | `data/uploads` |
| `RECRUIT_TEST_DRIVER` | 测试驱动 `sqlite` / `mysql` / `pgsql` / `opengauss` / `dm` | `sqlite` |
| `RECRUIT_TEST_DSN` | 测试连接串（对应驱动前缀；库名须以 `_test` 结尾） | 空 |
| `RECRUIT_DEV_DSN` | `dev.ps1` 默认迁移连接串 | 空 |
| `RECRUIT_AUTH_REQUIRE_PLATFORM_TOTP` | 平台账号强制绑定 TOTP，优先级高于配置 | 空（按配置，默认 false） |
| `RECRUIT_WECHAT_MODE` | 微信小程序登录 `mock` / `live`，优先级高于配置 | 空（按配置，默认 mock） |
| `RECRUIT_SECRET_KEY` | `secretbox` 加密第三方密钥（含租户 appsecret） | 开发默认值（生产必须配置） |
| `RECRUIT_SMS_PROVIDER` | 短信下发方式：`log`（默认）/ `gateway` | `log`（生产必须改 `gateway`） |
| `RECRUIT_SMS_GATEWAY_URL` | 短信网关地址，`POST` JSON | 空 |
| `RECRUIT_SMS_GATEWAY_TOKEN` | 网关鉴权 Bearer Token | 空（网关不鉴权可留空） |
| `RECRUIT_SMS_TEMPLATE` | 网关侧模板码 | 空（`gateway` 模式必填） |
| `RECRUIT_SMS_TEXT` | 正文模板，`{code}` 为验证码占位 | 空（只传模板码与校验码） |

## 安全与运行注意

- `auth.devSmsCode=true` 仅限本地/联调，生产必须关闭。
- 短信默认只写日志（`RECRUIT_SMS_PROVIDER=log`），不会真正下发；生产必须配置网关四项后再启动，缺配置时发送接口直接报错而不是静默成功。
- 平台账号二次验证默认不强制；先用 `go run ./hack/admin-totp --username <账号> --generate` 绑定验证器，再开启 `auth.requirePlatformTotp`。
- 微信小程序登录默认走 Mock；生产需 `auth.wechatMode=live`，并在 `tenant_wechat` 写入 `active` 的小程序凭据与 `RECRUIT_SECRET_KEY`。
- `metrics.enabled` 默认关闭；容器配置已开启，生产需限制抓取来源。
- `lifecycle.enabled` 默认关闭，确认数据库时区后按需开启。
- MySQL / PostgreSQL / OpenGauss / 达梦的生产连接串与会话时区必须固定 UTC，配置示例与运维校验见 `docs/db/deploy-timezone.md`。
- JWT 密钥、数据库口令不得写入仓库；生产使用配置中心或密钥管理。

## 文档

- 总体方案：`多租户SaaS招聘系统开发规划-GoFrame版-20261120.md`
- 契约与页面映射：`docs/api/`
- 表结构：`docs/db/schema.md`、`docs/db/ddl/`
- 状态机与权限码：`docs/domain/`
- 执行与验收：`docs/exec/`
- 客户待确认项：`docs/customer-confirmations.md`
