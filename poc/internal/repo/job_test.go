package repo_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"recruit-saas-poc/internal/repo"
	"recruit-saas-poc/internal/tenant"
)

func newDB(t *testing.T) gdb.DB {
	t.Helper()
	db, err := gdb.New(gdb.ConfigNode{
		Type: "sqlite",
		Link: fmt.Sprintf("sqlite::@file(%s)", filepath.Join(t.TempDir(), "test.db")),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	t.Cleanup(func() { _ = db.Close(ctx) })
	for _, s := range []string{
		`CREATE TABLE tenant (id INTEGER PRIMARY KEY, code TEXT UNIQUE, name TEXT, domain TEXT UNIQUE)`,
		`CREATE TABLE job (id INTEGER PRIMARY KEY AUTOINCREMENT, tenant_id INTEGER, title TEXT, created_at INTEGER)`,
	} {
		if _, err = db.Exec(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	repo.SetProvider(func() gdb.DB { return db })
	return db
}

func ctxFor(id int64, code string) context.Context {
	return tenant.With(context.Background(), tenant.Info{ID: id, Code: code})
}

func TestTenantIsolation(t *testing.T) {
	newDB(t)
	ctxA := ctxFor(1, "default")
	ctxB := ctxFor(2, "acme")

	if _, err := repo.CreateJob(ctxA, "A 的职位"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateJob(ctxB, "B 的职位"); err != nil {
		t.Fatal(err)
	}

	jobsA, err := repo.ListJobs(ctxA)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobsA) != 1 || jobsA[0].Title != "A 的职位" {
		t.Fatalf("tenant A leaked: %+v", jobsA)
	}

	jobsB, _ := repo.ListJobs(ctxB)
	if len(jobsB) != 1 || jobsB[0].Title != "B 的职位" {
		t.Fatalf("tenant B leaked: %+v", jobsB)
	}

	other, err := repo.GetJob(ctxA, jobsB[0].Id)
	if err != nil {
		t.Fatal(err)
	}
	if other != nil {
		t.Fatalf("cross-tenant read succeeded: %+v", other)
	}
}

func TestInsertRequiresTenant(t *testing.T) {
	newDB(t)
	if _, err := repo.CreateJob(context.Background(), "无租户"); err == nil {
		t.Fatal("expected error without tenant context")
	}
}
