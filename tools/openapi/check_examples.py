"""Validate OpenAPI examples against their schemas.

Only covers the subset used by this repository: $ref, allOf, oneOf/anyOf,
type, enum, required, properties, additionalProperties, items and basic
numeric/string constraints. It is intentionally small and dependency-free.
"""

from __future__ import annotations

import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2] / "docs" / "api" / "openapi"
METHODS = {"get", "post", "put", "patch", "delete"}
FILES = {p.name: yaml.safe_load(p.read_text(encoding="utf-8")) for p in ROOT.glob("*.yaml")}


def resolve(ref: str, fname: str) -> tuple[dict, str]:
    target, _, frag = ref.partition("#")
    if target:
        fname = Path(target).name
    node = FILES[fname]
    for part in [p for p in frag.split("/") if p]:
        part = part.replace("~1", "/").replace("~0", "~")
        node = node[part]
    return node, fname


def type_ok(value, name: str) -> bool:
    if name == "null":
        return value is None
    if name == "boolean":
        return isinstance(value, bool)
    if name == "integer":
        return isinstance(value, int) and not isinstance(value, bool)
    if name == "number":
        return isinstance(value, (int, float)) and not isinstance(value, bool)
    if name == "string":
        return isinstance(value, str)
    if name == "array":
        return isinstance(value, list)
    if name == "object":
        return isinstance(value, dict)
    return True


def check(value, schema, fname: str, path: str, errors: list[str]) -> None:
    if schema is True or schema is None:
        return
    if schema is False:
        errors.append(f"{path}: schema is false")
        return

    if "$ref" in schema:
        target, target_file = resolve(schema["$ref"], fname)
        check(value, target, target_file, path, errors)
        siblings = {k: v for k, v in schema.items() if k != "$ref"}
        if siblings:
            check(value, siblings, target_file, path, errors)
        return

    if "allOf" in schema:
        for sub in schema["allOf"]:
            check(value, sub, fname, path, errors)

    for key in ("oneOf", "anyOf"):
        if key in schema:
            ok = False
            for sub in schema[key]:
                local: list[str] = []
                check(value, sub, fname, path, local)
                if not local:
                    ok = True
                    break
            if not ok:
                errors.append(f"{path}: no {key} branch matched")
            return

    declared = schema.get("type")
    if declared is not None:
        names = declared if isinstance(declared, list) else [declared]
        if not any(type_ok(value, n) for n in names):
            errors.append(f"{path}: expected type {names}, got {type(value).__name__}")
            return

    if "enum" in schema and value not in schema["enum"]:
        errors.append(f"{path}: {value!r} not in enum {schema['enum']}")

    if isinstance(value, dict):
        for req in schema.get("required", []):
            if req not in value:
                errors.append(f"{path}: missing required property {req!r}")
        props = schema.get("properties", {})
        extra = schema.get("additionalProperties")
        for key, item in value.items():
            child = f"{path}.{key}"
            if key in props:
                check(item, props[key], fname, child, errors)
            elif isinstance(extra, dict):
                check(item, extra, fname, child, errors)

    if isinstance(value, list) and "items" in schema:
        for idx, item in enumerate(value):
            check(item, schema["items"], fname, f"{path}[{idx}]", errors)

    if isinstance(value, str):
        if "minLength" in schema and len(value) < schema["minLength"]:
            errors.append(f"{path}: shorter than minLength {schema['minLength']}")
        if "maxLength" in schema and len(value) > schema["maxLength"]:
            errors.append(f"{path}: longer than maxLength {schema['maxLength']}")

    if isinstance(value, (int, float)) and not isinstance(value, bool):
        if "minimum" in schema and value < schema["minimum"]:
            errors.append(f"{path}: below minimum {schema['minimum']}")
        if "maximum" in schema and value > schema["maximum"]:
            errors.append(f"{path}: above maximum {schema['maximum']}")


def check_media(media: dict, fname: str, path: str, errors: list[str]) -> None:
    schema = media.get("schema")
    if schema is None:
        return
    if "example" in media:
        check(media["example"], schema, fname, path, errors)
    for name, example in (media.get("examples") or {}).items():
        if isinstance(example, dict) and "value" in example:
            check(example["value"], schema, fname, f"{path}.{name}", errors)


def main() -> int:
    errors: list[str] = []
    for fname, doc in FILES.items():
        for url, ops in (doc.get("paths") or {}).items():
            for method, op in ops.items():
                if method not in METHODS:
                    continue
                base = f"{fname} {method.upper()} {url}"
                body = op.get("requestBody") or {}
                for ctype, media in (body.get("content") or {}).items():
                    check_media(media, fname, f"{base} request {ctype}", errors)
                for code, resp in (op.get("responses") or {}).items():
                    target, target_file = resp, fname
                    if isinstance(resp, dict) and "$ref" in resp:
                        target, target_file = resolve(resp["$ref"], fname)
                    for ctype, media in (target.get("content") or {}).items():
                        check_media(media, target_file, f"{base} {code} {ctype}", errors)

    for err in errors[:80]:
        print(err)
    if len(errors) > 80:
        print(f"... {len(errors) - 80} more")
    print(f"examples checked: {len(errors)} problem(s)")
    return 1 if errors else 0


if __name__ == "__main__":
    raise SystemExit(main())