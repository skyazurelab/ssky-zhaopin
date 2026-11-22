# 旧接口清单（能力参考）

- 来源：`D:\code\zhaopin-main\buildadmin-recruit`
- 路由文件：`route/admin.php`、`route/api.php`、`route/company.php`
- 解析到接口：**346** 条
- 用途：能力查漏与迁移参考，**不是新 API 的验收基线**；新契约见 `docs/api/API-DESIGN.md`。

## 按端统计

| 端 | 数量 |
| --- | --- |
| admin | 183 |
| api | 93 |
| company | 70 |

## 按方法 / 鉴权 / 优先级

| 维度 | 分布 |
| --- | --- |
| 方法 | POST 171、GET 161、PUT 9、DELETE 5 |
| 鉴权 | required 311、public 28、optional 7 |
| 优先级 | P0 104、P1 164、P2 78 |

## 控制器分布（Top 20）

| 控制器 | 接口数 | 优先级 |
| --- | --- | --- |
| Apply | 15 | P0 |
| Interview | 15 | P1 |
| Notice | 15 | P1 |
| Resume | 14 | P0 |
| Payment | 14 | P1 |
| Live | 11 | P2 |
| Login | 10 | P0 |
| Signup | 10 | P2 |
| Package | 9 | P1 |
| Distribution | 9 | P1 |
| Redpacket | 9 | P2 |
| Article | 9 | P2 |
| Job | 9 | P0 |
| Profile | 9 | P0 |
| Invoice | 8 | P1 |
| Company | 7 | P0 |
| Authcompany | 7 | P0 |
| Zpxx | 7 | P0 |
| Jobfair | 7 | P2 |
| Chat | 7 | P1 |

## 需要人工复核

- 未匹配优先级规则的接口：**0** 条（`priority_source=review`）

## 统计口径说明

本次解析 346 条。规划原写 354 条，多出的 8 条是 3 个路由文件中的 `Route::group` 分组节点（admin 2、api 3、company 3）被计成了接口。以本 CSV 为准。

## 下一步

1. 人工复核 `priority_source=review` 的接口，补齐 `priority_reason`。
2. 为 P0 接口补 `contract.json`（请求/响应/错误码/幂等）。
3. 每周更新 `status`: `todo / wip / parity / tested / cutover`。
