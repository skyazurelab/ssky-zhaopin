// Package tenant 是租户表访问的唯一入口。
//
// 设计要点：
//  1. Model 强制追加 tenant_id 条件，并挂载写操作 hook，插入时覆盖 tenant_id；
//  2. 无租户上下文时读操作返回空集、写操作返回错误；
//  3. ModelWithoutScope 仅供 platform repository 访问平台表，业务代码禁止使用。
package tenant

import (
	"context"
	"database/sql"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	tenantctx "recruit/server/internal/tenant"
)

const (
	tenantColumn = "tenant_id"
	dbTimeLayout = "2006-01-02 15:04:05"
)

var (
	dbProvider  = func() gdb.DB { return g.DB() }
	errNoTenant = gerror.New("tenant context missing")
)

// SetDBProvider 仅供测试注入隔离数据库，生产代码不要调用。
func SetDBProvider(provider func() gdb.DB) {
	if provider == nil {
		dbProvider = func() gdb.DB { return g.DB() }
		return
	}
	dbProvider = provider
}

// DB 返回当前数据库句柄，只允许 repository 包内部使用。
func DB() gdb.DB {
	return dbProvider()
}

// Model 返回带租户作用域的模型。所有租户表读写都应从这里进入。
func Model(ctx context.Context, table string) *gdb.Model {
	m := DB().Model(table).Ctx(ctx)
	id := tenantctx.ID(ctx)
	if id > 0 {
		m = m.Where(tenantColumn, id)
	} else {
		// 没有租户上下文时读不到任何行；写操作由 hook 明确报错，避免静默写坏数据。
		m = m.Where(tenantColumn, -1)
	}
	return m.Hook(tenantHook())
}

// ModelWithoutScope 不做租户过滤，仅供 internal/repository/platform 使用。
// 业务代码禁止调用，CI 应通过 forbidigo 规则约束。
func ModelWithoutScope(ctx context.Context, table string) *gdb.Model {
	return DB().Model(table).Ctx(ctx)
}

// Create 是插入租户表的推荐入口，tenant_id 由 hook 从上下文注入。
func Create(ctx context.Context, table string, data any) (int64, error) {
	return Model(ctx, table).Data(data).InsertAndGetId()
}

// Update 更新租户表，tenant_id 条件与写入校验由 Model 保证。
func Update(ctx context.Context, table string, data any, where string, args ...any) (int64, error) {
	result, err := Model(ctx, table).Data(data).Where(where, args...).Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Delete 删除租户表行，tenant_id 条件由 Model 保证。
func Delete(ctx context.Context, table string, where string, args ...any) (int64, error) {
	result, err := Model(ctx, table).Where(where, args...).Delete()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func tenantHook() gdb.HookHandler {
	return gdb.HookHandler{
		Insert: func(ctx context.Context, in *gdb.HookInsertInput) (sql.Result, error) {
			id, err := requireTenantID(ctx)
			if err != nil {
				return nil, err
			}
			// 覆盖业务层可能误传的 tenant_id，租户归属只由上下文决定。
			for _, row := range in.Data {
				if row != nil {
					row[tenantColumn] = id
				}
			}
			return in.Next(ctx)
		},
		Update: func(ctx context.Context, in *gdb.HookUpdateInput) (sql.Result, error) {
			if _, err := requireTenantID(ctx); err != nil {
				return nil, err
			}
			// 统一补 updated_at：调用方显式给了则保留，否则用当前 UTC 时间。
			injectUpdatedAt(in.Data)
			return in.Next(ctx)
		},
		Delete: func(ctx context.Context, in *gdb.HookDeleteInput) (sql.Result, error) {
			if _, err := requireTenantID(ctx); err != nil {
				return nil, err
			}
			return in.Next(ctx)
		},
	}
}

func requireTenantID(ctx context.Context) (int64, error) {
	id := tenantctx.ID(ctx)
	if id <= 0 {
		return 0, errNoTenant
	}
	return id, nil
}

// injectUpdatedAt 为数据映射补 updated_at：若未显式给出，则写入当前 UTC 时间。
// 仅处理 map[string]any / gdb.Map 类型；string 等原始数据不做解析。
func injectUpdatedAt(data any) {
	// gdb.Map 即 map[string]any 的别名，一次类型断言即可覆盖两种写法。
	if d, ok := data.(map[string]any); ok {
		v, exists := d["updated_at"]
		if !exists || v == nil {
			d["updated_at"] = time.Now().UTC().Format(dbTimeLayout)
		}
	}
}
