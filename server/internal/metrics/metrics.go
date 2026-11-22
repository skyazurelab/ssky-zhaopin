// Package metrics 提供进程内 Prometheus 文本指标，不引入额外依赖。
//
// 只记录 HTTP 请求这类低基数维度：租户、方法、路由模板、状态段。
// 路由模板取 ghttp.Request.Router.Uri，避免把 /orders/123 这类真实 ID 写进标签。
package metrics

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// bucketBounds 是请求耗时直方图的秒级边界。
var bucketBounds = [...]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.2, 0.3, 0.5, 0.8, 1, 2, 5}

type labelKey struct {
	Tenant string
	Method string
	Route  string
	Status string
}

type sample struct {
	buckets   [len(bucketBounds) + 1]atomic.Uint64
	sumMicros atomic.Uint64
	count     atomic.Uint64
}

var registry sync.Map // map[labelKey]*sample

type transitionKey struct {
	From string
	To   string
}

var transitionRegistry sync.Map // map[transitionKey]*atomic.Uint64

type paymentKey struct {
	Tenant  string
	Channel string
	Result  string
}

var paymentRegistry sync.Map // map[paymentKey]*atomic.Uint64

type quotaKey struct {
	Tenant   string
	Resource string
}

var quotaRegistry sync.Map // map[quotaKey]*atomic.Uint64

type quotaUsageKey struct {
	Tenant   string
	Resource string
}

type quotaUsageSample struct {
	used  atomic.Int64
	limit atomic.Int64
}

var quotaUsageRegistry sync.Map // map[quotaUsageKey]*quotaUsageSample

// Observe 记录一次请求。duration 为请求总耗时，status 为最终 HTTP 状态码。
func Observe(tenant, method, route string, status int, duration time.Duration) {
	if route == "" {
		route = "/unmatched"
	}
	key := labelKey{
		Tenant: nonEmpty(tenant, "unknown"),
		Method: strings.ToUpper(nonEmpty(method, "UNKNOWN")),
		Route:  route,
		Status: statusClass(status),
	}
	value, _ := registry.LoadOrStore(key, &sample{})
	item := value.(*sample)
	item.count.Add(1)
	item.sumMicros.Add(uint64(duration.Microseconds()))

	seconds := duration.Seconds()
	for index, bound := range bucketBounds {
		if seconds <= bound {
			// Prometheus histogram 的 bucket 是累计值：所有 le >= 实际耗时的桶都要 +1。
			for next := index; next < len(item.buckets); next++ {
				item.buckets[next].Add(1)
			}
			return
		}
	}
	item.buckets[len(bucketBounds)].Add(1)
}

// Render 输出 Prometheus 文本格式。输出顺序固定，便于测试与 diff。
func Render() string {
	keys := make([]labelKey, 0, 64)
	registry.Range(func(key, _ any) bool {
		keys = append(keys, key.(labelKey))
		return true
	})
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].Tenant < keys[j].Tenant ||
			(keys[i].Tenant == keys[j].Tenant && keys[i].Method < keys[j].Method) ||
			(keys[i].Tenant == keys[j].Tenant && keys[i].Method == keys[j].Method && keys[i].Route < keys[j].Route) ||
			(keys[i].Tenant == keys[j].Tenant && keys[i].Method == keys[j].Method && keys[i].Route == keys[j].Route && keys[i].Status < keys[j].Status)
	})

	var out strings.Builder
	out.WriteString("# HELP http_requests_total Total HTTP requests by tenant, route and status class.\n")
	out.WriteString("# TYPE http_requests_total counter\n")
	for _, key := range keys {
		item := load(key)
		out.WriteString("http_requests_total{")
		out.WriteString(labels(key))
		out.WriteString("} ")
		out.WriteString(strconv.FormatUint(item.count.Load(), 10))
		out.WriteString("\n")
	}

	out.WriteString("# HELP http_request_duration_seconds HTTP request latency.\n")
	out.WriteString("# TYPE http_request_duration_seconds histogram\n")
	for _, key := range keys {
		item := load(key)
		for index, bound := range bucketBounds {
			fmt.Fprintf(&out, "http_request_duration_seconds_bucket{%s,le=\"%g\"} %d\n",
				labels(key), bound, item.buckets[index].Load())
		}
		fmt.Fprintf(&out, "http_request_duration_seconds_bucket{%s,le=\"+Inf\"} %d\n",
			labels(key), item.buckets[len(bucketBounds)].Load())
		fmt.Fprintf(&out, "http_request_duration_seconds_sum{%s} %g\n",
			labels(key), float64(item.sumMicros.Load())/1e6)
		fmt.Fprintf(&out, "http_request_duration_seconds_count{%s} %d\n",
			labels(key), item.count.Load())
	}

	out.WriteString("# HELP tenant_status_transitions_total Tenant lifecycle state transitions.\n")
	out.WriteString("# TYPE tenant_status_transitions_total counter\n")
	transitionKeys := make([]transitionKey, 0, 8)
	transitionRegistry.Range(func(key, _ any) bool {
		transitionKeys = append(transitionKeys, key.(transitionKey))
		return true
	})
	sort.Slice(transitionKeys, func(i, j int) bool {
		if transitionKeys[i].From != transitionKeys[j].From {
			return transitionKeys[i].From < transitionKeys[j].From
		}
		return transitionKeys[i].To < transitionKeys[j].To
	})
	for _, key := range transitionKeys {
		value, _ := transitionRegistry.Load(key)
		fmt.Fprintf(&out, "tenant_status_transitions_total{from=\"%s\",to=\"%s\"} %d\n",
			escape(key.From), escape(key.To), value.(*atomic.Uint64).Load())
	}

	out.WriteString("# HELP payment_notify_total Payment provider callbacks by result.\n")
	out.WriteString("# TYPE payment_notify_total counter\n")
	paymentKeys := make([]paymentKey, 0, 8)
	paymentRegistry.Range(func(key, _ any) bool {
		paymentKeys = append(paymentKeys, key.(paymentKey))
		return true
	})
	sort.Slice(paymentKeys, func(i, j int) bool {
		if paymentKeys[i].Tenant != paymentKeys[j].Tenant {
			return paymentKeys[i].Tenant < paymentKeys[j].Tenant
		}
		if paymentKeys[i].Channel != paymentKeys[j].Channel {
			return paymentKeys[i].Channel < paymentKeys[j].Channel
		}
		return paymentKeys[i].Result < paymentKeys[j].Result
	})
	for _, key := range paymentKeys {
		value, _ := paymentRegistry.Load(key)
		fmt.Fprintf(&out, "payment_notify_total{tenant=\"%s\",channel=\"%s\",result=\"%s\"} %d\n",
			escape(key.Tenant), escape(key.Channel), escape(key.Result), value.(*atomic.Uint64).Load())
	}

	out.WriteString("# HELP package_quota_exhausted_total Package quota rejections by resource.\n")
	out.WriteString("# TYPE package_quota_exhausted_total counter\n")
	quotaKeys := make([]quotaKey, 0, 8)
	quotaRegistry.Range(func(key, _ any) bool {
		quotaKeys = append(quotaKeys, key.(quotaKey))
		return true
	})
	sort.Slice(quotaKeys, func(i, j int) bool {
		if quotaKeys[i].Tenant != quotaKeys[j].Tenant {
			return quotaKeys[i].Tenant < quotaKeys[j].Tenant
		}
		return quotaKeys[i].Resource < quotaKeys[j].Resource
	})
	for _, key := range quotaKeys {
		value, _ := quotaRegistry.Load(key)
		fmt.Fprintf(&out, "package_quota_exhausted_total{tenant=\"%s\",resource=\"%s\"} %d\n",
			escape(key.Tenant), escape(key.Resource), value.(*atomic.Uint64).Load())
	}
	out.WriteString("# HELP package_quota_usage_ratio Package quota usage ratio (used / limit); 0 when unlimited.\n")
	out.WriteString("# TYPE package_quota_usage_ratio gauge\n")
	usageKeys := make([]quotaUsageKey, 0, 8)
	quotaUsageRegistry.Range(func(key, _ any) bool {
		usageKeys = append(usageKeys, key.(quotaUsageKey))
		return true
	})
	sort.Slice(usageKeys, func(i, j int) bool {
		if usageKeys[i].Tenant != usageKeys[j].Tenant {
			return usageKeys[i].Tenant < usageKeys[j].Tenant
		}
		return usageKeys[i].Resource < usageKeys[j].Resource
	})
	for _, key := range usageKeys {
		value, _ := quotaUsageRegistry.Load(key)
		item := value.(*quotaUsageSample)
		used, limit := item.used.Load(), item.limit.Load()
		ratio := 0.0
		if limit > 0 {
			ratio = float64(used) / float64(limit)
		}
		fmt.Fprintf(&out, "package_quota_usage_ratio{tenant=\"%s\",resource=\"%s\"} %s\n",
			escape(key.Tenant), escape(key.Resource), strconv.FormatFloat(ratio, 'f', 4, 64))
	}
	return out.String()
}

// IncTenantTransition 记录一次租户状态推进，维度限定为起止状态，保持低基数。
func IncTenantTransition(from, to string) {
	if from == "" || to == "" {
		return
	}
	value, _ := transitionRegistry.LoadOrStore(transitionKey{From: from, To: to}, new(atomic.Uint64))
	value.(*atomic.Uint64).Add(1)
}

// IncPaymentNotify 记录一次支付渠道回调结果，result 取 success / failed / invalid / ignored。
func IncPaymentNotify(tenant, channel, result string) {
	key := paymentKey{
		Tenant:  nonEmpty(tenant, "unknown"),
		Channel: nonEmpty(channel, "unknown"),
		Result:  nonEmpty(result, "unknown"),
	}
	value, _ := paymentRegistry.LoadOrStore(key, new(atomic.Uint64))
	value.(*atomic.Uint64).Add(1)
}

// IncPackageQuotaExhausted 记录一次套餐额度耗尽导致的操作拒绝。
// resource 取 job_post / job_refresh / resume_view / member。
func IncPackageQuotaExhausted(tenant, resource string) {
	key := quotaKey{
		Tenant:   nonEmpty(tenant, "unknown"),
		Resource: nonEmpty(resource, "unknown"),
	}
	value, _ := quotaRegistry.LoadOrStore(key, new(atomic.Uint64))
	value.(*atomic.Uint64).Add(1)
}

// SetPackageQuotaUsage 记录企业最近一次配额使用快照，limit=0 时使用率按 0 渲染。
func SetPackageQuotaUsage(tenant, resource string, used, limit int) {
	if used < 0 {
		used = 0
	}
	if limit < 0 {
		limit = 0
	}
	key := quotaUsageKey{
		Tenant:   nonEmpty(tenant, "unknown"),
		Resource: nonEmpty(resource, "unknown"),
	}
	value, _ := quotaUsageRegistry.LoadOrStore(key, &quotaUsageSample{})
	item := value.(*quotaUsageSample)
	item.used.Store(int64(used))
	item.limit.Store(int64(limit))
}

// DeletePackageQuotaUsage 清除配额使用快照，用于套餐失效或企业不再受配额管理。
func DeletePackageQuotaUsage(tenant, resource string) {
	quotaUsageRegistry.Delete(quotaUsageKey{
		Tenant:   nonEmpty(tenant, "unknown"),
		Resource: nonEmpty(resource, "unknown"),
	})
}

// Reset 清空指标，只用于测试。
func Reset() {
	registry = sync.Map{}
	transitionRegistry = sync.Map{}
	paymentRegistry = sync.Map{}
	quotaRegistry = sync.Map{}
	quotaUsageRegistry = sync.Map{}
}

func load(key labelKey) *sample {
	value, ok := registry.Load(key)
	if !ok {
		return &sample{}
	}
	return value.(*sample)
}

func labels(key labelKey) string {
	return fmt.Sprintf(`tenant="%s",method="%s",route="%s",status="%s"`,
		escape(key.Tenant), escape(key.Method), escape(key.Route), escape(key.Status))
}

func escape(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return strings.ReplaceAll(value, "\n", `\n`)
}

func statusClass(status int) string {
	switch {
	case status >= 200 && status < 300:
		return "2xx"
	case status >= 300 && status < 400:
		return "3xx"
	case status >= 400 && status < 500:
		return "4xx"
	case status >= 500:
		return "5xx"
	default:
		return "unknown"
	}
}

func nonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
