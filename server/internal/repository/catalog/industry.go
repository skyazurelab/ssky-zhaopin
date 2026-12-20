package catalog

import (
	"context"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
)

// Industry 是全局行业表的读取行。行业表没有 tenant_id，必须直接走 tenantrepo.DB()。
type Industry struct {
	ID   int64  `orm:"id"`
	Name string `orm:"name"`
	Sort int    `orm:"sort"`
}

// JobCategory 是全局职位分类表的读取行。分类表没有 tenant_id。
type JobCategory struct {
	ID       int64  `orm:"id"`
	ParentID int64  `orm:"parent_id"`
	Name     string `orm:"name"`
	Icon     string `orm:"icon"`
	Sort     int    `orm:"sort"`
}

type companyIndustryRow struct {
	ID         int64 `orm:"id"`
	IndustryID int64 `orm:"industry_id"`
}

type companyJobCount struct {
	CompanyID int64 `orm:"company_id"`
	JobCount  int   `orm:"job_count"`
}

type categoryJobCount struct {
	CategoryID int64 `orm:"category_id"`
	JobCount   int   `orm:"job_count"`
}

// ListIndustries 读取启用的行业，按 sort 升序；状态过滤在 SQL 完成。
func ListIndustries(ctx context.Context) ([]Industry, error) {
	rows := make([]Industry, 0)
	err := tenantrepo.DB().Model("industry").Ctx(ctx).
		Fields("id", "name", "sort").
		Where("status", "enabled").
		Order("sort ASC, id ASC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// IndustryJobCounts 统计每个行业下当前租户的在招职位数。
//
// 分两步取数再在内存里累加：先取本租户 active 企业到行业的映射，再取本租户
// 按企业分组的在招职位数。company 与 job 都带 tenant_id，跨库 JOIN 语法也有差异，
// 拆开查询既避免跨租户串数据，也免去方言问题。
func IndustryJobCounts(ctx context.Context) (map[int64]int, error) {
	companies := make([]companyIndustryRow, 0)
	err := tenantrepo.Model(ctx, "company").Ctx(ctx).
		Fields("id", "industry_id").
		Where("status", "active").
		Scan(&companies)
	if err != nil {
		return nil, err
	}

	counts := make(map[int64]int)
	if len(companies) == 0 {
		return counts, nil
	}

	industryOf := make(map[int64]int64, len(companies))
	for _, row := range companies {
		industryOf[row.ID] = row.IndustryID
	}

	jobs := make([]companyJobCount, 0)
	d := dialect.ForDB(tenantrepo.DB())
	err = tenantrepo.Model(ctx, "job").Ctx(ctx).
		Fields("company_id", "COUNT(*) AS "+d.Quote("job_count")).
		Where("status", model.JobStatusPublished).
		WhereNull("deleted_at").
		Group("company_id").
		Scan(&jobs)
	if err != nil {
		return nil, err
	}
	for _, row := range jobs {
		industryID, ok := industryOf[row.CompanyID]
		if !ok || industryID <= 0 {
			continue
		}
		counts[industryID] += row.JobCount
	}
	return counts, nil
}

// ListJobCategories 读取启用的职位分类，按 parent_id、sort 升序，供 service 组树。
func ListJobCategories(ctx context.Context) ([]JobCategory, error) {
	rows := make([]JobCategory, 0)
	err := tenantrepo.DB().Model("job_category").Ctx(ctx).
		Fields("id", "parent_id", "name", "icon", "sort").
		Where("status", "enabled").
		Order("parent_id ASC, sort ASC, id ASC").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// JobCategoryJobCounts 一次 GROUP BY category_id 取各分类直属的在招职位数。
// 祖先分类的累计值由 service 在内存中向上求和，避免逐分类查库。
func JobCategoryJobCounts(ctx context.Context) (map[int64]int, error) {
	rows := make([]categoryJobCount, 0)
	d := dialect.ForDB(tenantrepo.DB())
	err := tenantrepo.Model(ctx, "job").Ctx(ctx).
		Fields("category_id", "COUNT(*) AS "+d.Quote("job_count")).
		Where("status", model.JobStatusPublished).
		WhereNull("deleted_at").
		Group("category_id").
		Scan(&rows)
	if err != nil {
		return nil, err
	}

	counts := make(map[int64]int, len(rows))
	for _, row := range rows {
		counts[row.CategoryID] = row.JobCount
	}
	return counts, nil
}
