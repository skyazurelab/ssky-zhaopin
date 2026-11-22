# SDK 与 Mock

由 `docs/api/openapi/*.yaml` 生成。**改契约后重新生成，不要手改生成物。**

## 目录

| 路径 | 说明 |
| --- | --- |
| `tools/sdk/gen_ts.py` | 生成器，读取契约输出 TS 代码 |
| `sdk/ts/src/types.ts` | 全部 schema 的 `interface` / `type` |
| `sdk/ts/src/client.ts` | `createClient`、`ApiError`，统一拆信封 |
| `sdk/ts/src/<域>.ts` | 每个契约文件一组请求函数，函数名即 `operationId` |
| `sdk/ts/examples/quickstart.ts` | 可编译的调用示例 |
| `sdk/mock/server.py` | 按契约示例启动的 Mock 服务 |
| `tools/sdk/gen_go.py` | 生成器，读取契约输出 Go DTO |
| `sdk/go/dto/` | 每个契约文件一个 `.go`，统一 `package dto` |
| `tools/sdk/gen_go_client.py` | 生成器，按契约生成每个端点的强类型方法 |
| `sdk/go/client/client.go` | 传输层：信封拆包、`ApiError`、幂等键、查询编码 |
| `sdk/go/client/<域>.go` | 每个契约文件一个 `.go`，方法名即 `operationId` 的 Pascal 形式 |
| `sdk/go/examples/quickstart/` | 可编译运行的调用示例 |

## 生成与校验

```bash
python tools/sdk/gen_ts.py
python tools/sdk/gen_go.py
python tools/sdk/gen_go_client.py
npm.cmd --prefix sdk/ts install          # 仅首次
node sdk/ts/node_modules/typescript/bin/tsc -p sdk/ts/tsconfig.examples.json
cd sdk/go && go build ./... && go vet ./... && go test ./...
```

`tsconfig.examples.json` 同时编译 `src` 与 `examples`；示例编译失败视为 SDK 不可用。

## 前端接入

```ts
import { ApiError, apiListJobPosts, createClient } from '@recruit/sdk';

const client = createClient({
  baseUrl: 'https://demo.example.com',
  getToken: () => localStorage.getItem('access_token'),
});

const page = await apiListJobPosts(client, {
  query: { keyword: 'Go', city_code: '310100', page: 1, page_size: 20 },
});
console.log(page.total, page.list[0]?.title);
```

- 响应已拆掉 `{code,msg,data}`，直接拿到 `data`；`204` 返回 `void`。
- HTTP 非 2xx 或 `code !== 0` 抛 `ApiError`，带 `status`、`code`、`traceId`、`data`。
- 路径参数必填，查询参数放 `query`，`Idempotency-Key` 等放 `headers`。

## Go 接入

`dto` 只做数据结构，传输交给 `client`，两者都不含业务判断。

```go
import (
    "context"

    "recruit/sdk/client"
    "recruit/sdk/dto"
)

api := client.New(client.Options{
    BaseURL: "https://acme.example.com",   // 租户由域名解析，不要写进路径
    Token:   func(context.Context) string { return accessToken },
})

page, err := api.ApiListJobPosts(ctx, client.ApiListJobPostsArgs{
    Keyword:  "Go",
    CityCode: "310100",
    Page:     client.Ptr(1),
    PageSize: client.Ptr(20),
})
if apiErr, ok := client.AsApiError(err); ok {
    log.Printf("code=%d msg=%s trace=%s", apiErr.Code, apiErr.Message, apiErr.TraceID)
}
log.Println(page.Total, page.List[0].Title)
```

- 269 个端点各有一个强类型方法（`ApiListJobPosts`、`CompanyCreateJobPost`……），参数收在 `XxxArgs`，返回 `(*dto.X, error)`，空响应只返回 `error`。
- 可选查询参数是 `*int` / `*bool`，用 `client.Ptr(20)` 赋值；字符串与枚举传空值即视为不传。
- 响应自动拆 `{code,msg,data,trace_id}`，`data` 直接落到返回结构；`204` 返回 `nil`。
- 非 2xx 或 `code != 0` 返回 `*client.ApiError`，含 `Status`、`Code`、`Message`、`TraceID`、`Data`。
- 资金、投递、退款类 POST 用 `client.Idempotent(key)`；单个请求加头用 `client.Header(k, v)`。
- `Query` 里 `nil` 与空字符串会被跳过，切片展开为重复 key，与后端约定一致。
- DTO 约定：金额 `*_cent` 是 `int64`；可选结构体/时间戳是指针，避免 PATCH 时把零值写回；枚举是命名类型 + 常量。
- 生成物不要手改，改契约后重跑 `python tools/sdk/gen_go.py && python tools/sdk/gen_go_client.py`。
- `POST /files/v1/uploads`（multipart）不生成强类型方法，用 `api.Do(ctx, http.MethodPost, path, nil, body, &out)` 传原始流。

运行示例（默认连本地 Mock）：

```bash
python sdk/mock/server.py --port 8080
cd sdk/go && BASE_URL=http://127.0.0.1:8080 go run ./examples/quickstart
```

## Mock 服务

```bash
python sdk/mock/server.py --port 8080 --delay 0.2
```

- 270 条路由全部来自契约的 `responses.*.content.*.example`，不是手写假数据；
- `{id}` 匹配任意单段，静态段多的优先，`/job-posts/{id}` 不会抢 `/job-posts`；
- 返回 `X-Mock-Operation` 头，便于确认命中的是哪个 `operationId`；
- 支持 CORS 与 `OPTIONS`，前端可直接跨域联调。

```bash
curl http://127.0.0.1:8080/api/v1/regions
curl http://127.0.0.1:8080/api/v1/job-posts/9001
```

## 限制

- 只处理 `application/json` 与 `multipart/form-data`；微信回调的 XML 体不生成类型，也不由前端调用。
- 查询参数里的数组按重复 key 拼接（`a=1&a=2`），与后端约定一致。
- 生成物不含重试、缓存与鉴权刷新；这些属于前端请求层策略，接入时自行封装。
- Go SDK 只生成 DTO 与通用客户端，不按域生成强类型方法；需要时在业务侧包一层，避免把契约细节散落到各服务。