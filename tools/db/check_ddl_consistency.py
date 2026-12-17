#!/usr/bin/env python3
"""检查 MySQL 与 PG DDL 的表/列集合是否一致。

用法：python tools/db/check_ddl_consistency.py

如果有任何不一致，打印差异并退出码 1；CI 应拦截。
"""
from __future__ import annotations
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
MYSQL_DIR = ROOT / "docs" / "db" / "ddl"
PG_DIR = ROOT / "docs" / "db" / "ddl" / "pg"

TABLE_RE = re.compile(r"CREATE\s+TABLE\s+[`\"']?(\w+)[`\"']?\s*\(", re.IGNORECASE)
COL_RE = re.compile(r"^\s+[`\"']?(\w+)[`\"']?\s+\w+", re.MULTILINE)


def parse_tables(sql_dir: Path) -> dict[str, set[str]]:
    """返回 {table_name: {column_names}}。"""
    tables: dict[str, set[str]] = {}
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        for m in TABLE_RE.finditer(raw):
            name = m.group(1).lower()
            # 取该 CREATE TABLE 块内的列定义
            start = m.end()
            end = raw.find(")", start)
            if end < 0:
                continue
            block = raw[start:end]
            cols = set()
            for cm in COL_RE.finditer(block):
                col = cm.group(1).lower()
                if col not in ("primary", "unique", "key", "constraint", "index"):
                    cols.add(col)
            tables[name] = cols
    return tables


def main() -> None:
    mysql = parse_tables(MYSQL_DIR)
    pg = parse_tables(PG_DIR)

    missing_in_pg = set(mysql.keys()) - set(pg.keys())
    extra_in_pg = set(pg.keys()) - set(mysql.keys())

    errors: list[str] = []
    if missing_in_pg:
        errors.append(f"Tables in MySQL but missing in PG: {sorted(missing_in_pg)}")
    if extra_in_pg:
        errors.append(f"Tables in PG but missing in MySQL: {sorted(extra_in_pg)}")

    for table in sorted(set(mysql.keys()) & set(pg.keys())):
        mc = mysql[table]
        pc = pg[table]
        miss = mc - pc
        extra = pc - mc
        if miss:
            errors.append(f"Table '{table}': columns missing in PG: {sorted(miss)}")
        if extra:
            errors.append(f"Table '{table}': extra columns in PG: {sorted(extra)}")

    if errors:
        print("DDL consistency check FAILED:")
        for e in errors:
            print(f"  - {e}")
        sys.exit(1)
    else:
        print(f"OK. {len(mysql)} tables consistent between MySQL and PG.")


if __name__ == "__main__":
    main()
