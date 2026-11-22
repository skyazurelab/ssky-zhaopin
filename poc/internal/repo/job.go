package repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type Job struct {
	Id        int64  `json:"id" orm:"id"`
	TenantId  int64  `json:"tenant_id" orm:"tenant_id"`
	Title     string `json:"title" orm:"title"`
	CreatedAt int64  `json:"created_at" orm:"created_at"`
}

func ListJobs(ctx context.Context) ([]Job, error) {
	var jobs []Job
	err := Model(ctx, "job").OrderAsc("id").Scan(&jobs)
	return jobs, err
}

func GetJob(ctx context.Context, id int64) (*Job, error) {
	var job Job
	if err := Model(ctx, "job").Where("id", id).Scan(&job); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if job.Id == 0 {
		return nil, nil
	}
	return &job, nil
}

func CreateJob(ctx context.Context, title string) (int64, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return 0, gerror.New("title required")
	}
	return Insert(ctx, "job", g.Map{"title": title, "created_at": time.Now().Unix()})
}
