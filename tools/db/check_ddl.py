"""Structural checks for docs/db/ddl/*.sql (MySQL 8, no server required)."""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DDL = ROOT / "docs" / "db" / "ddl"
DECIMAL_ALLOW = {"longitude", "latitude", "commission_rate"}
# 全库唯一只有 INSERT、没有 UPDATE 的表（见 PLAN-MULTI-DB §10.6.3），不要求 updated_at。
UPDATED_AT_EXEMPT = {"user_status_log"}
TENANT_FILE = "003_tenant.sql"

TABLE_RE = re.compile(r"CREATE TABLE `(\w+)` \((.*?)\n\) ENGINE=([^\n]*)", re.S)
ALTER_RE = re.compile(r"ALTER TABLE `(\w+)`(.*?);", re.S)
ADD_COLUMN_RE = re.compile(r"ADD COLUMN `(\w+)`")

problems = []
stats = {"tables": 0, "columns": 0, "keys": 0}
seen_tables = {}
table_columns = {}


def fail(table, msg):
    problems.append(f"{table}: {msg}")


for path in sorted(DDL.glob("*.sql")):
    text = path.read_text(encoding="utf-8")
    if "AFTER " in text:
        fail(path.name, "leftover AFTER clause (patch parsing bug)")
    tables = TABLE_RE.findall(text)
    alters = ALTER_RE.findall(text)
    if not tables and not alters:
        fail(path.name, "no CREATE TABLE or ALTER TABLE parsed")
    for name, body, tail in tables:
        stats["tables"] += 1
        if name in seen_tables:
            fail(name, f"duplicate CREATE TABLE (also in {seen_tables[name]})")
        else:
            seen_tables[name] = path.name
        lines = [l.strip().rstrip(",") for l in body.split("\n") if l.strip()]
        columns, keys = {}, []
        for line in lines:
            cm = re.match(r"`(\w+)`\s+(\S+)(.*)$", line)
            km = re.match(r"(UNIQUE\s+)?KEY\s+`(\w+)`\s*\(([^)]*)\)", line)
            pm = re.match(r"PRIMARY KEY\s*\(`?(\w+)`?\)", line)
            if cm:
                columns[cm.group(1)] = (cm.group(2).lower(), cm.group(3))
                stats["columns"] += 1
            elif km:
                keys.append((km.group(2), [c.strip().strip("`") for c in km.group(3).split(",")]))
                stats["keys"] += 1
            elif pm:
                keys.append(("PRIMARY", [pm.group(1)]))
                stats["keys"] += 1
            elif line:
                fail(name, f"unparsed line: {line[:60]}")

        pk = [k for k, _ in keys if k == "PRIMARY"]
        if len(pk) != 1:
            fail(name, f"expected exactly one PRIMARY KEY, got {len(pk)}")

        for key_name, cols in keys:
            if key_name != "PRIMARY" and len(key_name) > 64:
                fail(name, f"index name too long: {key_name}")
            for col in cols:
                if col not in columns:
                    fail(name, f"key {key_name} references missing column {col}")
        names = [k for k, _ in keys if k != "PRIMARY"]
        if len(names) != len(set(names)):
            fail(name, "duplicate index names")
        table_columns[name] = set(columns)

        for required in ("created_at", "updated_at"):
            if required not in columns and not (required == "updated_at" and name in UPDATED_AT_EXEMPT):
                fail(name, f"missing audit column {required}")

        is_tenant = path.name == TENANT_FILE
        order = list(columns)
        if is_tenant:
            if "tenant_id" not in columns:
                fail(name, "tenant table without tenant_id")
            elif order[1] != "tenant_id":
                fail(name, f"tenant_id is not the 2nd column ({order[:3]})")
        elif path.name == "002_global.sql" and "tenant_id" in columns:
            fail(name, "global table must not have tenant_id")

        for col, (typ, attrs) in columns.items():
            if col.endswith("_cent") and not typ.startswith("bigint"):
                fail(name, f"{col} must be bigint, got {typ}")
            if typ.startswith("decimal") and col not in DECIMAL_ALLOW:
                fail(name, f"unexpected decimal column {col}")
            if col in ("id",) and typ not in ("bigint", "char(26)"):
                fail(name, f"id type must be bigint/char(26), got {typ}")
            if col == "status" and not typ.startswith("varchar"):
                fail(name, f"status must be varchar enum, got {typ}")

        if "ENGINE=InnoDB" not in "ENGINE=" + tail:
            fail(name, "engine is not InnoDB")
        if "utf8mb4" not in tail:
            fail(name, "charset is not utf8mb4")
        if "COMMENT=" not in tail:
            fail(name, "missing table comment")

    for name, body in alters:
        if name not in seen_tables:
            fail(path.name, f"ALTER TABLE targets unknown table {name}")
            continue
        for column in ADD_COLUMN_RE.findall(body):
            if column in table_columns[name]:
                fail(name, f"duplicate column {column} in {path.name}")
            else:
                table_columns[name].add(column)

print(f"tables={stats['tables']} columns={stats['columns']} keys={stats['keys']}")
if problems:
    print(f"FAIL: {len(problems)} problem(s)")
    for item in problems:
        print("  -", item)
    sys.exit(1)
print("OK: DDL structure valid")
