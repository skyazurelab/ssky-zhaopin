// Package jobs 注册进程内定时任务。任务只做幂等推进，失败只记日志，不阻塞 HTTP 服务。
package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"recruit/server/internal/lifecycle"
)

const (
	advanceJobName = "tenant-lifecycle-advance"
	archiveJobName = "tenant-lifecycle-archive"
)

// RegisterTenantLifecycle 按配置注册租户状态推进任务。
// 默认关闭，生产在 config.yaml 设置 lifecycle.enabled: true 后生效。
func RegisterTenantLifecycle(ctx context.Context) error {
	if !configBool(ctx, "lifecycle.enabled", false) {
		g.Log().Info(ctx, "tenant lifecycle jobs disabled")
		return nil
	}

	advancePattern := configString(ctx, "lifecycle.advanceCron", "0 0 2 * * *")
	if _, err := gcron.AddSingleton(ctx, advancePattern, func(ctx context.Context) {
		result, err := lifecycle.AdvanceSubscriptions(ctx, time.Now().UTC(), lifecycle.Options{})
		if err != nil {
			g.Log().Errorf(ctx, "tenant lifecycle advance failed: %v", err)
			return
		}
		if result.Changed() > 0 {
			g.Log().Infof(ctx, "tenant lifecycle advance: to_grace=%d to_frozen=%d",
				len(result.ToGrace), len(result.ToFrozen))
		}
	}, advanceJobName); err != nil {
		return fmt.Errorf("register tenant lifecycle advance job: %w", err)
	}

	archivePattern := configString(ctx, "lifecycle.archiveCron", "0 0 3 * * *")
	if _, err := gcron.AddSingleton(ctx, archivePattern, func(ctx context.Context) {
		result, err := lifecycle.ArchiveTenants(ctx, time.Now().UTC(), lifecycle.Options{})
		if err != nil {
			g.Log().Errorf(ctx, "tenant lifecycle archive failed: %v", err)
			return
		}
		if len(result.Archived) > 0 {
			g.Log().Infof(ctx, "tenant lifecycle archive: archived=%d", len(result.Archived))
		}
	}, archiveJobName); err != nil {
		return fmt.Errorf("register tenant lifecycle archive job: %w", err)
	}
	return nil
}

func configBool(ctx context.Context, key string, def bool) bool {
	value, err := g.Cfg().Get(ctx, key, def)
	if err != nil || value == nil || value.IsNil() {
		return def
	}
	return value.Bool()
}

func configString(ctx context.Context, key, def string) string {
	value, err := g.Cfg().Get(ctx, key, def)
	if err != nil || value == nil || value.IsNil() {
		return def
	}
	text := value.String()
	if text == "" {
		return def
	}
	return text
}
