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
// 约定：
//   - 已经是 gdb 格式的 link 原样返回；其余无法识别的也原样返回，由 gdb 报出明确错误，
//     避免在这里吞掉配置问题。
//   - libpq 值可以用单引号或双引号包裹，从而包含空格（如 password='p a ss'）；
//     引号内的反斜杠按 libpq 规则转义下一个字符。
//   - 缺少 dbname / database 时，返回不带 "/dbname" 的 link（如
//     "pgsql:user:pass@tcp(host:port)"），不再生成 `.../` 这种空库名。调用方
//     （gdb / 服务端）会按自身默认库处理或报错，问题不会被这里静默掩盖。
func NormalizeLink(driver, link string) string {
	link = strings.TrimSpace(link)
	prefix := strings.ToLower(driver) + ":"
	if link == "" || !strings.HasPrefix(strings.ToLower(link), prefix) {
		return link
	}
	body := link[len(prefix):]
	fields, ok := parseLibpqFields(body)
	if !ok {
		// gdb link（user:pass@tcp(...)）或无法识别的写法：原样交给 gdb。
		return link
	}

	var (
		values = make(map[string]string, 8)
		extras []string
	)
	for _, field := range fields {
		if isLinkCoreKey(field.key) {
			values[field.key] = field.value
			continue
		}
		extras = append(extras, field.key+"="+field.value)
	}

	host := firstNonEmpty(values["host"], values["hostaddr"], "127.0.0.1")
	if port := values["port"]; port != "" {
		host += ":" + port
	}
	normalized := fmt.Sprintf(
		"%s:%s:%s@tcp(%s)",
		driver,
		firstNonEmpty(values["user"], values["username"]),
		firstNonEmpty(values["password"], values["pass"]),
		host,
	)
	// 缺 dbname 时不拼空库名 `.../`；见函数注释中的约定。
	if dbname := firstNonEmpty(values["dbname"], values["database"]); dbname != "" {
		normalized += "/" + dbname
	}
	if len(extras) > 0 {
		normalized += "?" + strings.Join(extras, "&")
	}
	return normalized
}

type libpqField struct {
	key   string
	value string
}

// parseLibpqFields 解析 "key=value key2='value with space'"。
// 返回 ok=false 表示 body 不是 libpq 关键字式（例如 gdb link 以 user:pass@ 开头）。
func parseLibpqFields(body string) ([]libpqField, bool) {
	var (
		fields []libpqField
		i      int
	)
	for {
		i = skipSpace(body, i)
		if i >= len(body) {
			break
		}
		start := i
		for i < len(body) && body[i] != '=' && !isSpace(body[i]) {
			i++
		}
		if i >= len(body) || body[i] != '=' || i == start {
			return nil, false
		}
		key := strings.ToLower(body[start:i])
		if strings.ContainsAny(key, ":@()") {
			// gdb link 的 user:pass@tcp(...) 形态（密码里即使有 = 也不能当关键字式）。
			return nil, false
		}
		i++ // '='
		i = skipSpace(body, i)

		value, next, ok := parseLibpqValue(body, i)
		if !ok {
			return nil, false
		}
		fields = append(fields, libpqField{key: key, value: value})
		i = next
	}
	if len(fields) == 0 {
		return nil, false
	}
	return fields, true
}

// parseLibpqValue 读取一个 libpq 值：带引号时可含空格，引号内 \x 取 x。
// 无引号时读到下一个空白为止（值里允许出现 '='）。
func parseLibpqValue(body string, i int) (value string, next int, ok bool) {
	if i >= len(body) {
		return "", i, true
	}
	if body[i] != '\'' && body[i] != '"' {
		start := i
		for i < len(body) && !isSpace(body[i]) {
			i++
		}
		return body[start:i], i, true
	}
	quote := body[i]
	i++
	var b strings.Builder
	for i < len(body) {
		switch body[i] {
		case '\\':
			if i+1 >= len(body) {
				return "", i, false
			}
			b.WriteByte(body[i+1])
			i += 2
		case quote:
			return b.String(), i + 1, true
		default:
			b.WriteByte(body[i])
			i++
		}
	}
	return "", i, false // 引号未闭合
}

func skipSpace(s string, i int) int {
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	return i
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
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
