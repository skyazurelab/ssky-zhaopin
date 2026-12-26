// Package drivers 一次性注册应用与运维命令支持的全部 gdb 驱动：
// mysql、pgsql、sqlite，以及带方言适配的 dm（双引号标识符驱动）与 opengauss。
//
// cmd/main.go、hack 命令与 dbtest 统一空导入本包，避免新增方言时漏掉某个入口
// 导致运行时才发现 "driver is not registered"。
package drivers

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"

	_ "recruit/server/internal/dbcfg/dmdriver"
	_ "recruit/server/internal/dbcfg/opengaussdriver"
)
