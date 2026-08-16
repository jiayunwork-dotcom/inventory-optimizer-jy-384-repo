# inventory-optimizer

仓库库存 ABC 分类与安全库存优化工具。

读取 `items.csv`（`sku,annual_demand,unit_cost,lead_time_days`），对库存物料按
年度使用金额做 ABC/Pareto 分类，并计算安全库存与订货点。

## 用法

```
go run . -input items.csv [-z 1.65]
```

- `-input`：必填，CSV 文件路径。缺失或非法 → 用法提示到 stderr 并退出码 2。
- `-z`：可选，安全系数（默认 1.65）。
- 数据非法 → 错误信息到 stderr，退出码 1。

## 内部包

- `internal/parse` — 解析 CSV 为 `[]Item`。
- `internal/abc` — 按年度使用金额做 ABC 分类。
- `internal/stock` — 计算安全库存与订货点。

## 构建与测试

```
go vet ./...
go build ./...
go test ./...
```

## 示例数据

见 `example/items.csv`。
