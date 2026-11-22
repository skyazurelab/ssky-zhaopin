from __future__ import annotations

import json
import re
import shutil
import subprocess
from collections import deque
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2]
OPENAPI = ROOT / "docs" / "api" / "openapi"
OUT = ROOT / "sdk" / "go" / "dto"

DOCS: dict[str, dict] = {
    p.stem: yaml.safe_load(p.read_text(encoding="utf-8")) or {}
    for p in sorted(OPENAPI.glob("*.yaml"))
}
NAMES: dict[tuple[str, str], str] = {}

INITIALISMS = {
    "id", "ids", "url", "urls", "uri", "api", "ip", "html", "json",
    "sku", "http", "https", "oss", "sdk", "ui", "uuid", "sql", "tcp",
    "udp", "tls", "ssl", "cdn", "jwt", "pdf", "csv", "dns", "cpu",
    "gpu", "ai", "qr", "sms", "mms", "cors", "sms", "wx",
}


def pascal(name: str) -> str:
    parts = re.split(r"[^0-9A-Za-z]+", name)
    return "".join(p[:1].upper() + p[1:] for p in parts if p)


def field_name(name: str) -> str:
    parts = [p for p in re.split(r"[^0-9A-Za-z]+", name) if p]
    if not parts:
        return "Field"
    out = []
    for part in parts:
        low = part.lower()
        if low in INITIALISMS:
            out.append(low.upper())
        else:
            out.append(part[:1].upper() + part[1:])
    return "".join(out)


def register() -> None:
    used: dict[str, tuple[str, str]] = {}
    for stem, doc in DOCS.items():
        for key in (doc.get("components") or {}).get("schemas") or {}:
            name = key
            if name in used and used[name] != (stem, key):
                name = pascal(stem) + key
            base, index = name, 2
            while name in used and used[name] != (stem, key):
                name = f"{base}{index}"
                index += 1
            used[name] = (stem, key)
            NAMES[(stem, key)] = name


register()


def ref_stem(ref: str, stem: str) -> str:
    head = ref.split("#")[0]
    return Path(head).name[: -len(".yaml")] if head else stem


def resolve(ref: str, stem: str) -> tuple[dict, str]:
    target = ref_stem(ref, stem)
    node = DOCS[target]
    for part in [p for p in ref.split("#")[-1].split("/") if p]:
        node = node[part.replace("~1", "/").replace("~0", "~")]
    return node, target


def is_nullable(schema: dict) -> bool:
    declared = schema.get("type")
    if isinstance(declared, list) and "null" in declared:
        return True
    for key in ("oneOf", "anyOf"):
        branches = schema.get(key)
        if isinstance(branches, list) and any(
            isinstance(b, dict) and b.get("type") == "null" for b in branches
        ):
            return True
    return False


def single_branch(schema: dict):
    """oneOf/anyOf 去掉 null 分支后只剩一支时直接内联，避免类型退化成 any。"""
    for key in ("oneOf", "anyOf"):
        branches = schema.get(key)
        if not isinstance(branches, list):
            continue
        real = [b for b in branches if not (isinstance(b, dict) and b.get("type") == "null")]
        if len(real) == 1:
            return real[0]
    return None


def const_name(type_name: str, value) -> str:
    text = pascal(str(value))
    return type_name + text


class Emitter:
    def __init__(self) -> None:
        self.queue: deque[tuple[str, str, dict, str]] = deque()
        self.done: set[str] = set()
        self.owner: dict[str, tuple[str, int]] = {}
        self.imports: dict[str, set[str]] = {}
        self.current = ""

    def need_import(self, pkg: str) -> None:
        self.imports.setdefault(self.current, set()).add(pkg)

    def claim(self, name: str, schema: dict, stem: str) -> str:
        """同名但不同 schema 的嵌套类型加域前缀，避免跨文件互相覆盖。"""
        ident = (stem, id(schema))
        if name not in self.owner:
            self.owner[name] = ident
            return name
        if self.owner[name] == ident:
            return name
        base = pascal(stem) + name
        candidate, index = base, 2
        while candidate in self.owner and self.owner[candidate] != ident:
            candidate = f"{base}{index}"
            index += 1
        self.owner[candidate] = ident
        return candidate

    def enqueue(self, kind: str, name: str, schema: dict, stem: str) -> str:
        name = self.claim(name, schema, stem)
        if name in self.done:
            return name
        self.done.add(name)
        self.queue.append((kind, name, schema, stem))
        return name

    def map_type(self, schema: dict, stem: str, hint: str) -> str | None:
        extra = schema.get("additionalProperties")
        if schema.get("properties") or "additionalProperties" not in schema:
            return None
        if extra is True or extra is None or extra == {}:
            return "map[string]any"
        if isinstance(extra, dict):
            value, _ = self.go_type(extra, stem, hint + "Value")
            return "map[string]" + value
        return None

    def go_type(self, schema, stem: str, hint: str) -> tuple[str, bool]:
        if schema is True or schema is None:
            return "any", False
        if schema is False:
            return "struct{}", False
        if "$ref" in schema:
            key = schema["$ref"].split("/")[-1]
            target = ref_stem(schema["$ref"], stem)
            name = NAMES.get((target, key), key)
            if not (schema.get("type") or schema.get("nullable") or is_nullable(schema)):
                return name, False
            return "*" + name, False

        branch = single_branch(schema)
        if branch is not None:
            inner, _ = self.go_type(branch, stem, hint)
            if is_nullable(schema) and not inner.startswith(("*", "map[", "[]", "any")):
                inner = "*" + inner
            return inner, False

        if "allOf" in schema:
            if len(schema["allOf"]) == 1:
                return self.go_type(schema["allOf"][0], stem, hint)
            return "any", False

        if "enum" in schema:
            if len(schema["enum"]) == 1:
                value = schema["enum"][0]
                if isinstance(value, str):
                    return "string", False
                if isinstance(value, bool):
                    return "bool", False
                if isinstance(value, int):
                    return "int", False
            name = self.enqueue("enum", hint, schema, stem)
            return ("*" + name if is_nullable(schema) else name), False

        declared = schema.get("type")
        names = declared if isinstance(declared, list) else ([declared] if declared else [])

        if "array" in names:
            item, _ = self.go_type(schema.get("items", {}), stem, hint + "Item")
            return "[]" + item, False
        if "object" in names or "properties" in schema:
            mapped = self.map_type(schema, stem, hint)
            if mapped is not None:
                return mapped, False
            name = self.enqueue("struct", hint, schema, stem)
            return ("*" + name if is_nullable(schema) else name), False
        if "string" in names:
            if schema.get("format") == "date-time":
                self.need_import("time")
                return ("*time.Time" if is_nullable(schema) else "time.Time"), False
            return ("*string" if is_nullable(schema) else "string"), False
        if "integer" in names:
            base = "int64" if schema.get("format") == "int64" else "int"
            return ("*" + base if is_nullable(schema) else base), False
        if "number" in names:
            return ("*float64" if is_nullable(schema) else "float64"), False
        if "boolean" in names:
            return ("*bool" if is_nullable(schema) else "bool"), False
        if "null" in names:
            return "any", False
        return "any", False

    SCALARS = {"string", "bool", "int", "int64", "float64", "any", "struct{}"}

    def field_type(self, sub: dict, stem: str, hint: str, required: bool) -> str:
        go_type, _ = self.go_type(sub, stem, hint)
        if required or go_type.startswith(("*", "[]", "map[")):
            return go_type
        # 可选的结构体/时间用指针：omitempty 对 struct 和 time.Time 无效，
        # 不加指针会序列化出空对象或零值时间，PATCH 语义会被破坏。
        leaf = go_type.lstrip("[]")
        if leaf in self.SCALARS or leaf == "":
            return go_type
        return "*" + go_type

    def render_fields(self, schema: dict, stem: str, owner: str) -> list[str]:
        required = set(schema.get("required") or [])
        lines: list[str] = []
        for key, sub in (schema.get("properties") or {}).items():
            field = field_name(key)
            go_type = self.field_type(sub, stem, owner + field, key in required)
            tag = key + ("" if key in required else ",omitempty")
            lines.append(f"\t{field} {go_type} `json:\"{tag}\"`")
        return lines

    def render_struct(self, name: str, schema: dict, stem: str) -> list[str]:
        return [f"type {name} struct {{"] + self.render_fields(schema, stem, name) + ["}"]

    def render_map(self, name: str, schema: dict, stem: str) -> list[str]:
        mapped = self.map_type(schema, stem, name) or "map[string]any"
        return [f"type {name} {mapped}"]

    def render_allof(self, name: str, schema: dict, stem: str) -> list[str]:
        lines = [f"type {name} struct {{"]
        for branch in schema["allOf"]:
            if "$ref" in branch:
                embedded, _ = self.go_type(branch, stem, name)
                lines.append(f"\t{embedded.lstrip('*')}")
                continue
            lines += self.render_fields(branch, stem, name)
        lines.append("}")
        return lines

    def render_enum(self, name: str, schema: dict, stem: str) -> list[str]:
        values = [v for v in schema.get("enum") or [] if v is not None]
        base = "string" if all(isinstance(v, str) for v in values) else "int"
        lines = [f"type {name} {base}", "", "const ("]
        for value in values:
            literal = json.dumps(value, ensure_ascii=False) if base == "string" else str(value)
            lines.append(f"\t{const_name(name, value)} {name} = {literal}")
        lines.append(")")
        return lines

    def emit(self, stem: str) -> str:
        self.current = stem
        schemas = (DOCS[stem].get("components") or {}).get("schemas") or {}
        for key, schema in schemas.items():
            name = NAMES[(stem, key)]
            self.owner[name] = (stem, id(schema))
            if len(schema.get("allOf") or []) > 1:
                self.done.add(name)
                self.queue.append(("allof", name, schema, stem))
            elif isinstance(schema.get("enum"), list):
                self.done.add(name)
                self.queue.append(("enum", name, schema, stem))
            elif self.map_type(schema, stem, name) is not None:
                self.done.add(name)
                self.queue.append(("map", name, schema, stem))
            elif schema.get("properties") is not None or schema.get("type") in ("object", None):
                self.done.add(name)
                self.queue.append(("struct", name, schema, stem))
            else:
                self.done.add(name)
                self.queue.append(("alias", name, schema, stem))

        body: list[str] = []
        while self.queue:
            kind, name, schema, src = self.queue.popleft()
            if src != stem:
                continue
            if kind == "struct":
                body += self.render_struct(name, schema, src)
            elif kind == "map":
                body += self.render_map(name, schema, src)
            elif kind == "enum":
                body += self.render_enum(name, schema, src)
            elif kind == "allof":
                body += self.render_allof(name, schema, src)
            else:
                alias, _ = self.go_type(schema, src, name)
                body += [f"type {name} = {alias}"]
            body.append("")

        pkgs = self.imports.get(stem) or set()
        head = ["// Code generated by tools/sdk/gen_go.py; DO NOT EDIT.", "", "package dto", ""]
        if pkgs:
            head.append("import (")
            head += [f'\t"{p}"' for p in sorted(pkgs)]
            head.append(")")
            head.append("")
        return "\n".join(head + body).rstrip() + "\n"


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    for stale in OUT.glob("*.go"):
        stale.unlink()
    emitter = Emitter()
    written = 0
    for stem, doc in DOCS.items():
        if not ((doc.get("components") or {}).get("schemas")):
            continue
        code = emitter.emit(stem)
        (OUT / f"{stem.replace('-', '_')}.go").write_text(code, encoding="utf-8", newline="\n")
        written += 1
    if shutil.which("gofmt"):
        subprocess.run(["gofmt", "-w", str(OUT)], check=False)
    print(f"generated {written} go files into {OUT} (gofmt applied)")


if __name__ == "__main__":
    main()