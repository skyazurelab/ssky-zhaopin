# 旧接口清单（能力参考）

由 `tools/inventory/scan_routes.py` 从旧 PHP 路由文件生成。**仅用于能力查漏，不作为新 API 的验收基线**；新契约见 `docs/api/API-DESIGN.md` 与 `docs/api/RESOURCE-MAP.md`。

## 文件

| 文件 | 说明 |
| --- | --- |
| `routes.csv` | 346 条接口，一行一个 method + path |
| `SUMMARY.md` | 按端 / 方法 / 鉴权 / 优先级 / 控制器的统计，以及人工复核清单 |
| `capabilities.csv` | 能力清单种子：角色、端、优先级、旧接口来源、目标端点，驱动新 API 设计 |

## 重新生成

```powershell
python tools/inventory/scan_routes.py --src D:/code/zhaopin-main/buildadmin-recruit
```

## 字段

| 字段 | 说明 |
| --- | --- |
| `seq` | 行号 |
| `module` | `admin` / `api` / `company`，来自控制器命名空间 |
| `method` / `path` | 路由方法与完整路径 |
| `controller` / `action` | 控制器与动作 |
| `auth` | `required` / `optional` / `public`，由中间件推导 |
| `middleware` | 继承分组后的有效中间件 |
| `priority` | P0/P1/P2，规则见 `scan_routes.py` 的 `PRIORITY` |
| `priority_reason` | 分级理由 |
| `priority_source` | `auto` 表示命中规则，`review` 表示需人工判定 |
| `side_effect` | `read` / `write` |
| `status` | `todo / wip / parity / tested / cutover` |
| `notes` | 默认记录源文件与行号，人工复核可追加结论 |

## 统计口径修正

规划原写 354 个接口，按 `Route::` 统计为 185 + 96 + 73。实际逐条解析后是 **346** 条：

- 8 条差额是 3 个路由文件里的 `Route::group` 分组节点（admin 2、api 3、company 3）被当成了接口。
- 当前分布：admin 183、api 93、company 70；P0 104、P1 164、P2 78。
- P0 104 条低于规划设定的 120 条上限，MVP 范围成立。

## 使用约定

- 新增接口先改 CSV 的 `status=todo`，实现后改 `wip`，契约 diff 为 0 改 `parity`，双租户用例通过改 `tested`，切流后改 `cutover`。
- `priority_source=review` 必须清零后才允许冻结接口范围。
- P2 允许上线时返回“功能升级中”，但页面必须有提示，不能静默 404。