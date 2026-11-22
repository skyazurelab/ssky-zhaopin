package home

import (
	"context"
	"strings"
	"sync"
	"time"

	apihome "recruit/server/api/v1/home"
	"recruit/server/api/v1/jobposts"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	"recruit/server/internal/modules/jobpost"
	"recruit/server/internal/modules/notification"
	repo "recruit/server/internal/repository/home"
)

// blockTimeout 是单个区块的取数上限；超时按降级处理，不阻塞首屏。
const blockTimeout = 800 * time.Millisecond

// dbTimeLayout 与库内 datetime 列一致：UTC、秒级。
const dbTimeLayout = "2006-01-02 15:04:05"

var cst = time.FixedZone("CST", 8*3600)

// Service 负责首页聚合：并行取数、单区块降级、登录态附加未读数。
type Service struct {
	jobs          *jobpost.Service
	notifications *notification.Service
}

// NewService 创建服务。
func NewService() *Service {
	return &Service{jobs: jobpost.NewService(), notifications: notification.NewService()}
}

// Get 返回首页聚合数据。任一区块失败时该区块返回空数组并记入 degraded。
func (s *Service) Get(ctx context.Context, cityCode string, jobLimit, articleLimit int) (*apihome.HomeResult, error) {
	result := &apihome.HomeResult{
		Banners:        make([]apihome.BannerBrief, 0),
		QuickEntries:   defaultQuickEntries(),
		Categories:     make([]jobposts.CategoryBrief, 0),
		RecommendJobs:  make([]jobposts.JobSummary, 0),
		LatestArticles: make([]apihome.ArticleBrief, 0),
		Notices:        make([]apihome.NoticeBrief, 0),
		Degraded:       make([]string, 0),
		ServerTime:     time.Now().In(cst).Format(time.RFC3339),
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	run := func(name string, fn func(context.Context) error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			blockCtx, cancel := context.WithTimeout(ctx, blockTimeout)
			defer cancel()
			if err := fn(blockCtx); err != nil {
				mu.Lock()
				result.Degraded = append(result.Degraded, name)
				mu.Unlock()
			}
		}()
	}

	run("banners", func(ctx context.Context) error {
		rows, err := repo.ListBanners(ctx)
		if err != nil {
			return err
		}
		list := make([]apihome.BannerBrief, 0, len(rows))
		for _, row := range rows {
			item := apihome.BannerBrief{
				ID:       row.ID,
				ImageURL: row.ImageURL,
				LinkType: row.LinkType,
				Sort:     row.Sort,
			}
			if title := strings.TrimSpace(row.Title); title != "" {
				item.Title = &title
			}
			if value := strings.TrimSpace(row.LinkValue); value != "" {
				item.LinkValue = &value
			}
			list = append(list, item)
		}
		mu.Lock()
		result.Banners = list
		mu.Unlock()
		return nil
	})

	run("categories", func(ctx context.Context) error {
		rows, err := repo.ListTopCategories(ctx)
		if err != nil {
			return err
		}
		list := make([]jobposts.CategoryBrief, 0, len(rows))
		for _, row := range rows {
			list = append(list, jobposts.CategoryBrief{ID: row.ID, Name: row.Name})
		}
		mu.Lock()
		result.Categories = list
		mu.Unlock()
		return nil
	})

	run("recommend_jobs", func(ctx context.Context) error {
		list, err := s.jobs.List(ctx, jobpost.ListFilter{
			Public:   true,
			CityCode: cityCode,
			PageSize: jobLimit,
		})
		if err != nil {
			return err
		}
		mu.Lock()
		result.RecommendJobs = list.List
		mu.Unlock()
		return nil
	})

	run("latest_articles", func(ctx context.Context) error {
		rows, err := repo.ListLatestArticles(ctx, articleLimit)
		if err != nil {
			return err
		}
		list := make([]apihome.ArticleBrief, 0, len(rows))
		for _, row := range rows {
			item := apihome.ArticleBrief{
				ID:          row.ID,
				Title:       row.Title,
				PublishedAt: formatDBTime(row.PublishedAt),
			}
			if summary := strings.TrimSpace(row.Summary); summary != "" {
				item.Summary = &summary
			}
			if cover := strings.TrimSpace(row.CoverURL); cover != "" {
				item.CoverURL = &cover
			}
			list = append(list, item)
		}
		mu.Lock()
		result.LatestArticles = list
		mu.Unlock()
		return nil
	})

	run("notices", func(ctx context.Context) error {
		rows, err := repo.ListNotices(ctx, 5)
		if err != nil {
			return err
		}
		list := make([]apihome.NoticeBrief, 0, len(rows))
		for _, row := range rows {
			list = append(list, apihome.NoticeBrief{
				ID:          row.ID,
				Title:       row.Title,
				PublishedAt: formatDBTime(row.PublishedAt),
				IsPinned:    row.IsPinned == 1,
			})
		}
		mu.Lock()
		result.Notices = list
		mu.Unlock()
		return nil
	})

	run("unread_notification_count", func(ctx context.Context) error {
		principal, ok := authn.PrincipalFrom(ctx)
		if !ok || principal.Scope != consts.ScopeApp {
			// 未登录或非求职者：保持 null，不算降级。
			return nil
		}
		count, err := s.notifications.UnreadCount(ctx)
		if err != nil {
			return err
		}
		unread := count.UnreadTotal
		mu.Lock()
		result.UnreadNotificationCount = &unread
		mu.Unlock()
		return nil
	})

	wg.Wait()
	return result, nil
}

// defaultQuickEntries 生成首页快捷入口。
// 当前没有配置表，先按用工类型静态生成；后续接配置表时只改这里。
func defaultQuickEntries() []apihome.QuickEntry {
	return []apihome.QuickEntry{
		{Code: "full_time", Label: "全职", Path: "/jobs?employment_type=full_time"},
		{Code: "part_time", Label: "兼职", Path: "/jobs?employment_type=part_time"},
		{Code: "internship", Label: "实习", Path: "/jobs?employment_type=internship"},
	}
}

// formatDBTime 把库内 UTC 时间转成 RFC3339（+08:00）。
func formatDBTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC)
	if err != nil {
		if fallback, parseErr := time.Parse(time.RFC3339, value); parseErr == nil {
			return fallback.In(cst).Format(time.RFC3339)
		}
		return value
	}
	return parsed.In(cst).Format(time.RFC3339)
}
