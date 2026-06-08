# 测试指南

MiniMall 采用四层测试金字塔，由下到上：**单元 → API(httptest) → 集成(Testcontainers) → E2E(真实栈)**。

```
                    ┌─────────────────┐
                    │ 4. E2E          │  api_full_test.py + test/e2e
                    └────────┬────────┘
              ┌──────────────┴──────────────┐
              │ 3. Integration              │  test/integration (MySQL 容器)
              └──────────────┬──────────────┘
        ┌────────────────────┴────────────────────┐
        │ 2. API / HTTP (httptest + mock gRPC)   │  internal/gateway/api_coverage_test.go
        └────────────────────┬────────────────────┘
  ┌──────────────────────────┴──────────────────────────┐
  │ 1. Unit (table-driven, domain logic)                 │  internal/*/*_test.go
  └──────────────────────────────────────────────────────┘
```

## 快速命令

```bash
# 第 1–2 层：单元 + API 覆盖 + race + 契约检查
sh scripts/test_unit.sh

# Go lint
sh scripts/lint.sh

# 第 3–4 层：需 Docker（Testcontainers + compose 栈）
sh scripts/test_integration.sh

# 仅 API 层（内存 httptest，最快）
go test -race -short -count=1 ./internal/gateway/...

# 仅集成层
go test -tags=integration -race -count=1 ./test/integration/...

# 仅 E2E（网关已启动）
BASE_URL=http://localhost:18000 go test -tags=e2e -count=1 ./test/e2e/...

# 基准测试
go test -bench=. -benchmem ./internal/gateway/...
```

## 各层说明

| 层级 | 目录 / 文件 | 技术 | CI |
| --- | --- | --- | --- |
| 1 单元 | `internal/order`, `internal/user`, `internal/flashsale` 等 | `testing` 表格驱动、`testify` | `unit` job |
| 2 API | `internal/gateway/api_coverage_test.go` | `httptest` + `fullStubClients()` 全覆盖路由 | `unit` job |
| 3 集成 | `test/integration/*_integration_test.go` | `testcontainers-go` + goose 迁移 | `integration` job |
| 4 E2E | `scripts/api_full_test.py`, `test/e2e/` | 真实 HTTP / `BASE_URL` | `integration` job |

新增 HTTP 路由时：

1. 在 `router.go` 注册
2. 更新 `internal/gateway/routes_manifest_test.go` 中的 `documentedHTTPRoutes`
3. 在 `api_coverage_test.go` 增加 `apiCase`
4. 在 `scripts/api_full_test.py` 增加探测（E2E）

## 覆盖率与质量红线

- `scripts/test_unit.sh` 对 `./internal/...` 默认门禁 **≥ 12%**（可用 `MIN_INTERNAL_COVERAGE=15` 调整）
- 使用 **`-race`** 开启竞争检测
- 契约：`scripts/contract_check.py` 比对 OpenAPI 与路由
- Lint：`scripts/lint.sh` 与 CI 的 `golangci-lint` 使用同一份 `.golangci.yaml`

```bash
go test ./internal/... -coverprofile=coverage.out -covermode=atomic
go tool cover -html=coverage.out
```

## Mock 约定

- `fullStubClients()`：API 层默认 gRPC 桩，所有方法返回成功
- `testClients()`：同 `fullStubClients()`，供需要定制行为的测试覆盖字段

## 压测（可选）

Staging 环境使用 vegeta / k6 / wrk 验证限流与超时，见 `scripts/load/`。
