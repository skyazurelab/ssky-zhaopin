"""按 OpenAPI 里的示例起一个本地 Mock 服务。

  python sdk/mock/server.py --port 8080

行为：
- 路由按契约路径生成，`{id}` 匹配任意单段；静态段多的优先，避免 /job-posts/{id} 抢掉 /job-posts；
- 直接回契约里的 response example（已是完整信封），没有示例时回 code=0 + data=null；
- 204 与 text/plain 也照契约返回；
- 支持 CORS，方便前端本地联调。
"""

from __future__ import annotations

import argparse
import json
import re
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2]
OPENAPI = ROOT / "docs" / "api" / "openapi"
METHODS = ("get", "post", "put", "patch", "delete")
PREFERRED = ("200", "201", "202", "204")


def build_routes():
    routes = []
    for path in sorted(OPENAPI.glob("*.yaml")):
        doc = yaml.safe_load(path.read_text(encoding="utf-8")) or {}
        for url, item in (doc.get("paths") or {}).items():
            pattern = "^" + re.sub(r"\{[^/]+\}", "[^/]+", url) + "$"
            for method in METHODS:
                op = item.get(method)
                if not op or op.get("x-internal"):
                    continue
                status, media, body = pick_example(op, doc)
                routes.append({
                    "method": method.upper(),
                    "regex": re.compile(pattern),
                    "url": url,
                    "operation": op.get("operationId"),
                    "static": len([s for s in url.split("/") if s and not s.startswith("{")]),
                    "status": status,
                    "media": media,
                    "body": body,
                })
    routes.sort(key=lambda r: (-r["static"], -len(r["url"])))
    return routes


def pick_example(op, doc):
    for status in PREFERRED:
        resp = (op.get("responses") or {}).get(status)
        if resp is None:
            continue
        if "$ref" in resp:
            resp = resolve(doc, resp["$ref"])
        if status == "204":
            return 204, None, None
        content = resp.get("content") or {}
        if not content:
            return int(status), None, None
        media = "application/json" if "application/json" in content else next(iter(content))
        media_obj = content[media] or {}
        if "example" in media_obj:
            return int(status), media, media_obj["example"]
        return int(status), media, None
    return 200, "application/json", {"code": 0, "msg": "ok", "data": None, "trace_id": "mock"}


def resolve(doc, ref):
    _, _, frag = ref.partition("#")
    node = doc
    for part in [p for p in frag.split("/") if p]:
        node = node[part]
    return node


class Handler(BaseHTTPRequestHandler):
    routes = []
    delay = 0.0

    def _dispatch(self, method):
        if method == "OPTIONS":
            return self._send(204, None, None)
        path = self.path.split("?", 1)[0]
        for route in self.routes:
            if route["method"] != method or not route["regex"].match(path):
                continue
            body = route["body"]
            if body is None and route["status"] not in (204,):
                body = {"code": 0, "msg": "ok", "data": None, "trace_id": "mock"}
            return self._send(route["status"], route["media"], body, route["operation"])
        return self._send(404, "application/json",
                          {"code": 40401, "msg": "mock 未匹配到路由", "data": None, "trace_id": "mock"})

    def _send(self, status, media, body, operation=None):
        if self.delay:
            import time
            time.sleep(self.delay)
        self.send_response(status)
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key")
        self.send_header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
        if operation:
            self.send_header("X-Mock-Operation", operation)
        if status == 204 or body is None:
            self.end_headers()
            return
        if media == "application/json":
            data = json.dumps(body, ensure_ascii=False).encode("utf-8")
            self.send_header("Content-Type", "application/json; charset=utf-8")
        else:
            data = str(body).encode("utf-8")
            self.send_header("Content-Type", f"{media or 'text/plain'}; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        self._dispatch("GET")

    def do_POST(self):
        self._dispatch("POST")

    def do_PUT(self):
        self._dispatch("PUT")

    def do_PATCH(self):
        self._dispatch("PATCH")

    def do_DELETE(self):
        self._dispatch("DELETE")

    def do_OPTIONS(self):
        self._dispatch("OPTIONS")

    def log_message(self, fmt, *args):
        print("%s %s" % (self.address_string(), fmt % args))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=8080)
    parser.add_argument("--delay", type=float, default=0.0, help="每个请求的模拟延迟（秒）")
    args = parser.parse_args()

    Handler.routes = build_routes()
    Handler.delay = args.delay
    print(f"mock 路由 {len(Handler.routes)} 条，监听 http://{args.host}:{args.port}")
    print("示例：curl http://127.0.0.1:%d/api/v1/regions" % args.port)
    ThreadingHTTPServer((args.host, args.port), Handler).serve_forever()


if __name__ == "__main__":
    main()