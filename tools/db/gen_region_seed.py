"""生成行政区划种子数据 docs/db/seed/001_region.sql。

数据源：modood/Administrative-divisions-of-China（MIT）的 dist/pcas-code.json，
只保留省/市/区县三级，编码补齐为 6 位，与旧库 province_code / city_code 对齐。

用法：
    python tools/db/gen_region_seed.py                  # 默认从 jsDelivr 拉取
    python tools/db/gen_region_seed.py --input pcas.json # 用本地文件
"""
from __future__ import annotations

import argparse
import io
import json
import os
import urllib.request

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
OUT = os.path.join(ROOT, "docs", "db", "seed", "001_region.sql")
URLS = [
    "https://gcore.jsdelivr.net/gh/modood/Administrative-divisions-of-China@master/dist/pcas-code.json",
    "https://cdn.jsdelivr.net/gh/modood/Administrative-divisions-of-China@master/dist/pcas-code.json",
    "https://raw.githubusercontent.com/modood/Administrative-divisions-of-China/master/dist/pcas-code.json",
]
HEADER = """-- 行政区划种子数据（GB/T 2260）
-- 来源：https://github.com/modood/Administrative-divisions-of-China
--       文件 dist/pcas-code.json（省级 %d / 市级 %d / 区县 %d）
-- 生成方式：tools/db/gen_region_seed.py，仅保留省/市/区县三级，编码补齐为 6 位。
-- 执行：go run ./hack/migrate --seed   （在 server/ 下）
"""


def fetch(urls: list[str]) -> bytes:
    last = None
    for url in urls:
        try:
            with urllib.request.urlopen(url, timeout=60) as resp:
                return resp.read()
        except Exception as exc:  # noqa: BLE001 - 依次尝试镜像
            last = exc
    raise SystemExit(f"下载失败：{last}")


def six(code: str, level: int) -> str:
    if level == 1:
        return code.ljust(2, "0") + "0000"
    if level == 2:
        return code.ljust(4, "0") + "00"
    return code


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--input", default="", help="本地 pcas-code.json 路径")
    args = parser.parse_args()

    raw = io.open(args.input, "rb").read() if args.input else fetch(URLS)
    data = json.loads(raw.decode("utf-8"))

    rows = []
    for pi, prov in enumerate(data, start=1):
        pcode = six(prov["code"], 1)
        rows.append((pcode, prov["name"], 1, "", pcode, pcode, pi))
        for ci, city in enumerate(prov.get("children") or [], start=1):
            ccode = six(city["code"], 2)
            rows.append((ccode, city["name"], 2, pcode, pcode, ccode, ci))
            for di, area in enumerate(city.get("children") or [], start=1):
                acode = six(area["code"], 3)
                # 不设区的地级市（如东莞、中山）源数据会把城市自身列为一个区县，
                # 与市级 code 重复，置入唯一键 region.uk_code 会冲突，直接跳过。
                if acode == ccode:
                    continue
                rows.append((acode, area["name"], 3, ccode, pcode, ccode, di))

    counts = (sum(1 for r in rows if r[2] == 1), sum(1 for r in rows if r[2] == 2),
              sum(1 for r in rows if r[2] == 3))
    lines = [HEADER % counts]
    batch = []
    for code, name, level, parent, province, city, sort in rows:
        escaped = name.replace("\\", "\\\\").replace("'", "''")
        batch.append(f"('{code}','{escaped}',{level},'{parent}','{province}','{city}',{sort})")
        if len(batch) >= 200:
            lines.append("INSERT INTO `region` (`code`,`name`,`level`,`parent_code`,`province_code`,`city_code`,`sort`) VALUES\n"
                         + ",\n".join(batch) + ";\n")
            batch = []
    if batch:
        lines.append("INSERT INTO `region` (`code`,`name`,`level`,`parent_code`,`province_code`,`city_code`,`sort`) VALUES\n"
                     + ",\n".join(batch) + ";\n")

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    io.open(OUT, "w", encoding="utf-8", newline="\n").write("\n".join(lines))
    print(f"rows={len(rows)} prov={counts[0]} city={counts[1]} district={counts[2]} -> {OUT}")


if __name__ == "__main__":
    main()