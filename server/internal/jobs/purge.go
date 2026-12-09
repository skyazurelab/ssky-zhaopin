package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"recruit/server/internal/purge"
)

const purgeJobName = "job-post-purge"

// RegisterPurgeJob 注册软删职位物理清理任务。
// 与租户生命周期任务共用 lifecycle.enabled 开关，默认每日 04:00 执行。
func RegisterPurgeJob(ctx context.Context) error {
	if !configBool(ctx, "lifecycle.enabled", false) {
		g.Log().Info(ctx, "job post purge disabled")
		return nil
	}
	days := configInt(ctx, "lifecycle.purgeRetentionDays", 90)
	batch := configInt(ctx, "lifecycle.purgeBatch", 200)
	pattern := configString(ctx, "lifecycle.purgeCron", "0 0 4 * * *")
	if _, err := gcron.AddSingleton(ctx, pattern, func(ctx context.Context) {
		result, err := purge.JobPosts(ctx, g.DB(), time.Now().UTC(), purge.Options{Days: days, Batch: batch})
		if err != nil {
			g.Log().Errorf(ctx, "job post purge failed: %v", err)
			return
		}
		if result.Deleted == 0 && result.Skipped == 0 {
			return
		}
		g.Log().Infof(ctx, "job post purge: deleted=%d skipped=%d", result.Deleted, result.Skipped)
		if result.Skipped > 0 {
			g.Log().Warningf(ctx, "job post purge: %d expired jobs kept because they have applications", result.Skipped)
		}
	}, purgeJobName); err != nil {
		return fmt.Errorf("register job post purge job: %w", err)
	}
	return nil
}

func configInt(ctx context.Context, key string, def int) int {
	value, err := g.Cfg().Get(ctx, key, def)
	if err != nil || value == nil || value.IsNil() {
		return def
	}
	if parsed := value.Int(); parsed != 0 {
		return parsed
	}
	return def
}
