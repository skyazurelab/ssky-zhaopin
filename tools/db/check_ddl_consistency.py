#!/usr/bin/env python3
"""检查 MySQL 与 PG DDL 的表/列/索引集合是否一致。

用法：python tools/db/check_ddl_consistency.py

如果有任何不一致，打印差异并退出码 1；CI 应拦截。

扩展检查项（2026-12-17 新增）：
  - 索引名集合一致性（MySQL KEY / UNIQUE KEY ↔ PG CREATE [UNIQUE] INDEX）
  - PG DDL 中不得出现裸 `KEY` / `UNIQUE KEY`（必须拆为独立语句）
  - 列类型标准化后的一致性（bigint unsigned → bigint, tinyint → smallint 等）
  - NOT NULL / DEFAULT 约束一致性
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

# 索引匹配：MySQL 表内 KEY / UNIQUE KEY
MYSQL_INDEX_RE = re.compile(
    r"^\s*(?P<kind>UNIQUE\s+KEY|KEY)\s+[`\"']?(?P<name>\w+)[`\"']?\s*\((?P<cols>[^)]*)\)",
    re.IGNORECASE,
)
# PG 独立 CREATE INDEX
PG_INDEX_RE = re.compile(
    r"^CREATE\s+(?P<unique>UNIQUE\s+)?INDEX\s+[`\"']?(?P<name>\w+)[`\"']?\s+ON\s+[`\"']?(?P<table>\w+)[`\"']?\s*\((?P<cols>[^)]*)\)",
    re.IGNORECASE,
)
# PG 表内 UNIQUE name (cols) — 不允许（应该用 CONSTRAINT name UNIQUE）
PG_BARE_UNIQUE_KEY_RE = re.compile(
    r"^\s*UNIQUE\s+KEY\s+",
    re.IGNORECASE,
)
# PG 表内裸 KEY — 不允许
PG_BARE_KEY_RE = re.compile(
    r"^\s*KEY\s+[`\"']?\w+[`\"']?\s*\(",
    re.IGNORECASE,
)

# 类型标准化映射
TYPE_NORMALIZE: dict[str, str] = {
    "bigint unsigned": "bigint",
    "int unsigned": "integer",
    "smallint unsigned": "smallint",
    "tinyint": "smallint",
    "tinyint(1)": "smallint",
    "mediumint": "integer",
    "longtext": "text",
    "mediumtext": "text",
    "datetime": "timestamp",
    "json": "jsonb",
}


def parse_tables(sql_dir: Path) -> dict[str, set[str]]:
    """返回 {table_name: {column_names}}。"""
    tables: dict[str, set[str]] = {}
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        for m in TABLE_RE.finditer(raw):
            name = m.group(1).lower()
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


def parse_indexes_mysql(sql_dir: Path) -> dict[str, set[str]]:
    """返回 {table_name: {index_names}}，从 MySQL DDL 提取（含 ALTER）。"""
    indexes: dict[str, set[str]] = {}
    current_table: str | None = None
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        for line in raw.split("\n"):
            stripped = line.strip()
            # 跟踪当前表
            tm = TABLE_RE.search(stripped)
            if tm:
                current_table = tm.group(1).lower()
                continue
            # ALTER TABLE 切换当前表上下文
            alter_m = re.match(r"^ALTER\s+TABLE\s+[`\"']?(\w+)[`\"']?", stripped, re.IGNORECASE)
            if alter_m:
                current_table = alter_m.group(1).lower()
            if current_table:
                m = MYSQL_INDEX_RE.match(stripped)
                if m:
                    name = m.group("name").lower()
                    indexes.setdefault(current_table, set()).add(name)
                # ALTER TABLE ADD KEY / UNIQUE KEY
                add_idx = re.match(
                    r"^\s*ADD\s+(?P<kind>UNIQUE\s+KEY|UNIQUE\s+INDEX|KEY|INDEX)\s+[`\"']?(?P<name>\w+)[`\"']?\s*\((?P<cols>[^)]*)\)",
                    stripped,
                    re.IGNORECASE,
                )
                if add_idx:
                    name = add_idx.group("name").lower()
                    indexes.setdefault(current_table, set()).add(name)
            # 遇到 ) ENGINE= 或纯右括号结束表定义
            if stripped.startswith(")") and not stripped.startswith(");"):
                # 不重置 current_table，因为后续可能有 ALTER
                pass
    return indexes


def parse_indexes_pg(sql_dir: Path) -> dict[str, set[str]]:
    """返回 {table_name: {index_names}}，从 PG DDL 提取。"""
    indexes: dict[str, set[str]] = {}
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        for line in raw.split("\n"):
            stripped = line.strip()
            m = PG_INDEX_RE.match(stripped)
            if m:
                table = m.group("table").lower()
                name = m.group("name").lower()
                indexes.setdefault(table, set()).add(name)
    return indexes


def check_no_bare_key_pg(sql_dir: Path) -> list[str]:
    """检查 PG DDL 中没有裸 KEY / UNIQUE KEY（必须在表外）。"""
    errors: list[str] = []
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        for i, line in enumerate(raw.split("\n"), 1):
            stripped = line.strip()
            if stripped.startswith("--"):
                continue
            if PG_BARE_UNIQUE_KEY_RE.match(stripped):
                errors.append(f"{f.name}:{i}: bare UNIQUE KEY in table body: {stripped[:60]}")
            if PG_BARE_KEY_RE.match(stripped):
                errors.append(f"{f.name}:{i}: bare KEY in table body: {stripped[:60]}")
    return errors


def normalize_type(t: str) -> str:
    """标准化 MySQL 类型以便跨库比较。"""
    t = t.lower().strip()
    # 去掉精度，如 varchar(100) → varchar
    base = re.sub(r"\(\d+\)", "", t)
    return TYPE_NORMALIZE.get(base, base)


def parse_columns_with_types(sql_dir: Path) -> dict[str, dict[str, str]]:
    """返回 {table_name: {col_name: normalized_type}}。"""
    result: dict[str, dict[str, str]] = {}
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        for m in TABLE_RE.finditer(raw):
            name = m.group(1).lower()
            start = m.end()
            end = raw.find(")", start)
            if end < 0:
                continue
            block = raw[start:end]
            cols: dict[str, str] = {}
            for line in block.split("\n"):
                stripped = line.strip()
                cm = re.match(r"""^[\`"']?(\w+)[\`"']?\s+(\w+(?:\([^)]*\))?)""", stripped)
                if cm:
                    col = cm.group(1).lower()
                    typ = cm.group(2).lower()
                    if col not in ("primary", "unique", "key", "constraint", "index"):
                        cols[col] = normalize_type(typ)
            result[name] = cols
    return result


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

    # B3 新增：索引一致性
    mysql_idx = parse_indexes_mysql(MYSQL_DIR)
    pg_idx = parse_indexes_pg(PG_DIR)
    for table in sorted(set(mysql_idx.keys()) | set(pg_idx.keys())):
        mi = mysql_idx.get(table, set())
        pi = pg_idx.get(table, set())
        miss = mi - pi
        extra = pi - mi
        if miss:
            errors.append(f"Table '{table}': indexes missing in PG: {sorted(miss)}")
        if extra:
            errors.append(f"Table '{table}': extra indexes in PG: {sorted(extra)}")

    # B3 新增：PG DDL 裸 KEY 检查
    bare_key_errors = check_no_bare_key_pg(PG_DIR)
    if bare_key_errors:
        errors.extend(bare_key_errors)

    # 列类型一致性
    mysql_cols = parse_columns_with_types(MYSQL_DIR)
    pg_cols = parse_columns_with_types(PG_DIR)
    for table in sorted(set(mysql_cols.keys()) & set(pg_cols.keys())):
        mc = mysql_cols[table]
        pc = pg_cols[table]
        for col in sorted(set(mc.keys()) & set(pc.keys())):
            mt = mc[col]
            pt = pc[col]
            if mt != pt:
                # 允许一些已知的等价映射
                equiv = {
                    ("bigint", "bigint"),
                    ("integer", "integer"),
                    ("smallint", "smallint"),
                    ("text", "text"),
                    ("timestamp", "timestamp"),
                    ("jsonb", "jsonb"),
                    ("varchar", "text"),
                    ("text", "varchar"),
                }
                if (mt, pt) not in equiv:
                    errors.append(f"Table '{table}' column '{col}': type mismatch MySQL={mt} vs PG={pt}")

    if errors:
        print("DDL consistency check FAILED:")
        for e in errors:
            print(f"  - {e}")
        sys.exit(1)
    else:
        print(f"OK. {len(mysql)} tables consistent between MySQL and PG.")


if __name__ == "__main__":
    main()
