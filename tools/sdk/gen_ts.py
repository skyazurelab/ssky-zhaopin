"""从 OpenAPI 契约生成 TypeScript SDK。

sdk/ts/src/types.ts    所有 schema
sdk/ts/src/client.ts   fetch 客户端与 ApiError
sdk/ts/src/<域>.ts     请求函数，函数名即 operationId
"""

from __future__ import annotations

import json
import re
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2]
OPENAPI = ROOT / "docs" / "api" / "openapi"
OUT = ROOT / "sdk" / "ts" / "src"
METHODS = ("get", "post", "put", "patch", "delete")
JSON_MEDIA = "application/json"

DOCS: dict[str, dict] = {
    p.stem: yaml.safe_load(p.read_text(encoding="utf-8")) or {}
    for p in sorted(OPENAPI.glob("*.yaml"))
}
NAMES: dict[tuple[str, str], str] = {}
USED: dict[str, tuple[str, str]] = {}


def pascal(name: str) -> str:
    parts = re.split(r"[^0-9A-Za-z]+", name)
    return "".join(p[:1].upper() + p[1:] for p in parts if p)


def ts_key(name: str) -> str:
    return name if re.match(r"^[A-Za-z_$][0-9A-Za-z_$]*$", name) else json.dumps(name)


def register() -> None:
    for stem, doc in DOCS.items():
        for key in (doc.get("components") or {}).get("schemas") or {}:
            name = key
            if name in USED and USED[name] != (stem, key):
                name = pascal(stem) + key
            USED[name] = (stem, key)
            NAMES[(stem, key)] = name


register()


def resolve(ref: str, stem: str) -> tuple[dict, str]:
    target, _, frag = ref.partition("#")
    if target:
        stem = Path(target).name[: -len(".yaml")]
    node = DOCS[stem]
    for part in [p for p in frag.split("/") if p]:
        node = node[part.replace("~1", "/").replace("~0", "~")]
    return node, stem


def parent(text: str) -> str:
    return f"({text})" if (" | " in text or " & " in text) else text


def primitive(name: str) -> str:
    return {
        "string": "string",
        "integer": "number",
        "number": "number",
        "boolean": "boolean",
        "null": "null",
        "object": "Record<string, unknown>",
        "array": "unknown[]",
    }.get(name, "unknown")


def literal(value) -> str:
    if value is None:
        return "null"
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, (int, float)):
        return str(value)
    return json.dumps(str(value), ensure_ascii=False)


def type_of(schema, stem: str) -> str:
    if schema is True or schema is None:
        return "unknown"
    if schema is False:
        return "never"
    if "$ref" in schema:
        target, target_stem = resolve(schema["$ref"], stem)
        key = schema["$ref"].split("/")[-1]
        base = NAMES.get((target_stem, key), key)
        rest = {k: v for k, v in schema.items() if k != "$ref"}
        return f"{base} & {type_of(rest, stem)}" if rest else base
    if "allOf" in schema:
        return " & ".join(parent(type_of(s, stem)) for s in schema["allOf"])
    for combinator in ("oneOf", "anyOf"):
        if combinator in schema:
            return " | ".join(parent(type_of(s, stem)) for s in schema[combinator])
    if "enum" in schema:
        values = [literal(v) for v in schema["enum"]]
        if "null" in str(schema.get("type")) and "null" not in values:
            values.append("null")
        return " | ".join(values) if values else "never"

    declared = schema.get("type")
    names = declared if isinstance(declared, list) else ([declared] if declared else [])

    if "array" in names:
        item = type_of(schema.get("items", {}), stem)
        return f"{parent(item)}[]"
    if "object" in names or "properties" in schema:
        props = schema.get("properties") or {}
        required = set(schema.get("required") or [])
        lines = []
        for key, sub in props.items():
            optional = "" if key in required else "?"
            lines.append(f"  {ts_key(key)}{optional}: {type_of(sub, stem)};")
        extra = schema.get("additionalProperties")
        if isinstance(extra, dict):
            lines.append(f"  [key: string]: {type_of(extra, stem)};")
        elif extra is True:
            lines.append("  [key: string]: unknown;")
        body = "{\n" + "\n".join(lines) + "\n}" if lines else "Record<string, unknown>"
        if "null" in names and body != "Record<string, unknown>":
            body += " | null"
        return body
    if len(names) > 1:
        return " | ".join(primitive(n) for n in names)
    if len(names) == 1:
        return primitive(names[0])
    return "unknown"


def emit_types() -> str:
    out = ["// 由 tools/sdk/gen_ts.py 生成，请勿手改。", ""]
    for stem, doc in DOCS.items():
        schemas = (doc.get("components") or {}).get("schemas") or {}
        if not schemas:
            continue
        out.append(f"// ---- {stem}.yaml ----")
        for key, schema in schemas.items():
            rendered = type_of(schema, stem)
            name = NAMES[(stem, key)]
            if rendered.startswith("{"):
                out.append(f"export interface {name} {rendered}")
            else:
                out.append(f"export type {name} = {rendered};")
            out.append("")
    return "\n".join(out)


def unwrap(schema: dict, stem: str) -> str:
    """拆掉统一信封，返回 data 的类型。

    allOf 里第一支通常是公共 Envelope，它的 data 没有类型；必须按具体程度挑分支，
    否则所有接口都会退化成 unknown。
    """
    if "$ref" in schema:
        schema, stem = resolve(schema["$ref"], stem)
    candidates = []
    for branch in schema.get("allOf") or [schema]:
        branch_stem = stem
        if "$ref" in branch:
            branch, branch_stem = resolve(branch["$ref"], stem)
        data = (branch.get("properties") or {}).get("data")
        if data is None:
            continue
        score = 2 if any(k in data for k in ("$ref", "type", "properties", "oneOf", "allOf")) else 0
        candidates.append((score, data, branch_stem))
    if candidates:
        _, data, data_stem = max(candidates, key=lambda item: item[0])
        return type_of(data, data_stem)
    return type_of(schema, stem)


def response_type(op: dict, stem: str) -> str:
    responses = op.get("responses") or {}
    for status in ("200", "201", "202", "204"):
        resp = responses.get(status)
        if resp is None:
            continue
        if "$ref" in resp:
            resp, _ = resolve(resp["$ref"], stem)
        content = resp.get("content") or {}
        if status == "204" or not content:
            return "void"
        if JSON_MEDIA in content:
            return unwrap((content[JSON_MEDIA] or {}).get("schema") or {}, stem)
        media = next(iter(content))
        return type_of((content[media] or {}).get("schema") or {}, stem)
    return "void"


def params_of(op: dict, stem: str, where: str) -> list[dict]:
    result = []
    for param in op.get("parameters") or []:
        if "$ref" in param:
            param, _ = resolve(param["$ref"], stem)
        if param.get("in") == where:
            result.append(param)
    return result


TYPE_WORDS = {
    "string", "number", "boolean", "unknown", "void", "null", "never",
    "Record", "Promise", "Client", "Array", "FormData",
}


def identifiers(text: str) -> set[str]:
    """收集需要从 types.ts 导入的类型名：本仓库约定 schema 类型为 PascalCase。"""
    return {m for m in re.findall(r"\b[A-Z][A-Za-z0-9_$]*\b", text)} - TYPE_WORDS


def emit_ops(stem: str, doc: dict) -> str:
    imports: set[str] = set()
    blocks: list[str] = []
    local_types = {
        pascal(op["operationId"]) + "Args"
        for item in (doc.get("paths") or {}).values()
        for method in METHODS
        if (op := item.get(method))
    }

    for route, item in (doc.get("paths") or {}).items():
        for method in METHODS:
            op = item.get(method)
            if not op or op.get("x-internal"):
                continue
            fn = op["operationId"]
            path_params = params_of(op, stem, "path")
            query = params_of(op, stem, "query")
            header = params_of(op, stem, "header")
            request_body = op.get("requestBody") or {}
            content = request_body.get("content") or {}
            body_schema = (content.get(JSON_MEDIA) or {}).get("schema")
            multipart = "multipart/form-data" in content
            if body_schema is not None:
                body_type = type_of(body_schema, stem)
            elif multipart:
                body_type = "FormData"
            else:
                body_type = None
            body_required = bool(request_body.get("required"))
            ret = response_type(op, stem)

            has_args = bool(path_params or query or header or body_type)
            required = bool(path_params) or body_required

            args_decl = ""
            if has_args:
                lines = [f"export interface {pascal(fn)}Args {{"]
                for param in path_params:
                    lines.append(f"  {ts_key(param['name'])}: {type_of(param.get('schema') or {}, stem)};")
                if query:
                    lines.append("  query?: {")
                    for param in query:
                        optional = "" if param.get("required") else "?"
                        lines.append(f"    {ts_key(param['name'])}{optional}: {type_of(param.get('schema') or {}, stem)};")
                    lines.append("  };")
                if header:
                    lines.append("  headers?: Record<string, string>;")
                if body_type:
                    optional = "" if body_required else "?"
                    lines.append(f"  body{optional}: {body_type};")
                lines.append("}")
                args_decl = "\n".join(lines) + "\n\n"

            template = route
            for param in path_params:
                template = template.replace("{" + param["name"] + "}", "${args." + param["name"] + "}")
            url = f"`{template}`"

            opts = []
            if query:
                opts.append("query: args.query")
            if header:
                opts.append("headers: args.headers")
            if body_type:
                opts.append("body: args.body")
            call = f"client.request({json.dumps(method.upper())}, {url}"
            if opts:
                call += ", { " + ", ".join(opts) + " }"
            call += ")"

            signature = ""
            if has_args:
                signature = f"args: {pascal(fn)}Args" + ("" if required else " = {}")
            params_text = "client: Client" + (", " + signature if signature else "")
            blocks.append(
                args_decl
                + f"export function {fn}({params_text}): Promise<{ret}> {{\n"
                + f"  return {call};\n"
                + "}\n"
            )
            imports |= identifiers(ret + " " + (args_decl or ""))

    imports -= local_types
    head = [
        "// 由 tools/sdk/gen_ts.py 生成，请勿手改。",
        "import type { Client } from './client';",
    ]
    if imports:
        head.append("import type { " + ", ".join(sorted(imports)) + " } from './types';")
    return "\n".join(head) + "\n\n" + "\n".join(blocks)


CLIENT = r'''// 由 tools/sdk/gen_ts.py 生成，请勿手改。
export interface ClientOptions {
  baseUrl: string;
  getToken?: () => string | null | undefined;
  fetchImpl?: typeof fetch;
  headers?: Record<string, string>;
}

export interface RequestOptions {
  query?: object;
  headers?: Record<string, string>;
  body?: unknown;
  signal?: AbortSignal;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: number;
  readonly traceId?: string;
  readonly data?: unknown;

  constructor(status: number, code: number, message: string, traceId?: string, data?: unknown) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.traceId = traceId;
    this.data = data;
  }
}

export interface Client {
  baseUrl: string;
  request<T>(method: string, path: string, options?: RequestOptions): Promise<T>;
}

function buildQuery(query?: object): string {
  if (!query) return '';
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(query as Record<string, unknown>)) {
    if (value === undefined || value === null || value === '') continue;
    if (Array.isArray(value)) {
      for (const item of value) search.append(key, String(item));
    } else {
      search.set(key, String(value));
    }
  }
  const text = search.toString();
  return text ? `?${text}` : '';
}

export function createClient(options: ClientOptions): Client {
  const doFetch = options.fetchImpl ?? fetch;
  const baseUrl = options.baseUrl.replace(/\/$/, '');

  return {
    baseUrl,
    async request<T>(method: string, path: string, opts: RequestOptions = {}): Promise<T> {
      const headers: Record<string, string> = {
        Accept: 'application/json',
        ...options.headers,
        ...opts.headers,
      };
      const token = options.getToken?.();
      if (token) headers.Authorization = `Bearer ${token}`;
      const isForm = typeof FormData !== 'undefined' && opts.body instanceof FormData;
      if (opts.body !== undefined && !isForm) headers['Content-Type'] = 'application/json';

      const response = await doFetch(baseUrl + path + buildQuery(opts.query), {
        method,
        headers,
        body: opts.body === undefined ? undefined : isForm ? (opts.body as FormData) : JSON.stringify(opts.body),
        signal: opts.signal,
      });

      const text = await response.text();
      if (response.status === 204 || text === '') {
        if (!response.ok) throw new ApiError(response.status, response.status, response.statusText);
        return undefined as T;
      }

      let payload: any;
      try {
        payload = JSON.parse(text);
      } catch {
        payload = text;
      }

      if (!response.ok) {
        const code = payload && typeof payload === 'object' ? Number(payload.code ?? response.status) : response.status;
        const message = payload && typeof payload === 'object' ? String(payload.msg ?? response.statusText) : String(payload);
        throw new ApiError(response.status, code, message, payload?.trace_id, payload?.data);
      }

      if (payload && typeof payload === 'object' && 'code' in payload && 'msg' in payload) {
        if (payload.code !== 0) {
          throw new ApiError(response.status, Number(payload.code), String(payload.msg), payload.trace_id, payload.data);
        }
        return payload.data as T;
      }
      return payload as T;
    },
  };
}
'''


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    (OUT / "types.ts").write_text(emit_types(), encoding="utf-8", newline="\n")
    (OUT / "client.ts").write_text(CLIENT, encoding="utf-8", newline="\n")

    exports = ["types", "client"]
    for stem, doc in DOCS.items():
        if not (doc.get("paths") or {}):
            continue
        (OUT / f"{stem}.ts").write_text(emit_ops(stem, doc), encoding="utf-8", newline="\n")
        exports.append(stem)

    index = ["// 由 tools/sdk/gen_ts.py 生成，请勿手改。"]
    index += [f"export * from './{name}';" for name in exports]
    (OUT / "index.ts").write_text("\n".join(index) + "\n", encoding="utf-8", newline="\n")
    print(f"generated {len(exports) - 2} domain files into {OUT}")


if __name__ == "__main__":
    main()