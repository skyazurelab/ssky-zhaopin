// Command dbcheck 以只读方式检查目标数据库是否满足多库部署约定。
//
// 检查项：
//   - session_timezone：当前连接的会话时区是否为 UTC（MySQL / PostgreSQL / OpenGauss / DM）；
//   - default_timezone：库/角色或实例的默认时区是否为 UTC（新建无参连接时的行为）；
//   - db_clock_utc：数据库 CURRENT_TIMESTAMP 与当前 UTC 时间的偏差；
//   - privileges：当前账号与 schema 的建表权限（OpenGauss 额外检查非 omm 账号与 schema 属主）；
//   - dm_license：达梦 DM8 的 license 到期时间（未过期/30 天内到期/已过期）；
//   - history_audit（--audit-history）：只读扫描 created_at / updated_at / last_login_at 是否
//     晚于当前 UTC 超过 10 分钟，用于发现历史数据中混入的本地墙钟时间。
//
// 用法（在 server/ 下）：
//
//	go run ./hack/dbcheck --dsn "mysql:recruit:recruit@tcp(127.0.0.1:3306)/recruit_test?charset=utf8mb4&parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27"
//	go run ./hack/dbcheck --dsn "pgsql:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=require timezone=UTC"
//	go run ./hack/dbcheck --dsn "opengauss:host=db-host port=5432 user=recruit password=*** dbname=recruit sslmode=require timezone=UTC"
//	go run ./hack/dbcheck --dsn "dm:RECRUIT:***@tcp(dm-host:5236)/RECRUIT?charset=utf8&timezone=UTC"
//	go run ./hack/dbcheck --dsn "..." --audit-history
//
// 本命令只执行 SELECT，不修改任何数据或配置；退出码 0 表示无 FAIL（允许 WARN），
// 1 表示存在 FAIL 或连接/查询失败。约定与排查手册见 docs/db/deploy-timezone.md。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dbcfg"
	_ "recruit/server/internal/dbcfg/dmdriver"
	_ "recruit/server/internal/dbcfg/opengaussdriver"
)

const (
	levelPass = "PASS"
	levelWarn = "WARN"
	levelFail = "FAIL"
	levelInfo = "INFO"

	dbTimeLayout = "2006-01-02 15:04:05"

	// historyFutureMargin 是历史数据审计判定「未来时间」的容差：数据库时钟与 UTC
	// 的正常偏差（见 --clock-tolerance）以及秒级取整都不会触发误报。
	historyFutureMargin = 10 * time.Minute

	// dmLicenseWarnDays 是达梦 license 剩余天数低于该值时给出 WARN 的阈值。
	dmLicenseWarnDays = 30
)

// errDSNRequired 与 hack/migrate 保持一致：非 MySQL 方言必须显式传 --dsn，
// 避免把 manifest 的默认 MySQL 连接当成目标库检查。
var errDSNRequired = errors.New("--dsn is required when driver is not mysql")

var supportedDrivers = map[string]bool{
	"mysql":     true,
	"pgsql":     true,
	"opengauss": true,
	"dm":        true,
}

type checkResult struct {
	Name   string
	Level  string
	Detail string
	Hint   string
}

type checker struct {
	driver         string
	now            func() time.Time
	clockTolerance time.Duration
	auditHistory   bool
	results        []checkResult
}

func (c *checker) add(name, level, detail, hint string) {
	c.results = append(c.results, checkResult{Name: name, Level: level, Detail: detail, Hint: hint})
}

func (c *checker) failCount() int {
	count := 0
	for _, r := range c.results {
		if r.Level == levelFail {
			count++
		}
	}
	return count
}

func (c *checker) counts() map[string]int {
	counts := map[string]int{levelPass: 0, levelWarn: 0, levelFail: 0, levelInfo: 0}
	for _, r := range c.results {
		counts[r.Level]++
	}
	return counts
}

func main() {
	dsnFlag := flag.String("dsn", "", "数据库连接串（格式同 hack/migrate）；留空使用 manifest 的 database.default（仅 mysql）")
	driverFlag := flag.String("driver", "", "数据库方言（mysql/pgsql/opengauss/dm）；留空从 DSN 前缀推断")
	auditFlag := flag.Bool("audit-history", false, "追加只读扫描：检查 created_at/updated_at/last_login_at 是否晚于当前 UTC 超过 10 分钟")
	toleranceFlag := flag.Duration("clock-tolerance", 2*time.Minute, "数据库时钟与 UTC 的允许偏差")
	timeoutFlag := flag.Duration("timeout", 60*time.Second, "检查总超时时间")
	flag.Parse()

	driver, err := resolveDriver(*driverFlag, *dsnFlag)
	if err != nil {
		fatal(err)
	}
	db, err := openDB(*dsnFlag, driver)
	if err != nil {
		fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeoutFlag)
	defer cancel()

	c := &checker{
		driver:         driver,
		now:            time.Now,
		clockTolerance: *toleranceFlag,
		auditHistory:   *auditFlag,
	}
	fmt.Printf("dbcheck: driver=%s target=%s\n", driver, connectionTarget(*dsnFlag, driver))
	c.run(ctx, db)
	printResults(c.results)
	counts := c.counts()
	fmt.Printf("summary: pass=%d warn=%d fail=%d info=%d\n",
		counts[levelPass], counts[levelWarn], counts[levelFail], counts[levelInfo])
	if c.failCount() > 0 {
		os.Exit(1)
	}
}

// resolveDriver 把 --driver / DSN 前缀归一为受支持的方言。
func resolveDriver(driverFlag, dsn string) (string, error) {
	driver := driverFromDSN(dsn)
	if raw := strings.TrimSpace(driverFlag); raw != "" {
		driver = normalizeDriver(raw)
	}
	if driver == "sqlite" {
		return "", errors.New("dbcheck 不支持 sqlite（无会话时区概念）")
	}
	if !supportedDrivers[driver] {
		return "", fmt.Errorf("unsupported driver %q (supported: mysql, pgsql, opengauss, dm)", driver)
	}
	return driver, nil
}

// normalizeDriver 把各种驱动别名收敛为 mysql / pgsql / opengauss / dm。
// 与 hack/migrate 的别名表保持一致；sqlite 不在此列（无会话时区概念）。
func normalizeDriver(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "mysql", "tidb", "oceanbase":
		return "mysql"
	case "pgsql", "postgres", "postgresql", "kingbase", "kingbasees":
		return "pgsql"
	case "opengauss", "gaussdb":
		return "opengauss"
	case "dm", "dameng", "dm8":
		return "dm"
	case "sqlite", "sqlite3":
		return "sqlite"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

// driverFromDSN 从连接串前缀推断方言，无法识别时回退 mysql（与 hack/migrate 一致）。
func driverFromDSN(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	idx := strings.Index(dsn, ":")
	if idx <= 0 {
		return "mysql"
	}
	return normalizeDriver(dsn[:idx])
}

func openDB(dsn, driver string) (gdb.DB, error) {
	if dsn == "" {
		if driver != "mysql" {
			return nil, fmt.Errorf("%w (driver=%s); pass --dsn or --driver mysql to use manifest database.default", errDSNRequired, driver)
		}
		return g.DB(), nil
	}
	// 与生产应用一致：不额外注入 Timezone，完全按 DSN 自身参数建连
	// （gdb 会把 link 查询串里的 timezone=UTC 解析到 ConfigNode.Timezone），
	// 这样缺少时区参数的问题才能被 session_timezone / db_clock_utc 暴露出来。
	node := gdb.ConfigNode{Link: dbcfg.NormalizeLink(driver, dsn), Type: driver}
	return gdb.New(node)
}

func (c *checker) run(ctx context.Context, db gdb.DB) {
	c.checkSessionTimezone(ctx, db)
	c.checkDefaultTimezone(ctx, db)
	c.checkClockUTC(ctx, db)
	c.checkPrivileges(ctx, db)
	c.checkDMLicense(ctx, db)
	if c.auditHistory {
		c.auditHistoryColumns(ctx, db)
	}
}

// isUTCValue 判断数据库返回的时区值是否等价于 UTC。
func isUTCValue(value string) bool {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "UTC", "ETC/UTC", "UCT", "GMT", "ETC/GMT", "GMT0", "GMT+0", "GMT-0", "+00:00", "+0:00", "00:00", "0:00", "+00", "0", "UTC+00", "UTC+00:00":
		return true
	default:
		return false
	}
}

// settingsContainUTC 判断 pg_db_role_setting.setconfig 拼接串中是否含 TimeZone=UTC。
func settingsContainUTC(settings string) bool {
	for _, item := range strings.Split(settings, ",") {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(key), "TimeZone") && isUTCValue(value) {
			return true
		}
	}
	return false
}

// isTrue 解析各驱动返回的布尔表达式结果（t/true/1）。
func isTrue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "t", "true", "1", "y", "yes", "on":
		return true
	default:
		return false
	}
}

// getString 执行单值查询并按字符串返回结果。
func getString(ctx context.Context, db gdb.DB, query string) (string, error) {
	value, err := db.GetValue(ctx, query)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value.String()), nil
}

func (c *checker) checkSessionTimezone(ctx context.Context, db gdb.DB) {
	const name = "session_timezone"
	var (
		query string
		label string
		hint  string
	)
	switch c.driver {
	case "mysql":
		query, label = "SELECT @@session.time_zone", "@@session.time_zone"
		hint = "MySQL 连接串需带 loc=UTC 与 time_zone=%27%2B00%3A00%27（会话时区应为 +00:00）"
	case "pgsql", "opengauss":
		query, label = "SHOW timezone", "timezone"
		hint = "连接串需带 timezone=UTC；或在库/角色级执行 ALTER DATABASE ... SET timezone TO 'UTC' / ALTER ROLE ... SET timezone TO 'UTC'"
	case "dm":
		// DM 的会话时区由驱动 timezone=UTC 参数换算；db_clock_utc 会对其做兜底校验。
		value, err := getString(ctx, db, "SELECT SESSIONTIMEZONE FROM DUAL")
		if err != nil {
			c.add(name, levelInfo, "当前达梦版本无法查询 SESSIONTIMEZONE，由 db_clock_utc 检查覆盖", "")
			return
		}
		if isUTCValue(value) {
			c.add(name, levelPass, fmt.Sprintf("SESSIONTIMEZONE=%s", value), "")
			return
		}
		c.add(name, levelFail, fmt.Sprintf("SESSIONTIMEZONE=%s", value), "DM 连接串需带 timezone=UTC（GoFrame dm 驱动据此把会话偏移设为 0）")
		return
	}
	value, err := getString(ctx, db, query)
	if err != nil {
		c.add(name, levelFail, fmt.Sprintf("查询 %s 失败: %v", label, err), "")
		return
	}
	if isUTCValue(value) {
		c.add(name, levelPass, fmt.Sprintf("%s=%s", label, value), "")
		return
	}
	c.add(name, levelFail, fmt.Sprintf("%s=%s", label, value), hint)
}

func (c *checker) checkDefaultTimezone(ctx context.Context, db gdb.DB) {
	const name = "default_timezone"
	switch c.driver {
	case "mysql":
		row, err := db.GetOne(ctx, "SELECT @@global.time_zone AS global_tz, @@system_time_zone AS system_tz")
		if err != nil {
			c.add(name, levelWarn, "查询全局时区失败: "+err.Error(), "")
			return
		}
		globalTZ := strings.TrimSpace(row["global_tz"].String())
		systemTZ := strings.TrimSpace(row["system_tz"].String())
		detail := fmt.Sprintf("global.time_zone=%s system_time_zone=%s", globalTZ, systemTZ)
		if isUTCValue(globalTZ) || (strings.EqualFold(globalTZ, "SYSTEM") && isUTCValue(systemTZ)) {
			c.add(name, levelPass, detail, "")
			return
		}
		c.add(name, levelWarn, detail+"（新建不带 time_zone 的连接默认不是 UTC）",
			"在 my.cnf 设置 default-time-zone='+00:00' 并重启，或确保所有连接串都显式带 time_zone=%27%2B00%3A00%27")
	case "pgsql", "opengauss":
		const query = `SELECT
  COALESCE((SELECT array_to_string(s.setconfig, ',') FROM pg_db_role_setting s
            JOIN pg_database d ON d.oid = s.setdatabase
            WHERE d.datname = current_database() AND s.setrole = 0), '') AS db_setting,
  COALESCE((SELECT array_to_string(s.setconfig, ',') FROM pg_db_role_setting s
            JOIN pg_roles r ON r.oid = s.setrole
            WHERE r.rolname = current_user AND s.setdatabase = 0), '') AS role_setting`
		row, err := db.GetOne(ctx, query)
		if err != nil {
			c.add(name, levelWarn, "无法查询库/角色级默认时区: "+err.Error(), "")
			return
		}
		dbSetting := row["db_setting"].String()
		roleSetting := row["role_setting"].String()
		if settingsContainUTC(dbSetting) || settingsContainUTC(roleSetting) {
			c.add(name, levelPass, fmt.Sprintf("库/角色默认时区已设为 UTC（db=%q role=%q）", dbSetting, roleSetting), "")
			return
		}
		c.add(name, levelWarn,
			fmt.Sprintf("未设置库/角色级 TimeZone=UTC（db=%q role=%q），无参新会话将使用实例默认时区", dbSetting, roleSetting),
			"执行 ALTER DATABASE <db> SET timezone TO 'UTC'; 与 ALTER ROLE <user> SET timezone TO 'UTC';（或 postgresql.conf / ALTER SYSTEM 设置 timezone='UTC'）")
	default:
		if c.driver == "dm" {
			value, err := getString(ctx, db, "SELECT DBTIMEZONE FROM DUAL")
			if err != nil {
				c.add(name, levelInfo, "当前达梦版本无法查询 DBTIMEZONE，按 docs/db/deploy-timezone.md §5 用 disql 人工核对", "")
				return
			}
			c.add(name, levelInfo, fmt.Sprintf("DBTIMEZONE=%s（达梦应用连接以 DSN timezone=UTC 与 db_clock_utc 为准）", value), "")
		}
	}
}

func (c *checker) checkClockUTC(ctx context.Context, db gdb.DB) {
	const name = "db_clock_utc"
	var query string
	switch c.driver {
	case "mysql":
		query = "SELECT DATE_FORMAT(CURRENT_TIMESTAMP(), '%Y-%m-%d %H:%i:%s') AS ts"
	case "pgsql", "opengauss":
		query = "SELECT TO_CHAR(CURRENT_TIMESTAMP, 'YYYY-MM-DD HH24:MI:SS') AS ts"
	case "dm":
		query = "SELECT TO_CHAR(CURRENT_TIMESTAMP, 'YYYY-MM-DD HH24:MI:SS') AS ts FROM DUAL"
	}
	value, err := getString(ctx, db, query)
	if err != nil {
		c.add(name, levelFail, "查询数据库当前时间失败: "+err.Error(), "")
		return
	}
	dbTime, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		c.add(name, levelFail, fmt.Sprintf("无法解析数据库时间 %q: %v", value, err), "")
		return
	}
	now := c.now().UTC()
	diff := dbTime.Sub(now)
	detail := fmt.Sprintf("db=%s utc_now=%s diff=%+.0fs", dbTime.Format(dbTimeLayout), now.Format(dbTimeLayout), diff.Seconds())
	if absDuration(diff) <= c.clockTolerance {
		c.add(name, levelPass, detail, "")
		return
	}
	c.add(name, levelFail, detail,
		"数据库当前时间与 UTC 偏差超出容差：会话/实例时区可能不是 UTC（整 8 小时偏差通常为 CST），或数据库主机时钟未同步")
}

func (c *checker) checkPrivileges(ctx context.Context, db gdb.DB) {
	const name = "privileges"
	switch c.driver {
	case "opengauss", "pgsql":
		row, err := db.GetOne(ctx,
			"SELECT current_user AS usr, current_database() AS db_name, current_schema() AS schema_name")
		if err != nil {
			c.add(name, levelFail, "查询当前账号/schema 失败: "+err.Error(), "")
			return
		}
		usr := strings.TrimSpace(row["usr"].String())
		dbName := strings.TrimSpace(row["db_name"].String())
		schema := strings.TrimSpace(row["schema_name"].String())
		detail := fmt.Sprintf("user=%s database=%s schema=%s", usr, dbName, schema)
		if c.driver == "opengauss" && strings.EqualFold(usr, "omm") {
			c.add(name, levelFail, detail+"（使用了初始用户 omm）",
				"OpenGauss 禁止初始用户 omm 远程连接；应用/迁移账号需另建普通用户并授予建表/schema 权限")
			return
		}
		canCreate, err := getString(ctx, db,
			"SELECT CASE WHEN has_schema_privilege(current_schema(), 'CREATE') THEN 't' ELSE 'f' END")
		if err != nil {
			c.add(name, levelWarn, detail+"；查询 schema CREATE 权限失败: "+err.Error(), "")
			return
		}
		owner := ""
		if value, ownerErr := getString(ctx, db,
			"SELECT pg_get_userbyid(nspowner) FROM pg_namespace WHERE nspname = current_schema()"); ownerErr == nil {
			owner = value
		}
		if owner != "" {
			detail += fmt.Sprintf(" owner=%s", owner)
		}
		if !isTrue(canCreate) {
			hint := fmt.Sprintf("当前账号对 schema %s 无 CREATE 权限", schema)
			if c.driver == "opengauss" && strings.EqualFold(schema, "public") {
				// OpenGauss 新建库的 public schema 默认属主为初始用户 omm（普通账号可能查不到属主，
				// 因此不对 owner 取值做前提），迁移前需移交属主或改用自有 schema。
				hint = fmt.Sprintf("OpenGauss 新建库的 public schema 默认属主为初始用户 omm，普通用户 %s 无建表权限；可由管理员执行 ALTER SCHEMA public OWNER TO %s; 或改用自有 schema 并设置 search_path", usr, usr)
			} else {
				hint += fmt.Sprintf("；可由管理员执行 GRANT USAGE, CREATE ON SCHEMA %s TO %s;", schema, usr)
			}
			c.add(name, levelFail, detail, hint)
			return
		}
		c.add(name, levelPass, detail, "")
	case "mysql":
		row, err := db.GetOne(ctx, "SELECT DATABASE() AS db_name, CURRENT_USER() AS usr")
		if err != nil {
			c.add(name, levelFail, "查询当前库/账号失败: "+err.Error(), "")
			return
		}
		dbName := strings.TrimSpace(row["db_name"].String())
		usr := strings.TrimSpace(row["usr"].String())
		if dbName == "" {
			c.add(name, levelFail, fmt.Sprintf("user=%s database=(空)", usr), "DSN 需指定库名（.../recruit?...），否则无法定位业务 schema")
			return
		}
		c.add(name, levelPass, fmt.Sprintf("user=%s database=%s", usr, dbName), "")
	case "dm":
		// 达梦对未加引号的列别名返回大写键名，这里用带引号的小写别名保证取值稳定。
		row, err := db.GetOne(ctx, `SELECT SYS_CONTEXT('USERENV','CURRENT_SCHEMA') AS "schema_name" FROM DUAL`)
		if err != nil {
			c.add(name, levelInfo, "无法查询当前达梦 schema，按 DSN 库名段（schema）为准", "")
			return
		}
		schema := strings.TrimSpace(recordString(row, "schema_name"))
		if schema == "" {
			c.add(name, levelFail, "CURRENT_SCHEMA 为空", "确认 DM DSN 的 schema 段已正确填写且 schema 已创建")
			return
		}
		c.add(name, levelPass, fmt.Sprintf("schema=%s", schema), "")
	}
}

func (c *checker) checkDMLicense(ctx context.Context, db gdb.DB) {
	if c.driver != "dm" {
		return
	}
	const name = "dm_license"
	value, err := getString(ctx, db, "SELECT EXPIRED_DATE FROM V$LICENSE")
	if err != nil {
		c.add(name, levelWarn, "无法查询 V$LICENSE: "+err.Error(), "可用 disql 执行 SELECT EXPIRED_DATE FROM V$LICENSE 人工核对")
		return
	}
	expiry, ok := parseLicenseDate(value)
	if !ok {
		c.add(name, levelWarn, fmt.Sprintf("无法解析 EXPIRED_DATE=%q", value), "")
		return
	}
	days := int(expiry.Sub(c.now().UTC()).Hours() / 24)
	detail := fmt.Sprintf("expired_date=%s remaining_days=%d", expiry.Format("2006-01-02"), days)
	switch {
	case days < 0:
		c.add(name, levelFail, detail, "达梦 license 已过期，需更换 license 或镜像")
	case days < dmLicenseWarnDays:
		c.add(name, levelWarn, detail, fmt.Sprintf("license 将在 %d 天内到期，请提前更换新的公共镜像或挂载正式 dm.key", days))
	default:
		c.add(name, levelPass, detail, "")
	}
}

// parseLicenseDate 解析达梦 V$LICENSE.EXPIRED_DATE 返回的日期文本。
func parseLicenseDate(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	layouts := []string{
		dbTimeLayout,
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

type tableTimeColumns struct {
	table   string
	columns []string
}

// recordString 读取记录列；兼容达梦等驱动对未加引号别名返回大写键名的情况。
func recordString(row gdb.Record, key string) string {
	if row == nil {
		return ""
	}
	if value, ok := row[key]; ok {
		return value.String()
	}
	if value, ok := row[strings.ToUpper(key)]; ok {
		return value.String()
	}
	return ""
}

// recordInt 读取记录中的整数列；兼容达梦等驱动的键名大小写差异。
func recordInt(row gdb.Record, key string) int {
	if row == nil {
		return 0
	}
	if value, ok := row[key]; ok {
		return value.Int()
	}
	if value, ok := row[strings.ToUpper(key)]; ok {
		return value.Int()
	}
	return 0
}

// discoverTimeColumns 从当前 schema 的基表中找出需要审计的时间列。
func discoverTimeColumns(ctx context.Context, db gdb.DB, driver string) ([]tableTimeColumns, error) {
	query := `SELECT c.table_name AS table_name, c.column_name AS column_name
FROM information_schema.columns c
JOIN information_schema.tables t ON t.table_schema = c.table_schema AND t.table_name = c.table_name
WHERE %s AND t.table_type = 'BASE TABLE'
  AND c.column_name IN ('created_at', 'updated_at', 'last_login_at')
ORDER BY c.table_name, c.column_name`
	if driver == "dm" {
		// 达梦没有可用的 information_schema.tables 口径，改用数据字典 USER_TABLES 排除视图；
		// 项目 DDL 使用带引号的小写标识符，数据字典中的表名/列名同为小写。
		query = `SELECT c.TABLE_NAME AS "table_name", c.COLUMN_NAME AS "column_name"
FROM ALL_TAB_COLUMNS c
JOIN USER_TABLES t ON t.TABLE_NAME = c.TABLE_NAME
WHERE c.OWNER = USER AND t.TABLE_NAME NOT IN (SELECT VIEW_NAME FROM USER_VIEWS)
  AND c.COLUMN_NAME IN ('created_at', 'updated_at', 'last_login_at')
ORDER BY c.TABLE_NAME, c.COLUMN_NAME`
	} else if driver == "mysql" {
		query = fmt.Sprintf(query, "c.table_schema = DATABASE()")
	} else {
		query = fmt.Sprintf(query, "c.table_schema = current_schema()")
	}
	rows, err := db.GetAll(ctx, query)
	if err != nil {
		return nil, err
	}
	byTable := make(map[string][]string)
	for _, row := range rows {
		table := strings.TrimSpace(recordString(row, "table_name"))
		column := strings.TrimSpace(recordString(row, "column_name"))
		if table == "" || column == "" {
			continue
		}
		byTable[table] = append(byTable[table], column)
	}
	tables := make([]string, 0, len(byTable))
	for table := range byTable {
		tables = append(tables, table)
	}
	sort.Strings(tables)
	result := make([]tableTimeColumns, 0, len(tables))
	for _, table := range tables {
		columns := byTable[table]
		sort.Strings(columns)
		result = append(result, tableTimeColumns{table: table, columns: columns})
	}
	return result, nil
}

func (c *checker) auditHistoryColumns(ctx context.Context, db gdb.DB) {
	const name = "history_audit"
	tables, err := discoverTimeColumns(ctx, db, c.driver)
	if err != nil {
		c.add(name, levelWarn, "发现时间列失败: "+err.Error(), "")
		return
	}
	if len(tables) == 0 {
		c.add(name, levelInfo, "当前 schema 未发现 created_at/updated_at/last_login_at 列", "")
		return
	}
	threshold := c.now().UTC().Add(historyFutureMargin).Format(dbTimeLayout)
	totalColumns, totalFuture := 0, 0
	for _, item := range tables {
		exprs := make([]string, 0, len(item.columns))
		args := make([]interface{}, 0, len(item.columns))
		for index, column := range item.columns {
			exprs = append(exprs, fmt.Sprintf(
				"COALESCE(SUM(CASE WHEN %s > ? THEN 1 ELSE 0 END), 0) AS c%d",
				dbcfg.QuoteIdent(c.driver, column), index,
			))
			args = append(args, threshold)
		}
		query := fmt.Sprintf("SELECT %s FROM %s", strings.Join(exprs, ", "), dbcfg.QuoteIdent(c.driver, item.table))
		row, err := db.GetOne(ctx, query, args...)
		if err != nil {
			c.add(name, levelWarn, fmt.Sprintf("审计表 %s 失败: %v", item.table, err), "")
			continue
		}
		for index, column := range item.columns {
			totalColumns++
			count := recordInt(row, fmt.Sprintf("c%d", index))
			if count <= 0 {
				continue
			}
			totalFuture += count
			c.add(name, levelWarn,
				fmt.Sprintf("%s.%s 有 %d 行晚于当前 UTC + %s（threshold=%s）", item.table, column, count, historyFutureMargin, threshold),
				"可能存在本地墙钟（如 CST）写入的历史数据，按 docs/db/deploy-timezone.md §6 抽样核对后再决定是否迁移")
		}
	}
	if totalFuture == 0 {
		c.add(name, levelPass, fmt.Sprintf("扫描 %d 张表 / %d 个时间列，未发现晚于当前 UTC + %s 的记录", len(tables), totalColumns, historyFutureMargin), "")
	} else {
		c.add(name, levelWarn, fmt.Sprintf("扫描 %d 张表 / %d 个时间列，共发现 %d 行未来时间记录", len(tables), totalColumns, totalFuture),
			"先按 docs/db/deploy-timezone.md §6 抽样核对，再由人工评审决定是否执行数据修正脚本")
	}
}

func printResults(results []checkResult) {
	for _, r := range results {
		line := fmt.Sprintf("[%s] %s: %s", r.Level, r.Name, r.Detail)
		if r.Hint != "" {
			line += " | 建议: " + r.Hint
		}
		fmt.Println(line)
	}
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// connectionTarget 返回输出中的实际连接目标，密码替换为 ***，避免日志泄漏凭据。
func connectionTarget(dsn, driver string) string {
	if strings.TrimSpace(dsn) == "" {
		return "manifest database.default"
	}
	return maskLinkPassword(dbcfg.NormalizeLink(driver, dsn))
}

// maskLinkPassword 把 gdb link 中 `type:user:password@` 的密码段替换为 ***。
// 不是 gdb link 形态时原样返回（例如无法识别的 DSN）。
func maskLinkPassword(link string) string {
	at := strings.Index(link, "@")
	if at < 0 {
		return link
	}
	head := link[:at]
	firstColon := strings.Index(head, ":")
	if firstColon < 0 {
		return link
	}
	secondColon := strings.Index(head[firstColon+1:], ":")
	if secondColon < 0 {
		return link
	}
	secondColon += firstColon + 1
	return head[:secondColon+1] + "***" + link[at:]
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "dbcheck:", err)
	os.Exit(1)
}
