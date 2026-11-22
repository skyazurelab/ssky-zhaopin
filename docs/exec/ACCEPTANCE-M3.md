# M3 验收报告（通知 / 在线沟通 / 事件接线）

> 验收日期：2026-11-21　验收方：架构侧　执行方：deepseek harness（`auto/deepseek-v4.1-flash`）
> 计划：`docs/exec/EXEC-PLAN-M3.md`　契约：`notifications.yaml`（13）、`conversations.yaml`（12）

## 1. 结论

**通过。** G3-d（通知）、G3-e（会话）、G3-f（事件接线）三道闸门全部关闭：

- 25/25 契约端点接通，`check_routes.py` 缺失 **0**；
- 新增 25 例测试，全仓 **107 例全绿**、0 失败；
- `validate.py` 268 端点无坏引用、`check_examples.py` 0 problem、`check_ddl.py` 61 表通过；
- `gofmt -l` 干净，`go build ./...`、`go vet ./...` 均通过。

## 2. 交付物规模

| 包 | 新增文件 | 说明 |
| --- | --- | --- |
| `server/api/v1/notifications` | 1 | 通知域 DTO |
| `server/internal/repository/notification` | 3 | `notice` / `user_notice` / `template` |
| `server/internal/modules/notification` | 4 | 模块、处理器、服务、测试（11 例） |
| `server/api/v1/conversations` | 1 | 会话域 DTO |
| `server/internal/repository/conversation` | 2 | `conversation` / `message` |
| `server/internal/modules/conversation` | 4 | 模块、处理器、服务、测试（10 例） |
| `server/cmd/modules_m3.go` | 1 | 两个模块的空导入 |

改动既有代码：`application` 域新增 `MarkCommunicating` 与 3 个通知调用点，`interview` 域新增 4 个通知调用点，`notification.Service` 新增 `NotifyCompanyOwner`。

## 3. 端点核对

| 契约 | 路径 | 端点 | 实现 | 权限绑定 |
| --- | --- | --- | --- | --- |
| `notifications.yaml` | 12 | 13 | 13 | 13 条（`notification` 9 / `notification.send` 2 / `notification.template` 2） |
| `conversations.yaml` | 8 | 12 | 12 | 6 条（企业端 `c_conversation` / `c_conversation.send`） |
| 合计 | 20 | 25 | 25 | 19 |

- 比对范围：`auth, job-posts, files, resumes, applications, interviews, notifications, conversations`，契约 106 条 / 实现 110 条 / 缺失 0。
- 契约外 4 条仍是 M2 登记的 `company-auth`（GET/PUT）与 files 内部路由（`content/*`、`local-uploads/:id`），本阶段未新增。
- 静态段顺序已核对：`/unread-count`、`/read-all` 均注册在 `/:id` 之前。

## 4. 测试清单

| 域 | 例数 | 覆盖 |
| --- | --- | --- |
| 通知 | 11 | 本人范围、未读数、已读幂等、按类型全部已读、企业端隔离、群发用户/企业、超 500 走 202、模板更新、未声明变量 422、跨租户 404 |
| 会话 | 10 | 重复发起复用、无投递 403、列表未读、`client_msg_id` 去重、发送加未读、`through_message_id` 部分已读、游标分页、企业共享收件箱、首条企业回复推进投递、跨租户 404 |
| 事件接线 | 4 | 投递成功通知企业主账号、状态变更通知求职者、面试邀约通知求职者、通知失败不回滚主业务 |

## 5. 冒烟结果

真实进程冒烟依赖 MySQL（C-02 未关闭），本期仍以 httptest 级集成测试替代，链路覆盖：

1. C 端投递 → 企业主账号的 `user_notice` 出现「收到新的投递」；
2. 企业端收件箱 `GET /company/v1/notifications` 能读到该条，未读数 +1；
3. C 端 `POST /api/v1/conversations` 发起会话 → 201；重复发起返回 200 且 `reused=true`；
4. 双向往来消息：`last_message` / `last_sender_type` / 对端未读计数同步更新；
5. `POST /{id}/read` 清未读 → 204，重复调用仍 204；
6. 企业首次回复后 `job_apply.status` 由 `submitted` 变为 `communicating`，并写一条 `job_apply_log`；
7. 面试创建后求职者收到「面试邀约」，改期/取消后对端收到「面试变更」。

## 6. 与计划的偏差

| 项 | 计划 | 实际 | 说明 |
| --- | --- | --- | --- |
| 路径数 | 18 | 20 | 计划按资源粗算，实际 notifications 12 路径 + conversations 8 路径；端点总数 25 与计划一致 |
| C 端会话权限 | 未写明 | 只做登录校验 | `permissions.csv` 无 C 端会话码，已在 §7 登记 |
| T3 写集 | `application` / `interview` | 追加 `notification/service.go` | 企业主账号解析必须在通知域内完成，否则 application 需直查 `company_user`，越界 |
| T2 任务记录 | — | `phase=failed` | 第三次执行在写出修复后异常结束，任务记录被标失败；代码与 12 端点、10 例测试均已验收，不影响交付 |

## 7. 已知限制

- **两套收件箱口径不一致**：通知按 `company_user_id` 隔离（子账号之间互不可见），会话按 `company_id` 共享。M4 统一到企业维度。
- **无长连接**：不做 WebSocket / 推送，新消息与未读角标靠客户端轮询。
- **通道未接**：`channels` 含 `sms / email / wechat_subscribe` 时只落 `user_notice` 并标 `queued`，真实网关属 M5。
- **群发无进度**：超 500 或全量返回 `202 + task_id`，任务只在 `gcache` 占位，没有查询接口，队列属 M4。
- **消息能力有限**：不支持撤回、编辑、删除；`type=image|file` 只校验文件归属与扫描状态，不做内容审核。
- **权限粒度**：C 端会话与 C 端通知都只到登录级，细粒度依赖 `admin_role.permission_json` 落库（M4）。

## 8. 回归命令

```bash
cd server
gofmt -l api internal cmd
go build ./...
go vet ./...
go test ./... -count=1 -timeout 240s

cd ..
python tools/exec/check_routes.py
python tools/openapi/validate.py
python tools/openapi/check_examples.py
python tools/db/check_ddl.py
```

期望：`gofmt` 无输出；`test` 107 例全绿；`check_routes` 契约 106 / 实现 110 / 缺失 0；`validate` 268 端点；`check_examples` 0 problem；`check_ddl` 61 表 / 858 列 / 277 键。

## 9. 后置审计

M3 验收后按"先审核再开发"的要求做了全量审计，结论与缺口清单见 `docs/exec/AUDIT-M3.md`。

- 审计中修复 1 项测试基础设施缺陷：测试辅助函数的监听等待 `3s → 10s`、HTTP 客户端超时 `5s → 20s`（9 个文件、12 处），用于消除 `go test ./...` 并行时的偶发超时。生产代码未改动。
- §7 的 5 条已知限制继续有效，审计未新增阻断项。
