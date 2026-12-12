#!/usr/bin/env python3
"""比对已实现路由与 OpenAPI 契约，输出缺失/多余端点。

用法：
    python tools/exec/check_routes.py                # 默认比对 auth、job-posts、files、resumes 四个已实现域
    python tools/exec/check_routes.py --only auth    # 只比对某个契约文件
    python tools/exec/check_routes.py --all          # 全量比对（未实现的域会大量报缺失）

实现路由来源：cd server && go run ./hack/routecheck
"""
from __future__ import annotations

import argparse
import os
import re
import subprocess
import sys

try:
    import yaml
except ImportError:  # pragma: no cover
    print("需要 PyYAML：pip install pyyaml")
    sys.exit(2)

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
OPENAPI_DIR = os.path.join(ROOT, "docs", "api", "openapi")
SERVER_DIR = os.path.join(ROOT, "server")

DEFAULT_TARGETS = ["auth", "job-posts", "files", "resumes", "applications", "interviews", "notifications", "conversations", "catalog", "home", "companies", "banners", "feedback", "system", "moderation", "articles", "job-fairs", "agreements", "admin-users", "activities", "orders", "platform", "job-seekers"]
# /metrics 是运维端点，不进 OpenAPI 契约。
IGNORED_ROUTES = {"/healthz", "/readyz", "/metrics", "/*"}


def load_contract(targets: list[str]) -> set[tuple[str, str]]:
    ops: set[tuple[str, str]] = set()
    names = targets or [f[:-5] for f in sorted(os.listdir(OPENAPI_DIR)) if f.endswith(".yaml")]
    for name in names:
        path = os.path.join(OPENAPI_DIR, f"{name}.yaml")
        if not os.path.exists(path):
            print(f"跳过不存在的契约：{path}")
            continue
        doc = yaml.safe_load(open(path, encoding="utf-8"))
        for route, item in (doc.get("paths") or {}).items():
            for method in item:
                if method.lower() in {"get", "post", "put", "patch", "delete", "head", "options"}:
                    ops.add((method.upper(), normalize(route)))
    return ops


def normalize(route: str) -> str:
    # /job-posts/{id} -> /job-posts/:id
    return re.sub(r"\{([^}]+)\}", r":\1", route.rstrip("/") or "/")


def load_routes() -> set[tuple[str, str]]:
    proc = subprocess.run(
        ["go", "run", "./hack/routecheck"],
        cwd=SERVER_DIR,
        capture_output=True,
        text=True,
        encoding="utf-8",
    )
    if proc.returncode != 0:
        print(proc.stderr[-2000:])
        raise SystemExit("routecheck 执行失败")
    routes: set[tuple[str, str]] = set()
    for line in proc.stdout.splitlines():
        line = line.strip()
        if not line or line.startswith("method,"):
            continue
        # 过滤服务日志等噪声行，只接受 METHOD,/path 形式。
        match = re.match(r"^([A-Z]+),(/\S*)$", line)
        if not match:
            continue
        method, _, path = line.partition(",")
        method = method.strip().upper()
        path = normalize(path.strip())
        if path in IGNORED_ROUTES or method == "ALL":
            continue
        routes.add((method, path))
    return routes


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--only", default="", help="逗号分隔的契约文件名（不含 .yaml）")
    parser.add_argument("--all", action="store_true", help="全量比对")
    args = parser.parse_args()

    targets = [] if args.all else ([t.strip() for t in args.only.split(",") if t.strip()] or DEFAULT_TARGETS)
    contract = load_contract(targets)
    implemented = load_routes()

    missing = sorted(contract - implemented)
    extra = sorted(implemented - contract)

    print(f"契约端点 {len(contract)} 条，实现端点 {len(implemented)} 条（比对范围：{targets or '全部契约'}）")
    if missing:
        print(f"\n未实现 {len(missing)} 条：")
        for method, path in missing:
            print(f"  {method:6s} {path}")
    if extra:
        print(f"\n契约外 {len(extra)} 条：")
        for method, path in extra:
            print(f"  {method:6s} {path}")
    if not missing and not extra:
        print("\nOK: 端点与契约完全一致")
    return 1 if missing else 0


if __name__ == "__main__":
    sys.exit(main())

