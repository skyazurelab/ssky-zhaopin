package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"recruit/sdk/dto"
)

func TestGeneratedListJobPosts(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/job-posts" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("keyword") != "go" || query.Get("page") != "2" || query.Get("only") != "" {
			t.Errorf("unexpected query %v", query)
		}
		if query.Get("is_top") != "true" {
			t.Errorf("is_top = %q", query.Get("is_top"))
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"list":[{"id":9001,"title":"Go 工程师","company":{"id":12,"name":"Acme"},"city":{"code":"310100","name":"上海"},"employment_type":"full_time","salary":{"min_cent":2000000,"max_cent":3000000,"months":12,"negotiable":false},"status":"published"}],"total":1,"page":2,"page_size":20}}`))
	})

	page, err := client.ApiListJobPosts(context.Background(), ApiListJobPostsArgs{
		Keyword:  "go",
		Page:     Ptr(2),
		PageSize: Ptr(20),
		IsTop:    Ptr(true),
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if page.Total != 1 || len(page.List) != 1 || page.List[0].Title != "Go 工程师" {
		t.Fatalf("unexpected payload %+v", page)
	}
	if page.List[0].Salary.MinCent != 2000000 {
		t.Fatalf("salary should stay in cents: %+v", page.List[0].Salary)
	}
}

func TestGeneratedPathParam(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/job-posts/9001" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"job":{"id":9001,"title":"Go"},"company":{"id":12,"name":"Acme"}}}`))
	})

	detail, err := client.ApiGetJobPost(context.Background(), ApiGetJobPostArgs{ID: 9001})
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.Job.ID != 9001 || detail.Company.Name != "Acme" {
		t.Fatalf("unexpected payload %+v", detail)
	}
}

func TestGeneratedBodyAndIdempotency(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/company/v1/job-posts" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Idempotency-Key") != "create-job-1" {
			t.Errorf("idempotency key = %q", r.Header.Get("Idempotency-Key"))
		}
		var body dto.JobPostCreateRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Title != "Go 工程师" || body.CityCode != "310100" {
			t.Errorf("body = %+v", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"id":9001,"title":"Go 工程师"}}`))
	})

	created, err := client.CompanyCreateJobPost(context.Background(), CompanyCreateJobPostArgs{
		IdempotencyKey: "create-job-1",
		Body: &dto.JobPostCreateRequest{
			Title:          "Go 工程师",
			CategoryID:     1001,
			EmploymentType: dto.EmploymentTypeFullTime,
			Salary:         dto.SalaryRange{MinCent: 2000000, MaxCent: 3000000, Months: 12},
			CityCode:       "310100",
		},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID != 9001 {
		t.Fatalf("unexpected payload %+v", created)
	}
}

func TestGeneratedNoContent(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/company/v1/job-posts/9001" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		if len(raw) != 0 {
			t.Errorf("DELETE 不应带请求体，got %q", raw)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	if err := client.CompanyDeleteJobPost(context.Background(), CompanyDeleteJobPostArgs{ID: 9001}); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
