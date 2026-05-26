# 贡献指南

MiniMall 按生产级微服务套件组织。提交变更时请遵守以下约定：

- 服务入口放在 `cmd/<service>`。
- 业务规则放在 `internal/<domain>/service.go`。
- 持久化通过 repository 接口隔离。
- 服务间 API 必须在 `protocol/proto/<domain>/` 中声明；异步事件在 `protocol/proto/events/`。
- 生成的 protobuf 代码位于独立模块 `protocol/gen/go/pb`。
- DDL 变更必须写在所属服务的 `migrations/<db>/` 目录。
- 每个迁移文件必须同时包含 `-- +goose Up` 与 `-- +goose Down`。
- 新的横切能力放在 `internal/kit`（仅平台，不放领域模型）。
- 各服务通过 `grpc_server.go` 直接实现 `pb.*Server`，禁止使用 `map[string]any` RPC 适配层。
- 有意义的行为变更需附带聚焦的测试。
- **项目文档（README、docs/、ADR、protocol/README 等）统一使用中文撰写。**

提交 PR 前请执行：

```bash
go run github.com/magefile/mage proto
go run github.com/magefile/mage test
go run github.com/magefile/mage build
docker compose config
```
