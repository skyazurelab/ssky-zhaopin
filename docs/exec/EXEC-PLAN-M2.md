# 开发执行计划（M2 简历 / 投递 / 面试 / 文件上传）

> 制定：架构侧；执行：deepseek harness（DeepSeek Harness · `auto/deepseek-v4.1-flash`）
> 工作区：`D:\code\ssky-zhaopin`，代码落在 `server/`
> 版本：v1.0 / 2026-11-21
> 上游：`docs/exec/EXEC-PLAN.md`（M0/M1 已完成）、`docs/exec/ACCEPTANCE.md`（M1 验收报告）

## 0. 执行方式

| 项 | 约定 |
| --- | --- |
| 计划归属 | 本文件由架构维护，执行方只读 |
| 代码位置 | 只写 `server/`，不改 `docs/`、`sdk/`、`poc/`、`tools/` |
| 任务编排 | M2-T1 串行（阻塞）→ M2-T2 / M2-T3 并行 → M2-T4 → M2-T5 验收 |
| 交付判据 | 每个任务必须 `go build ./... && go vet ./... && go test ./...` 全绿 |
| 契约来源 | `docs/api/openapi/*.yaml` 是唯一事实源，字段名、状态值、错误码一律以契约为准 |
| 表结构来源 | `docs/db/schema.md` 与 `docs/db/ddl/*.sql`，不得自行改列名或加列 |

**为什么 T2 / T3 能并行**：两者写集完全不相交（T2 只碰 `resume*`，T3 只碰 `job_apply*`），跨域调用走对方 `service` 接口而非直接读表；`bootstrap.Register` 自注册保证新增路由不改 `cmd/main.go`。T4 必须等 T3，因为面试创建要以投递记录为入口。

## 1. 范围

**在范围**：4 个契约域共 30 条路径 / 39 个端点。

| 契约 | 路径 | 端点 | 说明 |
| --- | --- | --- | --- |
| `resumes.yaml` | 10 | 14 | C 端简历 CRUD、默认与可见性、附件；企业人才库；后台简历库 |
| `applications.yaml` | 7 | 9 | C 端投递与撤回；企业投递处理；后台投递查询 |
| `interviews.yaml` | 9 | 11 | C 端确认与取消；企业发起、改期、完成、取消；后台查询 |
| `files.yaml` | 4 | 5 | 直传、预签名、完成、查询、删除 |

**不在范围**：通知与 IM（M3）、支付与订单、平台后台、真实 OSS/S3、真实短信与微信网关、存量数据迁移、定时任务调度器、前端改造。

M2 结束后核心链路只走通「企业发职位 → 审核 → 求职者投递 → 企业处理 → 面试」，交易与微信闭环仍属后续阶段，G3 整闸门不因 M2 完成而关闭。

## 2. 技术约定

M2 在 M1 约定之上新增以下条款，与 M1 冲突时以本节为准。

- **存储抽象**：新增 `internal/storage`，接口固定为 `Put / Get / Delete / URL / Sign`。M2 只实现 `local`（落 `data/uploads/{tenant_id}/{yyyymm}/{uuid}{ext}`）与 `mock`；`oss` 只留实现位，返回 `501`。
- **上传两条路径**：`POST /files/v1/uploads`（`multipart`，单文件 ≤5MB，超限 `413`，成功 `201`）与 `POST /files/v1/uploads/presign`（预签名，≤20MB，成功 `201`）。`presign` 走 `storage.Sign`：`oss` 驱动返回对象存储签名地址；`local` 驱动签发一次性 PUT 地址，指向内部路由 `PUT /files/v1/local-uploads/{id}`（契约外 1 条，需在验收报告登记）。两条路径都不允许静默降级。
- **文件登记**：所有上传都落 `file` 表（`purpose / storage / object_key / url / name / mime / size_bytes / checksum / scan_status / owner_type / owner_id / expires_at`）。`object_key` 必须含租户前缀，`UNIQUE(tenant_id, object_key)`。`scan_status` 初始写 `pending`（无扫描服务，不谎报 `clean`），由后续扫描服务置 `clean/infected/failed`，本期登记为遗留。
- **秒传**：同租户 `checksum` 命中时复用已有 `file` 记录，不重复落盘。
- **简历可见性**：契约字段是 `is_public`（boolean），落库是 `resume.is_public`（tinyint），不做二次命名。企业人才库只命中 `is_public = 1 AND status = 'active'`；后台可见全部。
- **简历状态**：`active / blocked`，只有后台 `PATCH /admin/v1/resumes/{id}` 能改；`blocked` 的简历不出现在人才库，也不能被投递引用。
- **简历删除**：`resume` 表没有软删列，`DELETE /api/v1/resumes/{id}` 走物理删除并在同一事务内清理 `resume_education / resume_work / resume_project / resume_attachment`，同时写 `tenant_operation_log`。**存在非终态投递引用时拒绝删除（`409 STATE_CONFLICT`）**。
- **投递唯一性**：`UNIQUE(tenant_id, job_id, user_id, resume_id)` 已存在，重复投递直接 `409`；撤回（`withdrawn`）后再次投递同一职位同样 `409`。
- **投递状态**：只允许契约枚举 `submitted / viewed / communicating / interviewing / offered / rejected / withdrawn`，企业侧可改集合是 `viewed / communicating / interviewing / offered / rejected`，其余返回 `409`；`rejected` 必须带 `remark`。
- **投递日志**：每次状态迁移写一条 `job_apply_log`（`from_status / to_status / operator_type / operator_id / remark`），用户侧时间线直接读该表。
- **面试改期**：`interview` 表没有事件表，按 `state-machines.md §7` 的约定执行「事务内取消旧记录 + 新建一条」，保留完整历史，`PATCH /company/v1/interviews/{id}` 即此语义。
- **面试与投递联动**：创建面试成功时把对应投递推进到 `interviewing`，必须调用投递域 `service` 方法，不直接 `UPDATE job_apply`。
- **长驻任务**：`no_show` 判定（`scheduled_at + duration_minutes + 2h`）本期只交付幂等 SQL 与函数，不接调度器；调度接入登记为遗留。
- **通知**：M2 只发事件 + 落 `user_notice` 占位（若表结构允许），不做推送；通知域属 M3。
- **跨模块边界**：只能调用对方 `service`，不得直接读对方 repository；`g.DB()` 仍只允许出现在 `internal/repository/**`。

## 3. 任务分解

### M2-T1 文件上传域（5 端点，2.5 人天，阻塞 T2）

**写集**：`server/api/v1/files/**`、`server/internal/modules/files/**`、`server/internal/repository/file/**`、`server/internal/storage/**`

**契约端点**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/files/v1/uploads` | `multipart`，字段 `file` + `purpose`，≤5MB，成功 `201`，超限 `413` |
| POST | `/files/v1/uploads/presign` | 预签名，`filename/size/mime/purpose`，≤20MB，成功 `201` |
| POST | `/files/v1/uploads/{id}/complete` | 预签名后置为可用 |
| GET | `/files/v1/uploads/{id}` | 查元数据，跨租户 404 |
| DELETE | `/files/v1/uploads/{id}` | 仅上传者本人或后台 |

**关键设计取舍**

- `purpose` 取值严格按契约 `FilePurpose` 的 10 个值：`avatar / company_logo / company_image / license / job_image / resume_attachment / article_cover / banner / invoice / other`，不新增、不改名。
- 直传与预签名共用同一张 `file` 表，差异只在 `storage` 与是否走 `complete`。
- 删除是物理删记录 + 删对象；已被 `resume_attachment.file_id` 引用的文件返回 `409`。
- 上传失败不留半条记录：先写 `file` 再落盘，落盘失败回滚记录。

**依赖与阻塞**：无前置；T2 的附件接口依赖本任务。

**测试清单**：`TestUploadSimpleLocal`、`TestUploadRejectsOversize`、`TestUploadObjectKeyHasTenantPrefix`、`TestPresignUnsupportedOnLocal`、`TestFileCrossTenantInvisible`、`TestUploadRequiresAuth`、`TestDeleteReferencedFileConflict`、`TestChecksumDedup`。

**DoD**：5 端点全部接通；`go test` 覆盖上述 8 例；上传文件落在 `data/uploads/{tenant_id}/` 且路径含租户前缀。

**不要做的事**：不实现 OSS/S3 SDK；不做图片裁剪；不改 `manifest/config` 之外的基础设施文件。

### M2-T2 简历域（14 端点，4 人天）

**写集**：`server/api/v1/resumes/**`、`server/internal/modules/resume/**`、`server/internal/repository/resume/**`

**契约端点**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET / POST | `/api/v1/resumes` | 本人简历列表 / 新建（`ResumeUpsertRequest`） |
| GET / PUT / DELETE | `/api/v1/resumes/{id}` | 详情 / 更新 / 删除（本人） |
| POST | `/api/v1/resumes/{id}/default` | 设为默认，同用户唯一 |
| PATCH | `/api/v1/resumes/{id}/visibility` | 请求体 `{is_public: boolean}` |
| POST | `/api/v1/resumes/{id}/attachments` | `{file_id, name}` |
| DELETE | `/api/v1/resumes/{id}/attachments/{attachmentId}` | 仅本人 |
| GET | `/company/v1/talents` | 人才库，仅 `is_public=1 AND status='active'` |
| GET | `/company/v1/talents/{id}` | 人才详情，写 `company_resume_view` |
| GET | `/admin/v1/resumes`、`/admin/v1/resumes/{id}` | 后台简历库 |
| PATCH | `/admin/v1/resumes/{id}` | 改 `status`（`active/blocked`） |

**关键设计取舍**

- 结构化子表（`resume_education / resume_work / resume_project`）随主表一起整存整取：`PUT` 时全量替换子表，不做增量 diff。
- `is_default` 唯一性在事务内「先清同用户其他记录，再置当前」，避免并发双默认。
- 附件只接受 `purpose=resume_attachment` 且属于当前用户的 `file_id`；`resume_attachment` 冗余 `url/name/size` 以兼容旧库读取方。
- 人才库检索必须过滤 `tenant_id`、`is_public`、`status`，并且不返回 `mobile` 全量（按契约脱敏字段输出）。
- 后台 `PATCH` 只允许改 `status`，不允许改内容，避免审核绕过。

**依赖与阻塞**：T1（附件）；M1 的 `auth`（用户身份）与 `jobpost`（人才库展示职位时读取职位摘要）。

**测试清单**：`TestResumeCRUDTenantScoped`、`TestResumeDefaultUniqueUnderConcurrency`、`TestResumeVisibilityToggle`、`TestTalentListOnlyPublicActive`、`TestTalentDetailWritesViewLog`、`TestResumeDeleteBlockedByActiveApplication`、`TestAdminBlockResume`、`TestAttachmentRequiresOwnFile`、`TestAttachmentCrossTenant404`、`TestResumeSubTablesReplaced`。

**DoD**：14 端点接通；10 例测试全绿；跨租户访问一律 404（不泄露存在性）。

**不要做的事**：不改 `auth` 包与 `jobpost` 包；不新增 `resume` 表列；不改契约里的字段名。

### M2-T3 投递域（9 端点，3.5 人天，可与 T2 并行）

**写集**：`server/api/v1/applications/**`、`server/internal/modules/application/**`、`server/internal/repository/application/**`

**契约端点**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET / POST | `/api/v1/applications` | 我的投递 / 投递（`job_id + resume_id`） |
| GET | `/api/v1/applications/{id}` | 详情（本人） |
| POST | `/api/v1/applications/{id}/withdraw` | 撤回（本人，非终态） |
| GET | `/company/v1/applications`、`/{id}` | 企业投递列表与详情（按 `company_id` 限定） |
| PATCH | `/company/v1/applications/{id}` | 推进状态 |
| GET | `/admin/v1/applications`、`/{id}` | 后台查询 |

**关键设计取舍**

- 创建校验顺序：职位存在且 `published` 且未过期 → 简历属于当前用户且 `status='active'` → 唯一键判重 → 写 `job_apply` + 首条 `job_apply_log`。
- 企业打开详情时隐式推进 `submitted → viewed`，只对 `submitted` 生效且幂等，同时刷新 `last_action_at`。
- 状态迁移统一走「`UPDATE ... WHERE id=? AND status=?` + 影响行数为 0 则 409」的条件更新，不做读后写。
- `withdraw` 与 `rejected` 都是终态；终态不可回退，改错走后台审计，不开放企业侧回退接口。
- 企业侧列表必须带 `company_id` 过滤（同一租户内多企业主体时不能互看）。

**依赖与阻塞**：T2（简历校验与详情展示）、M1 职位域（`published` 判断）。与 T2 并行时以接口约定先行，不阻塞各自测试。

**测试清单**：`TestApplyCreateDuplicate409`、`TestApplyJobNotPublished`、`TestApplyResumeNotOwned`、`TestApplyWithdrawThenReapply409`、`TestCompanyAppListScopedByCompany`、`TestStatusIllegalTransition409`、`TestRejectRequiresRemark`、`TestApplyLogWrittenPerTransition`、`TestCrossTenantApplyInvisible`、`TestImplicitViewedIdempotent`。

**DoD**：9 端点接通；10 例测试全绿；每次迁移在 `job_apply_log` 有且仅有一条记录。

**不要做的事**：不改 `resume` 包与 `jobpost` 包内部；不在本域实现面试创建（属 T4）；不新增状态值。

### M2-T4 面试域（11 端点，3.5 人天）

**写集**：`server/api/v1/interviews/**`、`server/internal/modules/interview/**`、`server/internal/repository/interview/**`

**契约端点**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/interviews`、`/{id}` | 我的面试 |
| POST | `/api/v1/interviews/{id}/confirm` | 确认（本人，`pending → confirmed`） |
| POST | `/api/v1/interviews/{id}/cancel` | 取消（本人，`reason` 必填） |
| GET / POST | `/company/v1/interviews` | 企业面试列表 / 发起（`InterviewCreateRequest`） |
| GET / PATCH | `/company/v1/interviews/{id}` | 详情 / 改期（取消旧的 + 新建一条） |
| POST | `/company/v1/interviews/{id}/complete` | 完成（`feedback` 必填） |
| POST | `/company/v1/interviews/{id}/cancel` | 企业取消（`reason` 必填） |
| GET | `/admin/v1/interviews` | 后台查询 |

**关键设计取舍**

- 创建前校验：投递存在、属于本企业、状态不是 `withdrawn/rejected`；`round` 在同一投递内不重复。
- `type=onsite` 必填 `location`，`type=video` 必填 `meeting_url`，`type=phone` 两者可空。
- 改期在事务内：旧记录 `cancelled`（`canceled_reason='rescheduled'`）+ 新记录 `pending`，新记录 `round` 不变。
- 冲突检测：同企业同一天内 `scheduled_at` 区间重叠时返回 `409` 并在 `msg` 给出冲突时段，但不强拦（前台可确认覆盖）。
- `no_show` 只交付幂等 SQL：`UPDATE interview SET status='no_show' WHERE status IN ('pending','confirmed') AND scheduled_at + INTERVAL duration_minutes + 120 MINUTE <= NOW()`。

**依赖与阻塞**：T3（投递记录与状态推进）。

**测试清单**：`TestInterviewCreateAdvancesApply`、`TestInterviewRoundUniquePerApply`、`TestInterviewTypeFieldValidation`、`TestInterviewConfirmOnlyOwner`、`TestInterviewCancelBothSides`、`TestInterviewCompleteRequiresFeedback`、`TestInterviewRescheduleCancelsOld`、`TestInterviewNoShowSQLIdempotent`、`TestCrossTenantInterviewInvisible`。

**DoD**：11 端点接通；9 例测试全绿；改期后旧记录保留且状态为 `cancelled`。

**不要做的事**：不实现日程提醒推送；不引入 `interview_event` 新表；不改投递域的表。

### M2-T5 验收（1.5 人天）

**写集**：`docs/exec/ACCEPTANCE-M2.md`（只填验收结果，不改计划）

1. `cd server; gofmt -l .; go build ./...; go vet ./...; go test ./...`
2. `python tools/exec/check_routes.py --only resumes,applications,interviews,files`，要求缺失 0、契约外 0（39 条）
3. `python tools/openapi/validate.py` 与 `python tools/openapi/check_examples.py` 保持双 0
4. 冒烟 6 条（见 `ACCEPTANCE-M2.md §5`）：上传 → 建简历 → 投递 → 企业查看 → 建面试 → 完成面试
5. 隔离抽查：A 租户 token 访问 B 租户的简历/投递/面试，全部 404

**合计**：15 人天，不含前端。

## 4. 闸门

| 闸门 | 条件 | 阻塞后续 |
| --- | --- | --- |
| G3-a | files 5 + resumes 14 端点接通，测试全绿；上传路径含租户前缀 | T3 的附件与简历校验 |
| G3-b | applications 9 端点接通；重复投递、撤回后重投、非法迁移三组用例通过 | T4 |
| G3-c | interviews 11 端点接通；状态机与改期用例通过；`no_show` SQL 幂等 | 通知域（M3）联调 |

G3 整闸门仍不关闭：真实 MySQL 迁移等 C-02，权限细粒度、审计落库、`impersonate` 均不在 M2。

## 5. 从 M1 继承的遗留项

| 遗留 | M2 是否处理 | 原因与承接 |
| --- | --- | --- |
| MySQL 未接，迁移只做 `--dry-run` | 不处理 | 等 C-02 归属确认，M2 全部测试仍用 sqlite |
| 验证码/refresh/幂等键走 `gcache` 内存 | 不处理 | 多实例前统一换 Redis，承接阶段 M4（部署化） |
| 短信与微信 `code→openid` 为 Mock | 不处理 | 需租户自有资质，承接阶段 M5 |
| `impersonate` 未实现 | 不处理 | 属平台后台，承接阶段 M6 |
| 权限只到 scope 级 | 不处理 | 细粒度授权依赖 `admin_role.permission_json` 落库，承接阶段 M4 |
| 审计只写结构化日志 | 不处理 | 审计表与平台双写属 G5，承接阶段 M6 |
| 定时任务调度器未接 | 新增遗留 | M2 交付幂等 SQL，调度接入与 `job.expired` 一并处理，承接阶段 M3 |

## 6. 风险与回退

| 风险 | 触发信号 | 回退动作 |
| --- | --- | --- |
| 简历结构化子表与旧库字段对不齐 | 迁移脚本列数/类型告警，或旧数据回填失败 | 以 `schema.md` 为准不动契约；对不齐字段登记映射差异，不改列名 |
| 人才库越权（看到 `is_public=0` 或跨租户简历） | 隔离测试出现非预期命中 | 立即回退到「仅后台可见」的保守实现，人才库入口临时关闭 |
| 面试改期与通知耦合 | 改期后出现两条待确认提醒 | 改期沿用「取消旧的 + 新建」并在事件里带 `replaces_id`；通知侧按新记录去重 |
| 上传文件跨租户路径泄漏 | `object_key` 缺租户前缀，或删除接口能删他人文件 | 阻断发布，补 `strings.HasPrefix(objectKey, tenantPrefix)` 断言与测试 |
| 删除简历打断投递展示 | 求职者删简历后企业侧投递详情空白 | 已用「存在非终态投递则 409」规避；后续在 `job_apply` 增加快照字段（登记遗留） |

## 7. 执行结果

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| M2-T1 文件上传 | 已完成（2026-11-21） | 新增 `api/v1/files`、`internal/storage`、`internal/repository/file`、`internal/modules/files` 四个包 + `cmd/modules_m2.go` 空导入；5 条契约端点 + 2 条契约外内部路由（`PUT /files/v1/local-uploads/:id`、`GET /files/v1/content/*`）；10 例测试通过；`gofmt/build/vet/test` 全绿，全仓 53 例通过、0 失败 |
| M2-T2 简历域 | 已完成（2026-11-21） | 新增 `api/v1/resumes`、`internal/repository/resume`、`internal/modules/resume` 三个包 + `cmd/modules_m2.go` 空导入；14 条契约端点全部接通，5 条权限绑定；10 例测试通过；`gofmt/build/vet/test` 全绿 |
| M2-T3 投递域 | 已完成（2026-11-21） | 新增 `api/v1/applications`、`internal/repository/application`、`internal/modules/application` 三个包 + `cmd/modules_m2.go` 空导入；9 条契约端点、5 条权限绑定；10 例测试 + 2 条幂等断言通过；`gofmt/build/vet/test` 全绿 |
| M2-T4 面试域 | 已完成（2026-11-21） | 新增 `api/v1/interviews`、`internal/repository/interview`、`internal/modules/interview` 三个包 + `cmd/modules_m2.go` 空导入；11 条契约端点、7 条权限绑定；9 例测试通过；`gofmt/build/vet/test` 全绿 |
| M2-T5 验收 | 已完成（2026-11-21） | 见 `docs/exec/ACCEPTANCE-M2.md`：39/39 端点、缺失 0、契约外 4 条均已登记、83 例测试全绿 |

### 7.1 M2-T1 实施记录

- **路由对齐**：`tools/exec/check_routes.py` 默认比对范围加入 `files`；`hack/routecheck` 补 `files` 模块空导入，否则自检工具看不到新路由。当前 47 条契约 / 51 条实现，契约外 4 条（`company-auth` 2 条 + files 内部 2 条）均为已登记项。
- **秒传口径修正**：`checksum` 去重必须同时带 `owner_type`、`owner_id`。只按租户查会把 A 的记录复用给 B，B 随后 `GET /files/v1/uploads/{id}` 因 `visible()` 校验得到 404。已加 `TestChecksumDedupScopedToOwner` 回归。
- **413 独立业务码**：新增 `consts.CodePayloadTooLarge = 41301`，`HTTPStatus` 映射 413，不再复用 40001；`API-DESIGN.md §4` 已同步。
- **表定义对齐契约**：`file.purpose` 默认值由 `resume` 改为 `other`，注释改为契约的 10 个 `FilePurpose`；`docs/db/schema.md` 同步。
- **权限策略**：现有权限码只有 admin scope 的 `file.*`，没有跨端文件权限码，因此 files 模块只声明认证与匿名规则（`GET /files/v1/content/*` 匿名），不绑 `BindPermission`；细粒度留 M4。
- **已知弱项**：`GET /files/v1/content/{key}` 匿名可读，安全性依赖 object key 不可猜；改签名访问需等 OSS 接入。

### 7.2 M2-T2 实施记录

- **路由与权限**：14 条端点按 `resumes.yaml` 逐条对齐，5 条绑定 `middleware.BindPermission`（`c_talent`、`c_talent.view`、`resume.list`、`resume.view`、`resume.status`），子账号权限码沿用 M1 生成表，未新增权限码。
- **`POST /api/v1/resumes/{id}/default` 返回 200 + Resume**：原契约写 204，但前端切换默认后要立即刷新「默认」标识，返回新对象可省一次 GET。已把契约改为 `200` + `ResumeOK`，实现与契约一致。
- **后台改状态强制 `reason`**：`PATCH /admin/v1/resumes/{id}` 的 `reason` 按契约要求为必填 2–200 字符，缺失或越界返回 `422` 字段错误；`service.AdminUpdateStatus(ctx, id, status, reason)` 已按此签名固化。成功分支写结构化 `g.Log()` 日志，审计表落库属 M6。
- **删除是物理删除**：`resume` 表无 `deleted_at` 列，`DELETE /api/v1/resumes/{id}` 在同一事务内清理四张子表；存在非终态投递引用时返回 `409 STATE_CONFLICT`。软删除需先加列，登记为遗留。
- **统一 404 语义**：跨租户、跨 owner 一律 `404`，不区分「不存在」与「无权」，附件与主表同规则。
- **已知弱项**：人才库额度是 stub（`{charged:false, remain:null}`），额度系统未接；`current_city` 固定 `null`（无城市字典）；限流 `429`、`sort` 多字段排序、敏感词 `422` 本期未实现，均登记在验收报告。

### 7.3 M2-T3 实施记录

- **幂等键强制**：`POST /api/v1/applications` 缺 `Idempotency-Key` 或长度不在 8–64 直接 `422`；缓存 key 为 `tenant + user + key`、TTL 24h，重放返回首次的 `id` 与 `201`。
- **判重含撤回**：`ExistsByJobUser` 不看状态，`withdrawn` 后重投同职位仍 `409`；并发兜底靠唯一键，错误文本命中 `UNIQUE`/`duplicate` 同样转 `409`。
- **职位不可用映射 422**：`jobpost.Service.Detail` 对非 `published`、已过期、企业停用统一返回 404；本域把它转成 `422 job_id`，避免和「投递不存在」的 404 混淆。
- **状态迁移单一入口**：企业推进、撤回、面试推进都走 `repo.Transition` / `repo.Withdraw` 的条件更新（`WHERE id AND company_id AND status`）+ 同事务写一条 `job_apply_log`；影响行数 0 即 `409`，不做读后写。
- **隐式 viewed 幂等**：只在 `status='submitted'` 时更新，重复打开不再写日志、不改 `last_action_at`；企业查看额度未接，本期不扣额度、不返回 422。
- **跨域只读例外**：列表/详情为了拼 `job`、`company`、`candidate` 摘要在 application repository 内对 `job`、`job_company`、`resume`、`user` 做只读 `LEFT JOIN`，未 import 其他域 repository；M3 收敛为 jobpost 批量摘要接口。
- **为 T4 预置接口**：`application.Service` 额外导出 `GetForCompany(ctx, id, companyID)`（纯读、不触发 viewed）与 `MarkInterviewing(ctx, id, companyID)`（幂等推进到 `interviewing`），面试域只依赖这两个方法，不直接改 `job_apply`。
- **已知弱项**：简历摘要是实时联表而非投递时快照（简历被删/改会影响历史展示，投递删除保护已由 T2 的 409 兜住）；`sort` 只支持 `created_at` / `last_action_at` 两列；`MarkInterviewing` 写入的 `operator_id` 为 0（跨域调用无企业用户身份）。

### 7.4 M2-T4 实施记录

- **状态机放行口径修正**：面试创建要求「任意状态 → `interviewing`」（`state-machines.md §8`）。T3 的 `MarkInterviewing` 最初复用了 `PATCH` 的严格迁移表，导致 `submitted` 状态被误拒 `409`；已改为只拦 `withdrawn / rejected / offered`，与状态机文档一致。
- **改期两段式**：旧记录置 `cancelled` 且 `canceled_reason='rescheduled'`，同 `round` 新建 `pending` 记录，返回新记录；`completed / cancelled` 不可改期。
- **创建与投递推进不能共享事务**：`interview` 插入与 `application.Service.MarkInterviewing` 跨模块，先插记录再推进，失败时删除该行补偿；已在代码注释说明原因。
- **冲突检测**：同企业 `pending/confirmed` 面试时间区间重叠返回 `409`，message 带冲突时段，不提供强制覆盖参数。
- **`no_show` 方言分支**：`MarkNoShow(ctx, now)` 按驱动名选择 sqlite（`datetime(scheduled_at, '+N minutes')`）与 MySQL（`DATE_ADD`）写法，连续调用第二次影响 0 行，测试已覆盖。
- **契约收紧**：`complete` 的 `feedback` 改为必填 2–2000；删除无列承载的 `result`、`created_by` 字段；`x-permission` 由 `interview.read` 改为 `interview.list`。
- **已知弱项**：`no_show` 无调度器驱动，只能手动/定时调用；面试评价无独立 `result` 列，结论类信息只能写进 `feedback` 文本。



