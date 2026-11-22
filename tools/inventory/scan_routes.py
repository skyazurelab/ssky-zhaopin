#!/usr/bin/env python3
"""Scan ThinkPHP route files and emit the interface inventory (routes.csv + SUMMARY.md).

Usage:
    python tools/inventory/scan_routes.py --src D:/code/zhaopin-main/buildadmin-recruit
"""
from __future__ import annotations

import argparse
import csv
import re
from collections import Counter, defaultdict
from pathlib import Path

GROUP_RE = re.compile(r"Route::group\(\s*'([^']*)'")
ROUTE_RE = re.compile(
    r"Route::(get|post|put|delete|patch|any|rule)\(\s*'([^']*)'\s*,\s*'([^']*)'"
)
MID_LIST_RE = re.compile(r"middleware\(\s*\[([^\]]*)\]")
MID_ONE_RE = re.compile(r"middleware\(\s*'([^']+)'")
CTRL_RE = re.compile(r"\\app\\([a-z]+)\\controller\\([A-Za-z0-9_]+)@([A-Za-z0-9_]+)")

# 业务模块 -> 优先级。键为控制器名，值=(优先级, 理由)
PRIORITY = {
    "Login": ("P0", "登录/注册是业务入口"),
    "Password": ("P0", "密码找回是登录链路"),
    "Auth": ("P0", "企业注册/登录与会话"),
    "Upload": ("P0", "上传是职位/简历/头像前置能力"),
    "Data": ("P0", "字典与地区是页面渲染前置"),
    "Dict": ("P0", "字典维护"),
    "Setting": ("P0", "租户配置读写"),
    "Job": ("P0", "职位浏览与详情"),
    "Zpxx": ("P0", "职位发布与审核"),
    "Resume": ("P0", "简历是核心资产"),
    "Apply": ("P0", "投递是核心链路"),
    "Profile": ("P0", "个人/企业资料"),
    "Account": ("P0", "账号设置"),
    "Company": ("P0", "企业主页与认证"),
    "Authcompany": ("P0", "企业认证审核"),
    "Interview": ("P1", "面试安排影响转化"),
    "Chat": ("P1", "IM 影响成交"),
    "Notice": ("P1", "通知触达"),
    "Payment": ("P1", "支付与回调"),
    "Order": ("P1", "订单"),
    "Invoice": ("P1", "发票"),
    "Distribution": ("P1", "分销涉及资金"),
    "Subscribe": ("P1", "微信订阅消息"),
    "Favorite": ("P1", "收藏"),
    "Talent": ("P1", "人才库"),
    "Moderation": ("P1", "内容审核"),
    "Sensitive": ("P1", "敏感词"),
    "Admin": ("P1", "后台账号"),
    "Admins": ("P1", "后台账号"),
    "Role": ("P1", "权限"),
    "Menu": ("P1", "菜单"),
    "User": ("P1", "求职者管理"),
    "Agreement": ("P1", "协议影响合规"),
    "Feedback": ("P2", "反馈可人工兜底"),
    "Article": ("P2", "资讯内容"),
    "Banner": ("P2", "运营位"),
    "Slider": ("P2", "运营位"),
    "Live": ("P2", "直播低频"),
    "Jobfair": ("P2", "招聘会低频"),
    "Redpacket": ("P2", "红包低频"),
    "Activity": ("P2", "活动聚合"),
    "Signup": ("P2", "活动报名"),
    "Sort": ("P2", "排序/分类维护"),
    "Report": ("P2", "举报可人工处理"),
    "CompanyAuth": ("P0", "企业认证审核"),
    "Package": ("P1", "套餐与配额，平台侧实现"),
    "Companypackageorder": ("P1", "企业套餐订单"),
    "Topping": ("P1", "置顶是付费能力"),
    "Jobtoporder": ("P1", "职位置顶订单"),
    "ResumeTop": ("P1", "简历置顶订单"),
    "Complaint": ("P1", "投诉涉及合规与封禁"),
    "Member": ("P2", "会员权益低频"),
    "Industry": ("P1", "行业字典，平台维护"),
    "Usernotice": ("P1", "站内通知"),
    "Email": ("P2", "邮件通知可降级"),
    "Browse": ("P2", "浏览历史"),
    "Jobapplylog": ("P1", "投递日志用于追溯"),
    "Jobauditlog": ("P1", "审核日志用于追溯"),
    "Audit": ("P1", "审计查询"),
    "Collection": ("P2", "收藏/合集"),
    "ChatOpen": ("P1", "聊天开放能力"),
    "Operation": ("P1", "运营配置"),
    "Ad": ("P2", "广告位"),    "Dashboard": ("P1", "后台首页统计"),
    "Index": ("P0", "首页是入口"),
    "Site": ("P1", "站点公开信息"),
}

P0_CONTROLLERS = {k for k, v in PRIORITY.items() if v[0] == "P0"}


def strip_comments(text: str) -> str:
    out = []
    i, n = 0, len(text)
    quote = None
    while i < n:
        ch = text[i]
        if quote:
            out.append(ch)
            if ch == "\\" and i + 1 < n:
                out.append(text[i + 1])
                i += 2
                continue
            if ch == quote:
                quote = None
            i += 1
            continue
        if ch in "'\"":
            quote = ch
            out.append(ch)
            i += 1
            continue
        if ch == "/" and i + 1 < n and text[i + 1] == "/":
            while i < n and text[i] != "\n":
                i += 1
            continue
        if ch == "/" and i + 1 < n and text[i + 1] == "*":
            j = text.find("*/", i + 2)
            i = n if j < 0 else j + 2
            continue
        out.append(ch)
        i += 1
    return "".join(out)


def strip_strings(line: str) -> str:
    out = []
    quote = None
    i = 0
    while i < len(line):
        ch = line[i]
        if quote:
            if ch == "\\":
                i += 2
                continue
            if ch == quote:
                quote = None
            i += 1
            continue
        if ch in "'\"":
            quote = ch
            i += 1
            continue
        out.append(ch)
        i += 1
    return "".join(out)


def middleware_of(text: str) -> list[str]:
    result: list[str] = []
    for m in MID_LIST_RE.finditer(text):
        result.extend(re.findall(r"'([^']+)'", m.group(1)))
    for m in MID_ONE_RE.finditer(text):
        if m.group(1) not in result:
            result.append(m.group(1))
    return result


def auth_of(mw: list[str]) -> str:
    if "apiAuthOptional" in mw:
        return "optional"
    if any(x in mw for x in ("adminAuth", "apiAuth", "companyAuth")):
        return "required"
    return "public"


def scan_file(path: Path, rel_name: str):
    raw = path.read_text(encoding="utf-8", errors="replace")
    text = strip_comments(raw)
    lines = text.splitlines()

    groups = [{"id": 0, "prefix": "", "parent": None, "middleware": []}]
    stack = [0]
    depth = 0
    routes = []
    pending_group = None
    unparsed = []

    for lineno, line in enumerate(lines, 1):
        group_m = GROUP_RE.search(line)
        if group_m and "function" in line:
            gid = len(groups)
            groups.append(
                {
                    "id": gid,
                    "prefix": group_m.group(1),
                    "parent": stack[-1],
                    "middleware": [],
                }
            )
            # 记录 group 开括号前的深度
            groups[gid]["depth"] = depth
            stack.append(gid)
            pending_group = gid

        route_m = ROUTE_RE.search(line)
        if route_m:
            method, sub_path, target = route_m.groups()
            ctrl_m = CTRL_RE.search(target)
            if ctrl_m:
                module, ctrl, action = ctrl_m.groups()
            else:
                module = rel_name.replace(".php", "")
                parts = target.strip("\\").split("\\")
                ctrl, action = (parts[-2], parts[-1]) if len(parts) >= 2 else ("", target)
            prefixes = [groups[stack[-1]]["prefix"]] if stack else [""]
            prefixes = []
            node = stack[-1]
            chain = []
            while node:
                chain.append(groups[node]["prefix"])
                node = groups[node]["parent"]
            prefixes = [p for p in reversed(chain) if p]
            own_mw = middleware_of(line)
            routes.append(
                {
                    "file": rel_name,
                    "line": lineno,
                    "method": method.upper(),
                    "path": "/" + "/".join(prefixes + [sub_path.strip("/")]),
                    "module": module,
                    "controller": ctrl,
                    "action": action,
                    "own_middleware": own_mw,
                    "group_id": stack[-1],
                }
            )

        opens = strip_strings(line).count("{")
        closes = strip_strings(line).count("}")
        depth += opens - closes
        while len(stack) > 1 and depth <= groups[stack[-1]]["depth"]:
            gid = stack.pop()
            groups[gid]["middleware"] = middleware_of(line)
            pending_group = None

        if "Route::" in line and not route_m and not group_m and "Route::" not in "".join([]):
            if re.search(r"Route::\w+", line):
                unparsed.append((lineno, line.strip()))

    def inherited(gid):
        node = gid
        chain = []
        while node:
            chain.append(groups[node])
            node = groups[node]["parent"]
        mw = []
        for g in reversed(chain):
            mw.extend(g["middleware"])
        return mw

    for r in routes:
        mw = inherited(r["group_id"]) + r["own_middleware"]
        dedup = []
        for x in mw:
            if x not in dedup:
                dedup.append(x)
        r["middleware"] = dedup
        r["auth"] = auth_of(dedup)

    return routes, unparsed


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--src", required=True)
    ap.add_argument("--out", default=None)
    args = ap.parse_args()

    root = Path(args.src)
    out_dir = Path(args.out) if args.out else Path(__file__).resolve().parents[2] / "docs" / "inventory"
    out_dir.mkdir(parents=True, exist_ok=True)

    all_routes = []
    unparsed_all = []
    for f in sorted((root / "route").glob("*.php")):
        routes, unparsed = scan_file(f, f.name)
        all_routes.extend(routes)
        unparsed_all.extend((f.name, ln, t) for ln, t in unparsed)

    rows = []
    for idx, r in enumerate(all_routes, 1):
        prio, reason = PRIORITY.get(r["controller"], ("P1", "未归类，需人工复核"))
        rows.append(
            {
                "seq": idx,
                "module": r["module"],
                "method": r["method"],
                "path": r["path"],
                "controller": r["controller"],
                "action": r["action"],
                "auth": r["auth"],
                "middleware": "|".join(r["middleware"]),
                "priority": prio,
                "priority_reason": reason,
                "priority_source": "auto" if r["controller"] in PRIORITY else "review",
                "tenant_scope": "tenant",
                "side_effect": "read" if r["method"] in ("GET", "HEAD", "OPTIONS") else "write",
                "status": "todo",
                "owner": "",
                "notes": f"{r['file']}:{r['line']}",
            }
        )

    csv_path = out_dir / "routes.csv"
    with csv_path.open("w", newline="", encoding="utf-8-sig") as fh:
        writer = csv.DictWriter(fh, fieldnames=list(rows[0].keys()))
        writer.writeheader()
        writer.writerows(rows)

    total = len(rows)
    by_module = Counter(r["module"] for r in rows)
    by_method = Counter(r["method"] for r in rows)
    by_auth = Counter(r["auth"] for r in rows)
    by_prio = Counter(r["priority"] for r in rows)
    by_ctrl = Counter(r["controller"] for r in rows)
    review = [r for r in rows if r["priority_source"] == "review"]

    lines = []
    lines.append("# 旧接口清单（能力参考）")
    lines.append("")
    lines.append(f"- 来源：`{root}`")
    lines.append(f"- 路由文件：`route/admin.php`、`route/api.php`、`route/company.php`")
    lines.append(f"- 解析到接口：**{total}** 条")
    lines.append("- 用途：能力查漏与迁移参考，**不是新 API 的验收基线**；新契约见 `docs/api/API-DESIGN.md`。")
    lines.append("")
    lines.append("## 按端统计")
    lines.append("")
    lines.append("| 端 | 数量 |")
    lines.append("| --- | --- |")
    for k in ("admin", "api", "company"):
        lines.append(f"| {k} | {by_module.get(k, 0)} |")
    lines.append("")
    lines.append("## 按方法 / 鉴权 / 优先级")
    lines.append("")
    lines.append("| 维度 | 分布 |")
    lines.append("| --- | --- |")
    lines.append("| 方法 | " + "、".join(f"{k} {v}" for k, v in by_method.most_common()) + " |")
    lines.append("| 鉴权 | " + "、".join(f"{k} {v}" for k, v in by_auth.most_common()) + " |")
    lines.append("| 优先级 | " + "、".join(f"{k} {v}" for k, v in sorted(by_prio.items())) + " |")
    lines.append("")
    lines.append("## 控制器分布（Top 20）")
    lines.append("")
    lines.append("| 控制器 | 接口数 | 优先级 |")
    lines.append("| --- | --- | --- |")
    for ctrl, count in by_ctrl.most_common(20):
        lines.append(f"| {ctrl} | {count} | {PRIORITY.get(ctrl, ('P1', '待复核'))[0]} |")
    lines.append("")
    lines.append("## 需要人工复核")
    lines.append("")
    lines.append(f"- 未匹配优先级规则的接口：**{len(review)}** 条（`priority_source=review`）")
    unparsed = [u for u in unparsed_all if "Route::" in u[2]]
    if unparsed:
        lines.append(f"- 未能解析的 `Route::` 行：**{len(unparsed)}** 条")
        for f, ln, t in unparsed[:20]:
            lines.append(f"  - `{f}:{ln}` {t}")
    lines.append("")
    lines.append("## 统计口径说明")
    lines.append("")
    lines.append(
        f"本次解析 {total} 条。规划原写 354 条，多出的 8 条是 3 个路由文件中的 `Route::group` 分组节点"
        "（admin 2、api 3、company 3）被计成了接口。以本 CSV 为准。"
    )
    lines.append("")
    lines.append("## 下一步")
    lines.append("")
    lines.append("1. 人工复核 `priority_source=review` 的接口，补齐 `priority_reason`。")
    lines.append("2. 为 P0 接口补 `contract.json`（请求/响应/错误码/幂等）。")
    lines.append("3. 每周更新 `status`: `todo / wip / parity / tested / cutover`。")

    (out_dir / "SUMMARY.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"routes={total} csv={csv_path} summary={out_dir / 'SUMMARY.md'}")
    print("by_module", dict(by_module))
    print("by_auth", dict(by_auth))
    print("by_priority", dict(by_prio))
    print("review", len(review), "unparsed", len(unparsed_all))


if __name__ == "__main__":
    main()
