# 文档索引

| 目录 / 文件 | 内容 |
| --- | --- |
| `../多租户SaaS招聘系统开发规划-GoFrame版-20261120.md` | 总体方案、里程碑、成本、决策记录、文档索引（§21） |
| `api/` | OpenAPI 契约（唯一事实源）、设计规范、页面映射 |
| `domain/` | 状态机与权限码 |
| `db/` | 表结构、可执行 DDL、旧库映射；多库部署时区配置见 `db/deploy-timezone.md` |
| `inventory/` | 旧平台路由与能力清单 |
| `exec/` | 执行计划与验收报告：M1 `EXEC-PLAN.md` / `ACCEPTANCE.md`；M2~M17 各自的 `EXEC-PLAN-M*.md` / `TASKS-M*.csv` / `ACCEPTANCE-M*.md`；三端联合验证 `VERIFY-JOINT-*.md`；后台前端规划 `PLAN-ADMIN-WEB.md` |
| `customer-confirmations.md` | 开工前需客户确认的 9 项 |

## 常用回归

一键回归：`.\scripts\check.ps1`（Windows）或 `make check`（Unix）。

```powershell
$env:PYTHONIOENCODING="utf-8"
python tools/openapi/validate.py
python tools/openapi/check_examples.py
python tools/openapi/check_capabilities.py
python tools/db/gen_schema.py
python tools/db/gen_schema_from_ddl.py --check
python tools/db/check_ddl.py
python tools/domain/check_permissions.py
python tools/exec/check_routes.py
cd server; gofmt -l .; go build ./...; go vet ./...; go test ./...; cd ..
cd sdk/go; go build ./...; go vet ./...; go test ./...
node sdk/ts/node_modules/typescript/bin/tsc -p sdk/ts/tsconfig.examples.json
```
