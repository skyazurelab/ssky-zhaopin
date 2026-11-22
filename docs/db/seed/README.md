# 种子数据

DDL 只建结构，字典类数据放在本目录，由 `hack/migrate --seed` 在**建表之后**执行。

```bash
cd server
go run ./hack/migrate --seed --dry-run     # 看会执行哪些文件
go run ./hack/migrate --seed               # 建表 + 灌种子
```

## 001_region.sql 行政区划

| 项 | 说明 |
| --- | --- |
| 来源 | [modood/Administrative-divisions-of-China](https://github.com/modood/Administrative-divisions-of-China) 的 `dist/pcas-code.json`（MIT） |
| 层级 | 只保留省 / 市 / 区县三级，编码补齐为 6 位（如 `11` → `110000`、`1101` → `110100`），与旧库 `city_code`、`province_code` 对齐 |
| 规模 | 31 省 / 342 市 / 2975 区县，共 3348 行 |
| 范围 | 仅中国大陆；港澳台未收录，需要时单独补 |
| 幂等 | 按 `code` 唯一键插入；不设区的地级市（东莞、中山、儋州）不再重复生成区县行；重灌请先 `TRUNCATE region` 或加 `INSERT IGNORE` |

前端按 `parent_code` 逐级懒加载，接口见 `docs/api/openapi/catalog.yaml` 的 `GET /api/v1/regions`。
数据每年由统计口径微调，升级时重新生成并比对 `code` 增删。