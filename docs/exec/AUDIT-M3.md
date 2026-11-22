# M0~M3 交付审计报告

> 审计方：架构侧　|　日期：2026-11-21　|　范围：`server/` 全部已交付代码（M0 基座、M1 auth/jobpost、M2 files/resumes/applications/interviews、M3 notifications/conversations）
> 目的：在开新功能前确认"现有功能有没有遗漏、有没有带病上线风险"

## 0. 结论

- **可以继续开发，但不能直接上线。** 8 个已交付域功能闭环、隔离正确、验证全绿；差距集中在尚未开工的 14 个契约域（160 个端点），属于排期问题，不是缺陷。
- **3 项须在新功能开工前处理**：行政区划表缺失、`job.deleted_at` 缺失、权限只到 scope 级。
- **1 项已修**：全量测试在并行负载下偶发失败（超时设置过紧），本次已修复并压测 2 轮。
- 未发现跨租户越权、未发现 `repository/` 外直连数据库、未发现生产路径硬编码密钥。

## 1. 审计方法

| 手段 | 覆盖内容 |
| --- | --- |
| 脚本对账 | `check_routes.py --all`（契约 ↔ 实现）、`validate.py`、`check_examples.py`、`check_ddl.py`、`check_permissions.py` |
| 静态扫描 | `g.DB()` 越界、原生 SQL、`panic`/`os.Exit`、TODO/FIXME、硬编码密钥、路由注册顺序 |
| 重复执行 | `go test ./... -count=2` 两轮，用于暴露并发/时序问题 |
| 人工阅读 | 跨域调用点、事务边界、状态机与契约一致性、测试建表与 DDL 对账 |

## 2. 全量验证结果

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go build ./...` | 通过 |
| `go vet ./...` | 通过 |
| `go test ./... -count=2 -timeout 900s` | 14 个包全绿，108 个 `Test` 函数 |
| `python tools/exec/check_routes.py` | 契约 106 / 实现 110 / 缺失 0 / 契约外 4（已登记） |
| `python tools/exec/check_routes.py --all` | 契约 268 / 实现 110 / 未实现 160 / 契约外 2（files 内部路由） |
| `python tools/openapi/validate.py` | 268 端点、无坏引用、无重复 operationId |
| `python tools/openapi/check_examples.py` | 0 problem |
| `python tools/db/check_ddl.py` | 61 表 / 858 列 / 277 键 |
| `python tools/domain/check_permissions.py` | 159 条（admin 103 / company 35 / platform 21） |

契约外 4 条仍为长期登记项，非缺陷：`GET|PUT /company/v1/company-auth`（契约在 `companies.yaml`，默认比对范围不含该文件）、`GET /files/v1/content/*any`、`PUT /files/v1/local-uploads/:id`（files 内部路由）。

## 3. 契约覆盖矩阵

| 契约 | 端点 | 已实现 | 未实现 |
| --- | ---: | ---: | ---: |
| platform.yaml | 29 | 0 | 29 |
| orders.yaml | 18 | 0 | 18 |
| companies.yaml | 18 | 2 | 16 |
| activities.yaml | 15 | 0 | 15 |
| feedback.yaml | 12 | 0 | 12 |
| admin-users.yaml | 11 | 0 | 11 |
| catalog.yaml | 10 | 0 | 10 |
| moderation.yaml | 10 | 0 | 10 |
| articles.yaml | 9 | 0 | 9 |
| job-fairs.yaml | 9 | 0 | 9 |
| agreements.yaml | 8 | 0 | 8 |
| banners.yaml | 6 | 0 | 6 |
| system.yaml | 6 | 0 | 6 |
| home.yaml | 1 | 0 | 1 |
| auth.yaml | 23 | 23 | 0 |
| job-posts.yaml | 19 | 19 | 0 |
| resumes.yaml | 14 | 14 | 0 |
| notifications.yaml | 13 | 13 | 0 |
| conversations.yaml | 12 | 12 | 0 |
| interviews.yaml | 11 | 11 | 0 |
| applications.yaml | 9 | 9 | 0 |
| files.yaml | 5 | 5 | 0 |
| **合计** | **268** | **110** | **160** |

已交付 8 个域 100% 对上契约；160 条未实现全部落在尚未排期的 14 个域。

## 4. 功能缺口清单

### P0 开工前必须处理

**4.1 行政区划表缺失，`regions` 端点无实现**

- `server/internal/repository/jobpost/repository.go:519` 查询 `city` 表取城市名，但 `docs/db/ddl/002_global.sql` 只有 `admin_menu`、`industry`、`job_category`、`package` 四张全局表，**没有 `city`/`region` 表**。
- 现状是静默降级（`err != nil` 返回空 map，调用方回退为编码本身），所以不会 500，但线上新建库后职位列表的城市显示为 `310100` 而不是"上海"。
- 契约 `GET /api/v1/regions`（`catalog.yaml`）同样没有实现。
- 规划 v2.6 明确把"行政区划"列入契约，属于 DDL 遗漏而不是设计如此。测试里出现的 `city` 表是 `jobpost/module_test.go:239` 自建的，不能作为结构依据。

**4.2 `job` 表缺 `deleted_at`，软删除退化为物理删除**

- `repository.go:39-70` 用 `TableFields` 探针判断列是否存在（结果缓存在 `sync.Map`），有列走软删、无列走硬删。
- 后果：按当前 DDL 部署，`DELETE /company/v1/job-posts/{id}` 会物理删除职位行，只留审计日志，误删不可恢复。
- 建议在 DDL 补列（`deleted_at datetime NULL`）后，探针自动切到软删，无需改业务代码；补列前应先确认历史数据处理方式。

**4.3 权限只到 scope 级**

- `server/internal/middleware/permission.go:15` 明写"细粒度角色权限（`admin_role.permission_json`）留待认证域接入后补齐"。
- 现状：路由绑定了权限码（57 处 `BindPermission`），但校验只比对"权限码所属端 == token scope"。**任一 admin token 都能调所有 admin 接口**，`admin_role.permission_json` 未参与判定。
- 影响面当前有限（admin 域尚未实现），但 M4 一开后台就是直接的安全缺口，必须与 admin 域同批落地。

### P1 影响 C 端/企业端闭环

| # | 缺口 | 证据 | 影响 |
| --- | --- | --- | --- |
| 4.4 | 收藏 3 端点未实现 | `catalog.yaml` 声明 `GET/PUT/DELETE /api/v1/favorites*`；`favorite` 表已在 DDL；无任何模块引用 | C 端"收藏职位"不可用；职位详情 `is_favorite` 恒 `false`（`jobpost/service.go:258`） |
| 4.5 | 浏览历史 2 端点未实现 | `browse_history` 表已在 DDL，无模块引用 | "最近看过"不可用 |
| 4.6 | 字典/行业/职位分类 4 端点未实现 | `catalog.yaml`；`industry`、`job_category`、`dict_item` 表均在 DDL | C 端筛选下拉无数据来源；后台字典维护缺失 |
| 4.7 | 首页聚合 1 端点未实现 | `home.yaml` | 首屏仍需 5 次串行请求，聚合收益未兑现 |
| 4.8 | 企业域 16/18 未实现 | `companies.yaml` 仅 `company-auth` 两条由认证域代实现 | 企业资料维护、成员管理、工作台全部缺失，企业端"我的"页面无法落地 |

### P2 已登记技术债（不阻断，继续挂账）

| # | 项 | 当前处置 |
| --- | --- | --- |
| 4.9 | 短信/微信网关为 Mock | `auth/sms.go:186`、`auth/wechat.go:55`、`auth/surfaces.go:246`，真实网关属 M5 |
| 4.10 | 群发超 500 返回 `202 + task_id` 但无进度查询 | 任务只存 `gcache`，队列属 M4 |
| 4.11 | 验证码/refresh/幂等键走 `gcache` | 多实例前必须换 Redis（M4 部署化） |
| 4.12 | 通知按 `company_user_id` 隔离、会话按 `company_id` 共享 | 两套收件箱口径不一致，M4 统一到企业维度 |
| 4.13 | 面试创建与投递推进跨事务，失败靠删记录补偿 | M4 引入领域事件/最终一致 |
| 4.14 | 人才库限流 `429`、多字段 `sort`、敏感词 `422` 未实现 | `ACCEPTANCE-M2.md` 已登记 |

## 5. 本次审计修复

**全量测试并行偶发失败**（复现 2 次：一次 `internal/middleware` 整体 FAIL，一次 `TestSmsCodeSendAndLogin` 6.82s 超时）。

- 根因：测试辅助函数监听等待 `3s`、HTTP 客户端超时 `5s`，单个用例在无竞争时已耗 2~3.5s，`go test ./...` 并行时（11 个包同时起 ghttp 服务 + sqlite）必然顶到上限。
- 修复：`*_test.go` 中监听等待 `3s → 10s`、客户端超时 `5s → 20s`，共 9 个文件、12 处，只改测试常量，不涉及生产代码。
- 验证：`go test ./... -count=2 -timeout 900s` 全绿退出码 0；`auth` 包单测 93s 仍全部通过。

## 6. 代码质量抽查

| 检查项 | 结论 |
| --- | --- |
| `g.DB()` 是否越界到 `repository/` 之外 | 0 处（仅 `cmd/main.go` 与测试） |
| 原生 SQL | 仅 `conversation/message.go:156,158` 的 `gdb.Raw("company_unread + 1")`，无用户输入拼接 |
| `panic` / `os.Exit` | 仅 bootstrap 注册期与中间件配置校验，符合预期 |
| 硬编码密钥 | 生产代码 0 处；测试常量均为测试专用 secret |
| 开发固定验证码 | `123456` 由 `RECRUIT_AUTH_DEV_SMS_CODE` 或配置开启，默认关闭 |
| 路由顺序 | 静态段（`/unread-count`、`/read-all`、`/batch-*`）均注册在 `/:id` 之前 |
| 事务边界 | 仅在 repository/service 层开启，跨模块调用只走 service |
| 跨租户/跨 owner/跨企业 | 统一返回 404，测试有断言 |

## 7. 文档一致性

- 契约 268、DDL 61 表、权限 159 条、实现路由 110 条，四份口径互相自洽。
- `docs/db/schema.md` 由 DDL 生成，`check_ddl.py` 校验通过，不存在文档与 DDL 漂移。
- `ACCEPTANCE-M3.md §7` 登记的 5 条限制（收件箱口径、无长连接、通道未接、群发无进度、权限粒度）仍然有效，本次审计不重复计入。
- 唯一不一致：规划 v2.6 已把"行政区划"写入契约，DDL 未跟进（见 4.1）。

## 8. 建议的 M4 顺序

1. **修 P0 三项**（行政区划表与 `regions` 端点、`job.deleted_at`、权限 JSON 落地）——约 3~4 人天，其中权限 JSON 与 admin 域同批。
2. **C 端数据底座**：`catalog` 剩余 4 + 收藏 3 + 浏览历史 2 + 首页聚合 1——约 6 人天，做完 C 端首屏与筛选才真正可用。
3. **企业域剩余 16 端点**：资料、成员、工作台——约 10 人天，做完企业端才能自助运营。
4. **后台管理域**：`admin-users`、`moderation`、`banners`、`articles`、`agreements`、`system` 与权限 JSON 联动——约 15 人天。
5. 多实例化：`gcache` → Redis、群发队列、通知口径统一（4.10~4.12）。

## 9. 待确认

- 行政区划数据来源：内置表 + 种子（约 3000 行）／对接第三方行政区划 API／沿用旧 PHP 库表。
- 职位删除语义：软删保留期（建议 90 天）与到期物理清理策略。
- 收藏是否需要"收藏企业"（`favorite.favorite_type` 已支持 `company`，契约目前只有职位）。
- 是否把 `catalog` + `home` 提前到 admin 之前（C 端演示价值更高）。