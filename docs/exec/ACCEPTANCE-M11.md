# M11 认证/会话共享状态验收（2026-11-22）

M11 只收口 M9/M10 遗留的“认证状态在进程内”问题：不新增业务域、不新增契约端点，
让同一套代码在单实例默认内存、多实例切换 Redis 两种形态下行为一致。

## 1. 交付清单

| # | 项目 | 结果 |
| --- | --- | --- |
| M11-1 | 缓存抽象 | 新增 `internal/cachex`：`Shared` 按 `cache.driver` 选择 `memory` / `redis`；未知驱动启动期 panic；`Memory()` 供测试隔离 |
| M11-2 | 启动接线 | 新增 `cmd/runtime.go`：启动期构造共享缓存，`session.SetDefaultStore` 与 `auth.SetCache` 指向同一实例，早于 `bootstrap.Build` |
| M11-3 | 多实例原子计数 | `cachex.Increment`：Redis 用 `INCRBY + PEXPIRE`，内存用包级互斥锁；验证码失败计数、登录失败计数、登录态版本、refresh 世代全部改走该入口；版本/世代写失败使改密流程失败关闭 |
| M11-4 | refresh 世代 | refresh 载荷新增 `rver`；改密只递增世代，`Rotate` 比对后拒绝旧 token，移除 Redis 下代价极高的全 key `KEYS` 扫描 |
| M11-5 | 安全清空 | `cachex.Clear` 对 Redis 返回 `ErrUnsafeClear`，禁止误发 `FLUSHDB`；测试/单实例内存仍可清空 |
| M11-6 | 读失败失败关闭 | 吊销/版本/refresh 世代读取失败不再按“未吊销 / 版本 0”放行：统一标记 `session.ErrStateUnavailable`，全局会话中间件与 auth 登录、刷新、登出、模拟登录返回 **503**；`/readyz` 同时 PING 缓存 |

## 2. 关键设计

- **默认不改变单实例行为**：`cache.driver` 默认 `memory`，现有 284 例测试与本地开发不依赖外部 Redis 服务；生产多实例显式改 `redis`。
- **一个共享实例，两个消费者**：全局 `middleware.Session` 与 auth 模块必须看到同一份吊销/版本；启动期一次性替换，运行期无分支、无锁竞争。
- **原子计数**：进程内互斥锁只能保证单实例；Redis 下用 `INCRBY`，多实例同时登录失败不会少计。TTL 每次递增刷新，语义与原有失败窗口一致。
- **refresh 世代替代扫描**：`auth:rver:{scope}:{subject}` 是短小的整数 key；改密递增后，旧 refresh 在轮换时因 `rver` 不匹配被拒绝，旧 key 留到自然过期，避免 `KEYS auth:refresh:*`。
- **清空边界**：`gcache` 的 Redis 适配器 `Clear()` 是 `FLUSHDB`，可能清掉同库其他系统；M11 明确拒绝，不提供“运维一键清 Redis”的危险能力。
- **失败可见**：登录失败计数写失败只告警不阻断登录；版本/世代写失败返回 error，改密/重置在写库前失败关闭，避免“密码已改但旧 token 仍可用”。
- **读失败即不可用**：`Store.RevokeAccess / IsRevoked / Version / RefreshVersion` 全部返回 error，并统一包装为 `session.ErrStateUnavailable`；中间件读不到吊销或版本时返回 503 而不是 401，避免把缓存故障误判成“用户已登出”。刷新流程只有 `ErrInvalidRefreshToken` 返回 401，其余缓存错误返回 503；登出先吊销 refresh、再吊销 access，任一步失败都返回 503。签发阶段的缓存写入失败同样映射 503，非缓存内部错误仍为 500，两者都不会签发 token。

## 3. 配置

`manifest/config/config.yaml` 新增：

```yaml
cache:
  # 认证/会话共享状态驱动：memory（单实例默认）| redis（多实例，使用 redis.default）。
  # Redis 下保存验证码、登录失败计数、refresh token、jti 吊销与登录态版本。
  driver: "memory"
```

生产多实例：

```yaml
cache:
  driver: "redis"

redis:
  default:
    address: "10.0.0.10:6379"
    db: 0
    pass: "{{SECRET_redis_password}}"
```

启动日志会打印 `auth state cache driver=redis`，用于确认接线生效。多实例部署还必须让 `/readyz` 通过：它会 PING 共享缓存，缓存不可用返回 503，避免流量进入读不到登录态的实例。

## 4. 闸门结果

| 校验 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` / `go vet ./internal/... ./hack/... ./cmd/...` | 通过 |
| `go test ./... -count=1 -timeout 1200s` | 全绿，**284** 个测试函数 / **43** 个测试文件 |
| `python tools/exec/check_routes.py` | 契约 **272** / 实现 **272** / 缺失 0 / 契约外 0 |
| `python tools/openapi/validate.py` | 24 契约、272 端点，全有效 |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 70 表 / 960 列 / 313 键 |
| `python tools/domain/check_permissions.py` | 179 条，菜单 50 |
| `python tools/openapi/check_capabilities.py` | 0 problem（212 条路径 / 24 项能力） |
| `sdk/go` build/vet、`sdk/ts` tsc | 通过 |

**Redis 后端测试**（`miniredis`，真实 `gredis` 适配器）：

- 两个 `gcache` 包装共享同一 Redis：计数器 1→2，jti 吊销、登录态版本、refresh 世代均即时可见。
- `cachex.Clear` 对 Redis 返回 `ErrUnsafeClear`。
- `cachex.Ping` 正常返回 nil；`miniredis.SetError` 注入故障后返回错误。
- `session.Store` 在 Redis 故障时 `IsRevoked / Version / RefreshVersion` 返回 error，而非 `false / 0`。
- 集成测试 `TestSessionGuardFailsClosedWhenStateUnavailable`：缓存正常时受保护接口 200，注入故障后同一 token 返回 503。

**跨进程冒烟**（miniredis 固定 6379，配置 `cache.driver=redis`，两次独立进程）：

```text
driver=redis counter=1 version=1
driver=redis counter=2 version=2
```

**服务进程冒烟**：

- `cache.driver=memory`：启动日志 `auth state cache driver=memory`，`GET /healthz` 200，`GET /readyz` 200（`cache_driver=memory`）。
- `cache.driver=redis`：启动日志 `auth state cache driver=redis`，HTTP 正常监听；Redis 故障时 `/readyz` 返回 503。
- 冒烟中发现并修复 `Shared` 在持锁状态下调用 `NewRedis` 导致的自锁死锁；现构造在锁外完成，再原子发布。

## 5. 故障语义

| 场景 | 状态码 | 响应 message |
| --- | --- | --- |
| access token 的 jti 已吊销 | 401 | 原有未授权语义 |
| token 版本与账号当前版本不一致 | 401 | 原有未授权语义 |
| 吊销状态或版本读取失败 | 503 | `auth state unavailable` |
| refresh token 无效/过期/世代不匹配 | 401 | `invalid refresh token` |
| refresh 状态读取失败（非 token 无效） | 503 | `auth state unavailable` |
| 登出时吊销 refresh 或 access 失败 | 503 | `logout failed` |
| 登录/模拟登录时版本读取失败 | 503 | `auth state unavailable` |
| 签发/刷新阶段缓存写入失败 | 503 | `auth state unavailable` |

`/readyz` 正常与故障响应示例：

```json
{"code":0,"msg":"OK","data":{"status":"ready","db":"up","cache":"up","cache_driver":"redis"},"trace_id":"..."}
```

```json
{"code":50001,"msg":"not ready","data":{"db":"up","cache":"down","cache_driver":"redis"},"trace_id":"..."}
```

> 实际 HTTP 状态为 503；`code` 沿用项目内部错误码常量 `consts.CodeInternal`（50001）。

## 6. 已知遗留

1. **refresh 旧 key 未物理删除**：改密后旧 refresh 靠世代校验失效，key 保留到 30 天 TTL；这是用少量存储换取无 `KEYS` 扫描的取舍。
2. **短信冷却 TTL 非原子**：M12 已收口。`cachex.Acquire` 在 Redis 下改用单条 `SET key 1 NX PX ttl`，不再存在 `SETNX` 成功、`PEXPIRE` 失败后永久占用的窗口。
3. **进程内调度仍在**：`gcron` 多实例重复触发，M10 的条件更新保证幂等；可改外部调度器。
4. **归档后物理删除未实现**：仍需 `hack/purge` 或独立归档任务。
5. **提醒与指标缺口**：到期/冻结提醒未接通知；队列积压、支付成功率、配额使用率未纳入指标。
6. **`docs/db/schema.md` 仍是旧库结果**：需在后续里程碑用生成器刷新。

## 7. 回归命令

```powershell
cd D:\code\ssky-zhaopin\server
gofmt -w .\internal .\cmd .\hack; gofmt -l .
go build ./...
go vet ./internal/... ./hack/... ./cmd/...
go test ./... -count=1 -timeout 1200s
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\domain\check_permissions.py
python tools\openapi\check_capabilities.py
cd sdk\go; go build ./...; go vet ./...
cd ..\..; node sdk\ts\node_modules\typescript\bin\tsc -p sdk\ts\tsconfig.examples.json
```