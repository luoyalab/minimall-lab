# MiniMall

MiniMall is an ecommerce microservice project inspired by the architecture style of OpenIM. The current business surface is deliberately focused so every infrastructure concern can be implemented with production-grade boundaries: explicit contracts, layered services, service discovery, durable events, observability, CI, and documented operational ownership.

## What Is Implemented

- Gin HTTP API gateway for external traffic.
- Internal gRPC calls using generated protobuf contracts.
- etcd service discovery with lease keepalive.
- NATS event bus for asynchronous domain events.
- MySQL logical database split:
  - `user_db`
  - `product_db`
  - `inventory_db`
  - `order_db`
  - `payment_db`
  - `read_db`
- Order state flow:
  - `STOCK_LOCKED`
  - `PAYMENT_PENDING`
  - `PAID` in the read model after payment event consumption.
- Transactional outbox tables in order/payment databases.
- Read model and backend analytics service.
- Structured JSON logs with propagated `X-Trace-ID`.
- `/healthz` and `/metrics` endpoints on services.
- Prometheus scrape configuration.
- Docker Compose deployment.
- Mage management tasks.
- CI workflow, contribution guide, ADR, development docs, and SQL migrations.
- Goose-powered embedded database migrations per service database.
- Standalone protocol module for protobuf contracts and generated gRPC clients.

## Services

| Service | Role |
| --- | --- |
| `api-gateway` | Public Gin HTTP API. |
| `user-service` | User write/read gRPC service, backed by `user_db`. |
| `product-service` | Product gRPC service, backed by `product_db`. |
| `inventory-service` | Stock gRPC service with MySQL row locking, backed by `inventory_db`. |
| `order-service` | Order orchestration gRPC service, backed by `order_db`, publishes outbox events. |
| `payment-service` | Payment gRPC service, backed by `payment_db`, publishes outbox events. |
| `notification-service` | NATS consumer that logs user notifications. |
| `analytics-service` | NATS consumer that maintains `read_db` and exposes admin overview. |
| `etcd` | Service discovery. |
| `nats` | Event bus. |
| `mysql` | Structured storage with logical databases. |
| `prometheus` | Metrics scraper. |

## Architecture

```text
Client
  -> Gin api-gateway
  -> gRPC service calls via etcd discovery
  -> per-domain MySQL databases
  -> transactional outbox
  -> NATS order.events
  -> notification-service
  -> analytics-service read model
```

## Run

```bash
go run github.com/magefile/mage up
```

API gateway:

```text
http://localhost:18000
```

Prometheus:

```text
http://localhost:29090
```

NATS monitoring:

```text
http://localhost:8222
```

etcd client port:

```text
localhost:22379
```

## Smoke Test

```bash
sh scripts/smoke.sh
```

Then pay the returned order:

```bash
curl -X POST http://localhost:18000/payments/{orderID}/pay
```

Check analytics:

```bash
curl http://localhost:18000/admin/overview
```

## Project Layout

```text
cmd/                    service entrypoints (wire pb.Register*Server)
internal/<domain>/      domain model, service, repository, grpc_server.go
internal/order/client/  typed gRPC clients for orchestration
internal/events/        async event subject/type contracts
internal/gateway/       HTTP edge with typed pb clients
internal/kit/           platform only (etcd, NATS, outbox, RPC pool, metrics)
protocol/proto/         RPC + integration event protobuf contracts
protocol/gen/go/pb/     generated gRPC code (minimall-protocol module)
migrations/             per-database schema (single DDL source)
configs/                per-service configuration
deployments/            local infra configuration
docs/                   architecture and development docs
bin/                    local build output (gitignored)
```

## Database Ownership

Every RPC service owns its own logical database and migration directory. See [docs/migrations.md](docs/migrations.md).

```text
user-service       -> user_db       -> migrations/user_db
product-service    -> product_db    -> migrations/product_db
inventory-service  -> inventory_db  -> migrations/inventory_db
order-service      -> order_db      -> migrations/order_db
payment-service    -> payment_db    -> migrations/payment_db
analytics-service  -> read_db       -> migrations/read_db
```

## Protocol Ownership

The protobuf contracts are owned by the standalone `protocol` Go module. Runtime services import generated code through `minimall-protocol/gen/go/pb` instead of generating transport code inside `internal/`. This keeps API contracts versionable and shareable across services, SDKs, gateways, and future external consumers.

## OpenIM Mapping

| OpenIM concept | MiniMall concept |
| --- | --- |
| `cmd/openim-*` | `cmd/*-service` |
| `pkg/common/cmd` | `internal/kit/config.go`, `server.go`, `grpc.go` |
| etcd discovery | `internal/kit/etcd.go` |
| `pkg/rpcli` | generated gRPC clients + `internal/kit/grpc.go` |
| Kafka topics | NATS subject `order.events` |
| `internal/rpc/*` | user/product/inventory/order/payment services |
| `internal/api` | Gin `api-gateway` |
| `protocol/` | `protocol/` standalone protobuf module |
| `prommetrics` | `internal/kit/metrics.go` |
| message transfer pipeline | transactional outbox + NATS consumers |

## Mage

```bash
go run github.com/magefile/mage build
go run github.com/magefile/mage up
go run github.com/magefile/mage down
```

Run `go run github.com/magefile/mage proto` after changing files under `protocol/proto`.
