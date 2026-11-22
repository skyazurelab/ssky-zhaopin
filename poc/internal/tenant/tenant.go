package tenant

import (
	"context"
	"strconv"
)

type Info struct {
	ID   int64
	Code string
}

type ctxKey struct{}

func With(ctx context.Context, info Info) context.Context {
	return context.WithValue(ctx, ctxKey{}, info)
}

func From(ctx context.Context) (Info, bool) {
	info, ok := ctx.Value(ctxKey{}).(Info)
	return info, ok
}

// Key builds a tenant-scoped cache/queue key: t{tid}:{suffix}.
func Key(ctx context.Context, suffix string) string {
	info, ok := From(ctx)
	if !ok || info.ID <= 0 {
		return "t0:" + suffix
	}
	return "t" + strconv.FormatInt(info.ID, 10) + ":" + suffix
}
