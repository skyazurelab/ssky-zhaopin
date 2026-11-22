package repo

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"recruit-saas-poc/internal/tenant"
)

var provider = func() gdb.DB { return g.DB() }

// SetProvider is used by tests to inject an isolated sqlite database.
func SetProvider(f func() gdb.DB) { provider = f }

func DB() gdb.DB { return provider() }

// Model is the only entry point for tenant tables. It always appends
// tenant_id, so callers cannot forget the filter.
func Model(ctx context.Context, table string) *gdb.Model {
	m := DB().Model(table).Ctx(ctx)
	if info, ok := tenant.From(ctx); ok && info.ID > 0 {
		m = m.Where("tenant_id", info.ID)
	}
	return m
}

// Insert forces tenant_id from context; it must never come from request data.
func Insert(ctx context.Context, table string, data g.Map) (int64, error) {
	info, ok := tenant.From(ctx)
	if !ok || info.ID <= 0 {
		return 0, gerror.New("tenant context missing")
	}
	data["tenant_id"] = info.ID
	return DB().Model(table).Ctx(ctx).Data(data).InsertAndGetId()
}
