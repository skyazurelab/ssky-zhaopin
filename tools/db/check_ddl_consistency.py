#!/usr/bin/env python3
"""检查 MySQL 与 PG DDL 的表/列/索引集合是否一致。

用法：python tools/db/check_ddl_consistency.py

如果有任何不一致，打印差异并退出码 1；CI 应拦截。

扩展检查项（2026-12-17 新增）：
  - 索引名集合一致性（MySQL KEY / UNIQUE KEY ↔ PG CREATE [UNIQUE] INDEX，
    PG 索引名带表名前缀，见 gen_ddl.pg_index_name）
  - PG DDL 中不得出现裸 `KEY` / `UNIQUE KEY`（必须拆为独立语句）
  - PG 索引名 schema 内全局唯一（MySQL 只要求表内唯一）
  - 每条 PG 语句必须以 ; 结束（否则会和下一条粘连）
  - 列类型标准化后的一致性（bigint unsigned → bigint, tinyint → smallint 等）
  - 已安装 pglast 时，用 PostgreSQL 语法解析全部 PG DDL
"""
from __future__ import annotations

import hashlib
import re
import sys
from pathlib import Path

# Windows 控制台默认不是 UTF-8；固定输出编码，避免中文差异信息打印时抛 UnicodeEncodeError。
if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

ROOT = Path(__file__).resolve().parents[2]
MYSQL_DIR = ROOT / "docs" / "db" / "ddl"
PG_DIR = ROOT / "docs" / "db" / "ddl" / "pg"
OPENGUAUSS_DIR = ROOT / "docs" / "db" / "ddl" / "opengauss"

PG_IDENT_MAX = 63


def pg_index_name(table: str, name: str) -> str:
    """与 tools/db/gen_ddl.py 的 pg_index_name 保持一致。

    MySQL 索引名表内唯一，PG 索引名 schema 内全局唯一，生成时统一加表名前缀。
    """
    if not table:
        return name
    combined = f"{table}_{name}"
    if len(combined) <= PG_IDENT_MAX:
        return combined
    digest = hashlib.sha256(combined.encode("utf-8")).hexdigest()[:8]
    return f"{combined[: PG_IDENT_MAX - 9]}_{digest}"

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
    # OpenGauss 的自增列使用 serial 类型，对应 MySQL 的自增整型列。
    "bigserial": "bigint",
    "serial": "integer",
    "smallserial": "smallint",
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


def check_pg_index_names_global(sql_dir: Path) -> list[str]:
    """PG 索引名在 schema 内必须全局唯一（MySQL 只要求表内唯一）。"""
    errors: list[str] = []
    seen: dict[str, str] = {}
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        for i, line in enumerate(raw.split("\n"), 1):
            m = PG_INDEX_RE.match(line.strip())
            if not m:
                continue
            name = m.group("name").lower()
            if name in seen:
                errors.append(
                    f"{f.name}:{i}: duplicate index name '{name}' already used by {seen[name]}"
                )
                continue
            seen[name] = f"{f.name}:{i}"
    for f in sorted(sql_dir.glob("*.sql")):
        for i, line in enumerate(f.read_text(encoding="utf-8").split("\n"), 1):
            m = re.match(r'^DROP\s+INDEX\s+(?:IF\s+EXISTS\s+)?[`"\']?(\w+)[`"\']?', line.strip(), re.IGNORECASE)
            if m:
                name = m.group(1).lower()
                if name not in seen:
                    errors.append(f"{f.name}:{i}: DROP INDEX '{name}' refers to an unknown index")
    return errors


def check_pg_syntax(sql_dir: Path) -> list[str]:
    """用 PostgreSQL 官方语法（通过 pglast）解析 PG DDL。

    未安装 pglast 时跳过（本地可不装）；CI 的 check-ddl job 会安装并要求通过。
    """
    try:
        from pglast import parser  # type: ignore[import-not-found]
    except ImportError:
        print("note: pglast 未安装，跳过 PG 语法解析校验（pip install pglast 可启用）")
        return []

    errors: list[str] = []
    for f in sorted(sql_dir.glob("*.sql")):
        raw = f.read_text(encoding="utf-8")
        try:
            parser.parse_sql(raw)
        except Exception as exc:  # noqa: BLE001 - 解析器的异常类型由 pglast 决定
            errors.append(f"{f.name}: PG syntax error: {exc}")
    return errors


def check_statement_terminators_pg(sql_dir: Path) -> list[str]:
    """PG DDL 每个语句必须以 ; 结束，否则会与下一条语句粘连成非法 SQL。"""
    errors: list[str] = []
    for f in sorted(sql_dir.glob("*.sql")):
        lines = f.read_text(encoding="utf-8").split("\n")
        for i, line in enumerate(lines, 1):
            stripped = line.strip()
            if not stripped or stripped.startswith("--"):
                continue
            # CREATE TABLE 的收尾括号必须带分号
            if stripped == ")":
                errors.append(f"{f.name}:{i}: statement not terminated: bare ')' should be ');'")
        last = next((l.strip() for l in reversed(lines) if l.strip()), "")
        if last and not last.endswith(";"):
            errors.append(f"{f.name}: last statement not terminated: {last[:60]}")
    return errors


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


def check_no_identity_opengauss(sql_dir: Path) -> list[str]:
    """OpenGauss 6.0 不支持 GENERATED ... AS IDENTITY，DDL 必须使用 serial 列。"""
    pattern = re.compile(r"\bGENERATED\s+(?:BY\s+DEFAULT|ALWAYS)\s+AS\s+IDENTITY\b", re.IGNORECASE)
    errors: list[str] = []
    for f in sorted(sql_dir.glob("*.sql")):
        for i, line in enumerate(f.read_text(encoding="utf-8").split("\n"), 1):
            if pattern.search(line):
                errors.append(f"{f.name}:{i}: identity column syntax is not supported by OpenGauss: {line.strip()[:60]}")
    return errors


def check_pg_like_dir(sql_dir: Path, label: str) -> list[str]:
    """检查 PG 兼容方言 DDL（PostgreSQL / OpenGauss）与 MySQL 源的一致性。"""
    mysql = parse_tables(MYSQL_DIR)
    target = parse_tables(sql_dir)
    errors: list[str] = []

    missing = set(mysql.keys()) - set(target.keys())
    extra = set(target.keys()) - set(mysql.keys())
    if missing:
        errors.append(f"Tables in MySQL but missing in {label}: {sorted(missing)}")
    if extra:
        errors.append(f"Tables in {label} but missing in MySQL: {sorted(extra)}")

    for table in sorted(set(mysql.keys()) & set(target.keys())):
        mc = mysql[table]
        tc = target[table]
        miss = mc - tc
        extra_cols = tc - mc
        if miss:
            errors.append(f"Table '{table}': columns missing in {label}: {sorted(miss)}")
        if extra_cols:
            errors.append(f"Table '{table}': extra columns in {label}: {sorted(extra_cols)}")

    # B3 新增：索引一致性
    mysql_idx = parse_indexes_mysql(MYSQL_DIR)
    target_idx = parse_indexes_pg(sql_dir)
    for table in sorted(set(mysql_idx.keys()) | set(target_idx.keys())):
        # 生成器给每个索引加了表名前缀（PG 全局唯一），比对时按同样规则换算
        mi = {pg_index_name(table, name) for name in mysql_idx.get(table, set())}
        ti = target_idx.get(table, set())
        miss = mi - ti
        extra_idx = ti - mi
        if miss:
            errors.append(f"Table '{table}': indexes missing in {label}: {sorted(miss)}")
        if extra_idx:
            errors.append(f"Table '{table}': extra indexes in {label}: {sorted(extra_idx)}")

    # B3 新增：DDL 裸 KEY 检查
    errors.extend(check_no_bare_key_pg(sql_dir))
    # 索引名全局唯一 + 语句终止符 + PG 语法解析（需 pglast）
    errors.extend(check_pg_index_names_global(sql_dir))
    errors.extend(check_statement_terminators_pg(sql_dir))
    errors.extend(check_pg_syntax(sql_dir))

    # 列类型一致性
    mysql_cols = parse_columns_with_types(MYSQL_DIR)
    target_cols = parse_columns_with_types(sql_dir)
    for table in sorted(set(mysql_cols.keys()) & set(target_cols.keys())):
        mc = mysql_cols[table]
        tc = target_cols[table]
        for col in sorted(set(mc.keys()) & set(tc.keys())):
            mt = mc[col]
            tt = tc[col]
            if mt != tt:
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
                if (mt, tt) not in equiv:
                    errors.append(f"Table '{table}' column '{col}': type mismatch MySQL={mt} vs {label}={tt}")
    return errors


def main() -> None:
    mysql = parse_tables(MYSQL_DIR)
    errors: list[str] = []
    errors.extend(check_pg_like_dir(PG_DIR, "PG"))
    errors.extend(check_pg_like_dir(OPENGUAUSS_DIR, "OpenGauss"))
    errors.extend(check_no_identity_opengauss(OPENGUAUSS_DIR))

    if errors:
        print("DDL consistency check FAILED:")
        for e in errors:
            print(f"  - {e}")
        sys.exit(1)
    else:
        print(f"OK. {len(mysql)} tables consistent between MySQL, PG and OpenGauss.")


if __name__ == "__main__":
    main()
