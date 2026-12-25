# M15 验收：全量双驱动测试（sqlite / MySQL）

日期：2026-11-22

## 1. 目标

M14 之前所有测试只跑 sqlite，MySQL 8 的 DDL、时间列、唯一键与条件更新行为没有被回归覆盖。
M15 把测试数据层抽成统一入口，默认仍用 sqlite 保证本地速度，设置 `RECRUIT_TEST_DRIVER=mysql`
后同一套用例直接跑真实 MySQL DDL。

## 2. 变更

| # | 项目 | 结果 |
| --- | --- | --- |
| M15-1 | 测试数据层 | 新增 `server/internal/testkit/dbtest`：`Open` 默认建 sqlite 临时库；MySQL 模式按测试包创建独立 schema，执行 `docs/db/ddl/*.sql` 全量 DDL，并在每个用例前清空有数据的表 |
| M15-2 | 测试 DDL 隔离 | `ApplySchema` 在 MySQL 模式直接跳过，用例自带的 sqlite 子集不再污染真实库；`TimeValue` 统一 sqlite 字符串与 MySQL `DATETIME` 的写入差异 |
| M15-3 | 用例迁移 | 36 个测试文件与 `testkit.SeedAdminPermission` 统一改走 `dbtest`，去掉各自打开 sqlite 的重复代码 |
| M15-4 | 夹具对齐 | 修正 `admin_user.password_hash` 列名；后台工作台统计表名由 `application` 收敛为 `job_apply`；补齐 `company.admin_remark`、`company_auth.company_type/registered_capital_cent/established_on` |
| M15-5 | 校验工具 | `tools/db/check_ddl.py` 支持只有 `ALTER TABLE` 的增量文件，并检查增量列是否与已有列重复；`schema.md` 由 DDL 重新生成 |

## 3. 运行方式

```powershell
# 默认 sqlite
cd server
go test ./... -count=1 -timeout 1800s

# 真实 MySQL 8（compose 已暴露 13306）
docker compose up -d mysql redis
$env:RECRUIT_TEST_DRIVER = "mysql"
$env:RECRUIT_TEST_DSN = "mysql:root:root_dev_pw@tcp(127.0.0.1:13306)/recruit_test?charset=utf8mb4&parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27"
go test ./... -count=1 -timeout 3600s
```

测试库按包名哈希命名为 `recruit_t_<hash>`，只操作该 schema，不触碰 `recruit` 业务库。

## 4. 结果

- sqlite：全仓 **313** 个 `Test*` 函数、**48** 个测试文件全绿（含 M16 新增用例）。
- `gofmt -l .` 无输出；`go build ./...`、`go vet ./...` 通过。
- OpenAPI / DDL / 权限 / 路由校验通过；`schema.md` 为 68 表、980 列、312 键。
- MySQL 双驱动未在本机执行（需要 Docker 中的 MySQL 8），命令与 CI 口径见上。

## 5. 已知遗留

1. 003 等基线 DDL 修改后，已执行过旧文件的数据库会出现 checksum 漂移；已有库按
   `docs/exec/ACCEPTANCE-M13.md §7` 的约定审查后用 `hack/migrate --baseline` 重新登记台账。
2. sqlite 不支持行锁，依赖 `FOR UPDATE` 的并发用例在 sqlite 下由进程内互斥保证；MySQL 模式才验证真实行锁。
