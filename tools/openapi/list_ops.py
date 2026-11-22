"""List endpoints of one or all OpenAPI contract files."""

import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2] / "docs" / "api" / "openapi"
METHODS = {"get", "post", "put", "patch", "delete"}


def main() -> int:
    names = sys.argv[1:] or sorted(p.stem for p in ROOT.glob("*.yaml"))
    for name in names:
        path = ROOT / f"{name}.yaml"
        doc = yaml.safe_load(path.read_text(encoding="utf-8"))
        print(f"== {name}")
        for url, ops in (doc.get("paths") or {}).items():
            for method, op in ops.items():
                if method in METHODS:
                    print(f"{method.upper():6} {url:60} {op.get('operationId', '')}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())