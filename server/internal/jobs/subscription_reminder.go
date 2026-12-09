package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"recruit/server/internal/reminder"
)

const subscriptionReminderJobName = "subscription-expiry-reminder"

// RegisterSubscriptionReminder 注册订阅到期提醒任务。
// 与租户生命周期任务共用 lifecycle.enabled 开关，默认每日 02:30 执行。
func RegisterSubscriptionReminder(ctx context.Context) error {
	if !configBool(ctx, "lifecycle.enabled", false) {
		g.Log().Info(ctx, "subscription reminder job disabled")
		return nil
	}

	pattern := configString(ctx, "lifecycle.subscriptionReminderCron", "0 30 2 * * *")
	if _, err := gcron.AddSingleton(ctx, pattern, func(ctx context.Context) {
		result, err := reminder.Run(ctx, time.Now().UTC(), reminder.Options{})
		if err != nil {
			g.Log().Errorf(ctx, "subscription reminder failed: %v", err)
			return
		}
		if result.Notified == 0 {
			return
		}
		g.Log().Infof(ctx, "subscription reminder: tenants=%d scanned=%d notified=%d skipped=%d channels=%v",
			result.Tenants, result.Scanned, result.Notified, result.Skipped, result.Channels)
		if hasExternalChannel(result.Channels) {
			// 短信/邮件/微信通道依赖服务商接入，当前只统计不投递。
			g.Log().Warning(ctx, "subscription reminder: external channels configured but no provider wired, inapp only")
		}
	}, subscriptionReminderJobName); err != nil {
		return fmt.Errorf("register subscription reminder job: %w", err)
	}
	return nil
}

func hasExternalChannel(channels map[string]int) bool {
	for channel, count := range channels {
		if count > 0 && channel != "inapp" {
			return true
		}
	}
	return false
}
