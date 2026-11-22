"""校验 docs/inventory/capabilities.csv 引用的端点是否真实存在于契约。

能力清单是排期与验收的入口：端点写错或已被合并，会让"能力已覆盖"变成假象。
"""

from __future__ import annotations

import csv
import re
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2]
OPENAPI = ROOT / "docs" / "api" / "openapi"
CAPS = ROOT / "docs" / "inventory" / "capabilities.csv"
METHODS = {"get", "post", "put", "patch", "delete"}
TOKEN = re.compile(r"^([A-Z/]+)\s+(/.*)$")


def load_paths() -> dict[str, set[str]]:
    index: dict[str, set[str]] = {}
    for path in sorted(OPENAPI.glob("*.yaml")):
        doc = yaml.safe_load(path.read_text(encoding="utf-8")) or {}
        for url, ops in (doc.get("paths") or {}).items():
            index.setdefault(url, set()).update(m.upper() for m in ops if m in METHODS)
    return index


def main() -> int:
    index = load_paths()
    problems: list[str] = []
    rows = 0
    with CAPS.open(encoding="utf-8") as fh:
        for row in csv.DictReader(fh):
            rows += 1
            for raw in row["endpoints"].split(";"):
                token = raw.strip()
                if not token:
                    continue
                match = TOKEN.match(token)
                if not match:
                    problems.append(f"{row['capability']}: 无法解析 {token!r}")
                    continue
                methods, url = match.group(1).split("/"), match.group(2)
                if url not in index:
                    problems.append(f"{row['capability']}: 端点不存在 {url}")
                    continue
                for method in methods:
                    if method not in index[url]:
                        problems.append(f"{row['capability']}: {url} 不支持 {method}")

    print(f"契约路径 {len(index)} 条，能力 {rows} 项")
    for problem in problems:
        print(f"  - {problem}")
    print(f"能力引用: {len(problems)} problem(s)")
    return 1 if problems else 0


if __name__ == "__main__":
    raise SystemExit(main())
