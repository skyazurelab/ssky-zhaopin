# API 设计规范

> 版本：v1.0　2026-11-20
> 定位：旧 PHP 接口**只作能力参考**，不作为契约。新接口按本规范设计，OpenAPI 为唯一事实源。

## 1. 原则

- 按**资源与用例**建模，不按旧控制器的 `add/edit/del` 逐个翻译。
- 列表页只返回列表需要的字段；详情页一次返回够用的聚合数据，减少 C 端串行请求。
- 不暴露通用 CRUD：每个资源只开放产品实际需要的动作。
- 契约先行：先写 `openapi/*.yaml`，再生成 Go 结构与 TypeScript 类型。
- 破坏性变更走新版本；新增字段不升版本，弃用字段保留一个版本并返回 `Deprecation` 头。

## 2. URL 与命名

| 端 | 前缀 | 说明 |
| --- | --- | --- |
| C 端 | `/api/v1` | H5 / 小程序 |
| 租户后台 | `/admin/v1` | 租户管理员与员工 |
| 企业端 | `/company/v1` | 企业账号 |
| 平台后台 | `/platform/v1` | 平台运营与客服 |
| 微信回调 | `/webhooks/wechat/{tenantCode}` | 支付 / 公众号 / 小程序 |
| 文件服务 | `/files/v1` | 四端共用，按 JWT scope 授权 |

- 资源用复数、kebab-case：`/job-posts`、`/resumes`、`/applications`、`/interviews`。
- 嵌套最多两层，且只用于真实归属：`/companies/{companyId}/job-posts`。
- 状态迁移用动作子资源：`POST /job-posts/{id}/approve`、`POST /orders/{id}/refund`。
- 查询参数显式命名：`?status=published&city_code=310100&keyword=go&page=1&page_size=20&sort=-published_at`。
- 禁止 `?where=`、`?filter=` 这类透传；禁止把租户放进路径（Host / appid 解析）。

**旧新对照**

| 旧 | 新 |
| --- | --- |
| `GET /admin/zpxx/index` | `GET /admin/v1/job-posts` |
| `GET /admin/zpxx/read?id=1` | `GET /admin/v1/job-posts/1` |
| `POST /admin/zpxx/add` | `POST /admin/v1/job-posts` |
| `POST /admin/zpxx/edit` | `PATCH /admin/v1/job-posts/1` |
| `POST /admin/zpxx/del` | `DELETE /admin/v1/job-posts/1` |
| `GET /admin/role/permission-tree` | `GET /admin/v1/permissions/tree` |
| `GET /company/v1/chat/conversations/:id/messages` | `GET /company/v1/conversations/{id}/messages` |

## 3. 方法与状态码

| 方法 | 语义 | 成功码 |
| --- | --- | --- |
| GET | 查询，无副作用 | 200 |
| POST | 创建或动作 | 201（创建）/ 200（动作） |
| PUT | 全量替换 | 200 / 204 |
| PATCH | 局部更新 | 200 |
| DELETE | 删除，幂等 | 204 |

- 400 参数格式错误；401 未认证；403 无权限；404 资源不存在或不属于当前租户；409 状态冲突；422 业务规则不满足；429 限流；500 服务端错误。
- 创建成功返回 `Location` 头。
- 批量动作走独立的动作集合，避免与 `/{id}` 静态段冲突：`POST /admin/v1/job-post-reviews`，body `{action, job_ids, remark}`，返回逐条结果；单条用 `POST /admin/v1/job-posts/{id}/approve`。
- 长任务：`202 + {task_id}`，用 `GET /tasks/{id}` 轮询；不要同步等导出/迁移完成。

## 4. 响应、错误与分页

统一信封，HTTP 状态码同时保持正确：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {},
  "trace_id": "01J8X..."
}
```

- `code=0` 成功；`40001` 参数校验；`40101` token 无效；`40301` 无权限；`40401` 不存在；`40901` 冲突；`41301` 载荷过大（超上传上限）；`42201` 业务规则；`42901` 限流；`50001` 内部错误。
- `204 No Content` 是唯一不带信封的响应（删除、部分动作），前端直接按状态码处理。
- 校验失败：`422` + `data.errors:[{field,code,message}]`。
- `trace_id` 必返，日志与前端报错可用同一条链路排查。

分页统一：

```json
{ "list": [], "total": 128, "page": 1, "page_size": 20 }
```

- `page_size` 默认 20，最大 100；后台列表可 `with_total=0` 省 count。
- 聊天、动态流用游标：`?cursor=...&limit=30`，返回 `next_cursor`。
- 金额一律整数分：`amount_cent`，货币字段 `currency:"CNY"`；禁止 float。
- 时间一律 RFC3339 带时区：`2026-11-20T15:00:00+08:00`；库内 UTC。

## 5. 认证、幂等与文件

- `POST /{surface}/v1/auth/login`、`POST /auth/refresh`、`POST /auth/logout`、`GET /auth/me`。
- Access Token 2 小时；Refresh Token 30 天、一次性轮换；登出吊销 `jti`。
- JWT claims：`tid`、`sub`、`scope`、`ver`、`pver`、`jti`、`exp`。权限码不塞 JWT，放 `/auth/me`；`pver` 是角色权限指纹（仅 admin/platform），角色权限变更后旧 token 立即 401，未带 `pver` 的存量 token 放行到过期。
- 资金、投递、退款类 POST 必须带 `Idempotency-Key`；Redis 保存 24 小时，同 key 返回首次结果。
- 上传：`POST /files/v1/uploads`（≤5MB）；更大文件走 `POST /files/v1/uploads/presign` 拿签名直传，再 `POST /files/v1/uploads/{id}/complete` 确认。限制 MIME、20MB、按租户前缀落盘，异步病毒扫描。

## 6. 微信与回调

- 微信服务器回调统一走 `GET|POST /webhooks/wechat/message`，租户由 Host 解析（每租户一个自有域名）；共用域名不在支持范围。
- `GET` 用于配置服务器地址时校验签名并原样返回 `echostr`；`POST` 接收消息与事件，验签失败、租户未配置微信或已停用时一律 403，不落业务数据。
- 微信要求 5 秒内响应，业务处理必须异步化，成功返回纯文本 `success`；按 `MsgId` / `event_id` 幂等，重复推送直接 200。
- 支付结果通知不复用本端点，仍走 `POST /payments/callback/{channel}`，按 `out_trade_no` 幂等。
- 回调独立限流、独立告警，不参与前端灰度，切流顺序放最后。

## 7. 资源域与端点预算

| 域 | 端点 | 主要资源 |
| --- | --- | --- |
| 租户后台 | 101 | auth、admins、roles、permissions、menus、settings、dictionaries、companies、company-auth、job-posts、resumes、applications、interviews、talent、notifications、templates、articles、banners、agreements、sensitive-words、moderation、orders、invoices、packages、subscriptions、job-fairs、live-rooms、red-packets、distribution、complaints、audit-logs |
| C 端 | 77 | auth、profile、home、job-posts、companies、articles、favorites、browse-history、regions、applications、interviews、conversations、resumes、notifications、activities、job-fairs、live-rooms、red-packets、distribution |
| 企业端 | 57 | auth、profile、members、job-posts、applications、talents、conversations、interviews、notifications、dashboard、files、orders |
| 平台后台 | 31 | auth、tenants、domains、packages、quotas、subscriptions、wechat、impersonations、audit-logs |
| 文件与回调 | 10 | files、payments callback、wechat message |
| **合计** | **276（原预算 272，超出 4 条）** | 实数为契约落地结果：admin 101 / api 77 / company 57 / platform 31 / 其他 10；超出预算的 4 条为浏览历史上报、角色删除、租户侧套餐查询与订阅查询，均补齐既有页面缺口 |

预算不是 KPI，是防范围失控的闸门：新增端点必须说明替代了哪个旧能力，或对应哪个新用例。

## 8. 旧接口处置

| 处置 | 判定 | 约数 |
| --- | --- | --- |
| 重写保留 | 核心能力，路径与字段重新设计 | 190 |
| 合并 | `add/edit` → POST/PATCH；`index+read` → list/detail；重复视图 | 100 |
| 聚合 | 首页、详情页、工作台多接口合一 | 12 |
| 下沉平台 | 套餐、订阅、租户配置移到 `/platform/v1` | 18 |
| 删除 | 死接口、`mockPaid` 等测试入口 | 26 |

按动作模式估算，最终以能力清单为准；`docs/inventory/routes.csv` 只用于查漏，不作为验收基线。

## 9. 契约流程

1. 产品/后端写能力条目：角色、目标、数据、优先级。
2. 后端写 `openapi/<domain>.yaml`，前端 Review 字段是否够用。
3. CI：`spectral` 校验规范，`oasdiff` 拦截破坏性变更。
4. 生成 TypeScript 类型与请求函数，前端不再手写 URL。
5. 实现后用 Schemathesis / Dredd 做契约回放，Playwright 只测关键链路。

## 10. 示例即测试

契约里的每个 `example` 都会被校验，不是文档装饰。

```bash
python tools/openapi/validate.py        # 结构：引用、operationId、路径参数、重复键
python tools/openapi/check_examples.py  # 语义：示例是否符合 schema
python tools/openapi/check_capabilities.py  # 对账：能力清单引用的端点是否存在
```

- `validate.py` 用自定义 Loader 拒绝重复 mapping key；YAML 默认“后者覆盖前者”，会把两个同名 path 静默合成一个。
- `check_examples.py` 覆盖 `$ref`、`allOf`、`oneOf/anyOf`、`type`、`enum`、`required`、`properties`、`additionalProperties`、`items`、`minLength/maxLength`、`minimum/maximum`；跨文件引用会跟进到目标文件。
- 检查范围为请求体与所有响应的 `example`（含 `examples[].value`）；新增端点必须同时给出最小请求示例与成功响应示例。
- 示例校验失败说明字段类型或必填项设计有问题：先修契约，再写代码。
- 两个脚本都不依赖第三方服务，可直接进 CI；Spectral 与 oasdiff 在此之上补充风格与破坏性变更检查。
