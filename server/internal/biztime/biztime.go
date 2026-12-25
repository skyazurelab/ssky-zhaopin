// Package biztime 收敛业务时区（CST，UTC+8）的自然日边界计算。
//
// 数据库内的 datetime/timestamp 列按全库约定存 UTC 墙钟时间（PLAN-MULTI-DB §12.1），
// 而「今日」「最近 N 天趋势」等业务口径按 CST 自然日划分。比较和分组前必须先把
// CST 当日零点换算成 UTC 存储值，否则会整体偏移 8 小时。
package biztime

import "time"

const (
	// CSTOffsetHours 是业务时区 CST（UTC+8）相对 UTC 的偏移小时数。
	CSTOffsetHours = 8
	// DBLayout 与库内 datetime/timestamp 列一致：UTC、秒级。
	DBLayout = "2006-01-02 15:04:05"
)

// CST 是业务时区（中国标准时间，UTC+8，无夏令时）。
var CST = time.FixedZone("CST", CSTOffsetHours*3600)

// DayStartUTC 返回 now 所在 CST 自然日的零点，换算为 UTC 时间。
// 例如 now = 2026-12-22 16:30 UTC（CST 2026-12-23 00:30），
// 返回 2026-12-22 16:00 UTC（CST 2026-12-23 00:00）。
func DayStartUTC(now time.Time) time.Time {
	local := now.In(CST)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, CST).UTC()
}
