# API 契约

> OpenAPI 3.1 是唯一事实源。旧 PHP 接口只作能力参考，见 `docs/inventory/`。

## 文件

| 文件 | 范围 | 端点 |
| --- | --- | --- |
| `openapi/components.yaml` | 信封、错误、分页参数、认证方案、城市/行业/分类/企业摘要 | — |
| `openapi/auth.yaml` | C 端 / 租户后台 / 企业端 / 平台端登录、刷新、登出、当前用户、个人资料与改密、平台代登录兑换 | 25 |
| `openapi/job-posts.yaml` | 职位：C 端检索与详情、企业端管理、后台审核 | 19 |
| `openapi/companies.yaml` | 企业：C 端企业主页、资料、认证、子账号、工作台、后台审核 | 18 |
| `openapi/home.yaml` | C 端首页聚合（banner、分类、推荐职位、公告、文章） | 1 |
| `openapi/applications.yaml` | 投递：C 端投递与撤回、企业端状态流转、后台只读 | 9 |
| `openapi/resumes.yaml` | 简历：C 端维护、企业端人才库、后台封禁 | 14 |
| `openapi/files.yaml` | 文件：直接上传、直传签名、完成确认、元数据与删除；含 2 条 `local` 驱动内部路由（`x-internal`） | 7 |
| `openapi/interviews.yaml` | 面试：C 端确认/取消、企业端发起/改期/完成、后台只读 | 11 |
| `openapi/conversations.yaml` | 会话：两端列表、消息游标分页、发送去重、未读数 | 12 |
| `openapi/notifications.yaml` | 通知：两端收件箱、已读、未读数、后台群发与模板 | 13 |
| `openapi/articles.yaml` | 资讯：C 端列表与详情、后台发布与下线 | 9 |
| `openapi/banners.yaml` | 广告位：按位置投放、生效窗口、曝光点击统计 | 6 |
| `openapi/agreements.yaml` | 协议：版本化、预约生效、发布即归档旧版 | 8 |
| `openapi/orders.yaml` | 交易：套餐订阅、置顶订单、支付参数、发票与退款；含租户后台套餐/订阅只读查询 | 20 |
| `openapi/platform.yaml` | 平台：租户、域名、套餐、配额、订阅、微信配置与回调、代登录、审计 | 29 |
| `openapi/feedback.yaml` | 反馈与投诉：C 端提交、进度查询、后台回复与处置 | 12 |
| `openapi/moderation.yaml` | 内容审核：待审队列、通过/驳回、敏感词库与匹配预览 | 10 |
| `openapi/job-fairs.yaml` | 招聘会：C 端浏览与报名、后台场次与名单 | 9 |
| `openapi/activities.yaml` | 运营：直播、红包、分销佣金、活动聚合 | 15 |
| `openapi/admin-users.yaml` | 后台账号、角色、权限树与菜单 | 11 |
| `openapi/system.yaml` | 工作台、租户审计、租户配置、异步任务、App 配置 | 6 |
| `openapi/catalog.yaml` | 字典、行业、职位分类、行政区划、收藏、浏览历史 | 10 |

约定：

- 每个域一个文件，公共结构放 `./components.yaml`；跨域只引用对方的只读摘要（如 `JobPostSummary`），不引用请求体。
- 路径前缀区分端：`/api/v1`、`/admin/v1`、`/company/v1`、`/platform/v1`；租户由 Host 解析，不进 URL。
- 金额整数分（`*_cent`），时间 RFC3339，分页 `page/page_size/total/list`。
- 服务端状态只有一个 `status` 字段，状态迁移走动作子资源。

## 实现状态

23 个契约文件（含 `components.yaml`）对应的 **276 个端点已全部实现**（M1~M13）。逐条比对以脚本为准：

```bash
python tools/exec/check_routes.py
```

当前结果：契约 276 / 实现 276 / **缺失 0** / **契约外 0**。`files` 域两条 `local` 驱动内部路由已收编进契约（标记 `x-internal: true`），切 OSS 后一并下线。新增或调整域时先改契约，再实现，并同步本清单与规划 §6.7。
## 校验

```bash
python tools/openapi/validate.py
python tools/openapi/check_examples.py
python tools/openapi/check_capabilities.py
```

`validate.py` 检查 YAML 可解析（含重复键）、`$ref` 可解析、`operationId` 唯一、路径参数已声明；`check_examples.py` 校验每个请求/响应示例是否符合 schema；`check_capabilities.py` 校验能力清单引用的端点是否真实存在。

CI 中再加：

```bash
npx @stoplight/spectral-cli lint docs/api/openapi/*.yaml
npx oasdiff breaking base.yaml docs/api/openapi/job-posts.yaml
```

## 相关文档

| 文档 | 用途 |
| --- | --- |
| `docs/api/API-DESIGN.md` | URL、方法、错误码、分页、幂等、上传与回调的通用规范 |
| `docs/api/PAGE-MAP.md` | 页面 → 端点 → 字段来源，含前端适配工作量 |
| `docs/api/RESOURCE-MAP.md` | 旧控制器 → 新资源映射 |
| `docs/domain/state-machines.md` | 各域状态机、迁移动作与定时任务 |
| `docs/domain/permissions.csv` | 权限码（admin / company / platform） |
| `docs/db/schema.md` | 表结构与索引，列名与本契约对齐 |

## 下一步

契约已覆盖 276 个端点，作为后端实现与 SDK 生成的基线。后续动作：

1. 用 Spectral 跑规范 lint，修复命名与示例问题；
2. TypeScript SDK、Go SDK 与 Mock 已生成（见 `sdk/README.md`）；契约变更后重跑 `python tools/sdk/gen_ts.py`、`python tools/sdk/gen_go.py`、`python tools/sdk/gen_go_client.py`，再跑 `tsc` 与 `go build ./...`；
3. 按域实现时若调整字段，先改契约再改代码，禁止代码先行；
4. 新增域必须先更新本清单与规划文档 §6.7。
