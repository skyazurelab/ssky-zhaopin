# M0/M1 验收报告（T1 骨架 + T2 认证域 + T3 职位域）

> 验收人：架构侧（独立复核，未依赖执行方自述）
> 日期：2026-11-20
> 代码位置：`server/`（module `recruit/server`，GoFrame v2.10.5，Go 1.25.12）
> 执行方：deepseek harness（Claude Code · `auto/deepseek-v4.1-flash`），按 `docs/exec/EXEC-PLAN.md` 分三轮执行

## 1. 结论

G1 / G2 / G3 三道闸门全部通过：骨架可启动、两个业务域与契约端点一致、`go build` / `go vet` / `go test` 全绿。

**M0 + M1（认证、职位）具备进入下一域（简历、投递）的开发条件**；但真实 MySQL 迁移与支付/短信/微信上线仍等客户确认 C-01 / C-02 / C-05。

## 2. 交付物规模

| 项 | 数量 |
| --- | --- |
| Go 源文件 | 55 个 / 11,142 行 |
| 其中测试文件 | 8 个 / 2,634 行 |
| 测试用例 | 44 个，全部通过 |
| 已注册路由 | 44 条（契约内 42 + company-auth 2） |
| 契约覆盖 | `auth.yaml` 23/23，`job-posts.yaml` 19/19 |

目录（按规划 §2 落地）：

```
server/
├── api/v1/{auth,jobposts}          # 接口 DTO
├── cmd/main.go                     # 中间件装配 + 模块空导入
├── hack/{migrate,gen-permissions,routecheck}
├── internal/
│   ├── authn/  tenant/  trace/  response/  consts/
│   ├── bootstrap/                  # 模块路由自注册
│   ├── middleware/                 # recovery/trace/cors/response/tenant/auth/permission/audit
│   ├── repository/{tenant,platform,auth,jobpost}   # 唯一 g.DB() 出口
│   ├── model/  modules/{auth,jobpost}/
└── manifest/config/config.yaml
```

## 3. 端点核对

```bash
python tools/exec/check_routes.py
```

```
契约端点 42 条，实现端点 44 条（比对范围：['auth', 'job-posts']）
契约外 2 条：
  GET    /company/v1/company-auth
  PUT    /company/v1/company-auth
```

- 缺失 **0** 条。
- 多出的 2 条是 `companies.yaml` 里的企业认证端点，认证域顺带实现了，不算越界，后续 companies 域直接复用。

## 4. 测试清单（44 个）

- 骨架：迁移脚本排序与语句切分、模块注册重名 panic、信封与 `trace_id`、租户优先级、停用租户拒绝、token 与租户不一致 401、权限 scope 校验。
- 数据隔离：`Model` 自动 `tenant_id`、插入覆盖业务层传入的 `tenant_id`、无租户上下文写拒绝 / 读为空。
- 认证：密码登录、短信登录、失败锁定、跨租户同手机号隔离、refresh 轮换、登出吊销、微信登录、三类后台登录、改密吊销、企业认证生命周期、资料更新与清空、改密保留当前会话。
- 职位：匿名列表与详情、跨租户隔离、状态机非法迁移 409、批量审核部分失败、refresh 幂等、软删除与复制、路由注册完整性。

## 5. 冒烟结果

| 请求 | 结果 |
| --- | --- |
| `GET /healthz` | `200`，`{"code":0,...,"trace_id":"01M7WH0A9TCQ8KX0NRA9GJB51E"}`，响应头带 `X-Trace-Id` |
| `GET /readyz` | `503`（本机无 MySQL，`Ping` 失败），错误链路完整打印中间件栈，符合预期 |

中间件实际顺序：`Recovery → TraceID → CORS → Response → Tenant → Auth → Permission → Audit`。

## 6. 与计划的偏差（已接受）

| 偏差 | 说明 |
| --- | --- |
| `internal/{authn,response,trace}` 独立成包 | 比计划里“全塞 middleware”更清晰，middleware 只做装配，未破坏约定 |
| `cmd/main.go` 的模块空导入由架构侧收尾 | T2/T3 并行，避免同一文件冲突；已在 G3 前补齐并验证 |
| company-auth 提前实现 | 属 `companies.yaml`，与职位域同批完成，不额外计工作量 |
| T2/T3 各被 60 分钟执行上限中断一次 | T3 在中断前已产出完成报告；T2 剩余 2 个资料端点，第二轮补齐 |

## 7. 已知限制（进 M2 前必读）

1. **MySQL 未接**：`hack/migrate` 只做顺序与语法自检（`--dry-run`），真实库迁移等 C-02 归属确认。
2. **状态存内存**：验证码、refresh、幂等键、jti 吊销全走 `gcache`，多实例部署必须替换为 Redis（ADR 待补）。
3. **网关为 Mock**：短信、微信 `code→openid` 是接口 + Mock，生产实现待接入租户自有配置。
4. **impersonate 未实现**：`authn.Claims` 已留 `act_by` / `imp` / `readonly` 字段，票据与双写审计属 T5。
5. **权限只到 scope 级**：`admin_role.permission_json` 的细粒度授权未接，当前按权限码所属端校验。
6. **审计只写日志**：`audit` 中间件输出结构化日志，尚未落审计表与平台侧双写。

## 8. 回归命令

```powershell
$env:PYTHONIOENCODING="utf-8"
cd server
gofmt -l .
go build ./...
go vet ./...
go test ./...
cd ..
python tools/exec/check_routes.py
python tools/openapi/validate.py
```
