# MiniMall Lab

MiniMall Lab is a compact ecommerce microservice lab inspired by the architecture style of OpenIM. The business logic is intentionally small, but the infrastructure pattern is complete enough to study production-style service decomposition.

## What Is Implemented

- Gin HTTP API gateway for external traffic.
- Internal gRPC calls using protobuf `structpb.Struct` payloads.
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
make up
```

API gateway:

```text
http://localhost:18000
```

Prometheus:

```text
http://localhost:19090
```

NATS monitoring:

```text
http://localhost:8222
```

etcd client port:

```text
localhost:12379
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

## OpenIM Mapping

| OpenIM concept | MiniMall Lab concept |
| --- | --- |
| `cmd/openim-*` | `cmd/*-service` |
| `pkg/common/cmd` | `internal/kit/config.go`, `server.go`, `grpc.go` |
| etcd discovery | `internal/kit/etcd.go` |
| `pkg/rpcli` | `internal/kit/grpc.go` client |
| Kafka topics | NATS subject `order.events` |
| `internal/rpc/*` | user/product/inventory/order/payment services |
| `internal/api` | Gin `api-gateway` |
| `prommetrics` | `internal/kit/metrics.go` |
| message transfer pipeline | transactional outbox + NATS consumers |

## Mage

```bash
go run github.com/magefile/mage build
go run github.com/magefile/mage up
go run github.com/magefile/mage down
```

The lab uses protobuf `structpb.Struct` for gRPC payloads to keep the focus on architecture. See `proto/minimall.proto` for the current contract. A later iteration can replace this with generated business-specific request/response types.
