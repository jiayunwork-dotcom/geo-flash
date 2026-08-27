# geo-flash：Go 地热闪蒸分离器核算服务，入口 go run . serve 与 POST /api/sep

给定井口比焓、总质量流量和分离器压力，按 0.1–2.0 MPa 饱和水表做单级或多级闪蒸焓平衡，算出蒸汽干度、蒸汽流量和卤水温度。分离器压力必须落在表内；干度须在 [0,1]（除非 clamp）。多级压力必须严格递减，蒸汽加卤水质量守恒，各级蒸汽焓加末级卤水焓与入口焓守恒。闪蒸蒸汽按饱和熵做汽轮机等熵膨胀；卤水温度可反查压力并与原闪蒸结果交叉核对。给料二氧化硅随闪蒸浓缩，并与卤水温度下的无定形溶解度比较。

## 构建

```
go run . serve -addr :8080
go run . sep example/well-180c.json
go build ./...
go test ./...
```

## API

- `POST /api/sep` — 井口焓、流量、分离压力 → 干度、蒸汽流量、卤水温度
- `POST /api/sat` — 压力 → hf、hg、汽化潜热、Tsat
- `POST /api/train` — 递减级压力 → 多级闪蒸列车
- `POST /api/turbine` — 闪蒸后蒸汽等熵膨胀到冷凝压力
- `POST /api/silica` — 闪蒸后卤水二氧化硅浓缩与溶解度
- `GET /api/health` — 存活

Module targets Go 1.21.
