package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type jobPost struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

func newTestServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return New(Options{BaseURL: server.URL, Token: func(context.Context) string { return "token-abc" }}), server
}

func TestGetUnwrapsEnvelope(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/job-posts/9001" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer token-abc" {
			t.Errorf("unexpected authorization %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"id":9001,"title":"Go 后端"},"trace_id":"t1"}`))
	})

	var out jobPost
	if err := client.Get(context.Background(), "/api/v1/job-posts/9001", nil, &out); err != nil {
		t.Fatalf("get: %v", err)
	}
	if out.ID != 9001 || out.Title != "Go 后端" {
		t.Fatalf("unexpected payload %+v", out)
	}
}

func TestQueryEncoding(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if got := query.Get("page"); got != "2" {
			t.Errorf("page = %q", got)
		}
		if got := query.Get("keyword"); got != "go 后端" {
			t.Errorf("keyword = %q", got)
		}
		if got := query.Get("city_code"); got != "" {
			t.Errorf("empty string should be skipped, got %q", got)
		}
		if got := query["status"]; len(got) != 2 || got[0] != "published" || got[1] != "pending_review" {
			t.Errorf("status = %v", got)
		}
		if got := query.Get("only_hot"); got != "true" {
			t.Errorf("only_hot = %q", got)
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":null}`))
	})

	query := Query{
		"page":      2,
		"keyword":   "go 后端",
		"city_code": "",
		"status":    []string{"published", "pending_review"},
		"only_hot":  true,
		"empty":     nil,
	}
	if err := client.Get(context.Background(), "/api/v1/job-posts", query, nil); err != nil {
		t.Fatalf("get: %v", err)
	}
}

func TestBusinessError(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":40901,"msg":"该职位已被审核","data":{"status":"published"},"trace_id":"t9"}`))
	})

	err := client.Post(context.Background(), "/admin/v1/job-posts/1/approve", map[string]any{"remark": "ok"}, nil)
	apiErr, ok := AsApiError(err)
	if !ok {
		t.Fatalf("expected ApiError, got %v", err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != CodeConflict || apiErr.TraceID != "t9" {
		t.Fatalf("unexpected error %+v", apiErr)
	}
	var data map[string]string
	if err := json.Unmarshal(apiErr.Data, &data); err != nil || data["status"] != "published" {
		t.Fatalf("unexpected error data %s", apiErr.Data)
	}
}

func TestPlainError(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("bad gateway"))
	})

	err := client.Get(context.Background(), "/api/v1/health", nil, nil)
	apiErr, ok := AsApiError(err)
	if !ok {
		t.Fatalf("expected ApiError, got %v", err)
	}
	if apiErr.Status != http.StatusBadGateway || apiErr.Message != "bad gateway" {
		t.Fatalf("unexpected error %+v", apiErr)
	}
}

func TestIdempotencyKeyAndNoContent(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Idempotency-Key"); got != "apply-9001-1" {
			t.Errorf("idempotency key = %q", got)
		}
		if got := r.Header.Get("X-Tenant"); got != "acme" {
			t.Errorf("x-tenant = %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	scoped := client.WithHeader("X-Tenant", "acme")
	if err := scoped.Post(context.Background(), "/api/v1/applications", map[string]any{"job_post_id": 9001}, nil, Idempotent("apply-9001-1")); err != nil {
		t.Fatalf("post: %v", err)
	}
	if client.headers["X-Tenant"] != "" {
		t.Fatal("WithHeader 不应修改原客户端")
	}
}

func TestPostBodyIsJSON(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("content-type = %q", got)
		}
		var body jobPost
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Title != "招聘 Go" {
			t.Errorf("body = %+v", body)
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"id":1,"title":"招聘 Go"}}`))
	})

	var out jobPost
	if err := client.Post(context.Background(), "/api/v1/job-posts", jobPost{Title: "招聘 Go"}, &out); err != nil {
		t.Fatalf("post: %v", err)
	}
	if out.ID != 1 {
		t.Fatalf("unexpected out %+v", out)
	}
}
