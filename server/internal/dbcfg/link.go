// Package dbcfg 归一化数据库连接配置的不同写法。
//
// gdb 只接受一种 link 形式：
//
//	type:username:password@protocol(host:port)/dbname?param1=value1
//
// 而 psql / pgx 文档、运维脚本里更常见的是 libpq 关键字式：
//
//	pgsql:host=127.0.0.1 port=5432 user=recruit password=recruit dbname=recruit_test sslmode=disable
//
// 两种写法都要能直接用（CI 矩阵、hack/migrate、dbtest 各取一种），否则会在
// gdb.New 处报 "invalid link configuration"，一个连接都建不起来。
package dbcfg

import (
	"fmt"
	"strings"
)

// NormalizeLink 把 libpq 关键字式 DSN 转成 gdb 的 link 格式。
//
//	NormalizeLink("pgsql", "pgsql:host=127.0.0.1 port=5432 user=recruit password=recruit dbname=recruit_test sslmode=disable")
//	→ "pgsql:recruit:recruit@tcp(127.0.0.1:5432)/recruit_test?sslmode=disable"
//
// 已经是 gdb 格式的 link 原样返回；其余无法识别的也原样返回，由 gdb 报出明确错误，
// 避免在这里吞掉配置问题。
func NormalizeLink(driver, link string) string {
	link = strings.TrimSpace(link)
	prefix := strings.ToLower(driver) + ":"
	if link == "" || !strings.HasPrefix(strings.ToLower(link), prefix) {
		return link
	}
	body := link[len(prefix):]
	// 关键字式一定以 "key=value" 开头；gdb 格式是 "user:pass@protocol(host)/db"。
	// 用首 token 判断，避免密码里带 @ 或 ( 时误判。
	first := body
	if i := strings.IndexAny(body, " \t"); i >= 0 {
		first = body[:i]
	}
	eq := strings.Index(first, "=")
	if eq <= 0 || strings.ContainsAny(first[:eq], ":@()") {
		return link
	}

	var (
		values = make(map[string]string, 8)
		extras []string
	)
	for _, field := range strings.Fields(body) {
		idx := strings.Index(field, "=")
		if idx <= 0 {
			continue
		}
		key := strings.ToLower(field[:idx])
		value := strings.Trim(field[idx+1:], `'"`)
		if isLinkCoreKey(key) {
			values[key] = value
			continue
		}
		extras = append(extras, key+"="+value)
	}

	host := firstNonEmpty(values["host"], values["hostaddr"], "127.0.0.1")
	if port := values["port"]; port != "" {
		host += ":" + port
	}
	normalized := fmt.Sprintf(
		"%s:%s:%s@tcp(%s)/%s",
		driver,
		firstNonEmpty(values["user"], values["username"]),
		firstNonEmpty(values["password"], values["pass"]),
		host,
		firstNonEmpty(values["dbname"], values["database"]),
	)
	if len(extras) > 0 {
		normalized += "?" + strings.Join(extras, "&")
	}
	return normalized
}

// isLinkCoreKey 报告 key 是否属于 gdb link 的固定位置参数（其余进 query 串）。
func isLinkCoreKey(key string) bool {
	switch key {
	case "user", "username", "password", "pass", "host", "hostaddr", "port", "dbname", "database":
		return true
	default:
		return false
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
