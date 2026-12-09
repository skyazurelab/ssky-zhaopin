package jobs

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"recruit/server/internal/consts"
	"recruit/server/internal/metrics"
	orderrepo "recruit/server/internal/repository/order"
	platformrepo "recruit/server/internal/repository/platform"
	tenantctx "recruit/server/internal/tenant"
)

const (
	quotaUsageJobName    = "package-quota-usage"
	quotaTenantPageSize  = 200
	quotaUsageTimeLayout = "2006-01-02 15:04:05"
)

// quotaUsageResources 与套餐订阅快照中的五类配额保持一致。
var quotaUsageResources = []string{"job_post", "job_refresh", "resume_view", "boost", "member"}

// QuotaUsageResult 是一次采集的汇总。
type QuotaUsageResult struct {
	Tenants       int `json:"tenants"`
	Subscriptions int `json:"subscriptions"`
}

// RegisterQuotaUsageCollector 注册套餐配额 gauge 采集任务。
// 仅在 metrics.enabled=true 时启用：默认每 10 分钟按租户扫描生效订阅并刷新
// package_quota_usage_ratio，进程启动时先同步执行一次，保证重启后指标立即有值。
func RegisterQuotaUsageCollector(ctx context.Context) error {
	if !configBool(ctx, "metrics.enabled", false) {
		g.Log().Info(ctx, "package quota usage collector disabled")
		return nil
	}
	run := func(ctx context.Context) {
		result, err := CollectQuotaUsage(ctx, time.Now().UTC())
		if err != nil {
			g.Log().Errorf(ctx, "package quota usage collect failed: %v", err)
			return
		}
		g.Log().Infof(ctx, "package quota usage snapshot: tenants=%d subscriptions=%d",
			result.Tenants, result.Subscriptions)
	}
	pattern := configString(ctx, "metrics.quotaUsageCron", "0 */10 * * * *")
	if _, err := gcron.AddSingleton(ctx, pattern, run, quotaUsageJobName); err != nil {
		return fmt.Errorf("register package quota usage job: %w", err)
	}
	go run(context.Background())
	return nil
}

// CollectQuotaUsage 扫描正常租户下所有生效订阅，刷新 package_quota_usage_ratio。
//
// gauge 只有 tenant+resource 两个标签，同租户多家企业订阅时取使用率最高的一条，
// 让「使用率 > 0.8」告警能覆盖任一企业。租户没有生效订阅时清除旧快照。
func CollectQuotaUsage(ctx context.Context, now time.Time) (QuotaUsageResult, error) {
	result := QuotaUsageResult{}
	tenants, err := activeTenants(ctx)
	if err != nil {
		return result, err
	}
	result.Tenants = len(tenants)
	nowStr := now.UTC().Format(quotaUsageTimeLayout)

	for _, tenant := range tenants {
		tctx := tenantctx.With(ctx, tenantctx.Info{
			ID: tenant.ID, Code: tenant.Code, Name: tenant.Name, Status: tenant.Status,
		})
		rows, err := orderrepo.ListActiveSubscriptionUsage(tctx, nowStr)
		if err != nil {
			return result, fmt.Errorf("tenant %s: list active subscriptions: %w", tenant.Code, err)
		}
		result.Subscriptions += len(rows)
		if len(rows) == 0 {
			for _, resource := range quotaUsageResources {
				metrics.DeletePackageQuotaUsage(tenant.Code, resource)
			}
			continue
		}
		companyIDs := make([]int64, 0, len(rows))
		for _, row := range rows {
			companyIDs = append(companyIDs, row.CompanyID)
		}
		members, err := orderrepo.CountActiveMembersByCompanies(tctx, companyIDs)
		if err != nil {
			return result, fmt.Errorf("tenant %s: count active members: %w", tenant.Code, err)
		}
		worst := worstQuotaUsage(rows, members)
		metrics.SetPackageQuotaUsage(tenant.Code, "job_post", worst.JobPostUsed, worst.JobPostLimit)
		metrics.SetPackageQuotaUsage(tenant.Code, "job_refresh", worst.JobRefreshUsed, worst.JobRefreshLimit)
		metrics.SetPackageQuotaUsage(tenant.Code, "resume_view", worst.ResumeViewUsed, worst.ResumeViewLimit)
		metrics.SetPackageQuotaUsage(tenant.Code, "boost", worst.BoostUsed, worst.BoostLimit)
		metrics.SetPackageQuotaUsage(tenant.Code, "member", members[worst.CompanyID], worst.MemberLimit)
	}
	return result, nil
}

func worstQuotaUsage(rows []orderrepo.SubscriptionQuotaUsage, members map[int64]int) orderrepo.SubscriptionQuotaUsage {
	worst := rows[0]
	best := math.Inf(-1)
	for _, row := range rows {
		ratio := math.Max(
			math.Max(quotaRatio(row.JobPostUsed, row.JobPostLimit), quotaRatio(row.JobRefreshUsed, row.JobRefreshLimit)),
			math.Max(
				math.Max(quotaRatio(row.ResumeViewUsed, row.ResumeViewLimit), quotaRatio(row.BoostUsed, row.BoostLimit)),
				quotaRatio(members[row.CompanyID], row.MemberLimit),
			),
		)
		if ratio > best {
			best = ratio
			worst = row
		}
	}
	return worst
}

func quotaRatio(used, limit int) float64 {
	if limit <= 0 {
		return 0
	}
	return float64(used) / float64(limit)
}

type activeTenant struct {
	ID     int64
	Code   string
	Name   string
	Status string
}

func activeTenants(ctx context.Context) ([]activeTenant, error) {
	out := make([]activeTenant, 0)
	for page := 1; ; page++ {
		rows, total, err := platformrepo.ListTenants(ctx, platformrepo.TenantFilter{
			Status:   consts.TenantStatusActive,
			Page:     page,
			PageSize: quotaTenantPageSize,
		})
		if err != nil {
			return nil, fmt.Errorf("list tenants: %w", err)
		}
		for _, row := range rows {
			out = append(out, activeTenant{ID: row.ID, Code: row.Code, Name: row.Name, Status: row.Status})
		}
		if len(rows) < quotaTenantPageSize || len(out) >= total {
			return out, nil
		}
	}
}
