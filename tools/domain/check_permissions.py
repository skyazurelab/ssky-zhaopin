"""Validate docs/domain/permissions.csv: unique codes, existing parents, scope rules."""
import csv
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SRC = ROOT / "docs" / "domain" / "permissions.csv"

rows = list(csv.DictReader(SRC.open(encoding="utf-8")))
codes = [r["code"] for r in rows]
problems = []

dups = {c for c in codes if codes.count(c) > 1}
for c in sorted(dups):
    problems.append(f"duplicate code: {c}")

known = set(codes)
menus = {r["code"] for r in rows if r["type"] == "menu"}
for r in rows:
    if not r["code"] or not r["name"]:
        problems.append(f"empty code/name: {r}")
    if r["type"] not in ("menu", "action"):
        problems.append(f"bad type: {r['code']} -> {r['type']}")
    if r["scope"] not in ("admin", "company", "platform"):
        problems.append(f"bad scope: {r['code']} -> {r['scope']}")
    if r["type"] == "action":
        if not r["parent_code"]:
            problems.append(f"action without parent: {r['code']}")
        elif r["parent_code"] not in known:
            problems.append(f"unknown parent: {r['code']} -> {r['parent_code']}")
        elif r["parent_code"] not in menus:
            problems.append(f"parent is not a menu: {r['code']} -> {r['parent_code']}")
        elif "." not in r["code"]:
            problems.append(f"action code should be dotted: {r['code']}")
    else:
        if r["parent_code"]:
            problems.append(f"menu with parent: {r['code']}")

scopes = {}
for r in rows:
    scopes.setdefault(r["scope"], 0)
    scopes[r["scope"]] += 1

print(f"rows={len(rows)} menus={len(menus)} " + " ".join(f"{k}={v}" for k, v in sorted(scopes.items())))
if problems:
    print(f"FAIL: {len(problems)} problem(s)")
    for p in problems:
        print("  -", p)
    sys.exit(1)
print("OK: permission codes valid")