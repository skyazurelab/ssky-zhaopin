"""校验 docs/api/openapi 下的契约文件。

检查项：
1. YAML 可解析；
2. 所有 $ref 可解析（同文件 #/... 与相对路径 ./x.yaml#/...）；
3. operationId 全局唯一；
4. 路径中的 {param} 都有对应的 in: path 参数；
5. 输出的端点数量统计。

用法：
    python tools/openapi/validate.py
    python tools/openapi/validate.py docs/api/openapi/job-posts.yaml
"""

from __future__ import annotations

import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2]
DEFAULT_DIR = ROOT / "docs" / "api" / "openapi"
HTTP_METHODS = {"get", "post", "put", "patch", "delete", "head", "options"}


class StrictLoader(yaml.SafeLoader):
    """SafeLoader that rejects duplicate mapping keys.

    YAML silently keeps the last duplicate key, which turns a copy-paste
    mistake such as two `/admin/v1/settings:` blocks into a contract that
    loses endpoints without any error.
    """

    def construct_mapping(self, node, deep=False):
        seen = set()
        for key_node, _ in node.value:
            key = self.construct_object(key_node, deep=deep)
            if key in seen:
                raise yaml.constructor.ConstructorError(
                    "while constructing a mapping",
                    node.start_mark,
                    "found duplicate key %r" % (key,),
                    key_node.start_mark,
                )
            seen.add(key)
        return super().construct_mapping(node, deep=deep)


def load(path: Path) -> dict:
    with path.open(encoding="utf-8") as fh:
        return yaml.load(fh, Loader=StrictLoader) or {}


def iter_refs(node, where=""):
    if isinstance(node, dict):
        for key, value in node.items():
            if key == "$ref" and isinstance(value, str):
                yield value, where
            else:
                yield from iter_refs(value, f"{where}/{key}")
    elif isinstance(node, list):
        for index, value in enumerate(node):
            yield from iter_refs(value, f"{where}/{index}")


def resolve_pointer(doc: dict, pointer: str):
    node = doc
    for raw in pointer.strip("/").split("/"):
        part = raw.replace("~1", "/").replace("~0", "~")
        if isinstance(node, list):
            node = node[int(part)]
        elif isinstance(node, dict) and part in node:
            node = node[part]
        else:
            raise KeyError(pointer)
    return node


def load_doc(target: Path, cache: dict[Path, dict]):
    if target not in cache:
        cache[target] = load(target)
    return cache[target]


def resolve_ref(ref: str, base: Path, cache: dict[Path, dict]):
    """解析 $ref，返回 (目标节点, 目标文件)。无法解析时返回 (None, None)。"""
    file_part, _, pointer = ref.partition("#")
    target = base if file_part == "" else (base.parent / file_part).resolve()
    if not target.exists():
        return None, None
    try:
        doc = load_doc(target, cache)
    except yaml.YAMLError:
        return None, target
    if not pointer:
        return doc, target
    try:
        return resolve_pointer(doc, pointer), target
    except (KeyError, IndexError, ValueError):
        return None, target


def check_file(path: Path, cache: dict[Path, dict]) -> list[str]:
    errors: list[str] = []
    if path not in cache:
        try:
            cache[path] = load(path)
        except yaml.YAMLError as exc:
            return [f"{path.name}: YAML 解析失败: {exc}"]
    doc = cache[path]

    for ref, where in iter_refs(doc):
        node, target = resolve_ref(ref, path, cache)
        if target is None:
            errors.append(f"{path.name}{where}: 引用文件不存在 {ref}")
        elif node is None:
            errors.append(f"{path.name}{where}: 引用目标不存在 {ref}")

    for route, item in (doc.get("paths") or {}).items():
        for method, operation in item.items():
            if method.lower() not in HTTP_METHODS:
                continue
            declared = set()
            for param in operation.get("parameters") or []:
                if "$ref" in param:
                    param, _ = resolve_ref(param["$ref"], path, cache)
                    if not isinstance(param, dict):
                        continue
                if param.get("in") == "path":
                    declared.add(param.get("name"))
            for part in route.split("/"):
                if part.startswith("{") and part.endswith("}"):
                    name = part[1:-1]
                    if name not in declared:
                        errors.append(
                            f"{path.name}: {method.upper()} {route} 缺少路径参数声明 {name}"
                        )
    return errors


def main(argv: list[str]) -> int:
    files = [Path(a).resolve() for a in argv[1:]] or sorted(DEFAULT_DIR.glob("*.yaml"))
    if not files:
        print(f"未找到契约文件: {DEFAULT_DIR}")
        return 1

    cache: dict[Path, dict] = {}
    errors: list[str] = []
    for path in files:
        if not path.exists():
            errors.append(f"{path}: 文件不存在")
            continue
        errors.extend(check_file(path, cache))

    operation_ids: dict[str, Path] = {}
    rows: list[tuple[str, int]] = []
    for path in files:
        doc = cache.get(path) or {}
        count = 0
        for route, item in (doc.get("paths") or {}).items():
            for method, operation in item.items():
                if method.lower() not in HTTP_METHODS:
                    continue
                count += 1
                op_id = operation.get("operationId")
                if not op_id:
                    errors.append(f"{path.name}: {method.upper()} {route} 缺少 operationId")
                    continue
                if op_id in operation_ids and operation_ids[op_id] != path:
                    errors.append(f"operationId 重复: {op_id}（{operation_ids[op_id].name} 与 {path.name}）")
                operation_ids.setdefault(op_id, path)
        rows.append((path.name, count))

    print("契约文件:")
    for name, count in rows:
        print(f"  {name:<24} {count:>3} 个端点")
    print(f"  {'合计':<22} {sum(c for _, c in rows):>3} 个端点")

    if errors:
        print("\n发现 %d 个问题:" % len(errors))
        for error in errors:
            print(f"  - {error}")
        return 1

    print("\nOK: 引用、operationId、路径参数均有效")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
