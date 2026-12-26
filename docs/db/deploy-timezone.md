# 多库部署与运维：时间约定与会话时区（UTC）

适用数据库：MySQL 8、PostgreSQL 16/18、OpenGauss 6.0、达梦 DM8。配套决策见
`docs/exec/PLAN-MULTI-DB.md` §12.1、§13.1；上线自检工具见 §2.1。

## 1. 时间约定

- 业务库的 `datetime` / `timestamp`（无时区）列统一存放 **UTC 墙钟时间**。
- 应用写入时显式使用 UTC（`time.Now().UTC()` 或模块内 `NowString()` 等 UTC 辅助函数）；
  API 输出按 RFC3339（`+08:00`）返回。
- 数据库会话时区必须为 UTC：否则列的 `CURRENT_TIMESTAMP` 默认值、驱动对
  `time.Time` 参数的编解码、`DATE()` / `DATEADD()` 等日期函数都会产生 8 小时偏移。
- 业务上的「今日 / 最近 N 天」按 CST（UTC+8）自然日计算，代码会先把 CST 零点
  换算为 UTC 存储值（`internal/biztime`），SQL 分桶使用
  `dialect.DateOfOffset(col, 8)`。会话时区不是 UTC 时，这些边界也会偏移。

## 2. 应用连接配置

生产配置可通过配置文件 `database.default.link` 或配置中心注入。各驱动的推荐写法：

| 驱动 | `database.default.link` 示例 | 会话参数 | 说明 |
| --- | --- | --- | --- |
| MySQL | `mysql:user:password@tcp(db-host:3306)/recruit?charset=utf8mb4&parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27` | `loc=UTC` + `time_zone=+00:00` | 不要写 `timezone=UTC`：go-sql-driver 会把未知参数当作系统变量执行 `SET timezone`，MySQL 无此变量会报错 |
| PostgreSQL | `pgsql:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=require timezone=UTC` | `timezone=UTC` | 支持 libpq 关键字式，`dbcfg.NormalizeLink` 会转换为 gdb link；也可写 `pgsql:recruit:***@tcp(db-host:5432)/recruit?sslmode=require&timezone=UTC` |
| 达梦 DM8 | `dm:RECRUIT:***@tcp(dm-host:5236)/RECRUIT?charset=utf8&timezone=UTC` | `timezone=UTC` | GoFrame dm 驱动将 `timezone=UTC` 转换为会话 timeZone 偏移 0 |
| OpenGauss 6.0 | `opengauss:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=disable timezone=UTC` | `timezone=UTC` | 前缀必须为 `opengauss:`（选择 OpenGauss 方言与 DDL）；复用 pgsql 驱动连接，初始化脚本创建普通用户并禁用初始用户 `omm` 远程连接 |

仓库内已更新的配置：

- `server/manifest/config/config.yaml`、`deploy/config.docker.yaml` 的 MySQL link 已带
  `loc=UTC&time_zone=%27%2B00%3A00%27`；生产覆盖 link 时请保留这两个参数。
- 程序内通过 `gdb.ConfigNode` 建连时（`internal/testkit/dbtest`、`hack/migrate`）已为
  非 sqlite 连接设置 `Timezone = "UTC"`；直接使用 `hack/migrate --dsn` 时仍建议在 DSN
  中显式保留 `timezone=UTC`，便于排查与复用。
- 本机开发/测试示例（`README.md`、`.env.example`、`docs/exec/ACCEPTANCE-M15.md`）的 MySQL
  DSN 已统一补 `parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27`；测试连接串统一使用
  `RECRUIT_TEST_DSN`（支持 `mysql:` / `pgsql:` / `opengauss:` / `dm:` 前缀，库名须以 `_test` 结尾）。
- 运维命令 `hack/migrate`、`hack/dbcheck`、`hack/purge`、`hack/lifecycle`、`hack/admin-totp`、
  `hack/backfill-dict`、`hack/reconcile` 的 `--dsn` 均支持 `mysql:` / `pgsql:` / `opengauss:` /
  `dm:` / `sqlite:` 前缀；除 sqlite 外自动固定 UTC 会话时区，libpq 关键字式连接串会先归一化为 gdb link。

### 2.1 上线前自检工具 `hack/dbcheck`（只读）

`server/hack/dbcheck` 使用与生产应用**同款的 DSN** 连接目标库，只执行 `SELECT`，不修改
数据或配置，也不额外注入 `Timezone`，用于暴露真实配置问题：

```bash
cd server
go run ./hack/dbcheck --dsn "mysql:recruit:***@tcp(db-host:3306)/recruit?charset=utf8mb4&parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27"
go run ./hack/dbcheck --dsn "pgsql:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=require timezone=UTC"
go run ./hack/dbcheck --dsn "opengauss:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=require timezone=UTC"
go run ./hack/dbcheck --dsn "dm:RECRUIT:***@tcp(dm-host:5236)/RECRUIT?charset=utf8&timezone=UTC"
```

检查项（输出 `[PASS]/[WARN]/[FAIL]/[INFO]`，含 `FAIL` 时退出码为 1，`WARN` 不影响退出码）：

| 检查项 | 含义 | 常见整改 |
| --- | --- | --- |
| `session_timezone` | 当前连接的会话时区：MySQL `@@session.time_zone=+00:00`；PG/OpenGauss `SHOW timezone` 为 UTC/UCT/Etc/UTC；DM `SESSIONTIMEZONE=+00:00` | 在 DSN 中补齐时区参数（见 §2） |
| `default_timezone` | 库/角色级或实例默认时区：MySQL `@@global.time_zone` / `@@system_time_zone`；PG/OpenGauss `pg_db_role_setting`；DM `DBTIMEZONE`（仅提示，不判定） | PG/OpenGauss 执行 `ALTER DATABASE ... SET timezone TO 'UTC'; ALTER ROLE ... SET timezone TO 'UTC';`；MySQL `my.cnf` 设置 `default-time-zone='+00:00'` |
| `db_clock_utc` | 数据库 `CURRENT_TIMESTAMP` 与当前 UTC 的偏差（默认容差 `--clock-tolerance=2m`） | 整 8 小时偏差通常是会话/实例时区不是 UTC；秒级偏差检查时钟同步 |
| `privileges` | 当前账号与 schema 的建表权限；OpenGauss 额外检查非 `omm` 账号与 `public` schema 属主；DM 检查当前 schema | 见 §4、§5 |
| `dm_license` | 仅 DM：`V$LICENSE.EXPIRED_DATE`，30 天内到期 WARN，已过期 FAIL | 更换带更新 license 的镜像或挂载正式 `dm.key` |
| `history_audit` | 仅传 `--audit-history` 时执行：扫描 `created_at`/`updated_at`/`last_login_at` 是否晚于当前 UTC + 10 分钟（见 §6.1） | 按 §6 抽样核对后决定是否执行数据修正脚本 |

其他参数：`--driver` 显式指定方言（缺省从 DSN 前缀推断）；`--timeout` 检查总超时（默认 60s）。
`--dsn` 留空时仅允许 mysql（使用 manifest 的 `database.default`），避免误连开发库；输出中的
目标连接串会把密码打码为 `***`。

## 3. PostgreSQL 运维配置

应用 DSN 已为每个连接设置 `timezone=UTC`，同时建议把数据库/实例默认时区固定为 UTC，
避免运维直连、后台任务或连接池复用未带参数的会话时出现偏移：

```sql
-- 按库/按角色设置默认时区（对后续新会话生效）
ALTER DATABASE recruit SET timezone TO 'UTC';
ALTER ROLE recruit SET timezone TO 'UTC';
```

或在 `postgresql.conf` / `ALTER SYSTEM` 中设置：

```conf
timezone = 'UTC'
```

执行 `ALTER SYSTEM` 后需 `SELECT pg_reload_conf();`（或重启实例）。校验：

```sql
SHOW timezone;                                -- 期望 UTC
SELECT now(), current_setting('TimeZone');    -- 会话时区 UTC
```

或用自检工具一次核对会话时区、库/角色默认时区、时钟与 schema 建表权限：

```bash
go run ./hack/dbcheck --dsn "pgsql:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=require timezone=UTC"
```

注意事项：

- 项目使用无时区的 `timestamp` 列，不依赖 `timestamptz` 的会话换算；但驱动、默认值和
  运维脚本中调用 `now()` / `CURRENT_TIMESTAMP` 时仍受会话时区影响，必须保持 UTC。
- 使用 PgBouncer 等连接池时，确认客户端启动参数中的 `timezone=UTC` 能透传，或把数据库/
  角色默认时区设为 UTC；建议上线前用应用同一账号经连接池执行 `SHOW timezone` 复核。
  本地实测 PgBouncer 1.26.2（`pool_mode=transaction`）：经连接池使用带 `timezone=UTC` 的应用 DSN
  执行 `hack/dbcheck`，`session_timezone` 与 `db_clock_utc` 均为 PASS；去掉 `timezone` 参数后，
  新会话按库/角色默认时区（实测设为 `Asia/Shanghai`）产生 +8 小时偏差，未观察到连接复用串时区。
  不同版本或 `track_extra_parameters` / `ignore_startup_parameters` 配置的行为可能不同，仍以
  实际连接池执行 `go run ./hack/dbcheck --dsn "..."` 复核为准。

## 4. OpenGauss 运维配置

- 应用 DSN / `database.default.type` 使用 `opengauss`（`opengauss:` 前缀），不要沿用 `pgsql:`：
  两者 DDL 与方言不同（OpenGauss 不支持 `GENERATED ... AS IDENTITY`、`TRUNCATE ... RESTART IDENTITY`
  与 `DATE(expr)`，自增列使用 `bigserial` 并单独同步序列），`pgsql:` 前缀会选到 PG 方言。
- `hack/migrate --dsn "opengauss:host=..." --seed` 使用 `docs/db/ddl/opengauss`，迁移结束后自动
  同步 `bigserial` 序列。应用 / 迁移账号不要使用初始用户 `omm`（OpenGauss 禁止初始用户远程连接），
  需另建普通用户。
- 新建库的 `public` schema 默认属主是初始用户 `omm`，即使 database owner 已改为普通用户，
  普通账号仍不能在 `public` 建表。初始化时由管理员（`omm` 本地连接）逐条执行：

  ```sql
  -- 以 omm 在本地 gsql 执行；注意 OpenGauss 的 gsql 传入多个 -c 时只执行最后一个 -c，
  -- 必须每次调用只写一条 -c（或用脚本文件），否则授权会被静默跳过。
  -- 在 postgres 库执行：
  ALTER USER recruit SYSADMIN;                 -- 测试夹具 dbtest 按包建库需要
  ALTER USER recruit CREATEDB;                 -- 仅创建测试临时库需要
  ALTER DATABASE recruit OWNER TO recruit;
  -- 连接到业务库 recruit 后执行（gsql -d recruit ...）：
  ALTER SCHEMA public OWNER TO recruit;        -- 或改用自有 schema 并设置 search_path
  ALTER DATABASE recruit SET timezone TO 'UTC';
  ALTER ROLE recruit SET timezone TO 'UTC';
  ```

- 会话时区同样要求 UTC：DSN 带 `timezone=UTC`，并建议设置库/角色默认时区（见上）；OpenGauss
  新建库默认会话时区可能是 `UCT`（与 UTC 等偏移）。用自检工具核对账号、schema 权限与时区：

  ```bash
  go run ./hack/dbcheck --dsn "opengauss:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=require timezone=UTC"
  ```

  若 `privileges` 报无 CREATE 权限并提示 `public schema 默认属主为初始用户 omm`，按上面的
  `ALTER SCHEMA public OWNER TO recruit;` 处理。

## 5. 达梦 DM8 运维配置

- 应用连接串使用 `timezone=UTC`（见上表），GoFrame dm 驱动会按偏移 0 建立会话；
  `hack/migrate` 连接 DM 时同样使用 UTC。
- 生产部署前由 DBA 确认 DM 实例操作系统/容器时区及实例级 NLS、时区默认值与 UTC 约定一致；
  DM 标识符大小写与排序设置见 `docs/exec/PLAN-MULTI-DB.md` §11（DDL 使用带引号小写标识符，
  `CASE_SENSITIVE=1`）。
- 用应用同款 DSN 通过 `disql` 连接后，执行 `SELECT CURRENT_TIMESTAMP, SYSDATE FROM DUAL;`
  并与当前 UTC 时间对比；若与应用写入时间出现固定小时偏移，先检查 DSN 是否带了
  `timezone=UTC` 以及驱动注册（`cmd/main.go` 已引入 `internal/dbcfg/dmdriver`）。
- DM 的 `DBTIMEZONE` 可能固定显示 `+08:00`，以 `timezone=UTC` 下的 `SESSIONTIMEZONE` 与
  `CURRENT_TIMESTAMP` 折合 UTC 为准。自检：

  ```bash
  go run ./hack/dbcheck --dsn "dm:RECRUIT:***@tcp(dm-host:5236)/RECRUIT?charset=utf8&timezone=UTC"
  ```

  `dbcheck` 同时输出 `dm_license`（`V$LICENSE.EXPIRED_DATE` 剩余天数）；CI 使用的
  `flashcatcloud/dm8:20260710` 默认 license 到期日为 2027-07-07（镜像入口脚本会下调内存参数，
  CI 在测试前动态调高 `HJ_BUF_GLOBAL_SIZE` 等，见 `docs/exec/PLAN-MULTI-DB.md` §19），
  临期前需更换镜像或挂载正式 `dm.key`。
- DM schema 需提前创建，DSN 库名段指向该 schema；DDL 变更使用
  `hack/migrate --driver dm --dsn ...`，迁移完成后会自动同步 identity 序列。

## 6. 历史数据与上线注意

- 本次约定只保证升级后的写入与查询统一 UTC；改造前在非 UTC 连接下写入的历史行
  **不会自动迁移**（见 PLAN §12.1 第 4 条）。上线前应抽样检查关键时间列（如
  `last_login_at`、`created_at`）是否与预期 UTC 偏差 8 小时；如需修正，单独评审数据脚本。
- 新增代码写入数据库时间列时必须使用 UTC（`NowString()` / `time.Now().UTC()`）；
  SQL 中使用 `DateOfOffset` / `biztime.DayStartUTC` 处理 CST 日界。
- 定时任务（`lifecycle`、配额、订阅扫描等）的 cron 触发时间仍按服务器本地时区解释；
  业务日期筛选应继续使用 CST 显式换算，不依赖进程或数据库会话时区。

### 6.1 自动初审：`--audit-history`

```bash
go run ./hack/dbcheck --dsn "<同 §2 的应用 DSN>" --audit-history
```

- 只读扫描当前 schema 的基表中 `created_at` / `updated_at` / `last_login_at`，统计晚于
  「当前 UTC + 10 分钟」的行数；命中时输出 `[WARN] history_audit` 与表名/列名/行数（`WARN`
  不改变退出码，需要人工判断）。
- 局限：只能发现「明显超前当前 UTC」的记录（例如最近仍在按 CST 墙钟写入的数据）；改造前
  整体偏移 +8 小时且时间较早的历史行仍落在当前时间之前，**无法靠该检查自动判定**，需结合
  切换时间点做 §6.2 的抽样核对。
- 该检查会逐表扫描，大表请在低峰期执行；命令只执行 `SELECT`，不会修改数据。

### 6.2 人工抽样核对

1. 记录切换时间点 `cutover_utc`（开始以 UTC 会话写入 / 发布新代码的时间，按 UTC 记录）。
2. 选取关键业务表（如登录/订单/投递/消息）与切换前后的若干行，对照应用日志、支付回调时间、
   外部系统记录，确认切换前写入的时间列是否为 CST 墙钟（比真实 UTC 大 8 小时）。
3. 需要列出所有待核对时间列时，可按方言查询元数据：
   - MySQL：`SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = DATABASE() AND data_type IN ('datetime','timestamp') ORDER BY table_name, column_name;`
   - PostgreSQL / OpenGauss：`SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = current_schema() AND data_type LIKE 'timestamp%' ORDER BY table_name, column_name;`
   - 达梦 DM8：`SELECT TABLE_NAME, COLUMN_NAME FROM ALL_TAB_COLUMNS WHERE OWNER = USER AND (DATA_TYPE LIKE 'TIMESTAMP%' OR DATA_TYPE = 'DATETIME') ORDER BY TABLE_NAME, COLUMN_NAME;`

### 6.3 数据修正脚本模板（需人工评审与备份，工具不执行）

仅当 §6.1 / §6.2 确认某些列在 `cutover_utc` 之前按 CST 墙钟写入时，才在**备份后、事务中**按表
执行 `-8 小时` 回退；不要对已按 UTC 写入的数据重复执行。

修正前先只读预览影响范围：用 `SELECT COUNT(*) AS affected FROM <table> WHERE <created_at> < '<cutover_utc>'`
统计将受影响的行数，并抽检边界前后记录（分页语法按方言调整），确认与 §6.2 抽样结论一致。
（标识符引用按方言调整：MySQL 用反引号，PG / OpenGauss / DM 用双引号。）

下面为模板（`<table>`、`<cutover_utc>` 替换为实际表名与 UTC 切换时间，列可按实际增减）：

```sql
-- MySQL：单表事务内回退 8 小时；先核对影响行数与抽样结果
START TRANSACTION;
UPDATE `<table>`
   SET `created_at` = DATE_SUB(`created_at`, INTERVAL 8 HOUR),
       `updated_at` = DATE_SUB(`updated_at`, INTERVAL 8 HOUR)
 WHERE `created_at` < '<cutover_utc>';
-- SELECT ROW_COUNT(); 并抽检切换边界前后的记录，确认后 COMMIT; 否则 ROLLBACK;
```

```sql
-- PostgreSQL / OpenGauss
BEGIN;
UPDATE "<table>"
   SET "created_at" = "created_at" - interval '8 hour',
       "updated_at" = "updated_at" - interval '8 hour'
 WHERE "created_at" < TIMESTAMP '<cutover_utc>';
-- 抽检确认后 COMMIT; 否则 ROLLBACK;
```

```sql
-- 达梦 DM8
UPDATE "<table>"
   SET "created_at" = DATEADD(HOUR, -8, "created_at"),
       "updated_at" = DATEADD(HOUR, -8, "updated_at")
 WHERE "created_at" < TIMESTAMP '<cutover_utc>';
COMMIT;
-- 先在备份/预发演练并抽检，确认后再提交
```

说明：`NULL` 值经 `DATE_SUB` / `- interval` / `DATEADD` 后仍为 `NULL`；`DEFAULT CURRENT_TIMESTAMP`
列无需改结构。修正前确认 `cutover_utc` 边界、目标列清单（避免把业务时间如 `expires_at` 误改）
与影响行数，并由人工复核后执行。

上述模板与 §6.2 元数据 SQL 已在本地四库实测（2026-12-25：MySQL 8.4、PostgreSQL 16、OpenGauss 6.0.0、
达梦 DM8）：5 行样本（切换前 2 行、边界 1 行、切换后 1 行、`NULL` 1 行）均只更新切换前的 2 行，
边界与切换后行不变，`NULL` 保持 `NULL`。

### 6.4 上线检查清单

- [ ] 各驱动的生产 link 均带对应时区参数（MySQL `loc=UTC` + `time_zone=+00:00`，PG/OpenGauss/DM `timezone=UTC`）
- [ ] 用应用同款 DSN 执行 `go run ./hack/dbcheck --dsn "..."`：无 `FAIL`；`session_timezone`、`db_clock_utc`、`privileges` 为 `PASS`；`default_timezone` 不出现 `WARN`（已设库/角色或实例默认 UTC）
- [ ] MySQL `SELECT @@session.time_zone` 为 `+00:00`；PG / OpenGauss `SHOW timezone` 为 `UTC`（或 UCT）；DM 按 §5 核对
- [ ] OpenGauss 应用账号不是 `omm`，且业务 schema / `public` 具备 CREATE 权限（`privileges` PASS）
- [ ] DM `dm_license` 检查未临期（30 天内 WARN，过期 FAIL）
- [ ] 经实际连接池/网关复测会话时区
- [ ] 登录时间、仪表盘「今日」与 CST 日期趋势在切换后验证正常
- [ ] 已执行 `go run ./hack/dbcheck --dsn "..." --audit-history` 并按 §6.2 / §6.3 完成历史非 UTC 数据的抽样核对与（如需）修正脚本评审
- [ ] CI 六矩阵（含 `TestSessionTimezoneUTC`、`TestLoginWritesUTCTimestamps`、日历边界与语义测试）通过
