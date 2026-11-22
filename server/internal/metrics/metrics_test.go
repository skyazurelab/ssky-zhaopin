package metrics_test

import (
	"strings"
	"testing"
	"time"

	"recruit/server/internal/metrics"
)

func TestRenderCountsAndHistogram(t *testing.T) {
	metrics.Reset()
	t.Cleanup(metrics.Reset)

	metrics.Observe("a", "GET", "/api/v1/job-posts", 200, 10*time.Millisecond)
	metrics.Observe("a", "GET", "/api/v1/job-posts", 200, 200*time.Millisecond)
	metrics.Observe("a", "GET", "/api/v1/job-posts", 500, 3*time.Second)
	metrics.IncTenantTransition("active", "grace")
	metrics.IncTenantTransition("active", "grace")
	metrics.IncTenantTransition("grace", "frozen")
	metrics.IncPaymentNotify("a", "wechat", "success")
	metrics.IncPaymentNotify("a", "wechat", "success")
	metrics.IncPaymentNotify("a", "wechat", "failed")
	metrics.IncPackageQuotaExhausted("a", "job_post")
	metrics.IncPackageQuotaExhausted("a", "job_post")
	metrics.IncPackageQuotaExhausted("a", "resume_view")
	metrics.SetPackageQuotaUsage("a", "job_post", 18, 20)
	metrics.SetPackageQuotaUsage("a", "resume_view", 3, 0)

	text := metrics.Render()
	for _, want := range []string{
		`http_requests_total{tenant="a",method="GET",route="/api/v1/job-posts",status="2xx"} 2`,
		`http_requests_total{tenant="a",method="GET",route="/api/v1/job-posts",status="5xx"} 1`,
		`http_request_duration_seconds_bucket{tenant="a",method="GET",route="/api/v1/job-posts",status="2xx",le="0.01"} 1`,
		`http_request_duration_seconds_bucket{tenant="a",method="GET",route="/api/v1/job-posts",status="2xx",le="0.025"} 1`,
		`http_request_duration_seconds_bucket{tenant="a",method="GET",route="/api/v1/job-posts",status="2xx",le="0.5"} 2`,
		`http_request_duration_seconds_bucket{tenant="a",method="GET",route="/api/v1/job-posts",status="2xx",le="+Inf"} 2`,
		`http_request_duration_seconds_count{tenant="a",method="GET",route="/api/v1/job-posts",status="2xx"} 2`,
		`http_request_duration_seconds_count{tenant="a",method="GET",route="/api/v1/job-posts",status="5xx"} 1`,
		`http_request_duration_seconds_sum{tenant="a",method="GET",route="/api/v1/job-posts",status="2xx"} 0.21`,
		`tenant_status_transitions_total{from="active",to="grace"} 2`,
		`tenant_status_transitions_total{from="grace",to="frozen"} 1`,
		`payment_notify_total{tenant="a",channel="wechat",result="failed"} 1`,
		`payment_notify_total{tenant="a",channel="wechat",result="success"} 2`,
		`package_quota_exhausted_total{tenant="a",resource="job_post"} 2`,
		`package_quota_exhausted_total{tenant="a",resource="resume_view"} 1`,
		`package_quota_usage_ratio{tenant="a",resource="job_post"} 0.9000`,
		`package_quota_usage_ratio{tenant="a",resource="resume_view"} 0.0000`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("render missing %q\n%s", want, text)
		}
	}
}

func TestRenderEscapesLabelsAndFallsBack(t *testing.T) {
	metrics.Reset()
	t.Cleanup(metrics.Reset)

	metrics.Observe("", "get", "/x\"y", 0, time.Millisecond)
	text := metrics.Render()
	for _, want := range []string{
		`tenant="unknown"`,
		`method="GET"`,
		`route="/x\"y"`,
		`status="unknown"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("render missing %q\n%s", want, text)
		}
	}
}
