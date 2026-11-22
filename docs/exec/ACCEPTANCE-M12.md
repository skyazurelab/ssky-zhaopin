# M12 生产可运维性收尾验收（2026-11-22）

M12 不新增业务域与契约端点，只收口 M9~M11 遗留的两项生产风险：
短信冷却的原子性，以及支付回调成功率不可观测。

## 1. 交付清单

| # | 项目 | 结果 |
| --- | --- | --- |
| M12-1 | 原子租约 | 新增 `cachex.Acquire`：Redis 用单条 `SET key 1 NX PX ttl`，内存用 `SetIfNotExist`；短信发送冷却改用该入口，不再出现 `SETNX + PEXPIRE` 两步间崩溃留下无 TTL key 的情况 |
| M12-2 | 支付回调指标 | 新增 `payment_notify_total{tenant,channel,result}`；渠道归并为 `wechat` / `alipay` / `unknown`，结果分为 `success` / `failed` / `invalid` / `ignored`，用于计算支付回调成功率 |
| M12-3 | 回归与文档 | 全量测试 **285** 例 / **43** 个测试文件；M11 遗留的短信冷却问题标记为已收口 |

## 2. 关键设计

- **一条命令完成占位**：Redis 的 `SET NX PX` 同时完成“不存在才写入”和“设置过期时间”，不存在 `SETNX` 成功、`PEXPIRE` 失败后永久占用的窗口。
- **内存后端语义一致**：`SetIfNotExist` 与 Redis 分支都返回“是否抢到租约”，调用方不再感知后端差异。
- **低基数指标**：支付回调只记录租户、渠道、结果三个标签；渠道按前缀归并，不把任意路径参数写进 Prometheus，避免恶意请求制造高基数。
- **全路径计数**：验签失败、报文解析失败、订单不存在、金额不匹配、订单已取消/过期、结算失败、成功都会落一次指标；`success / (success + failed + invalid)` 可作为回调成功率，`ignored` 单独观察重复或迟到回调。
- **不改变支付状态机**：指标只观察，不参与结算、幂等或权益发放；原 `settle`、`RecordNotify` 路径保持不变。

## 3. 闸门结果

| 校验 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` / `go vet ./internal/... ./hack/... ./cmd/...` | 通过 |
| `go test ./... -count=1 -timeout 1200s` | 全绿，**285** 个测试函数 / **43** 个测试文件 |
| `python tools/exec/check_routes.py` | 契约 **272** / 实现 **272** / 缺失 0 / 契约外 0 |
| `python tools/openapi/validate.py` | 24 契约、272 端点，全有效 |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 70 表 / 960 列 / 313 键 |
| `python tools/domain/check_permissions.py` | 179 条，菜单 50 |
| `python tools/openapi/check_capabilities.py` | 0 problem（212 条路径 / 24 项能力） |
| `sdk/go` build/vet、`sdk/ts` tsc | 通过 |

新增测试：`internal/cachex` 的 `TestAcquireIsAtomicAcrossWrappers`，用 miniredis 验证两个实例共享 Redis 时只有一个能抢到租约，TTL 到期后可再次获取；`internal/metrics` 增加支付回调计数的渲染断言。

`GET /metrics` 新增示例：

```text
# HELP payment_notify_total Payment provider callbacks by result.
# TYPE payment_notify_total counter
payment_notify_total{tenant="acme",channel="wechat",result="success"} 42
payment_notify_total{tenant="acme",channel="wechat",result="failed"} 3
```

## 4. 已知遗留

1. **队列积压未覆盖**：当前没有独立消息队列，`payment_notify_total` 之外暂无队列深度指标；接入队列后需补 `queue_depth{queue}`。
2. **配额使用率未覆盖**：`tenant_quota.used_value` 目前主要靠套餐订单快照展示，尚未形成可定期采集的 gauge；配额强制校验已在 M13 收口，使用率 gauge 仍待补。
3. **`impersonate` 活跃会话未覆盖**：票据表可查，但尚未暴露为 Prometheus gauge。
4. **真实短信/支付渠道**：短信发送仍为日志 Mock，微信/支付宝适配器需配置商户号与证书后联调；指标只观察现有回调路径。
5. **到期提醒与归档物理删除**：M10 的 `grace/frozen` 提醒、归档 90 天后物理删除仍未实现。
6. **`docs/db/schema.md` 仍是旧库结果**：需用生成器刷新；当前以 `docs/db/ddl/*.sql` 为准。

## 5. 回归命令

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