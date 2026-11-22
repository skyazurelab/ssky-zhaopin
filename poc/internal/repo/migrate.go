package repo

import (
	"context"
	"os"

	"github.com/gogf/gf/v2/frame/g"
)

func Migrate(ctx context.Context) error {
	if err := os.MkdirAll("data", 0o755); err != nil {
		return err
	}
	db := DB()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS tenant (
			id INTEGER PRIMARY KEY,
			code TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			domain TEXT NOT NULL UNIQUE
		)`,
		`CREATE TABLE IF NOT EXISTS job (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_job_tenant ON job(tenant_id, id)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(ctx, s); err != nil {
			return err
		}
	}
	count, err := db.Model("tenant").Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if _, err = db.Model("tenant").Data(g.List{
		{"id": 1, "code": "default", "name": "默认租户", "domain": "localhost"},
		{"id": 2, "code": "acme", "name": "Acme 集团", "domain": "acme.local"},
	}).Insert(); err != nil {
		return err
	}
	_, err = db.Model("job").Data(g.List{
		{"tenant_id": 1, "title": "Go 后端工程师", "created_at": 1},
		{"tenant_id": 1, "title": "前端工程师", "created_at": 2},
		{"tenant_id": 2, "title": "产品经理", "created_at": 3},
	}).Insert()
	return err
}
