基于 Go 实现的 SnowShield 项目，一款协调高山道路雪崩监测、封控、疏散与安全复开的联动服务。

服务默认监听 `127.0.0.1:21219`，数据写入 `SNOWSHIELD_DATA_DIR` 指定的本地目录。

运行方式：`go run ./cmd/snowshield`

离线构建方式：`go build -mod=vendor ./...`

健康与状态接口包括 `/healthz`、`/api/zones`、`/api/closures` 和 `/api/releases`。
