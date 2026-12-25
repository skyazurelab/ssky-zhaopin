package jobs_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/jobs"
	"recruit/server/internal/metrics"
	tenantrepo "recruit/server/internal/repository/tenant"
	"recruit/server/internal/testkit/dbtest"
)

func quotaTestDB(t *testing.T) gdb.DB {
	t.Helper()
	db := dbtest.Open(t)
	// MySQL / PostgreSQL 由真实 DDL 建好表结构，只有 sqlite 需要这里补建。
	if !dbtest.NeedsSchema() {
		return db
	}
	ddls := []string{
		`CREATE TABLE tenant (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL DEFAULT '', name TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active', deleted_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE package (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL DEFAULT '',
			code TEXT NOT NULL DEFAULT '', member_limit INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE company_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, company_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL DEFAULT '', password_hash TEXT NOT NULL DEFAULT '',
			mobile TEXT NOT NULL DEFAULT '',
			is_owner INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'active'
		)`,
		`CREATE TABLE company_package_order (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0, company_id INTEGER NOT NULL DEFAULT 0,
			package_id INTEGER NOT NULL DEFAULT 0, payment_order_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active', start_at DATETIME NULL, end_at DATETIME NULL,
			job_post_limit INTEGER NOT NULL DEFAULT 0, job_post_used INTEGER NOT NULL DEFAULT 0,
			job_refresh_limit INTEGER NOT NULL DEFAULT 0, job_refresh_used INTEGER NOT NULL DEFAULT 0,
			resume_view_limit INTEGER NOT NULL DEFAULT 0, resume_view_used INTEGER NOT NULL DEFAULT 0,
			boost_limit INTEGER NOT NULL DEFAULT 0, boost_used INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, ddl := range ddls {
		if _, err := db.Exec(context.Background(), ddl); err != nil {
			t.Fatalf("ddl: %v", err)
		}
	}
	return db
}

func seedQuota(t *testing.T, db gdb.DB) {
	t.Helper()
	ctx := context.Background()
	insert := func(table string, data g.Map) {
		t.Helper()
		if _, err := db.Model(table).Ctx(ctx).Unscoped().Data(data).Insert(); err != nil {
			t.Fatalf("insert %s: %v", table, err)
		}
	}
	insert("tenant", g.Map{"id": 1, "code": "tenant-a", "name": "甲租户", "status": "active"})
	insert("tenant", g.Map{"id": 2, "code": "tenant-b", "name": "乙租户", "status": "frozen"})
	insert("package", g.Map{"id": 3, "name": "标准版", "code": "standard", "member_limit": 4})

	subscription := func(id, tenantID, companyID int64, endAt string,
		jobPostLimit, jobPostUsed, jobRefreshLimit, jobRefreshUsed,
		resumeLimit, resumeUsed, boostLimit, boostUsed int) {
		t.Helper()
		insert("company_package_order", g.Map{
			"id": id, "tenant_id": tenantID, "company_id": companyID, "package_id": 3,
			"status": "active", "start_at": "2026-11-01 00:00:00", "end_at": endAt,
			"job_post_limit": jobPostLimit, "job_post_used": jobPostUsed,
			"job_refresh_limit": jobRefreshLimit, "job_refresh_used": jobRefreshUsed,
			"resume_view_limit": resumeLimit, "resume_view_used": resumeUsed,
			"boost_limit": boostLimit, "boost_used": boostUsed,
		})
	}
	// 企业 12 有两条未到期订阅，id 更大的 600 才是配额判定口径。
	subscription(598, 1, 12, "2027-02-01 00:00:00", 10, 10, 5, 1, 100, 2, 3, 3)
	subscription(600, 1, 12, "2027-01-01 00:00:00", 10, 9, 5, 1, 100, 2, 3, 3)
	subscription(601, 1, 13, "2027-01-01 00:00:00", 10, 2, 5, 0, 100, 10, 3, 0)
	// 企业 14 的订阅已过期，不参与采集。
	subscription(602, 1, 14, "2026-01-01 00:00:00", 10, 10, 5, 5, 100, 100, 3, 3)

	// username/password_hash 在真实 DDL 中是 NOT NULL 且无默认值；
	// mobile 默认空串且带 uk_tenant_id_mobile，逐条给不同值避免唯一键冲突。
	member := func(id, companyID int64, isOwner int) {
		t.Helper()
		insert("company_user", g.Map{
			"id": id, "tenant_id": 1, "company_id": companyID,
			"username": fmt.Sprintf("member%d", id), "password_hash": "x",
			"mobile":   fmt.Sprintf("139%08d", id),
			"is_owner": isOwner, "status": "active",
		})
	}
	member(900, 12, 1)
	member(901, 12, 0)
	member(902, 12, 0)
	member(903, 13, 0)
}

func TestCollectQuotaUsageRefreshesGauges(t *testing.T) {
	db := quotaTestDB(t)
	seedQuota(t, db)
	dbtest.SyncIdentity(t, db)
	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	metrics.Reset()
	t.Cleanup(metrics.Reset)

	now := time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)
	result, err := jobs.CollectQuotaUsage(context.Background(), now)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if result.Tenants != 1 || result.Subscriptions != 2 {
		t.Fatalf("result=%+v, want tenants=1 subscriptions=2", result)
	}

	text := metrics.Render()
	for _, want := range []string{
		`package_quota_usage_ratio{tenant="tenant-a",resource="job_post"} 0.9000`,
		`package_quota_usage_ratio{tenant="tenant-a",resource="job_refresh"} 0.2000`,
		`package_quota_usage_ratio{tenant="tenant-a",resource="resume_view"} 0.0200`,
		`package_quota_usage_ratio{tenant="tenant-a",resource="boost"} 1.0000`,
		`package_quota_usage_ratio{tenant="tenant-a",resource="member"} 0.5000`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("metrics missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, `tenant="tenant-b"`) {
		t.Fatalf("frozen tenant should not be collected:\n%s", text)
	}

	// 订阅全部过期后再次采集，旧快照应被清除。
	if _, err = db.Model("company_package_order").Ctx(context.Background()).Unscoped().
		Data(g.Map{"end_at": "2026-01-01 00:00:00"}).
		Where("tenant_id", 1).Update(); err != nil {
		t.Fatalf("expire subscriptions: %v", err)
	}
	result, err = jobs.CollectQuotaUsage(context.Background(), now)
	if err != nil {
		t.Fatalf("collect after expiry: %v", err)
	}
	if result.Subscriptions != 0 {
		t.Fatalf("subscriptions after expiry = %d, want 0", result.Subscriptions)
	}
	if text := metrics.Render(); strings.Contains(text, `tenant="tenant-a"`) {
		t.Fatalf("stale gauges not cleared:\n%s", text)
	}
}
