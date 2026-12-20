package catalog

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/dialect"
	"recruit/server/internal/model"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
)

// FavoriteRow 是 favorite 表的分页读取行。职位摘要由 service 批量补齐。
type FavoriteRow struct {
	ID        int64  `orm:"id"`
	TargetID  int64  `orm:"target_id"`
	CreatedAt string `orm:"created_at"`
}

// FavoriteListFilter 是收藏列表的下推条件。
type FavoriteListFilter struct {
	Keyword  string
	CityCode string
	Page     int
	PageSize int
}

// favoriteBase 返回当前用户 job 类型收藏的带租户作用域查询。
func favoriteBase(ctx context.Context, userID int64) *gdb.Model {
	return tenantrepo.Model(ctx, "favorite").Ctx(ctx).
		Where("user_id", userID).
		Where("favorite_type", "job")
}

// applyFavoriteJobFilter 把 keyword/city_code 下推到职位子查询。
// 软删职位不返回，total 与列表使用完全相同的条件。
func applyFavoriteJobFilter(ctx context.Context, m *gdb.Model, f FavoriteListFilter) *gdb.Model {
	d := dialect.ForDB(tenantrepo.DB())
	jobSubquery := "SELECT " + d.Quote("id") + " FROM " + d.Quote("job") +
		" WHERE " + d.Quote("tenant_id") + " = ? AND " + d.Quote("deleted_at") + " IS NULL"
	// 软删职位不再展示：列表与 total 必须用同一条件，否则分页页数会虚高。
	m = m.Where(d.Quote("target_id")+" IN ("+jobSubquery+")", tenantctx.ID(ctx))
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		m = m.Where(
			d.Quote("target_id")+" IN ("+jobSubquery+" AND "+d.Like("title")+")",
			tenantctx.ID(ctx), like,
		)
	}
	if cityCode := strings.TrimSpace(f.CityCode); cityCode != "" {
		m = m.Where(
			d.Quote("target_id")+" IN ("+jobSubquery+" AND "+d.Quote("city_code")+" = ?)",
			tenantctx.ID(ctx), cityCode,
		)
	}
	return m
}

// ListFavorites 在 favorite 表分页并按收藏时间倒序，返回本页记录与总数。
func ListFavorites(ctx context.Context, userID int64, f FavoriteListFilter) ([]FavoriteRow, int, error) {
	total, err := applyFavoriteJobFilter(ctx, favoriteBase(ctx, userID), f).Count()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []FavoriteRow{}, 0, nil
	}

	rows := make([]FavoriteRow, 0, f.PageSize)
	err = applyFavoriteJobFilter(ctx, favoriteBase(ctx, userID), f).
		Fields("id", "target_id", "created_at").
		Order("created_at DESC, id DESC").
		Page(f.Page, f.PageSize).
		Scan(&rows)
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// FavoriteJobExists 判断职位是否可收藏：存在、未软删、非草稿且属于当前租户。
// 跨租户由 tenantrepo.Model 的 tenant_id 条件自动排除。
func FavoriteJobExists(ctx context.Context, jobID int64) (bool, error) {
	count, err := tenantrepo.Model(ctx, "job").Ctx(ctx).
		Where("id", jobID).
		WhereNot("status", model.JobStatusDraft).
		WhereNull("deleted_at").
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// FavoriteExists 判断当前用户是否已收藏该职位。
func FavoriteExists(ctx context.Context, userID, jobID int64) (bool, error) {
	count, err := favoriteBase(ctx, userID).Where("target_id", jobID).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddFavorite 幂等写入收藏。唯一键冲突时以“已存在”处理，不产生重复行。
func AddFavorite(ctx context.Context, userID, jobID int64) error {
	exists, err := FavoriteExists(ctx, userID, jobID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	now := time.Now().UTC().Format(dbTimeLayout)
	_, err = tenantrepo.Model(ctx, "favorite").Ctx(ctx).Data(g.Map{
		"user_id":       userID,
		"favorite_type": "job",
		"target_id":     jobID,
		"created_at":    now,
		"updated_at":    now,
	}).Insert()
	if err == nil {
		return nil
	}
	// 并发下另一个请求可能已插入：唯一键冲突后复查一次，已存在即视为成功。
	if exists, checkErr := FavoriteExists(ctx, userID, jobID); checkErr == nil && exists {
		return nil
	}
	return err
}

// RemoveFavorite 删除当前用户对该职位的收藏，返回实际影响行数；未收藏返回 0。
func RemoveFavorite(ctx context.Context, userID, jobID int64) (int64, error) {
	result, err := tenantrepo.Model(ctx, "favorite").Ctx(ctx).
		Where("user_id", userID).
		Where("favorite_type", "job").
		Where("target_id", jobID).
		Delete()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "%", `\%`)
	value = strings.ReplaceAll(value, "_", `\_`)
	return value
}
