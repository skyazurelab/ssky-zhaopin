// Package reminder 负责订阅到期提醒。
//
// 每日扫描「7 / 3 / 1 天后到期」的企业订阅，按租户的通知模板渲染标题与正文，
// 写入 notice + user_notice（站内信）。同一订阅的同一提醒节点只写一次：
// user_notice 用 link_type=subscription、link_value=<订阅ID>:<剩余天数> 做幂等标记。
//
// 注意：这里直接写表，不走 notification.Send 的全量/定时分支——该分支只把请求
// 放进 gcache 并返回 task_id，不落库，无法承载定时提醒。
package reminder

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"recruit/server/internal/consts"
	notifyrepo "recruit/server/internal/repository/notification"
	orderrepo "recruit/server/internal/repository/order"
	platformrepo "recruit/server/internal/repository/platform"
	tenantctx "recruit/server/internal/tenant"
)

const (
	// TemplateCode 是订阅到期提醒使用的模板编码。
	TemplateCode = "subscription_expiring"

	receiverCompanyUser  = "company_user"
	bizTypeOrder         = "order"
	linkTypeSubscription = "subscription"
	statusPublished      = "published"
	targetCompany        = 3

	dbLayout       = "2006-01-02 15:04:05"
	dayLayout      = "2006-01-02"
	tenantPageSize = 200

	defaultTitle = "企业套餐{{days}}天后到期"
	defaultBody  = "贵企业「{{company}}」订阅的「{{package}}」将于 {{end_date}} 到期（剩余 {{days}} 天）。到期后职位发布、简历查看等配额将停止使用，请及时续费。"
)

var variablePattern = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_]+)\s*\}\}`)

// Options 控制一次提醒扫描。
type Options struct {
	// DryRun 只统计不写库。
	DryRun bool
	// Days 是提醒节点（距到期天数），默认 7/3/1。
	Days []int
	// TemplateCode 覆盖默认模板编码，测试或特殊租户可用。
	TemplateCode string
}

func (o Options) normalize() Options {
	if len(o.Days) == 0 {
		o.Days = []int{7, 3, 1}
	}
	if o.TemplateCode == "" {
		o.TemplateCode = TemplateCode
	}
	return o
}

// Result 是一次提醒扫描的汇总。
type Result struct {
	Tenants  int            `json:"tenants"`
	Scanned  int            `json:"scanned"`
	Notified int            `json:"notified"`
	Skipped  int            `json:"skipped"`
	Channels map[string]int `json:"channels"`
}

// Run 执行一次提醒扫描。now 由调用方传入，便于测试与补跑。
func Run(ctx context.Context, now time.Time, opts Options) (Result, error) {
	opts = opts.normalize()
	now = now.UTC()
	result := Result{Channels: map[string]int{}}

	tenants, err := listActiveTenants(ctx)
	if err != nil {
		return result, err
	}
	result.Tenants = len(tenants)

	for _, tenant := range tenants {
		tctx := tenantctx.With(ctx, tenantctx.Info{
			ID: tenant.ID, Code: tenant.Code, Name: tenant.Name, Status: tenant.Status,
		})
		templates, err := loadTemplates(tctx, opts.TemplateCode)
		if err != nil {
			return result, fmt.Errorf("tenant %s: list templates: %w", tenant.Code, err)
		}
		titleTpl, bodyTpl := pickTemplate(templates)

		for _, days := range opts.Days {
			day := now.AddDate(0, 0, days).Format(dayLayout)
			subs, err := orderrepo.ListSubscriptionsEndingOn(tctx, day)
			if err != nil {
				return result, fmt.Errorf("tenant %s: list subscriptions ending on %s: %w", tenant.Code, day, err)
			}
			for _, sub := range subs {
				result.Scanned++
				owner, err := notifyrepo.FindOwnerCompanyUser(tctx, sub.CompanyID)
				if err != nil {
					return result, fmt.Errorf("tenant %s: find company %d owner: %w", tenant.Code, sub.CompanyID, err)
				}
				if owner == nil || owner.IsOwner != 1 {
					result.Skipped++
					continue
				}
				marker := reminderMarker(sub.ID, days)
				exists, err := notifyrepo.ExistsUserNoticeByLink(tctx, receiverCompanyUser, owner.ID, linkTypeSubscription, marker)
				if err != nil {
					return result, fmt.Errorf("tenant %s: check reminder %s: %w", tenant.Code, marker, err)
				}
				if exists {
					result.Skipped++
					continue
				}

				companyName, err := orderrepo.GetCompanyName(tctx, sub.CompanyID)
				if err != nil {
					return result, fmt.Errorf("tenant %s: company %d name: %w", tenant.Code, sub.CompanyID, err)
				}
				packageName := ""
				if packages, err := orderrepo.PackagesByIDs(tctx, []int64{sub.PackageID}); err != nil {
					return result, fmt.Errorf("tenant %s: package %d: %w", tenant.Code, sub.PackageID, err)
				} else if pkg, ok := packages[sub.PackageID]; ok {
					packageName = pkg.Name
				}
				vars := variables{
					Company: companyName,
					Package: packageName,
					Days:    days,
					EndDate: sub.EndAt,
				}
				title := render(titleTpl, vars)
				content := render(bodyTpl, vars)

				if !opts.DryRun {
					if err := writeReminder(tctx, now, owner.ID, marker, title, content); err != nil {
						return result, fmt.Errorf("tenant %s: write reminder %s: %w", tenant.Code, marker, err)
					}
				}
				result.Notified++
				for _, channel := range channelSet(templates) {
					result.Channels[channel]++
				}
			}
		}
	}
	return result, nil
}

func writeReminder(ctx context.Context, now time.Time, ownerID int64, marker, title, content string) error {
	nowStr := now.Format(dbLayout)
	_, err := notifyrepo.CreateBroadcastWithNotices(ctx, g.Map{
		"title":        title,
		"content":      content,
		"target_type":  targetCompany,
		"status":       statusPublished,
		"published_at": nowStr,
		"is_pinned":    0,
		"created_at":   nowStr,
		"updated_at":   nowStr,
	}, []g.Map{{
		"receiver_type": receiverCompanyUser,
		"receiver_id":   ownerID,
		"biz_type":      bizTypeOrder,
		"title":         title,
		"content":       content,
		"is_read":       0,
		"link_type":     linkTypeSubscription,
		"link_value":    marker,
		"created_at":    nowStr,
		"updated_at":    nowStr,
	}})
	return err
}

// reminderMarker 生成「订阅 + 提醒节点」的幂等标记，例如 12:3。
func reminderMarker(subscriptionID int64, days int) string {
	return strconv.FormatInt(subscriptionID, 10) + ":" + strconv.Itoa(days)
}

type variables struct {
	Company string
	Package string
	Days    int
	EndDate string
}

// render 替换 {{var}} 占位符；未知变量保持原样，便于运营发现拼写错误。
func render(tpl string, vars variables) string {
	if tpl == "" {
		return ""
	}
	return variablePattern.ReplaceAllStringFunc(tpl, func(token string) string {
		name := variablePattern.FindStringSubmatch(token)[1]
		switch name {
		case "company":
			return vars.Company
		case "package":
			return vars.Package
		case "days":
			return strconv.Itoa(vars.Days)
		case "end_date":
			return vars.EndDate
		}
		return token
	})
}

// pickTemplate 优先取启用的站内信模板，其次取任一启用模板，最后回落到内置文案。
func pickTemplate(templates []notifyrepo.Template) (string, string) {
	title, body := "", ""
	for _, tpl := range templates {
		if tpl.Channel == "inapp" && (tpl.Title != "" || tpl.Body != "") {
			title, body = tpl.Title, tpl.Body
			break
		}
	}
	if title == "" && body == "" {
		for _, tpl := range templates {
			if tpl.Title != "" || tpl.Body != "" {
				title, body = tpl.Title, tpl.Body
				break
			}
		}
	}
	if title == "" {
		title = defaultTitle
	}
	if body == "" {
		body = defaultBody
	}
	return title, body
}

// channelSet 返回本租户该模板启用的通道集合；未配置模板时只走站内信。
func channelSet(templates []notifyrepo.Template) []string {
	if len(templates) == 0 {
		return []string{"inapp"}
	}
	seen := make(map[string]bool, len(templates))
	out := make([]string, 0, len(templates))
	for _, tpl := range templates {
		if tpl.Channel == "" || seen[tpl.Channel] {
			continue
		}
		seen[tpl.Channel] = true
		out = append(out, tpl.Channel)
	}
	return out
}

func loadTemplates(ctx context.Context, code string) ([]notifyrepo.Template, error) {
	enabled := true
	return notifyrepo.ListTemplates(ctx, notifyrepo.TemplateFilter{Code: code, Enabled: &enabled})
}

// listActiveTenants 只提醒正常租户；归档、冻结、注销的租户不再推送。
func listActiveTenants(ctx context.Context) ([]tenantListItem, error) {
	out := make([]tenantListItem, 0)
	for page := 1; ; page++ {
		rows, total, err := platformrepo.ListTenants(ctx, platformrepo.TenantFilter{
			Status:   consts.TenantStatusActive,
			Page:     page,
			PageSize: tenantPageSize,
		})
		if err != nil {
			return nil, fmt.Errorf("list tenants: %w", err)
		}
		for _, row := range rows {
			out = append(out, tenantListItem{ID: row.ID, Code: row.Code, Name: row.Name, Status: row.Status})
		}
		if len(rows) < tenantPageSize || len(out) >= total {
			return out, nil
		}
	}
}

type tenantListItem struct {
	ID     int64
	Code   string
	Name   string
	Status string
}
