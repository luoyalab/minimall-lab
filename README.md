# MiniMall Lab

MiniMall Lab is a tiny ecommerce system built to study the same architecture ideas used by OpenIM:

- independent service binaries under `cmd/*`
- service registration and discovery through `registry-service`
- synchronous service-to-service HTTP RPC
- asynchronous event delivery through NATS
- MySQL as the structured business database
- `/healthz` and `/metrics` on every service
- Docker Compose and Prometheus deployment

## Services

| Service | Responsibility |
| --- | --- |
| `registry-service` | Minimal service registry, like a tiny etcd/discovery layer. |
| `api-gateway` | Public HTTP entrypoint. |
| `user-service` | User registration and lookup. |
| `product-service` | Product creation and lookup. |
| `inventory-service` | Stock set, query, deduct, rollback. |
| `order-service` | Creates orders by calling user/product/inventory/payment services. |
| `payment-service` | Creates payments and publishes payment events to NATS. |
| `notification-service` | Queue-subscribes to NATS and logs notifications. |
| `mysql` | Structured storage for ecommerce data. |
| `nats` | Event bus for async business events. |
| `prometheus` | Scrapes service metrics. |

## Architecture

```text
Client
  -> api-gateway
  -> order-service
     -> user-service
     -> product-service
     -> inventory-service
     -> payment-service
        -> NATS subject: order.events
           -> notification-service
```

The intent is not to build a full ecommerce platform. The intent is to learn the microservice skeleton:

```text
cmd entrypoint
  -> shared startup helpers
  -> service registration
  -> service discovery
  -> domain service
  -> sync RPC
  -> async event bus
  -> metrics
  -> compose deployment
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

## Smoke Test

```bash
sh scripts/smoke.sh
```

Then pay the returned order:

```bash
curl -X POST http://localhost:18000/payments/{orderID}/pay
```

Watch notification logs:

```bash
docker compose logs -f notification-service
```

## How This Maps To OpenIM

| OpenIM concept | MiniMall Lab concept |
| --- | --- |
| `cmd/openim-*` | `cmd/*-service` |
| `pkg/common/cmd` | `internal/kit/server.go` and env startup |
| etcd discovery | `registry-service` |
| `pkg/rpcli` | `internal/kit/client.go` |
| Kafka topics | NATS subject `order.events` |
| Mongo/Redis storage split | MySQL for ecommerce relational data |
| `internal/rpc/*` | user/product/inventory/order/payment services |
| `internal/api` | `api-gateway` |
| `prommetrics` | `internal/kit/metrics.go` |

## Next Upgrade Steps

1. Replace HTTP RPC with gRPC/protobuf.
2. Add trace IDs and structured logs.
3. Add an order state machine and transactional outbox.
4. Split read models from write models.
5. Add Kubernetes manifests.
