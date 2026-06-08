# MiniMall

MiniMall 是一个受 OpenIM 架构风格启发的电商微服务项目。当前业务面刻意保持精简，以便在显式契约、分层服务、服务发现、可靠事件、可观测性、CI 与文档化运维归属等方面，按生产级边界落地基础设施能力。

## 已实现能力

- 对外流量：Gin HTTP API 网关。
- 服务间调用：基于 protobuf 生成的 gRPC 契约。
- etcd 服务发现（租约保活）。
- NATS 事件总线（异步领域事件）。
- MySQL 逻辑库拆分：
  - `user_db`
  - `product_db`（商品目录）
  - `inventory_db`（库存）
  - `order_db`
  - `payment_db`
  - `read_db`
- 订单状态流转：
  - `STOCK_LOCKED`
  - `PAYMENT_PENDING`
  - 支付事件消费后，读模型为 `PAID`。
- order/payment 库中的事务性 Outbox 表。
- 读模型与后台 analytics 服务。
- 可观测性三支柱：Prometheus 指标、OpenTelemetry → Jaeger 链路、Promtail/Loki 日志（Grafana 统一看板）。
- 结构化 JSON 日志，传播 `X-Trace-ID` / W3C Trace Context。
- 各服务提供 `/healthz`、`/readyz` 与 `/metrics`。
- Docker Compose 本地部署。
- Mage 任务编排。
- CI、贡献指南、ADR、开发文档与 SQL 迁移。
- 各服务库使用 Goose 嵌入式迁移。
- 独立 `protocol` 模块承载 protobuf 与 gRPC 生成代码。

## 服务一览

| 服务 | 职责 |
| --- | --- |
| `api-gateway` | 对外 Gin HTTP API。 |
| `user-service` | 用户读写 gRPC，数据在 `user_db`。 |
| `product-service` | 商品目录：类目、品牌、SPU/SKU、图片；`product_id` 即 SKU（兼容下单），数据在 `product_db`。 |
| `inventory-service` | 库存 gRPC（扣减/回滚/查询），数据在 `inventory_db`，与商品库隔离。 |
| `order-service` | 订单编排 gRPC，数据在 `order_db`，发布 Outbox 事件。 |
| `payment-service` | 支付 gRPC，数据在 `payment_db`，发布 Outbox 事件。 |
| `notification-service` | NATS 消费者，记录用户通知。 |
| `analytics-service` | CQRS 查询服务：事件投影 + 报表 API。 |
| `cdc-sync-service` | Binlog CDC：同步 `order_db`/`payment_db` → `read_db`。 |
| `etcd` | 服务发现。 |
| `nats` | 事件总线。 |
| `mysql` | 结构化存储（逻辑库隔离）。 |
| `prometheus` | 指标抓取与告警规则。 |
| `grafana` | Metrics / Logs / Traces 看板。 |
| `jaeger` | 分布式链路追踪 UI。 |
| `loki` / `promtail` | PLG 日志管道。 |

## 架构概览

```text
Client
  -> Gin api-gateway
  -> 经 etcd 发现的 gRPC 服务
  -> 各域独立 MySQL 逻辑库
  -> 事务性 Outbox
  -> NATS order.events
  -> notification-service
  -> analytics-service 读模型
```

## 启动

```bash
go run github.com/magefile/mage up       # 启动（不重复编译镜像）
go run github.com/magefile/mage rebuild  # 修改 Go 代码后重新构建
```

若 Docker 磁盘已被旧构建占满：`go run github.com/magefile/mage prune`。

API 网关：

```text
http://localhost:18000
```

前端开发（商城前台 + 后台管理）：

```bash
cd frontend
npm install
npm run dev
```

默认访问：

```text
http://localhost:5173
```

前后台联调最短路径：

```text
1) 管理员登录: /admin-login （账号 admin / 密码 minimall-admin）
2) 后台一键发布: /admin/publish （创建商品 + 设库存 + 可选创建并发布秒杀）
3) 用户注册/登录: /login （用户名密码，返回 JWT）
4) 普通购买: 首页选购 -> 服务端购物车 /cart -> 提交订单 -> /orders 或 /me 支付
5) 参与秒杀: 首页「限时秒杀」区直接抢购 -> /cart -> 提交秒杀订单
```

五阶段 API 说明见 [docs/minimal-mall-api.md](docs/minimal-mall-api.md)。

| 组件 | 地址 |
| --- | --- |
| Prometheus | http://localhost:29090 |
| Grafana | http://localhost:3000 （admin / minimall） |
| Jaeger | http://localhost:16686 |

详见 [docs/observability.md](docs/observability.md)。

NATS 监控：

```text
http://localhost:8222
```

etcd 客户端端口：

```text
localhost:22379
```

## 冒烟测试

```bash
sh scripts/smoke.sh
```

对返回的订单发起支付（需先 `POST /auth/token` 获取 JWT，`smoke.sh` 已自动处理）：

```bash
curl -H "Authorization: Bearer <token>" -X POST http://localhost:18000/payments/{orderID}/pay
```

查看统计（需管理端密钥 `X-Admin-Key`，默认见 `configs/api-gateway.yml`）：

```bash
curl -H "X-Admin-Key: minimall-admin-key" http://localhost:18000/admin/overview
curl -H "X-Admin-Key: minimall-admin-key" "http://localhost:18000/admin/orders?status=PAID&sortBy=amount&pageSize=5"
curl -H "X-Admin-Key: minimall-admin-key" "http://localhost:18000/admin/stats/daily?from=2026-05-01&to=2026-05-27"
```

CQRS（命令/查询分离、**Outbox 事件 + Binlog CDC** 双通道、报表 API）见 [docs/cqrs.md](docs/cqrs.md) 与 [docs/cqrs-cdc-requirements.md](docs/cqrs-cdc-requirements.md)。
```

四层架构（Nginx / etcd 动态配置 / Redis+MinIO / JetStream）实现说明见 [docs/layers.md](docs/layers.md)。

## 文档导航

- **[学习指南（推荐从这里开始）](docs/learning-guide.md)**
- [架构说明](docs/architecture.md)
- [后端接口与分层设计](docs/backend-architecture.md)
- [开发指南](docs/development.md)
- [部署说明](docs/deployment.md)
- [测试指南](docs/testing.md)
- [数据库迁移](docs/migrations.md)
- [RPC 内部文档](docs/rpc-internal.md)
- [API 接口文档](docs/api-reference.md)
- [OpenAPI 3.1 草案](docs/openapi.yaml)
- [文档规范](docs/documentation-standards.md)
- [压测方案](docs/performance-test-plan.md)
- [前端架构方案](docs/frontend-architecture.md)
- [文档模板：API](docs/templates/api-endpoint-template.md)
- [文档模板：RPC 变更](docs/templates/rpc-change-template.md)

## 目录结构

```text
cmd/                    服务入口（pb.Register*Server）
internal/<domain>/      领域模型、service、repository、grpc_server.go
internal/order/client/  订单编排用的类型化 gRPC 客户端
internal/events/        异步事件 subject / type 常量
internal/gateway/       HTTP 边缘层（类型化 pb 客户端）
internal/kit/           仅平台能力（etcd、NATS、outbox、RPC 连接池、指标）
protocol/proto/         RPC 与集成事件 protobuf 契约
protocol/gen/go/pb/     生成的 gRPC 代码（minimall-protocol 模块）
migrations/             各库 DDL（唯一 schema 来源）
configs/                各服务配置
deployments/            本地基础设施配置
docs/                   架构与开发文档
bin/                    本地构建产物（gitignore）
```

## 数据库归属

每个 RPC 服务拥有自己的逻辑库与迁移目录，详见 [docs/migrations.md](docs/migrations.md)。

```text
user-service       -> user_db       -> migrations/user_db
product-service    -> product_db    -> migrations/product_db
inventory-service  -> inventory_db  -> migrations/inventory_db
order-service      -> order_db      -> migrations/order_db
payment-service    -> payment_db    -> migrations/payment_db
analytics-service  -> read_db       -> migrations/read_db
```

## Protocol 归属

protobuf 契约由独立 Go 模块 `protocol` 维护。运行时服务通过 `minimall-protocol/gen/go/pb` 引用生成代码，不在 `internal/` 内生成传输层代码。这样契约可独立版本化，并可供各服务、SDK、网关及未来外部消费者共享。

## 与 OpenIM 的对应关系

| OpenIM 概念 | MiniMall 概念 |
| --- | --- |
| `cmd/openim-*` | `cmd/*-service` |
| `pkg/common/cmd` | `internal/kit`（config、server、grpc 拦截器等） |
| etcd 发现 | `internal/kit/etcd.go` |
| `pkg/rpcli` | `internal/kit/rpc_pool.go` + `internal/order/client` |
| Kafka 主题 | NATS 主题 `order.events` |
| `internal/rpc/*` | user/product/order/payment 等服务 |
| `internal/api` | Gin `api-gateway` |
| `protocol/` | 独立 `protocol/` 模块 |
| `prommetrics` | `internal/kit/metrics.go` |
| 消息管道 | 事务性 Outbox + NATS 消费者 |

## Mage 常用命令

```bash
go run github.com/magefile/mage build
go run github.com/magefile/mage up
go run github.com/magefile/mage rebuild
go run github.com/magefile/mage down
go run github.com/magefile/mage prune
```

修改 `protocol/proto` 下文件后，请执行：

```bash
go run github.com/magefile/mage proto
```

镜像版本、环境文件、健康检查和 `db-migrator` 发布步骤见 [docs/deployment.md](docs/deployment.md)。
