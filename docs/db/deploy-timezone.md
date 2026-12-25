# 多库部署与运维：时间约定与会话时区（UTC）

适用数据库：MySQL 8、PostgreSQL 16/18、OpenGauss 6.0、达梦 DM8。配套决策见
`docs/exec/PLAN-MULTI-DB.md` §12.1、§13.1。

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

注意事项：

- 项目使用无时区的 `timestamp` 列，不依赖 `timestamptz` 的会话换算；但驱动、默认值和
  运维脚本中调用 `now()` / `CURRENT_TIMESTAMP` 时仍受会话时区影响，必须保持 UTC。
- 使用 PgBouncer 等连接池时，确认客户端启动参数中的 `timezone=UTC` 能透传，或把数据库/
  角色默认时区设为 UTC；建议上线前用应用同一账号经连接池执行 `SHOW timezone` 复核。

## 4. OpenGauss 运维配置

- 应用 DSN / `database.default.type` 使用 `opengauss`（`opengauss:` 前缀），不要沿用 `pgsql:`：
  两者 DDL 与方言不同（OpenGauss 不支持 `GENERATED ... AS IDENTITY`、`TRUNCATE ... RESTART IDENTITY`
  与 `DATE(expr)`，自增列使用 `bigserial` 并单独同步序列），`pgsql:` 前缀会选到 PG 方言。
- `hack/migrate --dsn "opengauss:host=..." --seed` 使用 `docs/db/ddl/opengauss`，迁移结束后自动
  同步 `bigserial` 序列；应用账号不要使用初始用户 `omm`（OpenGauss 禁止初始用户远程连接），
  需另建普通用户并授予建表/建 schema 所需权限（测试环境 `recruit` 为 `SYSADMIN` 且为测试库属主）。
- 会话时区同样要求 UTC：DSN 带 `timezone=UTC`，并建议 `ALTER DATABASE recruit SET timezone TO 'UTC'`
  与 `ALTER ROLE recruit SET timezone TO 'UTC'`；用 `SHOW timezone` 与当前 UTC 时间复核。

## 5. 达梦 DM8 运维配置

- 应用连接串使用 `timezone=UTC`（见上表），GoFrame dm 驱动会按偏移 0 建立会话；
  `hack/migrate` 连接 DM 时同样使用 UTC。
- 生产部署前由 DBA 确认 DM 实例操作系统/容器时区及实例级 NLS、时区默认值与 UTC 约定一致；
  DM 标识符大小写与排序设置见 `docs/exec/PLAN-MULTI-DB.md` §11（DDL 使用带引号小写标识符，
  `CASE_SENSITIVE=1`）。
- 用应用同款 DSN 通过 `disql` 连接后，执行 `SELECT CURRENT_TIMESTAMP, SYSDATE FROM DUAL;`
  并与当前 UTC 时间对比；若与应用写入时间出现固定小时偏移，先检查 DSN 是否带了
  `timezone=UTC` 以及驱动注册（`cmd/main.go` 已引入 `internal/dbcfg/dmdriver`）。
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
- 上线检查清单：
  - [ ] 各驱动的生产 link 均带对应时区参数（MySQL `loc=UTC` + `time_zone=+00:00`，PG/OpenGauss/DM `timezone=UTC`）
  - [ ] PG / OpenGauss 用应用账号执行 `SHOW timezone` 为 `UTC`；MySQL 执行 `SELECT @@session.time_zone` 为 `+00:00`；DM 按 §5 核对
  - [ ] 经实际连接池/网关复测会话时区
  - [ ] 登录时间、仪表盘「今日」与 CST 日期趋势在切换后验证正常
  - [ ] 历史非 UTC 数据已完成抽样检查/单独处理
  - [ ] CI 五矩阵（含 `TestSessionTimezoneUTC`、`TestLoginWritesUTCTimestamps`、日历边界与语义测试）通过
