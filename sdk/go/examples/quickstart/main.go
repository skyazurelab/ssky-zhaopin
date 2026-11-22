// 示例：用生成的 DTO 与通用客户端访问 Mock 或真实环境。
//
//	BASE_URL=http://127.0.0.1:8080 ACCESS_TOKEN=xxx go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"os"

	"recruit/sdk/client"
	"recruit/sdk/dto"
)

func main() {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8080"
	}
	token := os.Getenv("ACCESS_TOKEN")

	api := client.New(client.Options{
		BaseURL: baseURL,
		Token:   func(context.Context) string { return token },
	})

	ctx := context.Background()
	page, err := api.ApiListJobPosts(ctx, client.ApiListJobPostsArgs{
		Keyword:  "Go",
		Page:     client.Ptr(1),
		PageSize: client.Ptr(5),
	})
	if err != nil {
		if apiErr, ok := client.AsApiError(err); ok {
			fmt.Fprintf(os.Stderr, "code=%d msg=%s trace_id=%s\n", apiErr.Code, apiErr.Message, apiErr.TraceID)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}

	fmt.Printf("共 %d 条\n", page.Total)
	for _, item := range page.List {
		fmt.Printf("- %d %s @ %s\n", item.ID, item.Title, item.Company.Name)
	}
	if len(page.List) == 0 {
		return
	}

	created, err := api.ApiCreateApplication(ctx, client.ApiCreateApplicationArgs{
		IdempotencyKey: "quickstart-apply-1",
		Body: &dto.ApplicationCreateRequest{
			JobID:    page.List[0].ID,
			ResumeID: 1001,
			Remark:   "可随时到岗",
		},
	})
	if err != nil {
		if apiErr, ok := client.AsApiError(err); ok {
			fmt.Fprintf(os.Stderr, "投递失败 code=%d msg=%s\n", apiErr.Code, apiErr.Message)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Printf("投递成功，当前状态 %s\n", created.Status)
}
