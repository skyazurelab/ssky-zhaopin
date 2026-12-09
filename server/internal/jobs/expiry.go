package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"recruit/server/internal/expiry"
)

const subscriptionExpiryJobName = "company-subscription-expiry"

// RegisterSubscriptionExpiry 注册套餐订阅过期落库任务。
// 与租户生命周期任务共用 lifecycle.enabled 开关，默认每日 00:10 执行。
func RegisterSubscriptionExpiry(ctx context.Context) error {
	if !configBool(ctx, "lifecycle.enabled", false) {
		g.Log().Info(ctx, "subscription expiry job disabled")
		return nil
	}
	batch := configInt(ctx, "lifecycle.subscriptionExpiryBatch", 200)
	pattern := configString(ctx, "lifecycle.subscriptionExpiryCron", "0 10 0 * * *")
	if _, err := gcron.AddSingleton(ctx, pattern, func(ctx context.Context) {
		result, err := expiry.Subscriptions(ctx, g.DB(), time.Now().UTC(), expiry.Options{Batch: batch})
		if err != nil {
			g.Log().Errorf(ctx, "subscription expiry failed: %v", err)
			return
		}
		if result.Expired == 0 {
			return
		}
		g.Log().Infof(ctx, "subscription expiry: expired=%d", result.Expired)
	}, subscriptionExpiryJobName); err != nil {
		return fmt.Errorf("register subscription expiry job: %w", err)
	}
	return nil
}
