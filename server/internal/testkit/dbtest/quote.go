package dbtest

import (
	"strings"
	"unicode"

	"github.com/gogf/gf/v2/database/gdb"

	"recruit/server/internal/dialect"
)

// Quote 按当前测试数据库方言引用标识符，供测试夹具拼接跨方言 SQL 使用。
func Quote(db gdb.DB, identifier string) string {
	return dialect.ForDB(db).Quote(identifier)
}

// sqlConditionKeywords 是简单条件表达式中允许保留的 SQL 关键字。
var sqlConditionKeywords = map[string]bool{
	"AND": true, "OR": true, "NOT": true, "IS": true, "NULL": true,
	"IN": true, "LIKE": true, "BETWEEN": true, "EXISTS": true,
	"TRUE": true, "FALSE": true,
}

// QuoteCondition 把简单 WHERE 条件（如 "tenant_id = ? AND status = ?"）中的
// 标识符按方言引用，方便测试夹具在多驱动下复用同一条条件字符串。
// 只适用于由标识符、占位符、数字、字符串字面量和基本关键字组成的条件，
// 不解析复杂 SQL 表达式。
func QuoteCondition(db gdb.DB, condition string) string {
	if strings.TrimSpace(condition) == "" {
		return condition
	}
	quote := func(identifier string) string {
		return dialect.ForDB(db).Quote(identifier)
	}
	var b strings.Builder
	for i := 0; i < len(condition); {
		ch := condition[i]
		if ch == '\'' {
			// 字符串字面量原样保留
			b.WriteByte(ch)
			i++
			for i < len(condition) {
				b.WriteByte(condition[i])
				if condition[i] == '\'' {
					i++
					break
				}
				i++
			}
			continue
		}
		if isIdentStart(rune(ch)) && ch < 0x80 {
			start := i
			for i < len(condition) && isIdentPart(rune(condition[i])) && condition[i] < 0x80 {
				i++
			}
			word := condition[start:i]
			if sqlConditionKeywords[strings.ToUpper(word)] {
				b.WriteString(word)
			} else {
				b.WriteString(quote(word))
			}
			continue
		}
		b.WriteByte(ch)
		i++
	}
	return b.String()
}

func isIdentStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func isIdentPart(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
