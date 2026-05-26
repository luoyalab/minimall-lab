# Architecture

MiniMall uses explicit service ownership, typed contracts, independent database schemas, and observable runtime boundaries.

## Runtime Topology

```text
Client
  -> api-gateway (Gin)
  -> gRPC services discovered through etcd
  -> per-domain MySQL databases
  -> transactional outbox
  -> NATS subjects
  -> read-model and notification consumers
```

## Service Boundaries

| Service | Owns | Database |
| --- | --- | --- |
| user-service | user profile lifecycle | `user_db` |
| product-service | product catalog | `product_db` |
| inventory-service | stock and row-level locking | `inventory_db` |
| order-service | order orchestration and outbox | `order_db` |
| payment-service | payment lifecycle and outbox | `payment_db` |
| analytics-service | read model and admin statistics | `read_db` |
| notification-service | async notification side effects | none |

Each service runs only its own `migrations/<db>` directory at startup. The `goose_db_version` table lives inside each service-owned database, so DDL version state is isolated by service boundary.

## Protocol Boundary

All gRPC contracts live in the standalone `protocol` Go module:

```text
protocol/proto/<domain>/*.proto
  -> protocol/gen/go/pb
  -> imported by api-gateway and RPC services
```

The service implementation module does not own generated transport code under `internal/`. This mirrors the production pattern where API contracts are versioned independently from service internals and can be consumed by SDKs, gateways, tests, and other services.

## Synchronous And Async Flow

Order creation is synchronous until a durable order is stored:

```text
api-gateway
  -> order-service
     -> user-service
     -> product-service
     -> inventory-service
     -> payment-service
```

Events are emitted through the transactional outbox:

```text
domain transaction
  -> write aggregate
  -> write outbox_events
  -> background publisher
  -> NATS order.events
  -> analytics-service / notification-service
```

## Why MySQL

This ecommerce domain has relational, transactional data: orders, payments, inventory, and unique constraints. MySQL is a better default than document storage here. The project uses logical database isolation first; physical database isolation can be introduced later without changing service ownership.

## Why NATS

NATS keeps the event bus lightweight for a small service suite. It is enough for domain event fanout and lets the project focus on service boundaries, outbox semantics, and consumer read models.
