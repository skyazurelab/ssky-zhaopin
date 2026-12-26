"""Generate docs/db/schema.md from the executable DDL files.

The legacy generator (gen_schema.py) reads the old MySQL dump and also rewrites
the base DDL. This generator is read-only: it consumes docs/db/ddl/*.sql in
filename order, applies CREATE TABLE and the ALTER TABLE clauses used by the
incremental migrations, and writes the final schema reference.

Usage:
    python tools/db/gen_schema_from_ddl.py
    python tools/db/gen_schema_from_ddl.py --dry-run
    python tools/db/gen_schema_from_ddl.py --stdout
"""

from __future__ import annotations

import argparse
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DDL_DIR = ROOT / "docs" / "db" / "ddl"
MD_OUT = ROOT / "docs" / "db" / "schema.md"

TABLE_RE = re.compile(r"CREATE TABLE `(\w+)` \((.*?)\n\) ENGINE=([^\n;]*)", re.S)
ALTER_RE = re.compile(r"ALTER TABLE `(\w+)`\s+(.*?);", re.S)
COMMENT_RE = re.compile(r"COMMENT\s+'((?:[^'\\]|\\.)*)'")
DEFAULT_RE = re.compile(r"DEFAULT\s+('(?:[^'\\]|\\.)*'|\S+)", re.I)
PRIMARY_RE = re.compile(r"PRIMARY KEY\s*\(([^)]*)\)", re.I)
KEY_RE = re.compile(r"^(UNIQUE\s+)?KEY\s+`(\w+)`\s*\(([^)]*)\)$", re.I)
DROP_INDEX_RE = re.compile(r"DROP\s+INDEX\s+`(\w+)`$", re.I)


def unescape(value: str) -> str:
    return value.replace("\\'", "'").replace("\\\\", "\\")


def split_top_level(text: str) -> list[str]:
    parts, buf = [], []
    depth, quote, escaped = 0, "", False
    for ch in text:
        if quote:
            buf.append(ch)
            if escaped:
                escaped = False
            elif ch == "\\":
                escaped = True
            elif ch == quote:
                quote = ""
            continue
        if ch in ("'", '"', "`"):
            quote = ch
            buf.append(ch)
        elif ch == "(":
            depth += 1
            buf.append(ch)
        elif ch == ")":
            depth -= 1
            buf.append(ch)
        elif ch == "," and depth == 0:
            parts.append("".join(buf).strip())
            buf = []
        else:
            buf.append(ch)
    if "".join(buf).strip():
        parts.append("".join(buf).strip())
    return parts


def parse_column(name: str, rest: str) -> dict:
    comment = ""
    match = COMMENT_RE.search(rest)
    if match:
        comment = unescape(match.group(1))
        rest = rest[: match.start()] + rest[match.end() :]
    rest = " ".join(rest.split())
    token, _, attrs = rest.partition(" ")
    typ = token
    if attrs.lower().startswith("unsigned"):
        typ += " unsigned"
        attrs = attrs[len("unsigned") :].strip()
    return {"name": name, "type": typ, "attrs": attrs, "comment": comment}


def parse_key(text: str) -> tuple[str, str, list[str]] | None:
    dirty = text.strip().rstrip(",")
    primary = PRIMARY_RE.match(dirty)
    if primary:
        return "primary", "PRIMARY", columns_of(primary.group(1))
    key = KEY_RE.match(dirty)
    if key:
        kind = "unique" if key.group(1) else "index"
        return kind, key.group(2), columns_of(key.group(3))
    return None


def columns_of(text: str) -> list[str]:
    result = []
    for item in text.split(","):
        item = item.strip()
        match = re.match(r"`(\w+)`", item)
        result.append(match.group(1) if match else item)
    return result


def placeholder() -> dict:
    return {"columns": {}, "keys": [], "comment": "", "sources": []}


def apply_create(schema: dict, name: str, body: str, tail: str, source: str) -> None:
    table = schema.setdefault(name, placeholder())
    if source not in table["sources"]:
        table["sources"].append(source)
    table["comment"] = table_comment(tail) or table["comment"]
    for raw in body.split("\n"):
        line = raw.strip().rstrip(",")
        if not line or line.startswith("--"):
            continue
        column = re.match(r"`(\w+)`\s+(.+)$", line)
        if column:
            table["columns"][column.group(1)] = parse_column(column.group(1), column.group(2))
            continue
        key = parse_key(line)
        if key:
            table["keys"].append(key)
            continue
        raise SystemExit(f"unparsed CREATE line in {name}: {line[:80]}")


def table_comment(tail: str) -> str:
    match = re.search(r"COMMENT='((?:[^'\\]|\\.)*)'", tail)
    return unescape(match.group(1)) if match else ""


def apply_alter(schema: dict, name: str, body: str, source: str) -> None:
    if name not in schema:
        raise SystemExit(f"ALTER before CREATE: {name}")
    table = schema[name]
    if source not in table["sources"]:
        table["sources"].append(source)
    for clause in split_top_level(body):
        clause = " ".join(clause.split())
        add_column = re.match(r"ADD\s+COLUMN\s+`(\w+)`\s+(.+)$", clause, re.I)
        modify_column = re.match(r"MODIFY\s+COLUMN\s+`(\w+)`\s+(.+)$", clause, re.I)
        drop_index = DROP_INDEX_RE.match(clause)
        drop_column = re.match(r"DROP\s+COLUMN\s+`(\w+)`$", clause, re.I)
        add_key = re.match(r"ADD\s+(UNIQUE\s+)?KEY\s+`(\w+)`\s*\(([^)]*)\)$", clause, re.I)
        add_primary = re.match(r"ADD\s+PRIMARY\s+KEY\s*\(([^)]*)\)$", clause, re.I)
        drop_key = re.match(r"DROP\s+KEY\s+`(\w+)`$", clause, re.I)
        if add_column or modify_column:
            match = add_column or modify_column
            table["columns"][match.group(1)] = parse_column(match.group(1), match.group(2))
        elif drop_column:
            table["columns"].pop(drop_column.group(1), None)
        elif add_key:
            kind = "unique" if add_key.group(1) else "index"
            upsert_key(table, (kind, add_key.group(2), columns_of(add_key.group(3))))
        elif add_primary:
            upsert_key(table, ("primary", "PRIMARY", columns_of(add_primary.group(1))))
        elif drop_index or drop_key:
            key_name = (drop_index or drop_key).group(1)
            table["keys"] = [key for key in table["keys"] if key[1] != key_name]
        else:
            raise SystemExit(f"unparsed ALTER clause in {name}: {clause[:100]}")


def upsert_key(table: dict, key: tuple[str, str, list[str]]) -> None:
    table["keys"] = [item for item in table["keys"] if item[1] != key[1]]
    table["keys"].append(key)


def load_schema() -> list[dict]:
    schema: dict[str, dict] = {}
    order: list[str] = []
    for path in sorted(DDL_DIR.glob("*.sql")):
        text = path.read_text(encoding="utf-8")
        events = []
        for match in TABLE_RE.finditer(text):
            events.append((match.start(), "create", match))
        for match in ALTER_RE.finditer(text):
            events.append((match.start(), "alter", match))
        for _, kind, match in sorted(events, key=lambda item: item[0]):
            if kind == "create":
                name = match.group(1)
                if name not in schema:
                    order.append(name)
                apply_create(schema, name, match.group(2), match.group(3), path.name)
            else:
                apply_alter(schema, match.group(1), match.group(2), path.name)
    return [schema[name] | {"name": name} for name in order]


def count_creates() -> int:
    return sum(len(TABLE_RE.findall(path.read_text(encoding="utf-8"))) for path in DDL_DIR.glob("*.sql"))


def scope_of(table: dict) -> str:
    source = table["sources"][0]
    if source == "001_platform.sql" or table["name"].startswith("platform_"):
        return "platform"
    if source == "002_global.sql":
        return "global"
    return "tenant"


def column_notes(column: dict) -> tuple[str, str]:
    attrs, typ = column["attrs"], column["type"]
    upper = attrs.upper()
    default = DEFAULT_RE.search(attrs)
    default_value = default.group(1) if default else ""
    nullable_default = default_value.upper() == "NULL" and "NOT NULL" not in upper
    type_display = typ + (" DEFAULT NULL" if nullable_default else "")
    constraints = []
    constraints.append("非空" if "NOT NULL" in upper else "可空")
    if default_value and not nullable_default:
        shown = "当前时间" if default_value.upper() == "CURRENT_TIMESTAMP" else default_value
        constraints.append("默认 " + shown)
    if "AUTO_INCREMENT" in upper:
        constraints.append("自增")
    if "ON UPDATE CURRENT_TIMESTAMP" in upper:
        constraints.append("更新时刷新")
    return type_display, " ".join(constraints)


def key_lines(table: dict) -> list[str]:
    unique = [f"`({', '.join(cols)})`" for kind, _, cols in table["keys"] if kind == "unique"]
    indexes = [f"`({', '.join(cols)})`" for kind, _, cols in table["keys"] if kind == "index"]
    lines = []
    if unique:
        lines.append("唯一键：" + "；".join(unique))
    if indexes:
        lines.append("索引：" + "；".join(indexes))
    return lines


def render_table(table: dict, level: int = 3) -> list[str]:
    label = table["comment"] or "（无表注释）"
    source = "、".join(f"`{name}`" for name in table["sources"])
    out = ["#" * level + f" {table['name']}", "", f"{label}　来源：{source}", "",
           "| 字段 | 类型 | 约束 | 说明 |", "| --- | --- | --- | --- |"]
    for column in table["columns"].values():
        typ, constraints = column_notes(column)
        out.append(f"| `{column['name']}` | {typ} | {constraints} | {column['comment']} |")
    out.append("")
    out.extend(key_lines(table))
    out.append("")
    return out


def render(schema: list[dict]) -> str:
    platform = [item for item in schema if scope_of(item) == "platform"]
    global_tables = [item for item in schema if scope_of(item) == "global"]
    tenant = [item for item in schema if scope_of(item) == "tenant"]
    columns = sum(len(item["columns"]) for item in schema)
    keys = sum(len(item["keys"]) for item in schema)
    creates = count_creates()
    duplicates = creates - len(schema)
    dup_note = f"，其中 {duplicates} 条重复定义已忽略" if duplicates else ""

    out = [
        "# 数据库 Schema", "",
        "> 由 `tools/db/gen_schema_from_ddl.py` 从 `docs/db/ddl/*.sql` 生成，**不要手改**。改完重跑：`python tools/db/gen_schema_from_ddl.py`。",
        "> 可执行 DDL 见 `docs/db/ddl/`，旧表映射见 `docs/db/legacy-mapping.md`。",
        f"> 生成器按文件名顺序合并 `CREATE TABLE` 与 `ALTER TABLE` 增量；DDL 共 {creates} 条 CREATE TABLE{dup_note}，文档按表名去重。",
        "",
        f"共 **{len(schema)}** 张表：平台 **{len(platform)}**、全局 **{len(global_tables)}**、租户 **{len(tenant)}**；"
        f"合并增量后 **{columns}** 列 / **{keys}** 键。",
        "",
        "## 约定", "",
        "| 项 | 约定 |", "| --- | --- |",
        "| 引擎/字符集 | `InnoDB` + `utf8mb4` + `utf8mb4_0900_ai_ci`（MySQL 8.0） |",
        "| 主键 | `id bigint unsigned AUTO_INCREMENT`；平台审计表用 `char(26)` ULID |",
        "| 租户列 | 所有租户表第二列固定 `tenant_id bigint unsigned NOT NULL DEFAULT 0` |",
        "| 唯一键 | 一律以 `tenant_id` 打头，如 `UNIQUE(tenant_id, mobile)`；全局表除外 |",
        "| 索引 | 列表查询走 `(tenant_id, status, created_at)`；每张租户表都建 `(tenant_id, created_at)` |",
        "| 金额 | 一律 `bigint` 存分，列名以 `_cent` 结尾，禁止浮点与 decimal；仅比例类（如 `commission_rate`、经纬度）允许 `decimal` |",
        "| 枚举 | 状态与类型用 `varchar(20)`，取值与 OpenAPI 契约一致，不用 `tinyint` 编码 |",
        "| 布尔 | `tinyint(1)`；优先 `is_`/`has_`/`can_` 前缀，契约已定名的（如 `enabled`）保持契约名 |",
        "| 时间 | `datetime`，统一存 **UTC 墙钟时间**（会话时区固定 UTC），API 按 RFC3339（`+08:00`）输出，不存 epoch；详见 `docs/db/deploy-timezone.md` |",
        "| 外键 | **不建数据库外键**，关联关系由应用层与索引保证 |",
        "| 软删 | `tenant` 注销、`job` 删除用 `deleted_at`（job 保留 90 天后物理清理）；其余业务表硬删 + 审计日志 |",
        "",
        "## 与契约的命名差异", "",
        "列名已尽量与 OpenAPI 契约对齐（见 `docs/db/legacy-mapping.md` 的列级变化）。以下差异是故意的：",
        "",
        "| 情形 | 例子 | 如何处理 |", "| --- | --- | --- |",
        "| 聚合 DTO | `Order`、`ApplicationSummary`、`Tenant`、`HomeFeed` | 多表 join 或子查询组装，不要求一对一建列 |",
        "| 统计字段 | `tenant.user_count`、`company.job_count`、`is_unread` | SQL 聚合计算，不落库 |",
        "| 嵌套对象 | `city`、`salary`、`company`、`expect` | 由常规列组装成嵌套结构 |",
        "| 契约定名布尔 | `enabled`、`recommended` | 列名保持 `enabled` / `is_recommended`，DTO 层映射一次 |",
        "",
        "## 方言说明", "",
        "MySQL DDL（`docs/db/ddl/*.sql`）是唯一事实源；其他方言的 DDL 由 `tools/db/gen_ddl.py` 生成，",
        "并由 `tools/db/check_ddl_consistency.py` 校验一致性（CI `DDL consistency` job）。",
        "运行时方言差异集中在 `server/internal/dialect`，测试数据层在 `server/internal/testkit/dbtest`。",
        "",
        "| 方言 | 驱动/DSN 前缀 | DDL 目录 | 运行时差异 |",
        "| --- | --- | --- | --- |",
        "| SQLite | `sqlite` | 不适用（每个测试使用临时库） | 本地默认测试驱动，不用于生产部署 |",
        "| MySQL 8 | `mysql`（默认） | `docs/db/ddl/*.sql` | 唯一事实源；`datetime`、`tinyint(1)`、`json`、`ON UPDATE CURRENT_TIMESTAMP` |",
        "| PostgreSQL 16 | `pgsql` | `docs/db/ddl/pg/` | `bigint unsigned`→`bigint`、`tinyint(1)`→`smallint`、`datetime`→`timestamp`、`json`→`jsonb`、`AUTO_INCREMENT`→`GENERATED BY DEFAULT AS IDENTITY`；索引拆为表外 `CREATE INDEX`；剥离 `ON UPDATE CURRENT_TIMESTAMP`（应用层维护 `updated_at`） |",
        "| OpenGauss 6.0 | `opengauss` | `docs/db/ddl/opengauss/` | 复用 PG 映射；identity 改为 `bigserial`/`serial`/`smallserial`；`TRUNCATE` 去掉 `RESTART IDENTITY` 并单独复位序列；`DATE()` 改为 `TO_CHAR(..., 'YYYY-MM-DD')`（日期分桶用 `col + interval`） |",
        "| 达梦 DM8 | `dm` | `docs/db/ddl/dm/` | 带双引号小写标识符；自增列用 `CREATE SEQUENCE` + `DEFAULT \"seq_<表>\".NEXTVAL`；`varchar(n)` 生成 `varchar(n CHAR)`；`datetime`→`timestamp`；`LIKE` 以 `LOWER(col) LIKE LOWER(?)` 对齐不区分大小写 |",
        "| 金仓 KingbaseES V9 | 复用 `pgsql` | `docs/db/ddl/pg/` | PG 模式、UTF-8 库；测试驱动 `RECRUIT_TEST_DRIVER=kingbase` |",
        "",
        "时间列统一存 UTC 墙钟时间；各库连接配置、会话时区自检与历史数据修正见 `docs/db/deploy-timezone.md`，",
        "多库实测结论与上线前人工检查项见 `docs/exec/ACCEPTANCE-MULTI-DB.md`。",
        "",
        f"## 平台表（{len(platform)}）", "",
        "平台库区域，不含 `tenant_id` 语义之外的业务数据；`platform_impersonation_log` 只授 `INSERT`。", "",
    ]
    out.extend(render_group(platform))

    out += [f"## 全局表（{len(global_tables)}）", "", "跨租户共享的字典与模板，不加 `tenant_id`。", ""]
    out.extend(render_group(global_tables))

    out += [f"## 租户表（{len(tenant)}）", ""]
    base = [item for item in tenant if item["sources"][0] == "003_tenant.sql"]
    m6 = [item for item in tenant if item["sources"][0] == "004_m6.sql"]
    m7 = [item for item in tenant if item["sources"][0] in ("005_m7.sql", "006_m7.sql")]
    jobseeker = [item for item in tenant if item["sources"][0] == "008_jobseeker.sql"]
    known = ("003_tenant.sql", "004_m6.sql", "005_m7.sql", "006_m7.sql", "008_jobseeker.sql")
    others = [item for item in tenant if item["sources"][0] not in known]
    out += ["### 基础表（003_tenant.sql）", ""]
    out.extend(render_group(base, 4))
    out += ["### M6 增量（004_m6.sql）", ""]
    out.extend(render_group(m6, 4))
    out += ["### M7 增量（005_m7.sql、006_m7.sql）", ""]
    out.extend(render_group(m7, 4))
    if jobseeker:
        out += ["### 求职者管理增量（008_jobseeker.sql）", ""]
        out.extend(render_group(jobseeker, 4))
    if others:
        out += ["### 其它增量", ""]
        out.extend(render_group(others, 4))
    return "\n".join(out).rstrip() + "\n"


def render_group(tables: list[dict], level: int = 3) -> list[str]:
    out = []
    for table in tables:
        out.extend(render_table(table, level))
    return out


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--dry-run", action="store_true", help="only print statistics")
    parser.add_argument("--stdout", action="store_true", help="print generated markdown")
    parser.add_argument("--check", action="store_true", help="fail if schema.md is out of date")
    args = parser.parse_args()
    schema = load_schema()
    content = render(schema)
    columns = sum(len(item["columns"]) for item in schema)
    keys = sum(len(item["keys"]) for item in schema)
    print(f"tables={len(schema)} creates={count_creates()} columns={columns} keys={keys}")
    if args.stdout:
        print(content, end="")
        return
    if args.dry_run:
        return
    if args.check:
        current = MD_OUT.read_text(encoding="utf-8") if MD_OUT.exists() else ""
        if current != content:
            raise SystemExit("schema.md is out of date; run python tools/db/gen_schema_from_ddl.py")
        print("schema.md is up to date")
        return
    MD_OUT.write_text(content, encoding="utf-8", newline="\n")
    print(f"wrote {MD_OUT.relative_to(ROOT)}")


if __name__ == "__main__":
    main()