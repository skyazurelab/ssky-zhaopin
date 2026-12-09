# M2 验收报告（简历 / 投递 / 面试 / 文件上传）

> 状态：**已完成**（2026-11-21，架构侧独立复核后填写）
> 上游计划：`docs/exec/EXEC-PLAN-M2.md`
> 代码位置：`server/`（module `recruit/server`，GoFrame v2.10.5）
> 契约基线：`resumes.yaml` 14 / `applications.yaml` 9 / `interviews.yaml` 11 / `files.yaml` 5，合计 **39 个端点 / 30 条路径**

## 1. 结论

| 项 | 结论 |
| --- | --- |
| G3-a（files + resumes） | 通过：5 + 14 端点接通，21 例测试通过，跨租户访问一律 404 |
| G3-b（applications） | 通过：9 端点接通，10 例测试 + 2 条幂等断言通过，每次迁移恰好一条日志 |
| G3-c（interviews） | 通过：11 端点接通，9 例测试通过，改期后旧记录为 `cancelled` |
| 是否具备进入 M3（通知 / IM）条件 | 具备（带 §7 已知限制）：核心链路「发布 → 审核 → 投递 → 处理 → 面试」已闭环 |

填写口径：三道子闸门全部通过才可判「具备」；任一未过须写明缺口端点与用例。

## 2. 交付物规模

统计口径：`server/` 下 `.go` 文件（含 `_test.go`），排除 `vendor/`；行数为物理行；路由数为 `server/hack/routecheck` 导出的注册路由。

| 项 | 数量 |
| --- | --- |
| Go 源文件 | 82 |
| 其中测试文件 | 12 |
| 测试用例 | 83 |
| 已注册路由 | 87（`go run ./hack/routecheck`，含 M0/M1 既有路由） |
| 契约覆盖 | files 5/5、resumes 14/14、applications 9/9、interviews 11/11 |

新增目录（按规划 §2 落地）：

```
server/
├── api/v1/{files,resumes,applications,interviews}
├── internal/
│   ├── modules/{files,resume,application,interview}
│   ├── repository/{file,resume,application,interview}
│   └── storage/
```

## 3. 端点核对

```bash
python tools/exec/check_routes.py
```

实际输出（全量比对，含 M1 已有域；`--only` 只筛选契约文件、不筛选实现路由，故用全量口径）：

```
契约端点 81 条，实现端点 85 条（比对范围：['auth', 'job-posts', 'files', 'resumes', 'applications', 'interviews']）

契约外 4 条：
  GET    /company/v1/company-auth
  GET    /files/v1/content/*any
  PUT    /company/v1/company-auth
  PUT    /files/v1/local-uploads/:id
```

| 项 | 预期 | 实际 |
| --- | --- | --- |
| M2 契约端点（四个域） | 39 | 39 |
| 全量契约端点 | — | 81 |
| 全量实现端点 | — | 85 |
| 缺失 | 0 | 0 |
| 契约外 | 0 | 4（均为已登记项，见下） |

契约外端点若存在，必须逐条说明用途与归属域，不得以「顺手实现」结案。

| 端点 | 用途 | 归属 |
| --- | --- | --- |
| `GET /company/v1/company-auth` | 查询企业认证状态 | 企业域（M1 遗留，T1 前既有） |
| `PUT /company/v1/company-auth` | 幂等提交认证材料 | 企业域（M1 遗留） |
| `GET /files/v1/content/*any` | `local` 存储下的文件读取 | files（T1，上线换 OSS 后移除） |
| `PUT /files/v1/local-uploads/:id` | `local` 存储下的预签名一次 PUT | files（T1） |

## 4. 测试清单（应覆盖类别）

| 域 | 应覆盖用例 |
| --- | --- |
| files | 直传落盘与登记、超限拒绝、`object_key` 租户前缀、`local` 下 `presign` 签发内部一次性 PUT 地址、跨租户不可见、未认证拒绝、被引用文件删除冲突、`checksum` 秒传 |
| resumes | 本人 CRUD 与租户隔离、默认简历唯一（并发）、`is_public` 切换、人才库只命中公开且 active、人才详情写 `company_resume_view`、有非终态投递时删除 409、后台屏蔽、附件必须引用本人 `purpose=resume_attachment` 文件、跨租户附件 404、子表全量替换 |
| applications | 重复投递 409、职位非 `published` 拒绝、简历非本人拒绝、撤回后重投 409、企业列表按 `company_id` 限定、非法状态迁移 409、`rejected` 必填备注、每次迁移恰有一条 `job_apply_log`、跨租户不可见、隐式 `viewed` 幂等 |
| interviews | 创建后投递转 `interviewing`、同投递 `round` 唯一、三类面试必填字段校验、确认仅本人、双方均可取消、完成需反馈、改期产生新旧两条记录、`no_show` SQL 幂等、跨租户不可见 |

## 5. 冒烟结果

**未执行真实 HTTP 全链路。** 原因：MySQL 未接（C-02 未关闭），`migrate` 只能 `--dry-run`，起真实进程需要手工造租户/企业/职位/用户与短信验证码，收益低于成本。

替代证据：下列 7 步的等价路径已由模块集成测试覆盖，均为真实 sqlite + 真实路由 + 真实 JWT。

| # | 等价用例 |
| --- | --- |
| 1 | `TestDirectUpload` / `TestUploadObjectKeyTenantPrefix`（files） |
| 2 | `TestResumeCRUDTenantScoped` + `TestAttachmentRequiresOwnFile`（resumes） |
| 3 | `TestApplyCreateDuplicate409`（applications） |
| 4 | `TestImplicitViewedIdempotent`（applications） |
| 5 | `TestInterviewCreateAdvancesApply`（interviews） |
| 6 | `TestInterviewCompleteRequiresFeedback`（interviews） |
| 7 | `TestCrossTenantApplyInvisible` + `TestCrossTenantInterviewInvisible` + `TestAttachmentCrossTenant404` |

MySQL 接通后按原顺序补跑一次，作为 G3 的正式冒烟证据。

| # | 请求 | 预期 |
| --- | --- | --- |
| 1 | `POST /files/v1/uploads`（multipart，PDF 500KB，`purpose=resume_attachment`） | `201`，返回 `file.id`，`url` 含租户前缀 |
| 2 | `POST /api/v1/resumes`（仅简历主体，默认 `is_public=true`） | `201`，返回 `resume.id` |
| 2.1 | `POST /api/v1/resumes/{id}/attachments`（`file_id` 为上一步文件） | `201`，附件数量 1 |
| 3 | `POST /api/v1/applications`（`job_id` 为已发布职位、`resume_id` 为上一步简历） | `200`，`status=submitted` |
| 4 | `GET /company/v1/applications/{id}`（企业 token） | `200`，`status` 变为 `viewed`，`last_action_at` 非空 |
| 5 | `POST /company/v1/interviews`（`round=1`、`type=video`、带 `meeting_url`） | `200`，面试 `pending`，投递转 `interviewing` |
| 6 | `POST /company/v1/interviews/{id}/complete`（带 `feedback`） | `200`，面试 `completed` |
| 7 | 用 A 租户 token 访问 B 租户上述三个资源 ID | 全部 `404` |

## 6. 与计划的偏差

| 偏差 | 说明 |
| --- | --- |
| `POST /api/v1/resumes/{id}/default` 由 `204` 改为 `200 + Resume` | 前端切默认后要立即刷新标识；契约 `resumes.yaml` 已同步，实现与契约一致 |
| `resume` 表无软删列 | 契约描述为软删除，本期按物理删除实现并清理四张子表；表结构未改，登记在 §7 |
| `applications.yaml` 的 `x-permission` 由 `application.read` 改为 `application.list` / `application.view` | 权限码以 `docs/domain/permissions.csv` 为准，原值不存在于生成表，属契约元数据笔误 |
| `interviews.yaml` 删除 `result` / `created_by`，`complete.feedback` 改为必填 | `interview` 表无对应列；空评价无法构成有效验收，故收紧为必填 2–2000 |
| `interviews.yaml` 的 `x-permission` 由 `interview.read` 改为 `interview.list` | 同 `applications` 口径，以 `permissions.csv` 为准 |

偏差判据：与 `EXEC-PLAN-M2.md` 的写集、端点数量、表结构约定不一致即算偏差，需架构侧确认后才可接受。

## 7. 已知限制

| # | 限制 | 承接 |
| --- | --- | --- |
| 1 | MySQL 未接，测试用 sqlite，迁移仍只 `--dry-run` | 等 C-02 |
| 2 | 验证码 / refresh / 幂等键走 `gcache`，非多实例安全 | M4 |
| 3 | 短信与微信 `code→openid` 为 Mock | M5 |
| 4 | `impersonate` 未实现 | M6 |
| 5 | 权限只到 scope 级 | M4 |
| 6 | 审计只写结构化日志，未落审计表 | M6 |
| 7 | 定时任务调度器未接，`no_show` 与 `job.expired` 只有幂等 SQL | M3 |
| 8 | `local` 存储下 `presign` 签发的是内部一次性 PUT 地址（`/files/v1/local-uploads/{id}`，契约外 1 条） | 上线换 OSS 后改走对象存储签名 |
| 9 | `scan_status` 初始为 `pending`，无杀毒服务 | 上线前接扫描服务并回填 |
| 10 | 删除简历不做快照，改以「存在非终态投递则 409」规避 | 后续在 `job_apply` 加快照字段 |
| 11 | ~~人才库额度未接，`GET /company/v1/talents` 返回 `{charged:false, remain:null}`~~ | 已修复：首次查看按 `resume_view` 扣减并写 `company_resume_view`，重复查看不扣，额度不足返回 422 |
| 12 | `current_city` 固定 `null`，无城市字典与定位解析 | 字典域补齐后回填 |
| 13 | 后台改简历状态的 `reason` 只写结构化日志，`resume` 表无对应列 | M6 审计表落库 |
| 14 | ~~人才库限流 `429`、多字段 `sort`、敏感词 `422` 未实现~~ | 已修复（2026-12-08）：`sort` 支持 `id/updated_at/work_years/education_level`；列表 30 次/分钟、详情 60 次/分钟，超限 429 + `Retry-After`；敏感词 422 已落地 |
| 15 | 企业查看投递详情未接简历查看额度，不扣减、不返回 `422 quota_exceeded` | 随订单/额度域接入 |
| 16 | 投递详情里的简历为实时联表，非投递时快照；简历被修改会影响历史展示 | M3 在 `job_apply` 加快照字段 |
| 17 | 投递列表 `sort` 仅支持 `created_at` / `last_action_at`，其余字段忽略 | 需要时按索引扩列 |
| 18 | `MarkInterviewing` 写日志的 `operator_id` 为 0（跨域无企业用户身份） | M4 传操作人上下文 |
| 19 | 面试 `no_show` 无调度器驱动，只有幂等 SQL 函数 `MarkNoShow` | M3 定时任务接入 |
| 20 | 面试创建与投递推进无法共享事务，失败靠删除新记录补偿 | M4 引入领域事件/最终一致 |
| 21 | 面试结论类信息只能写进 `feedback` 文本，无独立 `result` 列 | 需要时加列并回填契约 |
| 22 | 真实 HTTP 冒烟未执行，以模块集成测试替代（§5） | MySQL 接通后补跑 |

## 8. 回归命令

```powershell
$env:PYTHONIOENCODING="utf-8"
cd server
gofmt -l .
go build ./...
go vet ./...
go test ./...
cd ..
python tools/exec/check_routes.py --only resumes,applications,interviews,files
python tools/openapi/validate.py
python tools/openapi/check_examples.py
```
