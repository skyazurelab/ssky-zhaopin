# M13 套餐配额与收尾验收（2026-11-22）

M13 不新增契约端点，目标是把套餐购买后的额度和实际业务操作打通：
职位发布、职位刷新、简历查看、子账号席位四类资源由“只展示”变为“可强制校验”，
置顶赠送次数也接入同一快照，用尽后自动回落到单次付费；
所有扣减均用条件更新保证多实例并发下不超卖。

## 1. 交付清单

| # | 项目 | 结果 |
| --- | --- | --- |
| M13-1 | 统一配额仓储 | 新增 `internal/repository/quota`：`Check` 只读预检，`Consume` / `ConsumeTX` 条件自增；资源限定为 `job_post` / `job_refresh` / `resume_view` / `boost`，列名走白名单，避免动态 SQL 注入 |
| M13-2 | 职位发布配额 | 草稿保存不占用额度；`submit=true` 创建与草稿提交先做只读预检；审核通过时在事务内首次扣减 `job_post_used`；已发布职位编辑后重新审核不重复扣减 |
| M13-3 | 职位刷新配额 | 刷新动作在同一事务内更新 `refreshed_at` 并扣减 `job_refresh_used`；幂等键命中缓存时不再扣减 |
| M13-4 | 简历查看配额 | 首次查看某份简历才扣减 `resume_view_used`；重复查看、并发唯一键冲突均不重复计费；无额度时返回 422 + `quota_exceeded`（人才详情与企业查看投递详情共用） |
| M13-5 | 子账号席位 | 创建子账号时在事务内读取当前套餐模板 `member_limit`，按活跃非主账号数校验；用尽返回 422 + `quota_exceeded` |
| M13-6 | 可观测与到期过滤 | 新增 `package_quota_exhausted_total{tenant,resource}` 与 `package_quota_usage_ratio{tenant,resource}`；`ActivePackage`、订阅查询与配额扣减均过滤已到期套餐；全量测试 **302** 例 / **45** 个测试文件 |
| M13-7 | 置顶赠送抵扣 | 套餐有可用赠送置顶次数时，下单在同一事务内创建已支付零金额订单、激活职位并扣减 `boost_used`；无赠送、已用尽或套餐到期时回落到原有付费下单；幂等键重复不重复扣减 |

## 2. 配额口径

- **数据源**：`company_package_order` 快照（下单发放时从套餐模板复制 limit）。
  `tenant_quota` 仍是平台侧配额台账，不参与本里程碑的业务扣减。
- **0 表示不限**：`job_post_limit / job_refresh_limit / resume_view_limit` 为 `0` 时不拒绝操作，但仍递增 used 作为使用量基数。
- **置顶赠送次数**：`boost_limit = 0` 表示套餐不含赠送置顶，直接走付费下单；`boost_limit > 0` 时优先抵扣，
  扣减 `boost_used`，用尽后同样回落到付费下单，不返回 409。
- **无有效套餐**：`status='active'` 且未到期的记录不存在时，按历史兼容视为不限制、不扣减；
  套餐到期后的冻结/阻断由 M10 租户生命周期处理；M13 只负责不再按到期套餐扣减。
- **存储额度**：`storage_mb` 是租户级资源，来源为平台台账 `tenant_quota`；上传前按 `file` 表
  实时汇总校验，超出返回 422 `quota_exceeded`，并在登记 / 删除后回写 `used_value`；
  预签名记录在有效期内按申请大小预占，过期未完成的自动释放。
- **不回补**：职位关闭、删除、简历取消收藏等动作不退还已用额度；额度按“本周期已发生操作”累计。
- **赠送订单金额**：`amount_cent` 记录原价、`discount_cent` 全额抵扣，`payable_cent / paid_cent` 为 0，
  便于订单列表展示赠送价值；该订单不参与开票，申请开票时返回 409。

## 3. 并发与事务

扣减统一使用条件更新：

```sql
UPDATE company_package_order
SET job_post_used = job_post_used + 1, updated_at = ?
WHERE id = ?
  AND status = 'active'
  AND (job_post_limit = 0 OR job_post_used < job_post_limit);
```

- 受影响行数为 0 视为额度耗尽，不再依赖“先查后写”，多实例下不会超卖。
- 置顶赠送下单把 `payment_order`、`job_top_order`、`job.topped_until` 与 `boost_used` 放在同一事务；
  幂等键唯一冲突或任一写入失败会整体回滚，不会出现“扣了赠送次数但订单未生效”。
- 订阅页 `boost.used` 直接读 `company_package_order.boost_used` 快照，不再按生效置顶单数量估算。
- 职位审核、职位刷新、简历首次查看都把业务写入与额度扣减放在同一事务：
  任一失败整体回滚，不出现“扣了额度但业务没成功”。
- 子账号创建在事务内校验活跃非主账号数量，避免创建失败时浪费席位；
  并发极端场景仍建议后续增加专用席位锁或 `member_used` 快照列。

## 4. 接口行为

| 场景 | HTTP | 业务码 | 说明 |
| --- | --- | --- | --- |
| 提交式创建 / 草稿提交时额度不足 | 422 | `42201` | `data.errors[0].code=quota_exceeded`；入口预检，避免进入审核队列 |
| 审核通过时额度被并发耗尽 | 409 | `40901` | 审核端点契约只声明 409；最终扣减失败，职位保持 `pending_review` |
| 刷新额度不足 | 422 | `42201` | `data.errors[0].code=quota_exceeded`；不更新 `refreshed_at` |
| 查看新简历额度不足 | 422 | `42201` | `data.errors[0].code=quota_exceeded`；不写 `company_resume_view`，不返回简历详情 |
| 企业查看投递详情额度不足 | 422 | `42201` | `data.errors[0].code=quota_exceeded`；不写 `company_resume_view`，投递状态保持 `submitted` |
| 创建子账号超过 `member_limit` | 422 | `42201` | `data.errors[0].code=quota_exceeded`；子账号不落库 |
| 套餐有赠送次数时置顶 | 201 | `0` | 直接生成 `status=paid`、`payable_cent=0` 的订单，职位立即置顶，`boost_used + 1` |
| 无赠送或赠送次数用尽 | 201 | `0` | 生成 `pending_payment` 付费订单，金额与原价一致 |
| 置顶幂等键重复 | 201 | `0` | 返回首次订单，不重复扣减赠送次数 |
| 重复查看已计费简历 | 200 | `0` | 返回详情，`quota.charged=false` |
| 已发布职位编辑后重新审核 | 200 | `0` | 不再占用新的发布额度 |

前端应根据 422 + `data.errors[0].code=quota_exceeded` 引导升级套餐（审核通过并发耗尽仍为 409）；配额余量仍从 `/company/v1/dashboard` 的
`package.job_post_remain / job_refresh_remain / resume_view_remain` 读取。

## 5. 指标

```text
# HELP package_quota_exhausted_total Package quota rejections by resource.
# TYPE package_quota_exhausted_total counter
package_quota_exhausted_total{tenant="acme",resource="job_post"} 12
package_quota_exhausted_total{tenant="acme",resource="resume_view"} 3
```

`resource` 取 `job_post` / `job_refresh` / `resume_view` / `boost` / `member`，保持低基数。

```text
# HELP package_quota_usage_ratio Package quota usage ratio (used / limit); 0 when unlimited.
# TYPE package_quota_usage_ratio gauge
package_quota_usage_ratio{tenant="acme",resource="job_post"} 0.6000
package_quota_usage_ratio{tenant="acme",resource="resume_view"} 0.2000
```

- 使用率 = `used / limit`，保留 4 位小数；`limit=0`（不限）时固定为 `0.0000`。
- 套餐发放/续费后按新快照重置；每次配额预检、扣减或创建子账号后刷新；企业不再受套餐管理时删除对应标签。
- 使用率告警建议：`package_quota_usage_ratio > 0.8` 持续 10 分钟；耗尽次数仍看 `package_quota_exhausted_total`。
- gauge 是最近一次操作快照；事务回滚时可能短暂偏高，下一次预检或扣减会校正。
- `ActivePackage`、`GetActiveSubscription` 与配额 `Check/Consume` 查询均增加 `(end_at IS NULL OR end_at > now)`，到期数据即使状态未推进也不会在企业侧套餐信息或赠送抵扣中生效。

## 6. 闸门结果

| 校验 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` / `go vet ./internal/... ./hack/... ./cmd/...` | 通过 |
| `go test ./... -count=1 -timeout 1800s` | 全绿，**302** 个测试函数 / **45** 个测试文件 |
| `python tools/exec/check_routes.py` | 契约 **272** / 实现 **272** / 缺失 0 / 契约外 0 |
| `python tools/openapi/validate.py` | 24 契约、272 端点，全有效 |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 68 表 / 949 列 / 307 键 |
| `python tools/db/gen_schema_from_ddl.py --dry-run` | 68 表 / 973 列 / 312 键（合并 005/006 增量） |
| `python tools/domain/check_permissions.py` | 179 条，菜单 50 |
| `python tools/openapi/check_capabilities.py` | 0 problem（212 条路径 / 24 项能力） |
| `sdk/go` build/vet、`sdk/ts` tsc | 通过 |

新增/修改测试：

- `internal/repository/quota/quota_test.go`：边界、0=不限、无套餐兼容、置顶赠送 0 不等于不限、到期套餐不扣减、24 并发只放行 5 次、扣减后使用率 gauge。
- `internal/repository/company/repository_test.go`：到期套餐被 `ActivePackage` 跳过，`end_at IS NULL` 视为长期有效；8 个并发创建子账号只有 `member_limit` 个成功，其余返回 `ErrMemberLimit`。
- `internal/modules/jobpost/module_test.go`：发布额度、刷新额度、重新审核不重复扣减。
- `internal/modules/resume/module_test.go`：首次查看计费、重复查看免费、额度耗尽 422 `quota_exceeded`；简历高危敏感词拦截（创建 / 更新均不落库，review 级词放行）。
- `internal/modules/application/module_test.go`：企业查看投递详情首次查看计费、换职位重复查看免费、额度耗尽 422 且投递保持 `submitted`；无有效套餐时仍可查看且不扣费。
- `internal/modules/company/module_test.go`：子账号席位上限与成员使用率 gauge；停用后占满席位再重新启用返回 422 `quota_exceeded` 且状态保持停用。
- `internal/modules/order/module_test.go`：订阅页成员用量不含主账号，停用子账号不计入，到期套餐不返回；置顶赠送抵扣、幂等不重复扣减、用尽后回落付费、订阅页用量读快照。
- `internal/metrics/metrics_test.go`：配额耗尽计数与使用率 gauge 渲染。
- `internal/modules/files/module_test.go`：租户存储额度 1MB 下 2MB 上传返回 422 `quota_exceeded` 且不登记记录；256KB 上传成功后 `tenant_quota.used_value` 同步；再传 1MB 被拒；删除后用量归零并可重新占满。

## 7. 已知遗留

1. **平台台账与套餐快照仍分口径**：`storage_mb` 已由文件服务实时消费并回写 `tenant_quota.used_value`；
   `job_post / resume_view / boost / member` 的平台 `limit` 仍是台账值，企业侧扣减只看
   `company_package_order`，平台调额是否实时下发企业侧待产品确认。
2. **不回补额度**：关闭/删除职位、停用子账号、取消置顶均不自动返还额度，需产品确认是否按周期重置。
3. **004 的 checksum 会变化**：`004_m6.sql` 已去掉与 003 重复的建表/加列，只保留 `moderation_task` 与协议版本规整；已有库若执行过旧版 004，需审查后用 `go run ./hack/migrate --baseline` 重新登记台账，全新库可直接按 001→006 执行。

## 8. 收尾补充（2026-11-22）

| # | 项目 | 结果 |
| --- | --- | --- |
| S1 | C 端职位详情用户态 | `GET /api/v1/job-posts/{id}` 的 `is_favorite` 读 `favorite` 表；`application_status` 取 `job_id + user_id` 最近一条投递（`created_at DESC, id DESC`，含 `withdrawn`）；仅 `scope=app` 且 subject 为正整数时返回，未登录 / 后台 / 企业 token 保持 `null` |
| S2 | 配额错误码对齐契约 | 企业侧职位发布 / 刷新、人才详情、企业查看投递详情、子账号席位额度不足统一返回 422 + `data.errors[0].code=quota_exceeded`；后台审核通过时并发耗尽仍为 409（审核端点契约未声明 422） |
| S3 | 简历敏感词拦截 | 创建 / 全量更新前汇总标题、姓名、自我介绍、教育 / 工作 / 项目文本，命中启用中的 `level=block` 词返回 422 `sensitive_word` 且不落库；`level=review` 仅记录、不拦截 |
| S4 | 无套餐口径收敛 | `resumes.yaml` 人才详情文案改为“额度不足 422；无有效套餐不限制、不扣费”，与 `quota.ConsumeTX` 在无 active 套餐时返回 `Managed=false` 的行为一致，消除契约与实现差额 |
| S5 | Schema 文档刷新与 004 收敛 | 新增 `tools/db/gen_schema_from_ddl.py`，只读 DDL 并按序合并增量；`004_m6.sql` 去掉与 003 重复的建表/加列；`schema.md` 更新为 **68** 表、**973** 列、**312** 键，旧的 `gen_schema.py` 不再覆盖该文档 |
| S6 | 子账号席位并发防超卖 | `CreateMemberWithQuota` 在实例内按企业串行化，并在 MySQL 事务内对生效套餐订单行加 `SELECT ... FOR UPDATE` 后重新计数，避免多请求同时通过上限校验；创建前同时过滤已到期套餐（与 `ActivePackage` 口径一致）。SQLite 不支持行锁，测试与单实例部署由进程内互斥保证 |
| S7 | 重新启用占席位 | `PATCH /company/v1/members/{id}` 把子账号从非 active 改回 active 时走 `EnableMemberWithQuota`：与创建同样串行化并在事务内校验额度，超额返回 422 + `quota_exceeded`，账号保持停用；契约补充 422 响应 |
| S8 | 存储额度消费 | 文件上传 / 预签名按 `tenant_quota.storage_mb` 实时校验，超出返回 422 + `quota_exceeded`；用量按 `file` 表汇总（过期预签名自动释放）并回写台账 `used_value`；契约补充说明 |

新增/修改测试：`jobpost` 详情用例覆盖已收藏 / 已投递 / 未命中 / 非求职者 token；`resume` 增加高危词创建与更新拦截；`application` 增加企业查看投递详情首次计费 / 跨职位不重复计费 / 额度耗尽不推进状态；配额断言改为 422 + `quota_exceeded`。

## 9. 回归命令

```powershell
cd D:\code\ssky-zhaopin\server
gofmt -l .
go build ./...
go vet ./internal/... ./hack/... ./cmd/...
go test ./... -count=1 -timeout 1800s
cd ..
$env:PYTHONIOENCODING="utf-8"
python tools\exec\check_routes.py
python tools\openapi\validate.py
python tools\openapi\check_examples.py
python tools\db\check_ddl.py
python tools\db\gen_schema_from_ddl.py --dry-run
python tools\db\gen_schema_from_ddl.py --check
python tools\domain\check_permissions.py
python tools\openapi\check_capabilities.py
cd sdk\go; go build ./...; go vet ./...
cd ..\..; node sdk\ts\node_modules\typescript\bin\tsc -p sdk\ts\tsconfig.examples.json
```